// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.yaml.in/yaml/v3"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
)

func TestSignIn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	me := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK)
	if len(me.Organizations) != 1 || me.Organizations[0].Role != gen.Owner || *me.Email != ada {
		t.Fatalf("me = %+v", me)
	}
	// The same person again has the same account and organization.
	if again := f.signIn(t, ada); again.org != p.org {
		t.Errorf("a second sign-in made another organization")
	}
	for _, c := range p.cookies {
		// The page reads the CSRF value to send it back.
		if c.HttpOnly == (c.Name == csrfCookie) || !c.Secure || c.SameSite != http.SameSiteLaxMode || !strings.HasPrefix(c.Name, "__Host-") {
			t.Errorf("cookie = %+v", c)
		}
	}
	// A person taken off the list is out at the next request.
	all := f.handler
	f.handler = f.build(grace)
	want(t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
	f.handler = all
	want(t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)

	q := f.signIn(t, ada)
	want(t, q.send(t, http.MethodDelete, "/v1/sessions/current", nil), http.StatusNoContent)
	want(t, q.send(t, http.MethodGet, "/v1/me", nil), http.StatusUnauthorized)
}

func TestSignInRefusals(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	unverified := claims(ada)
	unverified["email_verified"] = false
	badNonce := claims(ada)
	badNonce["nonce"] = "another"
	noSubject := claims(ada)
	delete(noSubject, "sub")
	blankSubject := claims(ada)
	blankSubject["sub"] = " \t"
	noFlag := claims(ada)
	delete(noFlag, "email_verified")
	otherFlag := claims(ada)
	delete(otherFlag, "email_verified")
	otherFlag["Email_Verified"] = true
	// What the outcome is for the page, once the browser is back from the provider.
	const refused, failed, stale = "oidc_refused", "oidc_failed", "oidc_stale"
	tests := []struct {
		name   string
		claims map[string]any
		tamper func(s *started, j jar)
		want   string
	}{
		{"an address off the list", claims("mallory@example.com"), nil, refused},
		{"an unverified address", unverified, nil, refused},
		{"no word about the address", noFlag, nil, refused},
		{"a claim with a similar name", otherFlag, nil, refused},
		{"a wrong nonce", badNonce, nil, failed},
		{"no subject", noSubject, nil, failed},
		{"a blank subject", blankSubject, nil, failed},
		{"a wrong state", claims(ada), func(s *started, _ jar) {
			u, _ := url.Parse(s.callback)
			q := u.Query()
			q.Set("state", "another")
			s.callback = u.Path + "?" + q.Encode()
		}, stale},
		{"another browser", claims(ada), func(_ *started, j jar) { clear(j) }, stale},
		{"another attempt", claims(ada), func(s *started, _ jar) { s.attempt = uuid.Must(uuid.NewV7()) }, stale},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f.stub.SetClaims(tt.claims)
			j := jar{}
			s := f.start(t, j, loginStart, nil)
			if tt.tamper != nil {
				tt.tamper(&s, j)
			}
			rec := f.finish(t, j, s)
			if got := accountCode(t, rec); got != tt.want {
				t.Errorf("case %d = %d %s, want %s", i, rec.Code, got, tt.want)
			}
			for _, name := range []string{"__Host-alert-board_account", csrfCookie} {
				if j[name] != nil {
					t.Errorf("a refused sign-in set the cookie %s", name)
				}
			}
		})
	}
	var sessions, users int
	if err := f.pool.QueryRow(t.Context(), "SELECT (SELECT count(*) FROM accounts_go.sessions), (SELECT count(*) FROM users)").Scan(&sessions, &users); err != nil || sessions != 0 || users != 0 {
		t.Errorf("sessions = %d, users = %d, %v", sessions, users, err)
	}
}

// route is one operation of the contract.
type route struct{ method, path string }

func contract(t *testing.T) []route {
	t.Helper()
	raw, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	var out []route
	for path, operations := range doc.Paths {
		for method := range operations {
			if method != "parameters" {
				out = append(out, route{strings.ToUpper(method), path})
			}
		}
	}
	return out
}

