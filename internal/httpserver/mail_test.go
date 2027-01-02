// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/account"
	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/db"
)

const (
	previewPath = "/v1/account-deletions/preview"
	confirmPath = "/v1/account-deletions/confirm"
)

type mailbox struct {
	messages   []accounts.Message
	full, fail bool
}

func (m *mailbox) Send(_ context.Context, msg accounts.Message) error {
	if msg.Purpose == accounts.NewSignIn {
		return nil
	}
	if m.fail {
		return errors.New("delivery failed")
	}
	m.messages = append(m.messages, msg)
	return nil
}

func (f *fixture) enableMail(t *testing.T) *mailbox {
	t.Helper()
	m := &mailbox{}
	f.mail = &accounts.MailConfig{Mail: m, Submit: func(run func(context.Context)) bool {
		if m.full {
			return false
		}
		run(t.Context())
		return true
	}}
	f.handler = f.build(ada, grace)
	return m
}

func (m *mailbox) link(t *testing.T, purpose accounts.MailPurpose) map[string]string {
	t.Helper()
	if len(m.messages) == 0 || m.messages[len(m.messages)-1].Purpose != purpose {
		t.Fatalf("missing mail for %s", purpose)
	}
	return map[string]string{"token": m.messages[len(m.messages)-1].Token}
}

func (p *person) verify(t *testing.T, m *mailbox) {
	t.Helper()
	want(t, p.f.post(t, p.jar, "/v1/accounts/current/email-confirmation", nil), http.StatusAccepted)
	want(t, p.f.post(t, jar{}, "/v1/email-confirmations/confirm", m.link(t, accounts.Confirmation)), http.StatusNoContent)
}

func (p *person) requestDeletion(t *testing.T, ids []uuid.UUID, status int) map[string]string {
	t.Helper()
	rec := p.f.post(t, p.jar, deletionPath, map[string]any{"challenge": p.proof(t, deletionStart, nil), "organization_ids": ids})
	want(t, rec, status)
	if status == 202 {
		return decode[map[string]string](t, rec, status)
	}
	got := decode[struct{ Reason string }](t, rec, status)
	return map[string]string{"reason": got.Reason}
}

func TestMailDeletion(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	m := f.enableMail(t)
	p := f.signIn(t, ada)
	key := p.key(t)
	ids := []uuid.UUID{p.org}
	if got := p.requestDeletion(t, ids, 409); got["reason"] != "address_unconfirmed" || len(m.messages) != 0 {
		t.Fatal("unconfirmed address was not refused")
	}
	p.verify(t, m)
	if p.requestDeletion(t, ids, 202)["status"] != "confirmation_pending" {
		t.Fatal("expected a pending link")
	}
	first := m.link(t, accounts.DeletionConfirmation)
	want(t, f.post(t, jar{}, previewPath, first), 200)
	want(t, f.send(t, call{method: http.MethodGet, path: p.path("alerts"), bearer: key.Secret}), 200)
	want(t, f.browse(t, p.jar, http.MethodDelete, deletionPath, nil), 204)
	want(t, f.post(t, jar{}, confirmPath, first), 400)
	p.requestDeletion(t, ids, 202)
	old := m.link(t, accounts.DeletionConfirmation)
	p.requestDeletion(t, ids, 202)
	want(t, f.post(t, jar{}, confirmPath, old), 400)
	current := m.link(t, accounts.DeletionConfirmation)
	if p.requestDeletion(t, []uuid.UUID{}, 409)["reason"] != "organizations_changed" {
		t.Fatal("missing consent")
	}
	want(t, f.post(t, jar{}, previewPath, current), 200)
	other := f.signIn(t, grace)
	other.join(t, p, "member")
	if got := decode[struct{ Reason string }](t, f.post(t, jar{}, confirmPath, current), 409); got.Reason != "last_owner" {
		t.Fatal("expected last_owner")
	}
	f.stub.SetClaims(claims(ada))
	if p.requestDeletion(t, ids, 409)["reason"] != "last_owner" {
		t.Fatal("last owner can delete")
	}
	other.leave(t, p.org)
	want(t, f.post(t, other.jar, confirmPath, current), 202)
	want(t, other.send(t, http.MethodGet, "/v1/me", nil), 200)
	want(t, p.send(t, http.MethodGet, "/v1/me", nil), 401)
	want(t, f.post(t, jar{}, confirmPath, current), 400)
	if err := f.auth.Clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	m.link(t, accounts.DeletionCompleted)
	for _, message := range m.messages {
		if message.Token != "" && strings.Contains(f.log.String(), message.Token) {
			t.Error("mail proof in logs")
		}
	}
}

