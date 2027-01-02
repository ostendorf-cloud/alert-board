// SPDX-License-Identifier: Elastic-2.0

// Package account removes what the board holds about a person who deletes the account, and exports it
// before. The shared accounts themselves belong to the library accounts-go.
package account

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// maxOrganizations is the most organizations of one person that a deletion or an export handles.
const maxOrganizations = 1000

var (
	errTooMany    = errors.New("the person belongs to too many organizations")
	errNoSnapshot = errors.New("an accepted deletion has no confirmed organizations")
)

// Affected is an organization of a person who deletes the account.
type Affected struct {
	ID   uuid.UUID
	Name string
	// LastOwner says that nobody else owns it, so other members need a new owner.
	LastOwner bool
	// OtherMembers are the active members who stay.
	OtherMembers int64
}

// Deletions decides what an account deletion removes.
type Deletions struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
	mail   bool
}

// NewDeletions applies the confirmation policy for this installation.
func NewDeletions(pool *pgxpool.Pool, logger *slog.Logger, mail bool) *Deletions {
	return &Deletions{pool: pool, logger: logger, mail: mail}
}

func affected(ctx context.Context, q *sqlcgen.Queries, userID uuid.UUID) ([]Affected, error) {
	rows, err := q.DeletionImpact(ctx, sqlcgen.DeletionImpactParams{UserID: userID, MaxRows: maxOrganizations + 1})
	if err != nil {
		return nil, fmt.Errorf("read the organizations of the person: %w", err)
	}
	if len(rows) > maxOrganizations {
		return nil, errTooMany
	}
	out := make([]Affected, len(rows))
	for i, r := range rows {
		out[i] = Affected(r)
	}
	return out, nil
}

// Blocking reports whether other members would lose their last owner.
func (a Affected) Blocking() bool { return a.LastOwner && a.OtherMembers > 0 }

func (d *Deletions) needsConfirmation(ctx context.Context, q *sqlcgen.Queries, id uuid.UUID) (bool, error) {
	if !d.mail {
		return false, nil
	}
	verified, err := q.AddressVerified(ctx, id)
	if err != nil {
		return false, fmt.Errorf("read address verification: %w", err)
	}
	return !verified, nil
}

// Impact returns the organizations and whether the person must first confirm their address.
func (d *Deletions) Impact(ctx context.Context, id uuid.UUID) ([]Affected, bool, error) {
	q := sqlcgen.New(d.pool)
	required, err := d.needsConfirmation(ctx, q, id)
	if err != nil {
		return nil, false, err
	}
	all, err := affected(ctx, q, id)
	return all, required, err
}

type confirmationKey struct{}

// WithConfirmation carries the exact list shown in the dialog, including an empty list.
func WithConfirmation(ctx context.Context, ids []uuid.UUID) context.Context {
	return context.WithValue(ctx, confirmationKey{}, ids)
}