// open reports whether a route works without a session.
func open(r route) bool {
	return r.path == "/v1/email-confirmations/confirm" || strings.HasPrefix(r.path, "/v1/account-deletions/") || r.path == "/v1/sign-in-methods" || strings.HasPrefix(r.path, "/v1/oidc/") ||
		r.path == "/v1/accounts" || (strings.HasPrefix(r.path, "/v1/sessions") && r.path != "/v1/sessions/current") ||
		strings.HasPrefix(r.path, "/v1/pings/") || strings.HasPrefix(r.path, "/v1/intake/")
}

// readable reports whether an API token may call a route.
func readable(r route) bool {
	return r.method == http.MethodGet && (strings.HasSuffix(r.path, "/alerts") ||
		strings.HasSuffix(r.path, "/alerts/{alert_id}") || strings.HasSuffix(r.path, "/heartbeats") ||
		strings.Contains(r.path, "/heartbeats/") || strings.HasSuffix(r.path, "/summary"))
}

func fill(path string, org, other uuid.UUID) string {
	path = strings.ReplaceAll(path, "{organization_id}", org.String())
	for _, name := range []string{
		"{alert_id}", "{source_id}", "{heartbeat_id}", "{channel_id}", "{token_id}", "{target_id}",
		"{account_id}", "{picture_version}", "{credentialId}", "{id}",
	} {
		path = strings.ReplaceAll(path, name, other.String())
	}
	path = strings.ReplaceAll(path, "{provider}", auth.ProviderID)
	return path
}

// Every route of the contract is mounted, and every protected one refuses a request without a
// session and one of a foreign origin.
func TestProtectedRoutes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	for _, r := range contract(t) {
		path := fill(r.path, p.org, uuid.New())
		if open(r) {
			if rec := f.send(t, call{method: r.method, path: path}); rec.Code == http.StatusMethodNotAllowed || rec.Code == http.StatusInternalServerError {
				t.Errorf("%s %s = %d", r.method, r.path, rec.Code)
			}
			continue
		}
		if rec := f.send(t, call{method: r.method, path: path, origin: appURL}); rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s without a session = %d, want 401", r.method, r.path, rec.Code)
		}
		if rec := f.send(t, call{method: r.method, path: path, cookie: p.cookies, origin: "https://evil.example.net"}); rec.Code != http.StatusForbidden {
			t.Errorf("%s %s with a foreign origin = %d, want 403", r.method, r.path, rec.Code)
		}
		if r.method != http.MethodGet {
			if rec := f.send(t, call{method: r.method, path: path, cookie: p.cookies}); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s without an origin = %d, want 403", r.method, r.path, rec.Code)
			}
			if rec := f.send(t, call{method: r.method, path: path, cookie: p.cookies, origin: appURL}); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s without the CSRF value = %d, want 403", r.method, r.path, rec.Code)
			}
		}
	}
}