func TestMailFailure(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	m := f.enableMail(t)
	p := f.signIn(t, ada)
	p.verify(t, m)
	ids := []uuid.UUID{p.org}
	p.requestDeletion(t, ids, 202)
	expired := m.link(t, accounts.DeletionConfirmation)
	f.clock.Advance(31 * time.Minute)
	want(t, f.post(t, jar{}, confirmPath, expired), 400)
	f.clock.Advance(-31 * time.Minute)
	p.requestDeletion(t, ids, 202)
	old := m.link(t, accounts.DeletionConfirmation)
	m.full = true
	p.requestDeletion(t, ids, 429)
	want(t, f.post(t, jar{}, previewPath, old), 400)
	m.full = false
	m.fail = true
	p.requestDeletion(t, ids, 202)
	want(t, p.send(t, http.MethodGet, "/v1/me", nil), 200)
}

func TestMailOwnersLeaveAtOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	m := f.enableMail(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	b.join(t, a, "owner")
	links := make([]map[string]string, 2)
	for i, p := range []*person{a, b} {
		f.stub.SetClaims(claims([]string{ada, grace}[i]))
		p.verify(t, m)
		ids := []uuid.UUID{}
		if p == b {
			ids = append(ids, b.org)
		}
		p.requestDeletion(t, ids, 202)
		links[i] = m.link(t, accounts.DeletionConfirmation)
	}
	results := make(chan int, 2)
	for _, link := range links {
		go func() { results <- f.post(t, jar{}, confirmPath, link).Code }()
	}
	x, y := <-results, <-results
	if (x != 202 || y != 409) && (x != 409 || y != 202) {
		t.Fatalf("confirmation statuses %d %d", x, y)
	}
	if err := f.auth.Clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	if f.count(t, "SELECT count(*) FROM organizations WHERE id=$1", a.org) != 1 {
		t.Fatal("shared organization was removed")
	}
}

func TestNewMemberBeforeCleanup(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	other, p := f.signIn(t, grace), f.signIn(t, ada)
	p.requestDeletion(t, []uuid.UUID{p.org}, 202)
	other.join(t, p, "member")
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- f.auth.Clean(t.Context()) }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	want(t, other.send(t, http.MethodGet, p.path("alerts"), nil), 200)
	if !strings.Contains(f.log.String(), "without an owner") || !strings.Contains(f.log.String(), p.org.String()) {
		t.Error("missing warning for the remaining organization")
	}
}

// newRestrictedFixture is a server with the database rights of an installation.
func newRestrictedFixture(t *testing.T) *fixture {
	t.Helper()
	_, runtime := restrictedDatabase(t)
	f := newFixtureOn(t, runtime)
	if err := db.CheckRuntime(t.Context(), f.pool); err != nil {
		t.Fatal(err)
	}
	return f
}

func (p *person) id(t *testing.T) uuid.UUID {
	t.Helper()
	return decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK).Id
}

// boardRows counts the person and the organization that the board still holds.
func (f *fixture) boardRows(t *testing.T, user, org uuid.UUID) int {
	t.Helper()
	return f.count(t, `SELECT (SELECT count(*) FROM users WHERE id = $1) + (SELECT count(*) FROM organizations WHERE id = $2)`, user, org)
}

