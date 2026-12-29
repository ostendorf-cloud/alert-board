// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"bytes"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
)

// accountCode is the code of an error of the account routes.
func accountCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	return decode[struct {
		Code string `json:"code"`
	}](t, rec, rec.Code).Code
}

type challenge struct {
	Kind      string `json:"kind"`
	Challenge string `json:"challenge"`
}

// proof signs the person in at the provider again for one change.
func (p *person) proof(t *testing.T, path string, body map[string]any) string {
	t.Helper()
	rec := p.f.finish(t, p.jar, p.f.start(t, p.jar, path, body))
	return decode[challenge](t, rec, http.StatusAccepted).Challenge
}

const (
	deletionPath  = "/v1/accounts/current/deletion"
	deletionStart = deletionPath + "/oidc/start"
	keysPath      = "/v1/accounts/current/api-keys"
)

type personalKey struct {
	Key struct {
		ID uuid.UUID `json:"id"`
	} `json:"key"`
	Secret string `json:"secret"`
}

func (p *person) key(t *testing.T) personalKey {
	t.Helper()
	return decode[personalKey](t, p.send(t, http.MethodPost, keysPath, map[string]any{"name": "Laptop", "scope": "read"}), http.StatusCreated)
}

// join makes a person a member of the organization of another one. No current code does.
func (p *person) join(t *testing.T, other *person, role string) {
	t.Helper()
	id := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK).Id
	if _, err := p.f.pool.Exec(t.Context(), "INSERT INTO memberships (organization_id, user_id, role) VALUES ($1, $2, $3)", other.org, id, role); err != nil {
		t.Fatal(err)
	}
}

func (p *person) leave(t *testing.T, org uuid.UUID) {
	t.Helper()
	id := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK).Id
	if _, err := p.f.pool.Exec(t.Context(), "DELETE FROM memberships WHERE organization_id = $1 AND user_id = $2", org, id); err != nil {
		t.Fatal(err)
	}
}

type offeredMethods struct {
	Password  bool                `json:"password"`
	Signup    bool                `json:"signup"`
	Passkey   bool                `json:"passkey"`
	Providers []map[string]string `json:"providers"`
}

func TestSignInMethods(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	got := decode[offeredMethods](t, f.do(t, http.MethodGet, "/v1/sign-in-methods", nil), http.StatusOK)
	expected := offeredMethods{Password: true, Passkey: true, Providers: []map[string]string{{"id": "sso", "display_name": "Example", "kind": "oidc"}}}
	if diff := cmp.Diff(expected, got); diff != "" {
		t.Error(diff)
	}
}

// The two forms in which a provider says that an address is verified both work.
func TestVerifiedAddressForms(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, verified := range []any{true, "true"} {
		c := claims(ada)
		c["email_verified"] = verified
		f.signInWith(t, c)
	}
}

func TestAddressChanges(t *testing.T) {
	t.Parallel()
	const renamed = "ada.new@example.com"
	f := newFixture(t)
	m := f.enableMail(t)
	f.handler = f.build(ada, grace, renamed)
	p, other := f.signIn(t, ada), f.signIn(t, grace)
	f.stub.SetClaims(claims(ada))
	p.verify(t, m)
	p.requestDeletion(t, []uuid.UUID{p.org}, 202)
	old := m.link(t, accounts.DeletionConfirmation)

	moved := claims(ada)
	moved["email"] = renamed
	again := f.signInWith(t, moved)
	want(t, f.post(t, jar{}, previewPath, old), 400)
	if !decode[gen.DeletionImpact](t, again.send(t, http.MethodGet, "/v1/me/deletion-impact", nil), 200).AddressConfirmationRequired {
		t.Fatal("new address already confirmed")
	}
	if me := decode[gen.Me](t, again.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK); *me.Email != renamed || again.org != p.org {
		t.Errorf("after the change = %s in %s", *me.Email, again.org)
	}

	// Nobody gets the account of another person by its address.
	taken := map[string]map[string]any{"a new identity": claims(grace), "a known identity": claims(ada)}
	taken["a new identity"]["sub"] = "someone-else"
	taken["a known identity"]["email"] = grace
	for name, c := range taken {
		f.stub.SetClaims(c)
		j := jar{}
		if rec := f.finish(t, j, f.start(t, j, loginStart, nil)); accountCode(t, rec) != "oidc_refused" {
			t.Errorf("%s = %d %s", name, rec.Code, rec.Body)
		}
	}
	if same := f.signIn(t, grace); same.org != other.org {
		t.Error("the other account changed")
	}
	if n := f.count(t, "SELECT count(*) FROM users"); n != 2 {
		t.Errorf("users = %d", n)
	}
	if strings.Contains(f.log.String(), "@example.com") {
		t.Error("the log holds an address")
	}
}

func TestFirstSignInsAtOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.stub.SetClaims(claims(ada))
	jars := make([]jar, 4)
	calls := make([]started, len(jars))
	for i := range jars {
		jars[i] = jar{}
		calls[i] = f.start(t, jars[i], loginStart, nil)
		rec := f.send(t, call{method: http.MethodGet, path: calls[i].callback, cookie: jars[i].list(), host: "app.example.com"})
		if rec.Code != http.StatusSeeOther {
			t.Fatalf("callback = %d", rec.Code)
		}
	}
	codes := make([]int, len(jars))
	var all sync.WaitGroup
	for i := range jars {
		all.Go(func() {
			codes[i] = f.post(t, jars[i], "/v1/oidc/results", map[string]any{"attempt_id": calls[i].attempt}).Code
		})
	}
	all.Wait()
	if diff := cmp.Diff([]int{200, 200, 200, 200}, codes); diff != "" {
		t.Error(diff)
	}
	if n := f.count(t, "SELECT count(*) FROM accounts_go.accounts") + f.count(t, "SELECT count(*) FROM organizations"); n != 2 {
		t.Errorf("accounts and organizations = %d", n)
	}
}

func TestOldSessionIsNoSession(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	old := &http.Cookie{ //nolint:gosec // A browser sends only the name and the value.
		Name: "__Host-alert-board_session", Value: "abs_old",
	}
	rec := f.send(t, call{method: http.MethodGet, path: "/v1/me", cookie: []*http.Cookie{old}})
	want(t, rec, http.StatusUnauthorized)
	if !slices.ContainsFunc(rec.Result().Cookies(), func(c *http.Cookie) bool { return c.Name == old.Name && c.MaxAge < 0 }) {
		t.Error("the old cookie stays")
	}
}

func TestAccountRoutesRefuseTokens(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	key := p.key(t)
	for _, bearer := range []string{key.Secret, p.token(t, auth.ScopeJudge), "wrong"} {
		// A valid session beside the token does not help.
		rec := f.send(t, call{method: http.MethodGet, path: "/v1/accounts/current/profile", bearer: bearer, cookie: p.cookies})
		if rec.Code != http.StatusForbidden || accountCode(t, rec) != "forbidden" {
			t.Errorf("profile with a token = %d %s", rec.Code, rec.Body)
		}
	}
	// Password sign-up is off, and an unknown provider has no callback.
	if rec := f.post(t, jar{}, "/v1/accounts", map[string]any{"email": ada, "password": "a long enough password"}); rec.Code < 400 || rec.Code >= 500 {
		t.Errorf("sign-up = %d", rec.Code)
	}
	want(t, f.do(t, http.MethodGet, "/v1/oidc/other/callback?state=x", nil), http.StatusNotFound)
	want(t, f.do(t, http.MethodGet, "/v1/accounts/current/unknown", nil), http.StatusNotFound)
	want(t, f.do(t, http.MethodDelete, "/v1/accounts/current/profile", nil), http.StatusMethodNotAllowed)
}

