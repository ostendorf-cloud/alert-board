// SPDX-License-Identifier: Elastic-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/address"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

const uniqueViolation = "23505"

// conflict turns a duplicate key into the error for it.
func conflict(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == uniqueViolation {
		return accounts.ErrConflict
	}
	return err
}

// provision gives an account its place on the board: the user that memberships refer to and an
// organization of its own. It does so once. A person without a membership does not get another one.
func (s *Service) provision(ctx context.Context, id uuid.UUID, identity accounts.Identity, email, name string) error {
	return db.InTx(ctx, s.o.Pool, func(q *sqlcgen.Queries) error {
		// The lock stops a deletion of the account, and two sign-ins at once take turns.
		_, err := q.LockActiveAccount(ctx, id)
		if db.IsNoRows(err) {
			return accounts.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("lock the account: %w", err)
		}
		exists, err := q.UserExists(ctx, id)
		if err != nil {
			return fmt.Errorf("find the user: %w", err)
		}
		if exists {
			return nil
		}
		n, err := q.InsertUser(ctx, sqlcgen.InsertUserParams{ID: id, Issuer: identity.Issuer, Subject: identity.Subject, Email: email, Name: name})
		if err != nil {
			return fmt.Errorf("create the user: %w", err)
		}
		if n == 0 {
			return accounts.ErrConflict
		}
		title := name
		if title == "" {
			title, _, _ = strings.Cut(email, "@")
		}
		organization := uuid.Must(uuid.NewV7())
		if err := q.InsertOrganization(ctx, sqlcgen.InsertOrganizationParams{ID: organization, Name: title}); err != nil {
			return fmt.Errorf("create the organization: %w", err)
		}
		if err := q.InsertMembership(ctx, sqlcgen.InsertMembershipParams{OrganizationID: organization, UserID: id, Role: "owner"}); err != nil {
			return fmt.Errorf("create the membership: %w", err)
		}
		return nil
	})
}

// followAddress stores the address that the provider vouches for now. The account takes it over when
// its own address came from this identity. An address of another account is refused.
func (s *Service) followAddress(ctx context.Context, id uuid.UUID, identity accounts.Identity, email string) error {
	now := s.o.Now().UTC()
	return conflict(db.InTx(ctx, s.o.Pool, func(q *sqlcgen.Queries) error {
		current, err := q.LockActiveAccount(ctx, id)
		if db.IsNoRows(err) {
			return accounts.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("lock the account: %w", err)
		}
		recorded, err := q.IdentityEmail(ctx, sqlcgen.IdentityEmailParams{Issuer: identity.Issuer, Subject: identity.Subject, AccountID: id})
		if db.IsNoRows(err) {
			return accounts.ErrUnauthorized
		}
		if err != nil {
			return fmt.Errorf("read the address of the identity: %w", err)
		}
		if recorded != email {
			if err := q.SaveIdentityEmail(ctx, sqlcgen.SaveIdentityEmailParams{Issuer: identity.Issuer, Subject: identity.Subject, Email: email, Now: now}); err != nil {
				return fmt.Errorf("store the address of the identity: %w", err)
			}
		}
		if current == email || (recorded != "" && address.Key(recorded) != address.Key(current)) {
			return nil
		}
		if err := q.UpdateAccountEmail(ctx, sqlcgen.UpdateAccountEmailParams{ID: id, Email: email, EmailKey: address.Key(email), Now: now}); err != nil {
			return fmt.Errorf("store the address of the account: %w", err)
		}
		if err := q.UpdateUserEmail(ctx, sqlcgen.UpdateUserEmailParams{ID: id, Email: email}); err != nil {
			return fmt.Errorf("store the address of the user: %w", err)
		}
		return nil
	}))
}
