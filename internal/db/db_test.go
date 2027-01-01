// SPDX-License-Identifier: Elastic-2.0

package db_test

import (
	"bytes"
	"database/sql"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	ai "github.com/ostendorf-cloud/ai-go"
	"github.com/pressly/goose/v3"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/seal"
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

// Every migration goes up, one at a time. One with a down section also goes down and up again.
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
		var id uuid.UUID
		if err := pool.QueryRow(ctx, "SELECT activation_id FROM organization_model_settings WHERE organization_id=$1", org).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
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
	const languageVersion = 20261231233109
	if _, err = p.UpTo(ctx, languageVersion-1); err != nil {
		t.Fatal(err)
	}
	old := snapshot()
	upgrade := func() {
		t.Helper()
		if _, err = p.UpTo(ctx, languageVersion); err != nil {
			t.Fatal(err)
		}
	}
	upgrade()
	if row, err := q.ModelSettings(ctx, org); err != nil || row.JudgmentLanguage != "en-US" {
		t.Fatalf("default language: %v %v", row, err)
	}
	if _, err = pool.Exec(ctx, "UPDATE organization_model_settings SET judgment_language='xx'"); err == nil {
		t.Fatal("accepted invalid language")
	}
	exec("UPDATE organization_model_settings SET judgment_language='de-DE' WHERE organization_id=$1", org)
	german := snapshot()
	if _, err = p.DownTo(ctx, languageVersion-1); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(old, snapshot()); diff != "" {
		t.Fatal(diff)
	}
	upgrade()
	if diff := cmp.Diff(german, snapshot()); diff != "" {
		t.Fatal(diff)
	}
}

