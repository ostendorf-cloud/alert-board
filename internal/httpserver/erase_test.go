// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"log/slog"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
)

// withoutOrganization are the tables that hold nothing of an organization. A new table belongs here
// or in the deletion.
var withoutOrganization = []string{
	"account_activations", "account_deletion_confirmations", "ai_go_version", "ai_operator_totals",
	"checker_state", "goose_db_version", "login_attempts", "users", "web_sessions",
}

// organizationTables returns each table that holds rows of an organization, with the column of its ID.
func (f *fixture) organizationTables(t *testing.T) map[string]string {
	t.Helper()
	rows, err := f.pool.Query(t.Context(), `SELECT t.table_name, coalesce(min(c.column_name), '')
		FROM information_schema.tables t
		LEFT JOIN information_schema.columns c ON c.table_schema = t.table_schema AND c.table_name = t.table_name
			AND (c.column_name IN ('organization_id', 'subject_id') OR (t.table_name = 'organizations' AND c.column_name = 'id'))
		WHERE t.table_schema = 'public' AND t.table_type = 'BASE TABLE' GROUP BY t.table_name`)
	if err != nil {
		t.Fatal(err)
	}
	tables := map[string]string{}
	var table, column string
	if _, err := pgx.ForEachRow(rows, []any{&table, &column}, func() error {
		switch {
		case column != "":
			tables[table] = column
		case !slices.Contains(withoutOrganization, table):
			t.Errorf("does the table %s hold data of an organization?", table)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return tables
}

// contents returns the rows of an organization by table.
func (f *fixture) contents(t *testing.T, tables map[string]string, org uuid.UUID) map[string][]string {
	t.Helper()
	out := map[string][]string{}
	for table, column := range tables {
		rows, err := f.pool.Query(t.Context(), "SELECT x::text FROM "+table+" x WHERE "+column+"::text = $1 ORDER BY 1", org.String())
		if err != nil {
			t.Fatal(err)
		}
		if out[table], err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
			t.Fatal(err)
		}
	}
	return out
}

// fillOrganization leaves a row in every table that an organization can have rows in.
func (p *person) fillOrganization(t *testing.T) {
	t.Helper()
	f := p.f
	p.channel(t)
	if _, err := f.pool.Exec(t.Context(), "INSERT INTO windkraft_notices (organization_id,channel_id,kind,utc_day,next_try_at) SELECT organization_id,id,'limit',current_date,now() FROM channels WHERE organization_id=$1", p.org); err != nil {
		t.Fatal(err)
	}
	p.heartbeat(t, "Backup")
	p.token(t, "read")
	src := p.source(t, "alertmanager", true)
	// The second judgment names the first alert as related.
	for _, title := range []string{"harmless 1", "harmless 2"} {
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
	}
	f.judgeDue(t)
	if got := p.add(t, "example/shop", "ada"); got != integrationsPage+"added=1" {
		t.Fatalf("adding a repository led to %q", got)
	}
	want(t, p.createIssue(t, p.alertNamed(t, "harmless 1").Id, p.targets(t)[0].Id), http.StatusCreated)
	// Only versions before the shared token counts wrote this table.
	if _, err := f.pool.Exec(t.Context(), "INSERT INTO ai_usage (organization_id, day, calls) VALUES ($1, current_date, 1)", p.org); err != nil {
		t.Fatal(err)
	}
}

// restrictedDatabase returns a migrated database with the URL of its owner and the URL of the restricted
// login that the server of an installation uses.
func restrictedDatabase(t *testing.T) (owner, runtime string) {
	t.Helper()
	database, role := dbtest.NewForRoles(t), "runtime_"+strings.ReplaceAll(uuid.NewString(), "-", "")
	pool, err := pgxpool.New(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(t.Context(), "CREATE ROLE "+role+" LOGIN PASSWORD 'runtime_test'"); err != nil {
		t.Fatal(err)
	}
	if err := db.Install(t.Context(), database, role, false, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(database)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(role, "runtime_test")
	return database, u.String()
}

// A table that the deletion forgets, a wrong order or a missing right of the restricted login would
// leave an accepted deletion pending forever.
func TestDeletionErasesEveryTable(t *testing.T) {
	t.Parallel()
	database, runtime := restrictedDatabase(t)
	f := newSortingFixtureOn(t, database)
	p, other := f.signIn(t, ada), f.signIn(t, grace)
	people := []*person{p, other}
	for _, who := range people {
		who.fillOrganization(t)
	}
	before := f.clock.Now()
	f.queueSummary(t, f.nextDay())
	// The provider uses the real time, and the deletion needs a fresh sign-in there.
	f.clock.Advance(-f.clock.Now().Sub(before).Round(time.Hour))
	for _, who := range people {
		// This one waits for its judgment.
		src := who.source(t, "uptime_kuma", true)
		want(t, f.deliver(t, src, kuma(0, f.clock.Now())), http.StatusNoContent)
	}
	f.models.Config.AllowOwn, f.models.Key = true, ai.NewSecret(strings.Repeat("x", 32))
	for _, who := range people {
		want(t, who.send(t, http.MethodPut, who.path("model-settings"), map[string]any{
			"country": "DE", "protocol": "openai", "endpoint": "https://model.example.org/v1", "name": "example", "retain": false, "key": "sample",
		}), http.StatusNoContent)
	}

	tables := f.organizationTables(t)
	for _, who := range people {
		for table, rows := range f.contents(t, tables, who.org) {
			if len(rows) == 0 {
				t.Errorf("fillOrganization leaves %s empty", table)
			}
		}
	}
	p.key(t)
	other.key(t)
	deletedID := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), 200).Id
	keptID := decode[gen.Me](t, other.send(t, http.MethodGet, "/v1/me", nil), 200).Id
	kept := f.contents(t, tables, other.org)
	p.join(t, other, "member")
	personal := f.personTables(t)
	beforePersonal := f.contents(t, personal, keptID)

	// From here on the server has the rights of an installation.
	superuser := f.pool
	pool, err := pgxpool.New(t.Context(), runtime)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	f.pool = pool
	f.handler = f.build(ada, grace)
	f.stub.SetClaims(claims(ada))
	proof := p.proof(t, deletionStart, nil)
	want(t, f.post(t, p.jar, deletionPath, map[string]any{"challenge": proof, "organization_ids": []uuid.UUID{p.org}}), http.StatusAccepted)
	if err := f.auth.Clean(t.Context()); err != nil {
		t.Fatal(err)
	}

	f.pool = superuser
	for table, rows := range f.contents(t, tables, p.org) {
		if len(rows) != 0 {
			t.Errorf("%s still has %d rows of the deleted organization", table, len(rows))
		}
	}
	for table, rows := range f.contents(t, personal, deletedID) {
		if len(rows) > 0 {
			t.Errorf("%s still has %d rows of the deleted person", table, len(rows))
		}
	}
	if !cmp.Equal(beforePersonal, f.contents(t, personal, keptID)) {
		t.Error("the other account changed")
	}
	if !cmp.Equal(kept, f.contents(t, tables, other.org)) {
		t.Error("the other organization changed")
	}
	if n := f.count(t, "SELECT count(*) FROM accounts_go.account_deletions WHERE completed_at IS NULL"); n != 0 {
		t.Errorf("%d deletions are still pending", n)
	}
	want(t, other.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK)
	decode[gen.AlertList](t, other.send(t, http.MethodGet, other.path("alerts"), nil), http.StatusOK)
}

// personTables includes future tables that reference an account directly. The deletion record
// itself remains as evidence after cleanup.
func (f *fixture) personTables(t *testing.T) map[string]string {
	t.Helper()
	rows, err := f.pool.Query(t.Context(), `SELECT table_schema,table_name,column_name
 FROM information_schema.columns
 WHERE table_schema IN ('public','accounts_go') AND data_type='uuid'
 AND (column_name IN ('account_id','user_id') OR (column_name='id' AND table_name IN ('users','accounts')))
 AND table_name<>'account_deletions'`)
	if err != nil {
		t.Fatal(err)
	}
	tables := map[string]string{}
	var schema, table, column string
	if _, err := pgx.ForEachRow(rows, []any{&schema, &table, &column}, func() error {
		tables[pgx.Identifier{schema, table}.Sanitize()] = pgx.Identifier{column}.Sanitize()
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return tables
}