// A session that is older than ten minutes changes nothing without a new proof.
func TestChangesNeedAFreshProof(t *testing.T) {
	t.Parallel()
	const second = "ada-at-work"
	f := newFixture(t)
	p := f.signIn(t, ada)
	f.clock.Advance(11 * time.Minute)
	body := map[string]any{"name": "Laptop", "scope": "read"}
	if rec := p.send(t, http.MethodPost, keysPath, body); rec.Code != http.StatusForbidden || accountCode(t, rec) != "fresh_authentication_required" {
		t.Errorf("a key without a proof = %d %s", rec.Code, rec.Body)
	}
	const start = "/v1/accounts/current/credential-changes/oidc/start"
	// The provider has the time of the server.
	now := func(c map[string]any, signedIn time.Time) map[string]any {
		c["auth_time"], c["exp"] = signedIn.Unix(), f.clock.Now().Add(time.Hour).Unix()
		return c
	}
	f.stub.SetClaims(now(claims(ada), f.clock.Now().Add(-time.Hour)))
	if rec := f.finish(t, p.jar, f.start(t, p.jar, start, map[string]any{"operation": "create_api_key"})); accountCode(t, rec) != "oidc_failed" {
		t.Errorf("an old sign-in at the provider = %d %s", rec.Code, rec.Body)
	}
	later := f.clock.Now().Add(30 * time.Second)
	f.stub.SetClaims(now(claims(ada), later))
	body["challenge"] = p.proof(t, start, map[string]any{"operation": "remove_passkey"})
	if rec := p.send(t, http.MethodPost, keysPath, body); rec.Code < 400 {
		t.Errorf("a key with the proof of another change = %d", rec.Code)
	}
	body["challenge"] = p.proof(t, start, map[string]any{"operation": "create_api_key"})
	want(t, p.send(t, http.MethodPost, keysPath, body), http.StatusCreated)

	// A second identity of the person signs in to the same account, until it is removed.
	link := map[string]any{"challenge": p.proof(t, start, map[string]any{"operation": "link_oidc"})}
	work := now(claims(ada), later)
	work["sub"] = second
	f.stub.SetClaims(work)
	want(t, f.finish(t, p.jar, f.start(t, p.jar, "/v1/accounts/current/oidc/start", link)), http.StatusNoContent)
	if again := f.signInWith(t, work); again.org != p.org {
		t.Error("the second identity has another account")
	}
	f.stub.SetClaims(now(claims(ada), later))
	unlink := func(subject string) *httptest.ResponseRecorder {
		proof := p.proof(t, start, map[string]any{"operation": "unlink_oidc"})
		return p.send(t, http.MethodPost, "/v1/accounts/current/oidc/unlink", map[string]any{"provider": "sso", "subject": subject, "challenge": proof})
	}
	want(t, unlink("sub-"+ada), http.StatusNoContent)
	f.stub.SetClaims(work)
	// Without a last way in, nobody could sign in again.
	want(t, unlink(second), http.StatusConflict)
}

func picture(t *testing.T) []byte {
	t.Helper()
	var raw bytes.Buffer
	if err := png.Encode(&raw, image.NewRGBA(image.Rect(0, 0, 300, 300))); err != nil {
		t.Fatal(err)
	}
	return raw.Bytes()
}

