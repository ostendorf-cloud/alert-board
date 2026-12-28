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
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// maxOrganizations is the most organizations of one person that a deletion or an export handles.
const maxOrganizations = 1000

var (
	// ErrUnconfirmed says that the named organizations are not exactly those that would be deleted.
	ErrUnconfirmed = errors.New("the organizations to delete are not confirmed")
	errTooMany     = errors.New("the person belongs to too many organizations")
	errNoSnapshot  = errors.New("an accepted deletion has no confirmed organizations")
)

// Affected is an organization of a person who deletes the account.
type Affected struct {
	ID   uuid.UUID
	Name string
	// LastOwner says that nobody else owns it, so it is deleted with everything in it.
	LastOwner bool
	// OtherMembers are the people who lose it when it is deleted.
	OtherMembers int64
}

// Deletions decides what an account deletion removes.
type Deletions struct {
	pool   *pgxpool.Pool
	logger *slog.Logger
	// turn lets one request at a time hold two connections, so requests cannot starve each other.
	turn chan struct{}
}

// NewDeletions builds the deletions of a board.
func NewDeletions(pool *pgxpool.Pool, logger *slog.Logger) *Deletions {
	return &Deletions{pool: pool, logger: logger, turn: make(chan struct{}, 1)}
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

func lastOwned(all []Affected) []uuid.UUID {
	ids := []uuid.UUID{}
	for _, a := range all {
		if a.LastOwner {
			ids = append(ids, a.ID)
		}
	}
	return ids
}

// Impact returns every organization of a person and what the deletion does to it.
func (d *Deletions) Impact(ctx context.Context, userID uuid.UUID) ([]Affected, error) {
	return affected(ctx, sqlcgen.New(d.pool), userID)
}

// Confirm calls accept when the person named exactly the organizations that go with the account. The
// answer is stored before, and nobody can change an owner of these organizations meanwhile. accept
// reports whether the deletion was accepted.
func (d *Deletions) Confirm(ctx context.Context, userID uuid.UUID, organizationIDs []uuid.UUID, accept func() bool) error {
	select {
	case d.turn <- struct{}{}:
		defer func() { <-d.turn }()
	case <-ctx.Done():
		return ctx.Err()
	}
	return db.InTx(ctx, d.pool, func(q *sqlcgen.Queries) error {
		if _, err := q.LockOrganizationsOfUser(ctx, userID); err != nil {
			return fmt.Errorf("lock the organizations: %w", err)
		}
		all, err := affected(ctx, q, userID)
		if err != nil {
			return err
		}
		// Both lists are in the order of the ID.
		confirmed := slices.Clone(organizationIDs)
		slices.SortFunc(confirmed, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
		if !slices.Equal(slices.Compact(confirmed), lastOwned(all)) {
			return ErrUnconfirmed
		}
		// Outside of the transaction, so that it is there when the library accepts.
		outside := sqlcgen.New(d.pool)
		if err := outside.SaveDeletionConfirmation(ctx, sqlcgen.SaveDeletionConfirmationParams{UserID: userID, OrganizationIds: lastOwned(all)}); err != nil {
			return fmt.Errorf("store the confirmation: %w", err)
		}
		if accept() {
			return nil
		}
		// The statement keeps the row of a deletion that was accepted all the same.
		if err := outside.DeleteDeletionConfirmation(context.WithoutCancel(ctx), userID); err != nil {
			d.logger.ErrorContext(ctx, "removing a confirmation failed", "error", err)
		}
		return nil
	})
}

// Cleanup removes a person whose deletion was accepted from the board. It can run again at any time.
func (d *Deletions) Cleanup(ctx context.Context, userID uuid.UUID, _ time.Time) (bool, error) {
	err := db.InTx(ctx, d.pool, func(q *sqlcgen.Queries) error {
		pending, err := q.PendingDeletion(ctx, userID)
		if err != nil {
			return fmt.Errorf("read the deletion: %w", err)
		}
		if !pending {
			return errors.New("the deletion was not accepted")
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
			case a.LastOwner && known:
				gone = append(gone, a.ID)
			case a.LastOwner:
				d.logger.WarnContext(ctx, "an organization stays without an owner: its deletion was not confirmed", "organization_id", a.ID)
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