// Both workers listed the same request before one of them completed it.
func TestConcurrentDeletionCleanup(t *testing.T) {
	t.Parallel()
	f := newRestrictedFixture(t)
	p := f.signIn(t, ada)
	id := p.id(t)
	p.requestDeletion(t, []uuid.UUID{p.org}, http.StatusAccepted)

	store, err := db.Accounts.NewPostgres(f.pool)
	if err != nil {
		t.Fatal(err)
	}
	second, err := accounts.New(accounts.Config{
		Store: store, Clock: f.clock, Lifetime: time.Hour,
		Admit: func(context.Context, accounts.Account) bool { return true },
		Allow: func(context.Context, string) bool { return true },
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	listed, release, result := make(chan struct{}), make(chan struct{}), make(chan error, 1)
	board := account.NewDeletions(f.pool, f.logger, false)
	second, err = second.WithDeletion(accounts.DeletionConfig{Cleanup: func(ctx context.Context, id uuid.UUID, at time.Time) (bool, error) {
		close(listed)
		select {
		case <-release:
		case <-ctx.Done():
			return false, ctx.Err()
		}
		return board.Cleanup(ctx, id, at)
	}})
	if err != nil {
		t.Fatal(err)
	}
	go func() { result <- second.RunPendingDeletions(ctx) }()
	select {
	case <-listed:
	case err := <-result:
		t.Fatalf("the second worker ended before its cleanup: %v", err)
	}

	if err := f.auth.Clean(ctx); err != nil {
		t.Fatal(err)
	}
	if f.count(t, "SELECT count(*) FROM accounts_go.account_deletions WHERE account_id = $1 AND completed_at IS NOT NULL", id) != 1 {
		t.Fatal("the first worker did not complete the deletion")
	}
	close(release)
	if err := <-result; err != nil {
		t.Errorf("the second worker failed: %v", err)
	}
	if n := f.boardRows(t, id, p.org); n != 0 {
		t.Errorf("%d rows of the deleted person are left", n)
	}
}

// The rows of the board stay here, which no real completion leaves behind. They show that the cleanup
// decides on what it reads after the wait.
func TestDeletionCleanupWaitsForCompletion(t *testing.T) {
	t.Parallel()
	f := newRestrictedFixture(t)
	p := f.signIn(t, ada)
	id := p.id(t)
	p.requestDeletion(t, []uuid.UUID{p.org}, http.StatusAccepted)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	tx, err := f.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(context.WithoutCancel(ctx)) })
	var holder int
	if err := tx.QueryRow(ctx, "SELECT pg_backend_pid() FROM accounts_go.account_deletions WHERE account_id = $1 FOR UPDATE", id).Scan(&holder); err != nil {
		t.Fatal(err)
	}
	type outcome struct {
		complete bool
		err      error
	}
	result := make(chan outcome, 1)
	go func() {
		complete, err := account.NewDeletions(f.pool, f.logger, false).Cleanup(ctx, id, f.clock.Now())
		result <- outcome{complete, err}
	}()
	within(t, "the cleanup waits for the deletion", func() bool {
		select {
		case got := <-result:
			t.Fatalf("the cleanup did not wait: %v, %v", got.complete, got.err)
		default:
		}
		return f.count(t, `SELECT count(*) FROM pg_stat_activity
			WHERE $1::int = ANY (pg_blocking_pids(pid)) AND query LIKE '-- name: LockDeletion %'`, holder) == 1
	})
	if _, err := tx.Exec(ctx, "UPDATE accounts_go.account_deletions SET completed_at = now() WHERE account_id = $1", id); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if got := <-result; !got.complete || got.err != nil {
		t.Errorf("cleanup = %v, %v", got.complete, got.err)
	}
	if n := f.boardRows(t, id, p.org); n != 2 {
		t.Errorf("%d of 2 rows are left", n)
	}
}

func TestUnacceptedDeletionCleanup(t *testing.T) {
	t.Parallel()
	f := newRestrictedFixture(t)
	p := f.signIn(t, ada)
	id := p.id(t)
	board := account.NewDeletions(f.pool, f.logger, false)
	for name, target := range map[string]uuid.UUID{"active": id, "unknown": uuid.New()} {
		complete, err := board.Cleanup(t.Context(), target, f.clock.Now())
		if complete || err == nil || err.Error() != "the deletion was not accepted" {
			t.Errorf("%s: cleanup = %v, %v", name, complete, err)
		}
	}
	if n := f.boardRows(t, id, p.org); n != 2 {
		t.Errorf("%d of 2 rows are left", n)
	}
}

func TestMailRouteAdmission(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, path := range []string{previewPath, confirmPath, "/v1/email-confirmations/confirm"} {
		for _, req := range []call{{method: http.MethodPost, path: path, origin: "https://other.example.org"}, {method: http.MethodPost, path: path, origin: appURL, bearer: "invalid"}} {
			want(t, f.send(t, req), 403)
		}
	}
}

func TestMailOrganizationSetChanged(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	m := f.enableMail(t)
	p := f.signIn(t, ada)
	p.verify(t, m)
	p.requestDeletion(t, []uuid.UUID{p.org}, 202)
	link := m.link(t, accounts.DeletionConfirmation)
	id := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), 200).Id
	if _, err := f.pool.Exec(t.Context(), `WITH added AS (INSERT INTO organizations (id,name) VALUES ($1,'Lab') RETURNING id)
 INSERT INTO memberships(organization_id,user_id,role) SELECT id,$2,'member' FROM added`, uuid.New(), id); err != nil {
		t.Fatal(err)
	}
	got := decode[struct{ Reason string }](t, f.post(t, jar{}, confirmPath, link), 409)
	if got.Reason != "organizations_changed" {
		t.Error("link did not check consent again")
	}
	want(t, p.send(t, http.MethodGet, "/v1/me", nil), 200)
}
