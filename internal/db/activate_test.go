// SPDX-License-Identifier: Elastic-2.0

package db_test

import (
	"context"
	"database/sql"
	"log/slog"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pressly/goose/v3"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
)

const (
	legacyVersion       = 20261228155442
	confirmationVersion = 20261229000500
	loginIssuer         = "https://login.example.com"
)

// upgrade is a database of the version before, with its owner and the login of the server.
type upgrade struct {
	url, role string
	pool      *pgxpool.Pool
}

func newUpgrade(t *testing.T) *upgrade {
	t.Helper()
	u := &upgrade{url: dbtest.NewForRoles(t), role: "runtime_" + strings.ReplaceAll(uuid.NewString(), "-", "")}
	conn, err := sql.Open("pgx", u.url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	p, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.UpTo(t.Context(), legacyVersion); err != nil {
		t.Fatal(err)
	}
	u.pool, err = pgxpool.New(t.Context(), u.url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(u.pool.Close)
	u.exec(t, "CREATE ROLE "+u.role+" LOGIN")
	return u
}

func (u *upgrade) exec(t *testing.T, query string, args ...any) {
	t.Helper()
	if _, err := u.pool.Exec(t.Context(), query, args...); err != nil {
		t.Fatal(err)
	}
}

func (u *upgrade) install(ctx context.Context, activate bool) error {
	return db.Install(ctx, u.url, u.role, activate, slog.New(slog.DiscardHandler))
}

func (u *upgrade) mustInstall(t *testing.T, activate bool) {
	t.Helper()
	if err := u.install(t.Context(), activate); err != nil {
		t.Fatal(err)
	}
}

// person writes what the version before writes at a first sign-in.
func (u *upgrade) person(t *testing.T, subject, email, name string) uuid.UUID {
	t.Helper()
	id, org := uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	u.exec(t, "INSERT INTO users (id,issuer,subject,email,name,created_at) VALUES ($1,$2,$3,$4,$5,now()-interval '3 days')", id, loginIssuer, subject, email, name)
	u.exec(t, "INSERT INTO organizations (id,name) VALUES ($1,$2)", org, name)
	u.exec(t, "INSERT INTO memberships (organization_id,user_id,role) VALUES ($1,$2,'owner')", org, id)
	u.exec(t, "INSERT INTO web_sessions (id,token_hash,user_id,expires_at) VALUES ($1,$2,$3,now()+interval '1 day')", uuid.Must(uuid.NewV7()), id[:], id)
	return id
}

func (u *upgrade) lines(t *testing.T, query string) []string {
	t.Helper()
	rows, err := u.pool.Query(t.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (u *upgrade) count(t *testing.T, table string) int {
	t.Helper()
	var n int
	if err := u.pool.QueryRow(t.Context(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

const boardRows = `SELECT to_jsonb(u)::text FROM users u UNION ALL SELECT (to_jsonb(o) - ARRAY['task_enabled','task_state','task_limit','task_severity','default_target_id'])::text FROM organizations o
	UNION ALL SELECT to_jsonb(m)::text FROM memberships m ORDER BY 1`

func TestActivateAccounts(t *testing.T) {
	t.Parallel()
	u := newUpgrade(t)
	ada := u.person(t, "ada", "Ada@Example.com", " Ada ")
	u.person(t, "Ada", "other@example.com", "")
	u.person(t, "long", "long@example.com", strings.Repeat("x", 101))
	u.exec(t, "INSERT INTO login_attempts (state_hash,nonce_hash,cookie_hash,locale,expires_at) VALUES ('a','a','a','en-US',now())")
	u.exec(t, "INSERT INTO memberships (organization_id,user_id,role) SELECT organization_id,$1,'member' FROM memberships WHERE user_id<>$1", ada)
	before := u.lines(t, boardRows)

	// The preparation can run again and again beside the version before.
	u.mustInstall(t, false)
	u.mustInstall(t, false)
	if err := db.CheckActivated(t.Context(), u.pool); err == nil {
		t.Fatal("prepared accounts pass as activated")
	}
	if diff := cmp.Diff(before, u.lines(t, boardRows)); diff != "" {
		t.Fatalf("the preparation changed rows:\n%s", diff)
	}
	if n := u.count(t, "web_sessions"); n != 3 {
		t.Fatalf("%d sessions after the preparation", n)
	}
	// The version before still signs somebody in, and its login still reads and writes.
	late := u.person(t, "late", "late@example.com", "Late")
	old, err := u.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{"SET ROLE " + u.role, "UPDATE users SET name='Late too' WHERE subject='late'", "DELETE FROM login_attempts", "RESET ROLE"} {
		if _, err := old.Exec(t.Context(), stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	old.Release()
	before = u.lines(t, boardRows)

	// A replica that still runs stops the activation.
	config := u.pool.Config().ConnConfig.Copy()
	config.User = u.role
	// Compose requires password authentication even for the simulated replica.
	config.Password = uuid.NewString()
	u.exec(t, "ALTER ROLE "+u.role+" PASSWORD $1", pgx.QueryExecModeSimpleProtocol, config.Password)
	replica, err := pgx.ConnectConfig(t.Context(), config)
	if err != nil {
		t.Fatal(err)
	}
	if err := u.install(t.Context(), true); err == nil || !strings.Contains(err.Error(), "stop every replica") {
		t.Fatalf("activation beside a running server: %v", err)
	}
	_ = replica.Close(t.Context())

	// Several migration jobs at once import once.
	var jobs sync.WaitGroup
	results := make([]error, 3)
	for i := range results {
		jobs.Go(func() { results[i] = u.install(t.Context(), true) })
	}
	jobs.Wait()
	for _, err := range results {
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := db.CheckActivated(t.Context(), u.pool); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(before, u.lines(t, boardRows)); diff != "" {
		t.Errorf("the activation changed the board:\n%s", diff)
	}
	if a, b := u.count(t, "web_sessions"), u.count(t, "login_attempts"); a != 0 || b != 0 {
		t.Errorf("%d old sessions and %d sign-ins left", a, b)
	}
	imported := u.lines(t, `SELECT concat_ws('|', a.email, a.email_key, i.subject, e.email, coalesce(p.display_name,'-'), a.password_hash IS NULL,
		a.email_verified_at IS NULL, a.created_at=u.created_at, i.created_at=u.created_at, p.picture IS NULL)
		FROM accounts_go.accounts a JOIN users u ON u.id=a.id JOIN accounts_go.oidc_identities i ON i.account_id=a.id AND i.issuer=u.issuer
		JOIN accounts_go.oidc_identity_emails e ON e.issuer=i.issuer AND e.subject=i.subject JOIN accounts_go.account_profiles p ON p.account_id=a.id ORDER BY a.id`)
	if diff := cmp.Diff([]string{
		"Ada@Example.com|ada@example.com|ada|Ada@Example.com|Ada|t|t|t|t|t",
		"other@example.com|other@example.com|Ada|other@example.com|-|t|t|t|t|t",
		"long@example.com|long@example.com|long|long@example.com|-|t|t|t|t|t",
		"late@example.com|late@example.com|late|late@example.com|Late too|t|t|t|t|t",
	}, imported); diff != "" {
		t.Errorf("accounts (-want +got):\n%s", diff)
	}

	// Later runs neither bring a deleted account back nor undo a new name.
	u.exec(t, "UPDATE accounts_go.account_profiles SET display_name='Countess' WHERE account_id=$1", ada)
	for _, table := range []string{"accounts_go.account_profiles WHERE account_id", "accounts_go.oidc_identities WHERE account_id", "accounts_go.accounts WHERE id"} {
		u.exec(t, "DELETE FROM "+table+"=$1", late)
	}
	u.mustInstall(t, true)
	if n := u.count(t, "accounts_go.accounts"); n != 3 {
		t.Errorf("%d accounts after another run", n)
	}
	if names := u.lines(t, "SELECT display_name FROM accounts_go.account_profiles WHERE display_name IS NOT NULL"); !slices.Equal(names, []string{"Countess"}) {
		t.Errorf("names = %v", names)
	}
}

func TestActivationRefusals(t *testing.T) {
	t.Parallel()
	u := newUpgrade(t)
	good := u.person(t, "good", "good@example.com", "Good")
	one, two := u.person(t, "one", "Same@example.com", "One"), u.person(t, "two", "same@example.com", "Two")
	bad := u.person(t, "bad", "no address", "Bad")
	blank := uuid.Must(uuid.NewV7())
	// Rows from before the rule, which is NOT VALID.
	u.exec(t, "ALTER TABLE users DROP CONSTRAINT users_subject_check")
	u.exec(t, "INSERT INTO users (id,issuer,subject,email) VALUES ($1,$2,' ','blank@example.com')", blank, loginIssuer)
	u.exec(t, `ALTER TABLE users ADD CONSTRAINT users_subject_check CHECK (subject ~ '\S') NOT VALID`)

	err := u.install(t.Context(), true)
	if err == nil {
		t.Fatal("activated")
	}
	for _, id := range []uuid.UUID{one, two, bad, blank} {
		if !strings.Contains(err.Error(), id.String()) {
			t.Errorf("the error does not name %s", id)
		}
	}
	for _, text := range []string{good.String(), "example.com", "no address"} {
		if strings.Contains(err.Error(), text) {
			t.Errorf("the error holds %q", text)
		}
	}
	if a, s := u.count(t, "accounts_go.accounts"), u.count(t, "web_sessions"); a != 0 || s != 4 {
		t.Errorf("a refused activation left %d accounts and %d sessions", a, s)
	}
	// After the operator settled the rows it goes through.
	u.exec(t, "UPDATE users SET email=subject||'.fixed@example.com' WHERE id=ANY($1)", []uuid.UUID{two, bad})
	u.exec(t, "DELETE FROM users WHERE id=$1", blank)
	// An account that is there before the import is somebody else's.
	stray := uuid.Must(uuid.NewV7())
	u.exec(t, "INSERT INTO accounts_go.accounts (id,email,email_key,created_at,updated_at) VALUES ($1,'x@example.com','x@example.com',now(),now())", stray)
	if err := u.install(t.Context(), true); err == nil || !strings.Contains(err.Error(), stray.String()) {
		t.Fatalf("error = %v", err)
	}
	u.exec(t, "DELETE FROM accounts_go.accounts")
	u.mustInstall(t, true)
	if n := u.count(t, "accounts_go.accounts"); n != 4 {
		t.Errorf("%d accounts", n)
	}
}

func TestNewInstallationIsActive(t *testing.T) {
	t.Parallel()
	u := newUpgrade(t)
	u.mustInstall(t, false)
	if err := db.CheckActivated(t.Context(), u.pool); err != nil {
		t.Fatal(err)
	}
	conn, err := u.pool.Acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Release()
	if _, err := conn.Exec(t.Context(), "SET ROLE "+u.role); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{
		"SELECT 1 FROM accounts_go.accounts_go_version", "CREATE TABLE accounts_go.forbidden(i int)",
		"DELETE FROM account_activations", "INSERT INTO account_activations (imported_accounts) VALUES (0)", "TRUNCATE accounts_go.accounts",
	} {
		if _, err := conn.Exec(t.Context(), stmt); err == nil {
			t.Errorf("the server may run %s", stmt)
		}
	}
	if _, err := conn.Exec(t.Context(), "RESET ROLE; GRANT CREATE ON SCHEMA accounts_go TO "+u.role); err != nil {
		t.Fatal(err)
	}
	if err := u.install(t.Context(), false); err == nil {
		t.Error("a login that creates account tables is accepted")
	}
}

// The rollback of the migration keeps the confirmations and the activation out of the way.
func TestConfirmationsUpDownUp(t *testing.T) {
	t.Parallel()
	u := newUpgrade(t)
	ada, grace := u.person(t, "ada", "ada@example.com", "Ada"), u.person(t, "grace", "grace@example.com", "Grace")
	u.mustInstall(t, true)
	u.exec(t, "INSERT INTO account_deletion_confirmations (user_id,organization_ids) VALUES ($1,'{}'), ($2,ARRAY(SELECT id FROM organizations ORDER BY id))", ada, grace)
	conn, err := sql.Open("pgx", u.url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	p, err := goose.NewProvider(goose.DialectPostgres, conn, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	const rows = `SELECT to_jsonb(c)::text FROM account_deletion_confirmations c UNION ALL SELECT to_jsonb(a)::text FROM account_activations a ORDER BY 1`
	data, tables := u.lines(t, rows), schema(t, conn)
	for _, up := range []bool{false, true} {
		if _, err := p.ApplyVersion(t.Context(), confirmationVersion, up); err != nil {
			t.Fatal(err)
		}
	}
	if diff := cmp.Diff(data, u.lines(t, rows)); diff != "" || len(data) != 3 {
		t.Errorf("rows differ:\n%s", diff)
	}
	if diff := cmp.Diff(tables, schema(t, conn)); diff != "" {
		t.Errorf("schema differs:\n%s", diff)
	}
	if _, err := u.pool.Exec(t.Context(), "INSERT INTO account_deletion_confirmations (user_id,organization_ids) VALUES ($1,ARRAY[NULL]::uuid[])", ada); err == nil {
		t.Error("an empty element is accepted")
	}
	// The library goes down and up again beside the board and keeps the accounts.
	if err := db.Accounts.Rollback(t.Context(), u.pool); err != nil {
		t.Fatal(err)
	}
	u.mustInstall(t, false)
	if n := u.count(t, "accounts_go.accounts"); n != 2 {
		t.Errorf("%d accounts", n)
	}
}

// sqlc types the queries from accounts_go.sql, which has to say what the library really creates.
func TestAccountColumnsMatchTheLibrary(t *testing.T) {
	t.Parallel()
	columns := `SELECT table_name||'.'||column_name||' '||data_type||' '||is_nullable FROM information_schema.columns WHERE table_schema='accounts_go'`
	read := func(url string) []string {
		pool, err := pgxpool.New(t.Context(), url)
		if err != nil {
			t.Fatal(err)
		}
		defer pool.Close()
		return (&upgrade{pool: pool}).lines(t, columns)
	}
	migrated := dbtest.New(t)
	if err := db.Prepare(t.Context(), migrated, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatal(err)
	}
	library := read(migrated)
	url := dbtest.New(t)
	pool, err := pgxpool.New(t.Context(), url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	raw, err := os.ReadFile("accounts_go.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), string(raw)); err != nil {
		t.Fatal(err)
	}
	for _, column := range read(url) {
		if !slices.Contains(library, column) {
			t.Errorf("the library has no %s", column)
		}
	}
}