// The scope manage and the times of renewed secrets survive a way back to the version before, in which
// a manage token does not work.
func TestManageTokensUpgrade(t *testing.T) {
	t.Parallel()
	const version = 20261228234858
	ctx := t.Context()
	conn, err := sql.Open("pgx", dbtest.New(t))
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
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	migrate := func(up bool) {
		t.Helper()
		if _, err := p.ApplyVersion(ctx, version, up); err != nil {
			t.Fatal(err)
		}
	}
	// dump is the data of the four tables, without a column that only the new version has.
	dump := func(drop string) []string {
		t.Helper()
		var out []string
		for _, table := range []string{"api_tokens", "sources", "heartbeats", "channels"} {
			var data string
			if err := conn.QueryRowContext(ctx, "SELECT coalesce(jsonb_agg(to_jsonb(x) - $1::text ORDER BY id), '[]')::text FROM "+table+" x", drop).Scan(&data); err != nil {
				t.Fatal(err)
			}
			out = append(out, table+" "+data)
		}
		return out
	}
	value := func(query string, args ...any) string {
		t.Helper()
		var out sql.NullString
		if err := conn.QueryRowContext(ctx, query, args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out.String
	}
	id := func() uuid.UUID { return uuid.Must(uuid.NewV7()) }
	org := id()
	exec("INSERT INTO organizations (id,name) VALUES ($1,'Test')", org)
	insertToken := func(scope string, revoked bool) (uuid.UUID, error) {
		token := id()
		_, err := conn.ExecContext(ctx, `INSERT INTO api_tokens (id,organization_id,name,token_hash,scope,last_used_at,revoked_at)
			VALUES ($1,$2,$3,$4,$3,now(),CASE WHEN $5 THEN now() END)`, token, org, scope, token[:], revoked)
		return token, err
	}
	mustToken := func(scope string, revoked bool) uuid.UUID {
		t.Helper()
		token, err := insertToken(scope, revoked)
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	entry := func(table string, deleted bool) uuid.UUID {
		t.Helper()
		row := id()
		columns, values := "kind,token_hash", "'alertmanager',$3"
		switch table {
		case "heartbeats":
			columns, values = "interval_seconds,grace_seconds,token_hash", "60,60,$3"
		case "channels":
			columns, values = "kind,chat_id,language,key_id,bot_token", "'telegram','1','en-US','key',$3"
		}
		exec("INSERT INTO "+table+" (id,organization_id,name,deleted_at,"+columns+") VALUES ($1,$2,'Test',CASE WHEN $4 THEN now() END,"+values+")", row, org, row[:], deleted)
		return row
	}
	mustToken("read", false)
	mustToken("judge", true)
	if _, err := insertToken("manage", false); err == nil {
		t.Fatal("the version before knows the scope manage")
	}
	live, gone := map[string]uuid.UUID{}, map[string]uuid.UUID{}
	tables := []string{"sources", "heartbeats", "channels"}
	for _, table := range tables {
		live[table], gone[table] = entry(table, false), entry(table, true)
	}
	old := dump("secret_renewed_at")
	oldSchema := schema(t, conn)

	migrate(true)
	for _, table := range []string{"sources", "heartbeats"} {
		if got := value("SELECT convert_from(token_hash,'UTF8') FROM "+table+" WHERE id=$1", gone[table]); got != "deleted:"+gone[table].String() {
			t.Errorf("the hash of a deleted row of %s is %q", table, got)
		}
		// The hash of the deleted row is free, the one of the live row is not.
		hash := gone[table]
		exec("UPDATE "+table+" SET token_hash=$1 WHERE id=$2", hash[:], live[table])
		hash = live[table]
		exec("UPDATE "+table+" SET token_hash=$1 WHERE id=$2", hash[:], live[table])
		if got := value("SELECT secret_renewed_at::text FROM "+table+" WHERE id=$1", live[table]); got != "" {
			t.Errorf("an old row of %s was renewed at %s", table, got)
		}
	}
	if got := value("SELECT encode(bot_token,'hex') FROM channels WHERE id=$1", live["channels"]); got != strings.ReplaceAll(live["channels"].String(), "-", "") {
		t.Errorf("the bot token changed: %s", got)
	}
	upgraded := dump("secret_renewed_at")
	if diff := cmp.Diff(old[0], upgraded[0]); diff != "" {
		t.Errorf("the upgrade changed the tokens: %s", diff)
	}
	if diff := cmp.Diff(old[3], upgraded[3]); diff != "" {
		t.Errorf("the upgrade changed the channels: %s", diff)
	}
	if _, err := insertToken("admin", false); err == nil {
		t.Error("an unknown scope is accepted")
	}

	active, revoked := mustToken("manage", false), mustToken("manage", true)
	second := map[string]uuid.UUID{}
	for _, table := range tables {
		second[table] = entry(table, false)
		exec("UPDATE "+table+" SET secret_renewed_at=now() WHERE id IN ($1,$2)", live[table], second[table])
	}
	renewed, newSchema := dump(""), schema(t, conn)
	migrate(false)
	if diff := cmp.Diff(oldSchema, schema(t, conn)); diff != "" {
		t.Errorf("down does not restore the schema: %s", diff)
	}
	if got := value("SELECT string_agg(scope,',' ORDER BY id) FROM api_tokens"); got != "read,judge" {
		t.Errorf("scopes after down = %s", got)
	}
	migrate(true)
	if diff := cmp.Diff(renewed, dump("")); diff != "" {
		t.Errorf("down and up change the data: %s", diff)
	}
	if diff := cmp.Diff(newSchema, schema(t, conn)); diff != "" {
		t.Errorf("up again differs: %s", diff)
	}
	if got := value("SELECT string_agg(id::text,',' ORDER BY id) FROM api_tokens WHERE scope='manage' AND (revoked_at IS NULL)=(id=$1)", active); got != active.String()+","+revoked.String() {
		t.Errorf("manage tokens after up = %s", got)
	}
	if got := value("SELECT to_regnamespace('manage_rollback')::text"); got != "" {
		t.Error("the archive is still there")
	}

	// The version before replaces one secret of each kind, so the archived time no longer counts.
	migrate(false)
	other := id()
	exec("UPDATE sources SET token_hash=$1 WHERE id=$2", other[:], live["sources"])
	exec("UPDATE heartbeats SET token_hash=$1 WHERE id=$2", other[:], live["heartbeats"])
	exec("UPDATE channels SET bot_token=$1 WHERE id=$2", other[:], live["channels"])
	migrate(true)
	for _, table := range tables {
		if got := value("SELECT secret_renewed_at::text FROM "+table+" WHERE id=$1", live[table]); got != "" {
			t.Errorf("%s: a replaced secret has the time %s", table, got)
		}
		if got := value("SELECT secret_renewed_at::text FROM "+table+" WHERE id=$1", second[table]); got == "" {
			t.Errorf("%s: an unchanged secret lost its time", table)
		}
	}
}

func TestInstallRuntime(t *testing.T) {
	ctx := t.Context()
	url := dbtest.NewForRoles(t)
	owner, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if err := db.CheckRuntime(ctx, owner); err == nil {
		t.Fatal("owner accepted by serve")
	}
	install := func(role string) error { return db.Install(ctx, url, role, false, slog.New(slog.DiscardHandler)) }
	exec := func(sql string) {
		t.Helper()
		if _, err := owner.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	role := "runtime_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if err := install(role); err == nil {
		t.Fatal("missing login accepted")
	}
	exec("CREATE ROLE " + role + " LOGIN BYPASSRLS")
	if err := install(role); err == nil {
		t.Fatal("BYPASSRLS accepted")
	}
	exec("ALTER ROLE " + role + " NOBYPASSRLS")
	if err := install(role); err != nil {
		t.Fatal(err)
	}
	exec("REVOKE SELECT ON ai_models FROM " + role)
	if err := install(role); err != nil {
		t.Fatal(err)
	}
	conn, err := owner.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, "SET ROLE "+role); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{"SELECT 1 FROM ai_go_version", "SELECT 1 FROM goose_db_version", "CREATE TABLE forbidden(i int)", "DELETE FROM ai_reservations", "DELETE FROM ai_subject_totals", "DELETE FROM ai_operator_totals"} {
		if _, err := conn.Exec(ctx, stmt); err == nil {
			t.Errorf("runtime allowed %s", stmt)
		}
	}
	if _, err := conn.Exec(ctx, `SET ai.subject_id='one';
 INSERT INTO ai_models(subject_id,provider,endpoint,model,sealed_key) VALUES('one','openai','https://example.org/v1','sample','opaque');
 SET ai.subject_id='two'`); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM ai_models").Scan(&n); err != nil || n != 0 {
		t.Fatalf("other subject sees %d models, err %v", n, err)
	}
	for range 2 {
		if err := ai.Down(ctx, owner); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.Exec(ctx, "SELECT 1 FROM ai_budget_rollback.ai_reservations"); err == nil {
		t.Fatal("runtime can read archived reservations")
	}
	if _, err := conn.Exec(ctx, "SELECT 1 FROM ai_rollback.ai_models"); err == nil {
		t.Fatal("runtime can read rollback")
	}
	if err := install(role); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "SET ai.subject_id='one'"); err != nil {
		t.Fatal(err)
	}
	if err := conn.QueryRow(ctx, "SELECT count(*) FROM ai_models WHERE sealed_key='opaque'").Scan(&n); err != nil || n != 1 {
		t.Fatalf("restored %d models, err %v", n, err)
	}
	// The way back keeps manage tokens in an archive that the runtime login cannot read.
	files, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = files.Close() }()
	provider, err := goose.NewProvider(goose.DialectPostgres, files, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.ApplyVersion(ctx, 20261228234858, false); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"api_tokens", "sources", "heartbeats", "channels"} {
		_, err := conn.Exec(ctx, "SELECT 1 FROM manage_rollback."+table)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "42501" {
			t.Errorf("the runtime login reads the archived %s: %v", table, err)
		}
	}
	if err := install(role); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, "SELECT secret_renewed_at FROM sources"); err != nil {
		t.Error(err)
	}
	exec("ALTER TABLE organizations OWNER TO " + role)
	if err := install(role); err == nil {
		t.Fatal("table owner accepted")
	}
}

