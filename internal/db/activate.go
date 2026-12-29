// SPDX-License-Identifier: Elastic-2.0

package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/address"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// Accounts is where the library accounts-go keeps its tables, apart from those of the board.
var Accounts = accounts.PostgresConfig{Schema: "accounts_go"}

// ErrNotActivated says that the users of the version before were not moved yet.
var ErrNotActivated = errors.New("the accounts are not activated: stop the old version, then run `alert-board migrate --activate-accounts`")

const (
	importPage = 500
	// reportedRows is how many IDs an error names for each problem.
	reportedRows = 20
)

func migrateAccounts(ctx context.Context, url string) error {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return fmt.Errorf("open migration pool: %w", err)
	}
	defer pool.Close()
	if err := Accounts.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate account storage: %w", err)
	}
	return nil
}

// Prepare migrates a new database without a separate login for the server. Only tests need it.
func Prepare(ctx context.Context, url string, logger *slog.Logger) error {
	if err := Migrate(ctx, url, logger); err != nil {
		return err
	}
	if err := migrateAccounts(ctx, url); err != nil {
		return err
	}
	if err := migrateModels(ctx, url); err != nil {
		return err
	}
	pool, err := Connect(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	return activate(ctx, pool, "", false, logger)
}

// CheckActivated keeps the server from starting on accounts that were not moved yet.
func CheckActivated(ctx context.Context, pool *pgxpool.Pool) error {
	done, err := sqlcgen.New(pool).AccountsActivated(ctx)
	if err != nil {
		return fmt.Errorf("read the activation of the accounts: %w", err)
	}
	if !done {
		return ErrNotActivated
	}
	return nil
}

// activate moves the users of the version before to the shared accounts, once. Without a user there
// is nothing to move, so a new installation needs no word. With users it needs force, because the old
// version has to be stopped first.
func activate(ctx context.Context, pool *pgxpool.Pool, role string, force bool, logger *slog.Logger) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := sqlcgen.New(tx)
		if err := q.LockLegacyAccounts(ctx); err != nil {
			return fmt.Errorf("lock the accounts: %w", err)
		}
		done, err := q.AccountsActivated(ctx)
		if err != nil {
			return fmt.Errorf("read the activation of the accounts: %w", err)
		}
		if done {
			return nil
		}
		users, err := legacyUsers(ctx, q)
		if err != nil {
			return err
		}
		if len(users) > 0 {
			if !force {
				logger.WarnContext(ctx, "the accounts are prepared but not activated", "users", len(users))
				return nil
			}
			var connected int
			if err := tx.QueryRow(ctx, connections, role).Scan(&connected); err != nil {
				return fmt.Errorf("count the connections of the server: %w", err)
			}
			if connected > 0 {
				return fmt.Errorf("the server still has %d connections: stop every replica before the activation", connected)
			}
		}
		if err := preflight(ctx, q, users); err != nil {
			return err
		}
		if err := importUsers(ctx, q, users); err != nil {
			return err
		}
		sessions, err := q.EndLegacySessions(ctx)
		if err != nil {
			return fmt.Errorf("end the old sessions: %w", err)
		}
		if _, err := q.EndLegacyAttempts(ctx); err != nil {
			return fmt.Errorf("end the old sign-ins: %w", err)
		}
		if err := q.RecordActivation(ctx, int64(len(users))); err != nil {
			return fmt.Errorf("record the activation: %w", err)
		}
		logger.InfoContext(ctx, "accounts activated", "imported", len(users), "ended_sessions", sessions)
		return nil
	})
}

func legacyUsers(ctx context.Context, q *sqlcgen.Queries) ([]sqlcgen.User, error) {
	var out []sqlcgen.User
	after := uuid.Nil
	for {
		rows, err := q.LegacyUsers(ctx, sqlcgen.LegacyUsersParams{After: after, MaxRows: importPage})
		if err != nil {
			return nil, fmt.Errorf("read the users: %w", err)
		}
		out = append(out, rows...)
		if len(rows) < importPage {
			return out, nil
		}
		after = rows[len(rows)-1].ID
	}
}

// preflight refuses the whole import when one user cannot be moved. It names IDs and never an
// address, a name or a subject.
func preflight(ctx context.Context, q *sqlcgen.Queries, users []sqlcgen.User) error {
	var identity, email, duplicate []uuid.UUID
	keys := make(map[string][]uuid.UUID, len(users))
	for _, u := range users {
		if strings.TrimSpace(u.Issuer) == "" || strings.TrimSpace(u.Subject) == "" {
			identity = append(identity, u.ID)
		}
		if !address.Valid(u.Email) {
			email = append(email, u.ID)
			continue
		}
		key := address.Key(u.Email)
		keys[key] = append(keys[key], u.ID)
	}
	for _, ids := range keys {
		if len(ids) > 1 {
			duplicate = append(duplicate, ids...)
		}
	}
	slices.SortFunc(duplicate, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	existing, err := q.SharedAccountIDs(ctx, reportedRows+1)
	if err != nil {
		return fmt.Errorf("read the shared accounts: %w", err)
	}
	return errors.Join(
		found("users without an issuer or a subject", identity),
		found("users without a usable email address", email),
		found("users that share an email address with another", duplicate),
		found("shared accounts that exist before the import", existing),
	)
}

func found(what string, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	names := make([]string, 0, reportedRows)
	for _, id := range ids[:min(len(ids), reportedRows)] {
		names = append(names, id.String())
	}
	return fmt.Errorf("%s: %d (%s)", what, len(ids), strings.Join(names, ", "))
}

func importUsers(ctx context.Context, q *sqlcgen.Queries, users []sqlcgen.User) error {
	for page := range slices.Chunk(users, importPage) {
		ids, keys, names := make([]uuid.UUID, len(page)), make([]string, len(page)), make([]string, len(page))
		for i, u := range page {
			ids[i], keys[i] = u.ID, address.Key(u.Email)
			// A name that is no display name stays unset, so the person sees the address.
			names[i], _ = accounts.ValidateDisplayName(u.Name)
		}
		steps := []struct {
			what string
			run  func() (int64, error)
		}{
			{"accounts", func() (int64, error) {
				return q.ImportAccounts(ctx, sqlcgen.ImportAccountsParams{Ids: ids, EmailKeys: keys})
			}},
			{"identities", func() (int64, error) { return q.ImportIdentities(ctx, ids) }},
			{"addresses of the identities", func() (int64, error) { return q.ImportIdentityEmails(ctx, ids) }},
			{"profiles", func() (int64, error) {
				return q.ImportProfiles(ctx, sqlcgen.ImportProfilesParams{Ids: ids, Names: names})
			}},
		}
		for _, s := range steps {
			n, err := s.run()
			if err != nil {
				return fmt.Errorf("import the %s: %w", s.what, err)
			}
			if n != int64(len(page)) {
				return fmt.Errorf("import the %s: %d of %d rows", s.what, n, len(page))
			}
		}
	}
	return nil
}
