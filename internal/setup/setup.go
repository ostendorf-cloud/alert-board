// SPDX-License-Identifier: Elastic-2.0

// Package setup holds the rules that sources, Heartbeats and channels share.
package setup

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// ErrSecretUsed says that a supplied secret is the current one or belongs to another entry. It does
// not say which.
var ErrSecretUsed = errors.New("the secret is in use")

// NameTakenError says that a live entry of the collection already has the name.
type NameTakenError struct {
	// ID is the entry with the name.
	ID uuid.UUID
}

func (e *NameTakenError) Error() string { return "an entry has this name" }

// RequireFreeName fails with a NameTakenError when find returns an entry. The organization stays
// locked until the transaction ends, so of two creates in any process the second one sees the first.
// find has to be a statement of its own: one that waited for the lock would not see the new entry.
func RequireFreeName(ctx context.Context, q *sqlcgen.Queries, organizationID uuid.UUID, find func() (uuid.UUID, error)) error {
	if _, err := q.LockOrganization(ctx, organizationID); err != nil {
		return fmt.Errorf("lock the organization: %w", err)
	}
	id, err := find()
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the name: %w", err)
	}
	return &NameTakenError{ID: id}
}

// SecretError turns the refusal of a second row with the same hash into ErrSecretUsed. The error of
// the database stays out, because its detail names the hash.
func SecretError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" &&
		(pgErr.ConstraintName == "sources_token_hash_key" || pgErr.ConstraintName == "heartbeats_token_hash_key") {
		return ErrSecretUsed
	}
	return err
}