func TestOpsgenieUpgrade(t *testing.T) {
	t.Parallel()
	const version = 20261231190402
	ctx := t.Context()
	conn, err := sql.Open("pgx", dbtest.New(t))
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
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	read := func(query string) string {
		t.Helper()
		var result string
		if err := conn.QueryRowContext(ctx, query).Scan(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	apply := func(up bool) {
		t.Helper()
		if _, err := p.ApplyVersion(ctx, version, up); err != nil {
			t.Fatal(err)
		}
	}
	org := uuid.Must(uuid.NewV7())
	exec("INSERT INTO organizations (id,name) VALUES ($1,'Test')", org)
	const insert = "INSERT INTO sources (id,organization_id,kind,name,token_hash) VALUES ($1,$2,$3,'Lab',$4)"
	for _, kind := range []string{"uptime_kuma", "alertmanager"} {
		exec(insert, uuid.Must(uuid.NewV7()), org, kind, []byte(kind))
	}
	const legacy = "SELECT jsonb_agg(to_jsonb(s)-'default_severity' ORDER BY id)::text FROM sources s"
	rows, before := read(legacy), schema(t, conn)
	apply(true)
	after := schema(t, conn)
	if read("SELECT count(*) FROM sources WHERE default_severity='warning'") != "2" {
		t.Fatal("missing defaults")
	}
	for _, q := range []string{"UPDATE sources SET kind='other'", "UPDATE sources SET default_severity='unknown'"} {
		if _, err := conn.ExecContext(ctx, q); err == nil {
			t.Fatal("accepted invalid source")
		}
	}
	apply(false)
	if diff := cmp.Diff(before, schema(t, conn)); diff != "" || rows != read(legacy) {
		t.Fatalf("down changed legacy data or schema: %s", diff)
	}
	apply(true)
	if diff := cmp.Diff(after, schema(t, conn)); diff != "" || rows != read(legacy) {
		t.Fatalf("up changed legacy data or schema: %s", diff)
	}
	exec(insert, uuid.Must(uuid.NewV7()), org, "opsgenie", []byte("opsgenie"))
	exec("UPDATE sources SET default_severity='critical' WHERE kind='opsgenie'")
	const all = "SELECT jsonb_agg(s ORDER BY id)::text FROM sources s"
	for range 2 {
		data := read(all)
		if _, err := p.ApplyVersion(ctx, version, false); err == nil {
			t.Fatal("unsafe downgrade")
		}
		if diff := cmp.Diff(after, schema(t, conn)); diff != "" || data != read(all) {
			t.Fatalf("failed down changed data or schema: %s", diff)
		}
		exec("UPDATE sources SET deleted_at=now() WHERE kind='opsgenie'")
	}
}

func TestWindkraftMigrationRoundTrip(t *testing.T) {
	t.Parallel()
	const version = 20261231210415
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
	read := func(query string) string {
		t.Helper()
		var result string
		if err := pool.QueryRow(ctx, query).Scan(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	apply := func(up bool) {
		t.Helper()
		if _, err := p.ApplyVersion(ctx, version, up); err != nil {
			t.Fatal(err)
		}
	}
	org, source, alert, episode := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec("INSERT INTO organizations (id,name) VALUES ($1,'Test')", org)
	exec("INSERT INTO sources (id,organization_id,kind,name,token_hash) VALUES ($1,$2,'alertmanager','Test',$3)", source, org, source[:])
	exec("INSERT INTO alerts (id,organization_id,source_id,source_key,title,severity,state,goes_stale,last_seen_at) VALUES ($1,$2,$3,'test','Test','info','open',false,now())", alert, org, source)
	exec("INSERT INTO alert_episodes (id,organization_id,alert_id,started_at,reported_start) VALUES ($1,$2,$3,now(),now())", episode, org, alert)
	target := uuid.Must(uuid.NewV7())
	exec("INSERT INTO targets (id,organization_id,kind,repository,repository_id,installation_id) VALUES ($1,$2,'github','example/shop',1,2)", target, org)
	exec("INSERT INTO tickets (id,organization_id,alert_id,episode_id,target_id,repository,number,url,requested_at) VALUES (uuidv7(),$1,$2,$3,$4,'example/shop',42,'https://github.com/example/shop/issues/42',now())", org, alert, episode, target)
	const targets = "SELECT jsonb_agg(t ORDER BY id)::text FROM targets t"
	const tickets = "SELECT jsonb_agg(t ORDER BY id)::text FROM tickets t"
	githubTargets, githubTickets := read(targets), read(tickets)
	before := schema(t, conn)
	apply(true)
	after := schema(t, conn)
	const windkraftTarget = `INSERT INTO targets (id,organization_id,kind,server_url,project_id,project_name,token,key_id,deleted_at)
VALUES ($1,$2,'windkraft','https://example.net',$3,'Shop',$4,$5,$6)`
	const windkraftTicket = `INSERT INTO tickets (id,organization_id,alert_id,episode_id,target_id,project_name,number,requested_at)
VALUES (uuidv7(),$1,$2,$3,$4,'Shop',$5,now())`
	active, deleted := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	cipher, err := seal.New(bytes.Repeat([]byte{1}, seal.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	sealed, keyID, err := cipher.Seal("wkp_fixture", "test-project")
	if err != nil {
		t.Fatal(err)
	}
	exec(windkraftTarget, active, org, uuid.Must(uuid.NewV7()), sealed, keyID, nil)
	exec(windkraftTarget, deleted, org, uuid.Must(uuid.NewV7()), nil, nil, time.Now())
	exec(windkraftTicket, org, alert, episode, active, 42)
	exec(windkraftTicket, org, alert, episode, deleted, nil)
	allTargets, allTickets := read(targets), read(tickets)

	apply(false)
	if diff := cmp.Diff(before, schema(t, conn)); diff != "" {
		t.Fatalf("down did not restore the GitHub schema: %s", diff)
	}
	if githubTargets != read(targets) || githubTickets != read(tickets) {
		t.Fatal("down changed GitHub targets or tickets")
	}

	apply(true)
	if diff := cmp.Diff(after, schema(t, conn)); diff != "" {
		t.Fatalf("up did not restore the windkraft schema: %s", diff)
	}
	if allTargets != read(targets) || allTickets != read(tickets) {
		t.Fatal("round trip changed targets, ticket history or sealed credentials")
	}
	if read("SELECT (to_regnamespace('windkraft_rollback') IS NULL)::text") != "true" {
		t.Fatal("received an upgrade with archived credentials still present")
	}

	const latest = 20270101225001
	if _, err := p.UpTo(ctx, latest); err != nil {
		t.Fatal(err)
	}
	if _, err := p.DownTo(ctx, version); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(after, schema(t, conn)); diff != "" || allTargets != read(targets) || allTickets != read(tickets) {
		t.Fatalf("automation rollback changed existing history: %s", diff)
	}
	if _, err := p.UpTo(ctx, latest); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		"UPDATE organizations SET task_enabled=true",
		"UPDATE organizations SET task_limit=0",
		"UPDATE organizations SET task_state='closed'",
		"UPDATE organizations SET task_severity='unknown'",
		"UPDATE sources SET override_target_id=uuidv7()",
		"UPDATE sources SET override_target_id=(SELECT id FROM targets WHERE kind='windkraft' AND deleted_at IS NULL),tasks_excluded=true",
		"UPDATE tickets SET shared_ticket_id=id",
		"UPDATE tickets SET shared_ticket_id=uuidv7(),automatic_reserved_at=now()",
	} {
		if _, err := pool.Exec(ctx, query); err == nil {
			t.Errorf("accepted %s", query)
		}
	}
	exec("UPDATE organizations SET task_enabled=true,default_target_id=$1", active)
	if _, err := p.DownTo(ctx, version); err == nil {
		t.Fatal("rollback discarded active settings")
	}
}

func TestTaskRulesMigrationKeepsSettings(t *testing.T) {
	t.Parallel()
	const before, latest = 20270101000006, 20270101225001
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
	if _, err := p.UpTo(ctx, before); err != nil {
		t.Fatal(err)
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	read := func(query string) string {
		t.Helper()
		var result string
		if err := conn.QueryRowContext(ctx, query).Scan(&result); err != nil {
			t.Fatal(err)
		}
		return result
	}
	org, project, removed := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	exec("INSERT INTO organizations (id,name) VALUES ($1,'Test')", org)
	for _, id := range []uuid.UUID{project, removed} {
		exec("INSERT INTO targets (id,organization_id,kind,server_url,project_id,project_name,token,key_id) VALUES ($1,$2,'windkraft','https://example.net',$3,'Shop','x','k')", id, org, uuid.Must(uuid.NewV7()))
	}
	exec("UPDATE targets SET deleted_at=now(),token=NULL,key_id=NULL WHERE id=$1", removed)
	exec("UPDATE organizations SET task_enabled=true,default_target_id=$1,task_state='backlog',task_limit=9", project)
	for i, route := range []struct {
		target  *uuid.UUID
		blocked bool
	}{{nil, false}, {&project, false}, {&removed, true}} {
		exec("INSERT INTO sources (id,organization_id,kind,name,token_hash,override_target_id,route_blocked) VALUES (uuidv7(),$1,'alertmanager','Test',$2,$3,$4)", org, []byte{byte(i)}, route.target, route.blocked)
	}
	const organizations = "SELECT jsonb_agg(to_jsonb(o) - 'task_severity' ORDER BY id)::text FROM organizations o"
	const sources = "SELECT jsonb_agg(to_jsonb(s) - 'tasks_excluded' ORDER BY id)::text FROM sources s"
	oldSchema, oldOrganizations, oldSources := schema(t, conn), read(organizations), read(sources)
	kept := func(step string) {
		t.Helper()
		if diff := cmp.Diff([]string{oldOrganizations, oldSources}, []string{read(organizations), read(sources)}); diff != "" {
			t.Fatalf("%s changed stored settings:\n%s", step, diff)
		}
	}
	up := func() {
		t.Helper()
		if _, err := p.UpTo(ctx, latest); err != nil {
			t.Fatal(err)
		}
	}

	up()
	kept("up")
	if got := read("SELECT string_agg(DISTINCT task_severity,',') || ' ' || (SELECT count(*) FROM sources WHERE tasks_excluded) FROM organizations"); got != "info 0" {
		t.Fatalf("new settings = %s", got)
	}
	newSchema := schema(t, conn)
	if _, err := p.DownTo(ctx, before); err != nil {
		t.Fatal(err)
	}
	kept("down")
	if diff := cmp.Diff(oldSchema, schema(t, conn)); diff != "" {
		t.Fatalf("down did not restore the schema: %s", diff)
	}
	up()
	kept("up again")
	if diff := cmp.Diff(newSchema, schema(t, conn)); diff != "" {
		t.Fatalf("up did not restore the schema: %s", diff)
	}

	for use, undo := range map[string]string{
		"UPDATE organizations SET task_severity='warning'":                        "UPDATE organizations SET task_severity='info'",
		"UPDATE sources SET tasks_excluded=true WHERE override_target_id IS NULL": "UPDATE sources SET tasks_excluded=false",
	} {
		exec(use)
		if _, err := p.DownTo(ctx, before); err == nil || !strings.Contains(err.Error(), "Keep the task settings") {
			t.Fatalf("down after %s: %v", use, err)
		}
		up()
		exec(undo)
	}
}
