// SPDX-License-Identifier: Elastic-2.0

package db_test

import (
	"database/sql"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/google/go-cmp/cmp"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
)

// schema lists what the migrations create: columns, indexes and constraints.
func schema(t *testing.T, conn *sql.DB) []string {
	t.Helper()
	rows, err := conn.QueryContext(t.Context(), `
		SELECT 'column ' || table_name || '.' || column_name || ' ' || data_type || ' ' || is_nullable || ' ' || coalesce(column_default, '')
		  FROM information_schema.columns WHERE table_schema = 'public' AND table_name <> 'goose_db_version'
		UNION ALL SELECT 'index ' || indexdef FROM pg_indexes WHERE schemaname = 'public' AND tablename <> 'goose_db_version'
		UNION ALL SELECT 'constraint ' || conrelid::regclass::text || ' ' || pg_get_constraintdef(oid)
		  FROM pg_constraint WHERE connamespace = 'public'::regnamespace AND conrelid::regclass::text <> 'goose_db_version'
		ORDER BY 1`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var out []string
	for rows.Next() {
		var line string
		if err := rows.Scan(&line); err != nil {
			t.Fatal(err)
		}
		out = append(out, line)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Every migration goes up, one at a time. One with a down section also goes down and up again. New
// migrations have none: they are forward only.
func TestMigrationsUpDownUp(t *testing.T) {
	t.Parallel()
	url := dbtest.New(t)
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	provider, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range provider.ListSources() {
		before := schema(t, conn)
		if _, err := provider.ApplyVersion(t.Context(), source.Version, true); err != nil {
			t.Fatalf("up %d: %v", source.Version, err)
		}
		up := schema(t, conn)
		sql, err := os.ReadFile(filepath.Join("migrations", source.Path))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(sql), "-- +goose Down") {
			continue
		}
		if _, err := provider.ApplyVersion(t.Context(), source.Version, false); err != nil {
			t.Fatalf("down %d: %v", source.Version, err)
		}
		if diff := cmp.Diff(before, schema(t, conn)); diff != "" {
			t.Errorf("down %d does not restore the schema:\n%s", source.Version, diff)
		}
		if _, err := provider.ApplyVersion(t.Context(), source.Version, true); err != nil {
			t.Fatalf("up again %d: %v", source.Version, err)
		}
		if diff := cmp.Diff(up, schema(t, conn)); diff != "" {
			t.Errorf("up again %d differs:\n%s", source.Version, diff)
		}
	}
	// Migrate on a database that is up to date changes nothing.
	if err := db.Migrate(t.Context(), url, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
}

// A migration that merges late has a lower version than one the database already has.
func TestMigrateAppliesALowerVersionLate(t *testing.T) {
	t.Parallel()
	conn, err := sql.Open("pgx", dbtest.New(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	logger := slog.New(slog.DiscardHandler)

	files := fstest.MapFS{
		"20260102000000_later.sql": {Data: []byte("-- +goose Up\nCREATE TABLE later (id uuid PRIMARY KEY);\n")},
	}
	if err := db.ApplyMigrations(t.Context(), conn, files, logger); err != nil {
		t.Fatal(err)
	}
	files["20260101000000_earlier.sql"] = &fstest.MapFile{
		Data: []byte("-- +goose Up\nCREATE TABLE earlier (id uuid PRIMARY KEY);\n"),
	}
	if err := db.ApplyMigrations(t.Context(), conn, files, logger); err != nil {
		t.Fatalf("apply the lower version: %v", err)
	}
	var exists bool
	if err := conn.QueryRowContext(t.Context(), "SELECT to_regclass('earlier') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatal(err)
	}
	if !exists {
		t.Error("the lower version is not applied")
	}
}
