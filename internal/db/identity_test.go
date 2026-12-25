// SPDX-License-Identifier: Elastic-2.0

package db_test

import (
	"database/sql"
	"errors"
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/pressly/goose/v3"

	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
)

// The migration ends the sessions of accounts without an issuer or subject, keeps the accounts, and
// from then on the table refuses such an account.
func TestAccountNeedsIssuerAndSubject(t *testing.T) {
	t.Parallel()
	const version = 20261225121634
	conn, err := sql.Open("pgx", dbtest.New(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), version-1); err != nil {
		t.Fatal(err)
	}
	insert := func(issuer, subject string) (uuid.UUID, error) {
		id := uuid.Must(uuid.NewV7())
		_, err := conn.ExecContext(t.Context(), "INSERT INTO users (id, issuer, subject, email) VALUES ($1, $2, $3, 'ada@example.com')", id, issuer, subject)
		return id, err
	}
	const issuer = "https://login.example.com"
	blank := []struct{ name, issuer, subject string }{
		{"an empty subject", issuer, ""},
		{"a blank subject", issuer, " \t\n"},
		{"an empty issuer", "", "ada"},
		{"a blank issuer", " \t\n", "ada"},
	}
	accounts := append([]struct{ name, issuer, subject string }{{"a whole account", issuer, "ada"}}, blank...)
	for _, a := range accounts {
		id, err := insert(a.issuer, a.subject)
		if err != nil {
			t.Fatalf("%s: %v", a.name, err)
		}
		if _, err := conn.ExecContext(t.Context(), "INSERT INTO web_sessions (id, token_hash, user_id, expires_at) VALUES ($1, $2, $3, now() + interval '1 hour')",
			uuid.Must(uuid.NewV7()), id[:], id); err != nil {
			t.Fatalf("%s: %v", a.name, err)
		}
	}
	if _, err := provider.ApplyVersion(t.Context(), version, true); err != nil {
		t.Fatal(err)
	}

	var users, sessions int
	var left string
	if err := conn.QueryRowContext(t.Context(), "SELECT (SELECT count(*) FROM users), count(*), min(u.subject) FROM web_sessions s JOIN users u ON u.id = s.user_id").
		Scan(&users, &sessions, &left); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]any{len(accounts), 1, "ada"}, []any{users, sessions, left}); diff != "" {
		t.Errorf("users, sessions and the subject of the session left (-want +got):\n%s", diff)
	}

	if _, err := conn.ExecContext(t.Context(), "DELETE FROM web_sessions"); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), "DELETE FROM users"); err != nil {
		t.Fatal(err)
	}
	for _, a := range blank {
		_, err := insert(a.issuer, a.subject)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23514" {
			t.Errorf("%s: error = %v, want a check violation", a.name, err)
		}
	}
	if _, err := insert(issuer, "ada"); err != nil {
		t.Errorf("a whole account: %v", err)
	}
}