// One organization cannot read or change the data of another, on any route.
func TestOrganizationsAreApart(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)

	src := a.source(t, "alertmanager", true)
	hb := a.heartbeat(t, "Kuma")
	ch := a.channel(t)
	token := decode[gen.TokenSecret](t, a.send(t, http.MethodPost, a.path("tokens"), map[string]any{"name": "Model"}), http.StatusCreated)
	want(t, f.deliver(t, src, fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	id := a.alerts(t, "")[0].Id
	a.add(t, "example/shop", "ada")
	target := a.targets(t)[0].Id

	ids := map[string]uuid.UUID{
		"{alert_id}": id, "{source_id}": src.Source.Id, "{heartbeat_id}": hb.Heartbeat.Id,
		"{channel_id}": ch.Id, "{token_id}": token.Token.Id, "{target_id}": target,
	}
	bodies := map[string]any{
		"POST sources": map[string]any{"kind": "alertmanager", "name": "x"}, "PATCH sources": map[string]any{"name": "x"},
		"POST heartbeats": map[string]any{"name": "x", "interval_seconds": 60, "grace_seconds": 0}, "PATCH heartbeats": map[string]any{"paused": true},
		"POST channels":  map[string]any{"name": "x", "chat_id": "1", "language": "en-US", "bot_token": botToken},
		"PATCH channels": map[string]any{"name": "x"}, "POST tokens": map[string]any{"name": "x"},
		"POST alerts":  map[string]any{"until": f.clock.Now().Add(time.Hour)},
		"POST targets": map[string]any{"repository": "example/shop"},
	}
	checked := 0
	for _, r := range contract(t) {
		if !strings.Contains(r.path, "{organization_id}") {
			continue
		}
		// The path of the other organization with its IDs, and the own path with those IDs.
		their, own := r.path, r.path
		named := false
		for name, value := range ids {
			if strings.Contains(r.path, name) {
				named = true
				their, own = strings.ReplaceAll(their, name, value.String()), strings.ReplaceAll(own, name, value.String())
			}
		}
		targets := []string{strings.ReplaceAll(their, "{organization_id}", a.org.String())}
		if named {
			targets = append(targets, strings.ReplaceAll(own, "{organization_id}", b.org.String()))
		}
		kind := strings.Split(r.path, "/")[4]
		for _, target := range targets {
			body := bodies[r.method+" "+kind]
			if strings.HasSuffix(r.path, "/tickets") {
				body = map[string]any{"target_id": ids["{target_id}"], "title": "x", "body": ""}
			}
			rec := b.send(t, r.method, target, body)
			status := http.StatusNotFound
			// No session writes a judgment, also not in the own organization.
			if strings.HasSuffix(r.path, "/judgments") && strings.Contains(target, b.org.String()) {
				status = http.StatusForbidden
			}
			if rec.Code != status {
				t.Errorf("%s %s as another organization = %d, want %d: %s", r.method, r.path, rec.Code, status, rec.Body)
			}
			checked++
		}
	}
	if checked < 20 {
		t.Errorf("only %d requests checked", checked)
	}
	for _, list := range []string{"sources", "heartbeats", "channels", "tokens", "alerts", "targets"} {
		rec := b.send(t, http.MethodGet, b.path(list), nil)
		if body := rec.Body.String(); rec.Code != http.StatusOK || !strings.Contains(body, `"items":[]`) {
			t.Errorf("list of %s of the other organization = %d %s", list, rec.Code, body)
		}
	}
	// Nothing changed.
	if got := a.alert(t, id); got.State != gen.AlertStateOpen {
		t.Errorf("the alert is %s", got.State)
	}
}

func TestAPIToken(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	created := decode[gen.TokenSecret](t, a.send(t, http.MethodPost, a.path("tokens"), map[string]any{"name": "Model"}), http.StatusCreated)
	want(t, f.deliver(t, a.source(t, "alertmanager", false), fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	id := a.alerts(t, "")[0].Id
	beat := a.heartbeat(t, "Kuma").Heartbeat.Id

	for _, r := range contract(t) {
		if open(r) {
			continue
		}
		r.path = strings.ReplaceAll(r.path, "{heartbeat_id}", beat.String())
		rec := f.send(t, call{method: r.method, path: fill(r.path, a.org, id), bearer: created.Value})
		switch {
		case readable(r):
			if rec.Code != http.StatusOK {
				t.Errorf("%s %s with a token = %d, want 200", r.method, r.path, rec.Code)
			}
			want(t, f.send(t, call{method: r.method, path: fill(r.path, b.org, id), bearer: created.Value}), http.StatusNotFound)
		case rec.Code != http.StatusForbidden:
			t.Errorf("%s %s with a token = %d, want 403", r.method, r.path, rec.Code)
		}
	}
	listed := decode[gen.TokenList](t, a.send(t, http.MethodGet, a.path("tokens"), nil), http.StatusOK)
	if listed.Items[0].LastUsedAt == nil {
		t.Error("the last use is not stored")
	}
	want(t, a.send(t, http.MethodDelete, a.path("tokens", created.Token.Id.String()), nil), http.StatusNoContent)
	want(t, f.send(t, call{method: http.MethodGet, path: a.path("alerts"), bearer: created.Value}), http.StatusUnauthorized)
	if strings.Contains(f.log.String(), created.Value) {
		t.Error("the log holds the token")
	}
}