func TestProfileAndExport(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, other := f.signIn(t, ada), f.signIn(t, grace)
	key := p.key(t)
	want(t, p.send(t, http.MethodPut, "/v1/accounts/current/profile", map[string]any{"display_name": "Ada L"}), http.StatusOK)
	put := f.send(t, call{
		method: http.MethodPut, path: "/v1/accounts/current/profile/picture", body: picture(t), cookie: p.cookies, origin: appURL,
		header: http.Header{auth.CSRFHeader: {p.csrf()}, "Content-Type": {"image/png"}},
	})
	profile := decode[struct {
		Account uuid.UUID `json:"account_id"`
		Version uuid.UUID `json:"picture_version"`
	}](t, put, http.StatusOK)

	path := "/v1/accounts/" + profile.Account.String() + "/pictures/" + profile.Version.String()
	shown := p.send(t, http.MethodGet, path, nil)
	want(t, shown, http.StatusOK)
	want(t, other.send(t, http.MethodGet, path, nil), http.StatusNotFound)
	want(t, f.do(t, http.MethodGet, path, nil), http.StatusUnauthorized)

	rec := p.send(t, http.MethodGet, "/v1/me/export", nil)
	got := decode[gen.AccountExport](t, rec, http.StatusOK)
	if cache := rec.Header().Get("Cache-Control"); cache != "no-store" {
		t.Errorf("Cache-Control = %q", cache)
	}
	if got.Id != profile.Account || got.Email != ada || *got.DisplayName != "Ada L" || got.Picture == nil ||
		got.Picture.MediaType != "image/jpeg" || !bytes.Equal(got.Picture.Data, shown.Body.Bytes()) {
		t.Errorf("export = %+v", got)
	}
	if len(got.Identities) != 1 || got.Identities[0].Subject != "sub-"+ada || len(got.PersonalKeys) != 1 || got.PersonalKeys[0].Id != key.Key.ID ||
		len(got.Memberships) != 1 || got.Memberships[0].OrganizationId != p.org {
		t.Errorf("export = %+v", got)
	}
	for _, secret := range []string{key.Secret, "hash", grace} {
		if strings.Contains(rec.Body.String(), secret) {
			t.Errorf("the export holds %q", secret)
		}
	}
	if me := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK); *me.Name != "Ada L" {
		t.Errorf("name = %q", *me.Name)
	}
}

