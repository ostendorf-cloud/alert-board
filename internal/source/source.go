// SPDX-License-Identifier: Elastic-2.0

// Package source manages the sources of an organization and their tokens.
package source

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/events"
	"github.com/ostendorf-cloud/alert-board/internal/intake"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/token"
)

// ErrNotFound says that the organization has no such source.
var ErrNotFound = errors.New("no such source")

// Source is a system that pushes alerts.
type Source = sqlcgen.InsertSourceRow

// Create adds a source and returns its token, which is not stored.
func Create(ctx context.Context, pool *pgxpool.Pool, organizationID uuid.UUID, kind, name string, notify bool, staleAfterHours int32) (Source, string, error) {
	value := token.New(token.PrefixSource)
	var row Source
	err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		var err error
		row, err = q.InsertSource(ctx, sqlcgen.InsertSourceParams{
			ID: uuid.Must(uuid.NewV7()), OrganizationID: organizationID, Kind: kind, Name: name,
			TokenHash: token.Hash(value), Notify: notify, StaleAfterHours: staleAfterHours,
		})
		if err != nil {
			return fmt.Errorf("insert the source: %w", err)
		}
		return events.Publish(ctx, q, organizationID, events.Heartbeats)
	})
	return row, value, err
}

// List returns one page of the sources.
func List(ctx context.Context, pool *pgxpool.Pool, organizationID uuid.UUID, p page.Request) ([]Source, string, error) {
	rows, err := sqlcgen.New(pool).ListSources(ctx, sqlcgen.ListSourcesParams{OrganizationID: organizationID, After: p.Cursor, MaxRows: p.Rows()})
	if err != nil {
		return nil, "", fmt.Errorf("list the sources: %w", err)
	}
	out := make([]Source, len(rows))
	for i, r := range rows {
		out[i] = Source(r)
	}
	out, next := page.Cut(p, out, func(s Source) uuid.UUID { return s.ID })
	return out, next, nil
}

// Change holds the fields of an update. A nil field stays.
type Change struct {
	Name            *string
	Notify          *bool
	StaleAfterHours *int32
}

// Update changes a source.
func Update(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID, c Change) (Source, error) {
	row, err := sqlcgen.New(pool).UpdateSource(ctx, sqlcgen.UpdateSourceParams{
		OrganizationID: organizationID, ID: id, Name: c.Name, Notify: c.Notify, StaleAfterHours: c.StaleAfterHours,
	})
	if db.IsNoRows(err) {
		return Source{}, ErrNotFound
	}
	if err != nil {
		return Source{}, fmt.Errorf("update the source: %w", err)
	}
	return Source(row), nil
}

// ReplaceToken makes a new token and ends the old one.
func ReplaceToken(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID) (Source, string, error) {
	value := token.New(token.PrefixSource)
	row, err := sqlcgen.New(pool).ReplaceSourceToken(ctx, sqlcgen.ReplaceSourceTokenParams{
		OrganizationID: organizationID, ID: id, TokenHash: token.Hash(value),
	})
	if db.IsNoRows(err) {
		return Source{}, "", ErrNotFound
	}
	if err != nil {
		return Source{}, "", fmt.Errorf("replace the token: %w", err)
	}
	return Source(row), value, nil
}

// Delete ends the token and the open alerts of a source. Its history stays. The number is the ended
// alerts.
func Delete(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID, now time.Time) (int, error) {
	removed := 0
	err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		n, err := q.DeleteSource(ctx, sqlcgen.DeleteSourceParams{OrganizationID: organizationID, ID: id, Now: &now})
		if err != nil {
			return fmt.Errorf("delete the source: %w", err)
		}
		if n == 0 {
			return ErrNotFound
		}
		rows, err := q.LockOpenAlertsOfSource(ctx, sqlcgen.LockOpenAlertsOfSourceParams{OrganizationID: organizationID, SourceID: &id})
		if err != nil {
			return fmt.Errorf("find the open alerts: %w", err)
		}
		recorder := alert.NewRecorder(q, organizationID, now)
		for _, row := range rows {
			if err := recorder.End(ctx, row, alert.EndingRemoved, false); err != nil {
				return err
			}
		}
		removed = len(rows)
		return events.Publish(ctx, q, organizationID, events.Heartbeats)
	})
	return removed, err
}

// ByToken finds the source of a delivery.
func ByToken(ctx context.Context, pool *pgxpool.Pool, value string) (intake.Source, error) {
	row, err := sqlcgen.New(pool).FindSourceByToken(ctx, token.Hash(value))
	if db.IsNoRows(err) {
		return intake.Source{}, intake.ErrUnknownSource
	}
	if err != nil {
		return intake.Source{}, fmt.Errorf("find the source: %w", err)
	}
	return intake.Source{ID: row.ID, OrganizationID: row.OrganizationID, Kind: row.Kind}, nil
}