// Check runs inside the same transaction that stores the link or accepts deletion.
func (d *Deletions) Check(ctx context.Context, tx pgx.Tx, id uuid.UUID) error {
	q := sqlcgen.New(tx)
	if _, err := q.LockOrganizationsOfUser(ctx, id); err != nil {
		return fmt.Errorf("lock organizations: %w", err)
	}
	required, err := d.needsConfirmation(ctx, q, id)
	if err != nil {
		return err
	}
	if required {
		return accounts.DeletionRefusal("address_unconfirmed")
	}
	all, err := affected(ctx, q, id)
	if err != nil {
		return err
	}
	gone := []uuid.UUID{}
	for _, a := range all {
		if a.Blocking() {
			return accounts.DeletionRefusal("last_owner")
		}
		if a.OtherMembers == 0 {
			gone = append(gone, a.ID)
		}
	}
	ids, request := ctx.Value(confirmationKey{}).([]uuid.UUID)
	const changed = accounts.DeletionRefusal("organizations_changed")
	if !request {
		ids, err = q.GetDeletionConfirmation(ctx, id)
		if db.IsNoRows(err) {
			return changed
		}
		if err != nil {
			return fmt.Errorf("read confirmation: %w", err)
		}
	}
	confirmed := slices.Clone(ids)
	slices.SortFunc(confirmed, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	if !slices.Equal(confirmed, gone) {
		return changed
	}
	if request {
		if err := q.SaveDeletionConfirmation(ctx, sqlcgen.SaveDeletionConfirmationParams{UserID: id, OrganizationIds: gone}); err != nil {
			return fmt.Errorf("save confirmation: %w", err)
		}
	}
	return nil
}

// Cleanup removes a person whose deletion was accepted from the board. It can run again at any time.
func (d *Deletions) Cleanup(ctx context.Context, userID uuid.UUID, _ time.Time) (bool, error) {
	err := db.InTx(ctx, d.pool, func(q *sqlcgen.Queries) error {
		completedAt, err := q.LockDeletion(ctx, userID)
		if db.IsNoRows(err) {
			return errors.New("the deletion was not accepted")
		}
		if err != nil {
			return fmt.Errorf("read the deletion: %w", err)
		}
		// Another worker completed the request after this one listed it.
		if completedAt != nil {
			return nil
		}
		_, err = q.LockUser(ctx, userID)
		if db.IsNoRows(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("lock the person: %w", err)
		}
		confirmed, err := q.GetDeletionConfirmation(ctx, userID)
		if db.IsNoRows(err) {
			return errNoSnapshot
		}
		if err != nil {
			return fmt.Errorf("read the confirmation: %w", err)
		}
		if _, err := q.LockOrganizationsOfUser(ctx, userID); err != nil {
			return fmt.Errorf("lock the organizations: %w", err)
		}
		all, err := affected(ctx, q, userID)
		if err != nil {
			return err
		}
		var gone []uuid.UUID
		for _, a := range all {
			switch known := slices.Contains(confirmed, a.ID); {
			case a.OtherMembers == 0 && known:
				gone = append(gone, a.ID)
			case a.LastOwner:
				d.logger.WarnContext(ctx, "an organization stays without an owner: membership changed", "organization_id", a.ID)
			}
		}
		if err := eraseOrganizations(ctx, q, gone); err != nil {
			return err
		}
		return eraseUser(ctx, q, userID)
	})
	return err == nil, err
}

type statement struct {
	what string
	run  func(context.Context, []uuid.UUID) error
}

func eraseOrganizations(ctx context.Context, q *sqlcgen.Queries, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	// The order follows the foreign keys.
	for _, s := range []statement{
		{"tickets", q.EraseTickets},
		{"targets", q.EraseTargets},
		{"related alerts", q.EraseRelatedAlerts},
		{"judgments", q.EraseJudgments},
		{"judgment requests", q.EraseJudgmentRequests},
		{"notifications", q.EraseNotifications},
		{"summaries", q.EraseSummaryMessages},
		{"channels", q.EraseChannels},
		{"episodes", q.EraseEpisodes},
		{"alerts", q.EraseAlerts},
		{"heartbeats", q.EraseHeartbeats},
		{"sources", q.EraseSources},
		{"API tokens", q.EraseAPITokens},
		{"model usage", q.EraseUsage},
		{"model settings", q.EraseModelSettings},
		{"memberships", q.EraseMemberships},
		{"organizations", q.EraseOrganizations},
		{"models", q.EraseModels},
	} {
		if err := s.run(ctx, ids); err != nil {
			return fmt.Errorf("delete the %s: %w", s.what, err)
		}
	}
	return nil
}

func eraseUser(ctx context.Context, q *sqlcgen.Queries, id uuid.UUID) error {
	for _, s := range []struct {
		what string
		run  func(context.Context, uuid.UUID) error
	}{
		{"memberships", q.LeaveOrganizations},
		{"old sessions", q.EndSessionsOfUser},
		{"confirmation", q.EraseConfirmation},
		{"person", q.EraseUser},
	} {
		if err := s.run(ctx, id); err != nil {
			return fmt.Errorf("delete the %s: %w", s.what, err)
		}
	}
	return nil
}

// ForgetAbandoned removes confirmations whose deletion was never accepted.
func (d *Deletions) ForgetAbandoned(ctx context.Context) error {
	if err := sqlcgen.New(d.pool).DeleteAbandonedConfirmations(ctx); err != nil {
		return fmt.Errorf("remove abandoned confirmations: %w", err)
	}
	return nil
}