func TestPersonalKey(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, other := f.signIn(t, ada), f.signIn(t, grace)
	key := p.key(t)
	want(t, f.deliver(t, other.source(t, "alertmanager", false), fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	alert, beat := other.alerts(t, "")[0].Id, other.heartbeat(t, "Backup").Heartbeat.Id

	want(t, f.send(t, call{method: http.MethodGet, path: other.path("alerts"), bearer: key.Secret}), http.StatusNotFound)
	p.join(t, other, "member")
	for _, r := range contract(t) {
		if open(r) {
			continue
		}
		id := alert
		if strings.Contains(r.path, "{heartbeat_id}") {
			id = beat
		}
		rec := f.send(t, call{method: r.method, path: fill(r.path, other.org, id), bearer: key.Secret})
		status := http.StatusForbidden
		if readable(r) {
			status = http.StatusOK
			want(t, f.send(t, call{method: r.method, path: fill(r.path, uuid.New(), id), bearer: key.Secret}), http.StatusNotFound)
		}
		if rec.Code != status {
			t.Errorf("%s %s with a personal key = %d, want %d", r.method, r.path, rec.Code, status)
		}
	}
	want(t, f.send(t, call{method: http.MethodGet, path: p.path("alerts"), bearer: key.Secret}), http.StatusOK)

	// The tools name the organization.
	list := func(args map[string]any) toolResult { return callTool(t, f, key.Secret, "list_alerts", args) }
	if got := toolValue[gen.AlertList](t, f, key.Secret, "list_alerts", map[string]any{"organization_id": other.org}).Items; len(got) != 1 {
		t.Errorf("alerts of the shared organization = %d", len(got))
	}
	if got := toolValue[gen.AlertList](t, f, key.Secret, "list_alerts", map[string]any{"organization_id": p.org}).Items; len(got) != 0 {
		t.Errorf("alerts of the own organization = %d", len(got))
	}
	for text, args := range map[string]map[string]any{
		"Pass organization_id": {}, "No such organization.": {"organization_id": uuid.New()}, "organization_id": {"organization_id": "x"},
	} {
		if res := list(args); !res.IsError || !strings.Contains(res.Content[0].Text, text) {
			t.Errorf("list_alerts(%v) = %+v", args, res)
		}
	}
	token := other.token(t, auth.ScopeRead)
	if got := toolValue[gen.AlertList](t, f, token, "list_alerts", map[string]any{"organization_id": other.org}).Items; len(got) != 1 {
		t.Errorf("alerts with the token = %d", len(got))
	}
	if res := callTool(t, f, token, "list_alerts", map[string]any{"organization_id": p.org}); !res.IsError {
		t.Error("a token read another organization")
	}

	// Leaving the organization, the allow list and the end of the key count at once.
	p.leave(t, other.org)
	want(t, f.send(t, call{method: http.MethodGet, path: other.path("alerts"), bearer: key.Secret}), http.StatusNotFound)
	if res := list(map[string]any{"organization_id": other.org}); !res.IsError {
		t.Error("the key still reads the organization that the person left")
	}
	all := f.handler
	f.handler = f.build(grace)
	want(t, f.send(t, call{method: http.MethodGet, path: p.path("alerts"), bearer: key.Secret}), http.StatusUnauthorized)
	f.handler = all
	want(t, p.send(t, http.MethodDelete, keysPath+"/"+key.Key.ID.String(), nil), http.StatusNoContent)
	want(t, f.send(t, call{method: http.MethodGet, path: p.path("alerts"), bearer: key.Secret, cookie: p.cookies}), http.StatusUnauthorized)
	if strings.Contains(f.log.String(), key.Secret) {
		t.Error("the log holds the key")
	}
}

func (p *person) impact(t *testing.T) []gen.AffectedOrganization {
	t.Helper()
	return decode[gen.DeletionImpact](t, p.send(t, http.MethodGet, "/v1/me/deletion-impact", nil), http.StatusOK).Organizations
}

func TestDeleteAccount(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, other := f.signIn(t, ada), f.signIn(t, grace)
	key := p.key(t)
	want(t, f.deliver(t, p.source(t, "alertmanager", true), fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	p.heartbeat(t, "Backup")
	p.channel(t)
	p.join(t, other, "owner")

	impact := p.impact(t)
	if len(impact) != 2 || slices.IndexFunc(impact, func(o gen.AffectedOrganization) bool { return o.Id == p.org && o.Deleted && o.OtherMembers == 0 }) < 0 ||
		slices.IndexFunc(impact, func(o gen.AffectedOrganization) bool { return o.Id == other.org && !o.Deleted && o.OtherMembers == 1 }) < 0 {
		t.Fatalf("impact = %+v", impact)
	}
	send := func(body map[string]any) *httptest.ResponseRecorder { return f.post(t, p.jar, deletionPath, body) }

	// Nothing but the exact set with a valid proof deletes.
	f.stub.SetClaims(claims(ada))
	for name, tc := range map[string]struct {
		body map[string]any
		want int
	}{
		"no list":            {map[string]any{"challenge": p.proof(t, deletionStart, nil)}, http.StatusBadRequest},
		"an empty list":      {map[string]any{"challenge": p.proof(t, deletionStart, nil), "organization_ids": []uuid.UUID{}}, http.StatusConflict},
		"one too many":       {map[string]any{"challenge": p.proof(t, deletionStart, nil), "organization_ids": []uuid.UUID{p.org, other.org}}, http.StatusConflict},
		"no proof":           {map[string]any{"organization_ids": []uuid.UUID{p.org}}, http.StatusBadRequest},
		"a wrong proof":      {map[string]any{"challenge": strings.Repeat("A", 43), "organization_ids": []uuid.UUID{p.org}}, http.StatusUnauthorized},
		"an unknown setting": {map[string]any{"challenge": strings.Repeat("A", 43), "organization_ids": []uuid.UUID{p.org}, "force": true}, http.StatusBadRequest},
	} {
		if rec := send(tc.body); rec.Code != tc.want {
			t.Errorf("%s = %d, want %d: %s", name, rec.Code, tc.want, rec.Body)
		}
	}
	// Another person at the provider proves nothing.
	f.stub.SetClaims(claims(grace))
	if rec := f.finish(t, p.jar, f.start(t, p.jar, deletionStart, nil)); rec.Code < 400 {
		t.Errorf("the proof of another person = %d", rec.Code)
	}
	f.stub.SetClaims(claims(ada))
	if err := f.auth.Clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	want(t, p.send(t, http.MethodGet, p.path("alerts"), nil), http.StatusOK)

	want(t, send(map[string]any{"challenge": p.proof(t, deletionStart, nil), "organization_ids": []uuid.UUID{p.org}}), http.StatusAccepted)
	// It counts at once, before the data is gone.
	want(t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
	want(t, f.send(t, call{method: http.MethodGet, path: p.path("alerts"), bearer: key.Secret}), http.StatusUnauthorized)
	for range 2 {
		if err := f.auth.Clean(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	for table, left := range map[string]int{
		"users": 1, "organizations": 1, "memberships": 1, "accounts_go.accounts": 1, "alerts": 0, "sources": 0, "heartbeats": 0, "channels": 0,
		"account_deletion_confirmations": 0,
	} {
		if n := f.count(t, "SELECT count(*) FROM "+table); n != left {
			t.Errorf("%s = %d rows, want %d", table, n, left)
		}
	}
	want(t, other.send(t, http.MethodGet, other.path("alerts"), nil), http.StatusOK)
	// The same person can start again, with nothing of the old account.
	if again := f.signIn(t, ada); again.org == p.org || len(again.alerts(t, "")) != 0 {
		t.Error("the new account has data of the old one")
	}
}

// Two owners who leave at the same moment: one of them has to take the organization along knowingly.
func TestOwnersLeaveAtOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	b.join(t, a, "owner")
	people := []*person{a, b}
	proofs := make([]string, 2)
	for i, email := range []string{ada, grace} {
		f.stub.SetClaims(claims(email))
		proofs[i] = people[i].proof(t, deletionStart, nil)
	}
	codes := make([]int, 2)
	var all sync.WaitGroup
	consent := make([][]uuid.UUID, len(people))
	for i, p := range people {
		// Each confirms only what was shown: the shared organization stays with the other owner.
		ids := []uuid.UUID{}
		for _, o := range p.impact(t) {
			if o.Deleted {
				ids = append(ids, o.Id)
			}
		}
		consent[i] = ids
	}
	for i, p := range people {
		all.Go(func() {
			codes[i] = f.post(t, p.jar, deletionPath, map[string]any{"challenge": proofs[i], "organization_ids": consent[i]}).Code
		})
	}
	all.Wait()
	slices.Sort(codes)
	if diff := cmp.Diff([]int{http.StatusAccepted, http.StatusConflict}, codes); diff != "" {
		t.Fatal(diff)
	}
	if err := f.auth.Clean(t.Context()); err != nil {
		t.Fatal(err)
	}
	if n := f.count(t, "SELECT count(*) FROM organizations WHERE id = $1", a.org); n != 1 {
		t.Error("the shared organization is gone")
	}
}

// The outcome of an attempt is given out once and only for a short time.
func TestOutcomeIsGivenOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.stub.SetClaims(claims(ada))
	j := jar{}
	s := f.start(t, j, loginStart, nil)
	kept := jar{}
	for name, c := range j {
		kept[name] = c
	}
	want(t, f.finish(t, j, s), http.StatusOK)
	if rec := f.post(t, kept, "/v1/oidc/results", map[string]any{"attempt_id": s.attempt}); accountCode(t, rec) != "oidc_stale" {
		t.Errorf("the second time = %d", rec.Code)
	}
	late := jar{}
	s = f.start(t, late, loginStart, nil)
	f.clock.Advance(6 * time.Minute)
	if rec := f.finish(t, late, s); accountCode(t, rec) != "oidc_stale" {
		t.Errorf("too late = %d", rec.Code)
	}
}

// A person who closes the tab at the provider leaves an outcome with the email address behind.
func TestOutcomeThatNobodyFetchesIsRemoved(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.stub.SetClaims(claims(ada))
	j := jar{}
	s := f.start(t, j, loginStart, nil)
	want(t, f.send(t, call{method: http.MethodGet, path: s.callback, cookie: j.list(), host: "app.example.com"}), http.StatusSeeOther)
	left := func() int {
		t.Helper()
		if err := f.auth.Clean(t.Context()); err != nil {
			t.Fatal(err)
		}
		return f.count(t, "SELECT count(*) FROM accounts_go.oidc_returns WHERE email = $1", ada)
	}
	if n := left(); n != 1 {
		t.Fatalf("%d outcomes before the end, want 1", n)
	}
	f.clock.Advance(6 * time.Minute)
	if n := left(); n != 0 {
		t.Errorf("%d outcomes after the end, want 0", n)
	}
}
