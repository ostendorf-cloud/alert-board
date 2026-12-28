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
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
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

func TestModelSettingsUpgrade(t *testing.T) {
	t.Parallel()
	const version = 20261228155442
	ctx := t.Context()
	url := dbtest.New(t)
	conn, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.UpTo(ctx, version-1); err != nil {
		t.Fatal(err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	org, source, alert, episode := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec("INSERT INTO organizations (id,name) VALUES ($1,'Test')", org)
	exec("INSERT INTO sources (id,organization_id,kind,name,token_hash) VALUES ($1,$2,'alertmanager','Test',$3)", source, org, source[:])
	exec("INSERT INTO alerts (id,organization_id,source_id,source_key,title,severity,state,goes_stale,last_seen_at) VALUES ($1,$2,$3,'test','Test','info','open',false,now())", alert, org, source)
	exec("INSERT INTO alert_episodes (id,organization_id,alert_id,started_at,reported_start) VALUES ($1,$2,$3,now(),now())", episode, org, alert)
	exec("INSERT INTO judgment_requests (id,organization_id,alert_id,episode_id,revision,hold_until,next_try_at) VALUES (uuidv7(),$1,$2,$3,1,now(),now())", org, alert, episode)
	migrate := func(up bool) {
		t.Helper()
		if _, err := p.ApplyVersion(ctx, version, up); err != nil {
			t.Fatal(err)
		}
	}
	migrate(true)
	q := sqlcgen.New(pool)
	queued := func() *uuid.UUID {
		t.Helper()
		r, err := q.LockJudgmentRequest(ctx, sqlcgen.LockJudgmentRequestParams{OrganizationID: org, AlertID: alert})
		if err != nil {
			t.Fatal(err)
		}
		return r.ActivationID
	}
	if queued() != nil {
		t.Fatal("old work has consent")
	}
	country, recipient := "DE", "own example"
	if err := q.SetModelCountry(ctx, sqlcgen.SetModelCountryParams{OrganizationID: org, OwnCountry: &country}); err != nil {
		t.Fatal(err)
	}
	activate := func() uuid.UUID {
		t.Helper()
		if err := q.SetModelActivation(ctx, sqlcgen.SetModelActivationParams{OrganizationID: org, Enabled: true, ConfirmedRecipient: &recipient}); err != nil {
			t.Fatal(err)
		}
		s, err := q.ModelSettings(ctx, org)
		if err != nil || s.ActivationID == nil {
			t.Fatalf("activation: %v, %v", s, err)
		}
		return *s.ActivationID
	}
	first := activate()
	if queued() != nil {
		t.Fatal("activation authorized old work")
	}
	now := time.Now()
	if _, err := q.UpsertJudgmentRequest(ctx, sqlcgen.UpsertJudgmentRequestParams{ID: uuid.Must(uuid.NewV7()), OrganizationID: org, AlertID: alert, EpisodeID: episode, Revision: 2, Now: now, HoldUntil: now.Add(time.Minute)}); err != nil {
		t.Fatal(err)
	}
	if err := q.SetModelActivation(ctx, sqlcgen.SetModelActivationParams{OrganizationID: org}); err != nil {
		t.Fatal(err)
	}
	if first == activate() {
		t.Fatal("activation ID reused")
	}
	snapshot := func() string {
		t.Helper()
		var data string
		if err := pool.QueryRow(ctx, "SELECT row_to_json(s)::text FROM organization_model_settings s WHERE organization_id=$1", org).Scan(&data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := snapshot()
	migrate(false)
	migrate(true)
	if diff := cmp.Diff(before, snapshot()); diff != "" {
		t.Fatal(diff)
	}
	if diff := cmp.Diff(&first, queued()); diff != "" {
		t.Fatal(diff)
	}
	migrate(false)
	exec("UPDATE judgment_requests SET revision=3 WHERE organization_id=$1", org)
	migrate(true)
	if queued() != nil {
		t.Fatal("restored consent for changed request")
	}
}
