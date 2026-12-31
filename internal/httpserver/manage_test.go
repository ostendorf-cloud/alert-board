// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
	"github.com/ostendorf-cloud/alert-board/internal/token"
)

// actor calls the API for an organization, as a person or with a token.
type actor struct {
	name string
	send func(t *testing.T, method, path string, body any) *httptest.ResponseRecorder
}

func (p *person) actor() actor { return actor{"person", p.send} }

func (f *fixture) with(value string) actor {
	return actor{"token", func(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
		t.Helper()
		return f.send(t, call{method: method, path: path, body: body, bearer: value})
	}}
}

// collections are what the scope manage sets up, with the body of a create.
var collections = map[string]func(name string) map[string]any{
	"sources": func(name string) map[string]any { return map[string]any{"kind": "alertmanager", "name": name} },
	"heartbeats": func(name string) map[string]any {
		return map[string]any{"name": name, "interval_seconds": 60, "grace_seconds": 30}
	},
	"channels": func(name string) map[string]any {
		return map[string]any{"name": name, "chat_id": "-100", "language": "en-US", "bot_token": botToken}
	},
}

func names() []string { return slices.Sorted(maps.Keys(collections)) }

// entry is a created resource of any collection.
type entry struct {
	ID              uuid.UUID  `json:"id"`
	Name            string     `json:"name"`
	SecretSet       bool       `json:"secret_set"`
	SecretRenewedAt *time.Time `json:"secret_renewed_at"`
}

func created(t *testing.T, collection string, rec *httptest.ResponseRecorder) entry {
	t.Helper()
	raw := decode[map[string]json.RawMessage](t, rec, http.StatusCreated)
	body := rec.Body.Bytes()
	if collection != "channels" {
		body = raw[strings.TrimSuffix(collection, "s")]
	}
	var e entry
	if err := json.Unmarshal(body, &e); err != nil || e.ID == uuid.Nil {
		t.Fatalf("created %s: %v", rec.Body, err)
	}
	return e
}

func refused(t *testing.T, rec *httptest.ResponseRecorder, status int, code gen.ProblemCode) gen.Problem {
	t.Helper()
	want(t, rec, status)
	p := decodeProblem(t, rec)
	if p.Code != code {
		t.Fatalf("code = %s, want %s", p.Code, code)
	}
	return p
}

func (f *fixture) rows(t *testing.T, collection string) string {
	t.Helper()
	var out string
	if err := f.pool.QueryRow(t.Context(), "SELECT coalesce(json_agg(x ORDER BY id), '[]')::text FROM "+collection+" x").Scan(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

// A manage token reaches the setup and nothing else, and no other scope reaches the setup.
func TestScopesOnEveryRoute(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	src, hb, ch := a.source(t, "alertmanager", true), a.heartbeat(t, "Kuma"), a.channel(t)
	want(t, f.deliver(t, src, fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	alert := a.alerts(t, "")[0].Id
	tokens := map[string]string{auth.ScopeRead: a.token(t, auth.ScopeRead), auth.ScopeJudge: a.token(t, auth.ScopeJudge), auth.ScopeManage: a.token(t, auth.ScopeManage)}
	const org = "/v1/organizations/{organization_id}"
	allowed := map[string][]string{}
	for path, methods := range map[string]string{
		"/sources": "GET POST", "/sources/{source_id}": "GET PATCH DELETE", "/sources/{source_id}/token": "POST",
		"/heartbeats": "GET POST", "/heartbeats/{heartbeat_id}": "GET PATCH DELETE", "/heartbeats/{heartbeat_id}/token": "POST",
		"/channels": "GET POST", "/channels/{channel_id}": "GET PATCH DELETE",
	} {
		for method := range strings.SplitSeq(methods, " ") {
			allowed[method+" "+org+path] = []string{auth.ScopeManage}
		}
	}
	readers := []string{auth.ScopeRead, auth.ScopeJudge}
	allowed["GET "+org+"/heartbeats"] = append(readers, auth.ScopeManage)
	allowed["GET "+org+"/heartbeats/{heartbeat_id}"] = append(readers, auth.ScopeManage)
	allowed["GET "+org+"/alerts"] = readers
	allowed["GET "+org+"/alerts/{alert_id}"] = readers
	allowed["GET "+org+"/summary"] = readers
	allowed["POST "+org+"/alerts/{alert_id}/judgments"] = []string{auth.ScopeJudge}

	before := map[string]string{}
	for _, table := range append(names(), "api_tokens", "alerts", "judgments", "notifications") {
		if table != "api_tokens" { // The last use of a token changes.
			before[table] = f.rows(t, table)
		}
	}
	fillAll := func(path string, id uuid.UUID) string {
		path = strings.ReplaceAll(path, "{organization_id}", id.String())
		for name, value := range map[string]uuid.UUID{"{alert_id}": alert, "{source_id}": src.Source.Id, "{heartbeat_id}": hb.Heartbeat.Id, "{channel_id}": ch.Id} {
			path = strings.ReplaceAll(path, name, value.String())
		}
		return fill(path, id, uuid.New())
	}
	checked := 0
	for _, r := range contract(t) {
		if open(r) {
			continue
		}
		for scope, value := range tokens {
			if strings.HasPrefix(r.path, org) {
				refused(t, f.with(value).send(t, r.method, fillAll(r.path, b.org), nil), http.StatusNotFound, gen.NotFound)
			}
			if slices.Contains(allowed[r.method+" "+r.path], scope) {
				if r.method == http.MethodGet {
					want(t, f.with(value).send(t, r.method, fillAll(r.path, a.org), nil), http.StatusOK)
				}
				checked++
				continue
			}
			rec := f.with(value).send(t, r.method, fillAll(r.path, a.org), nil)
			if rec.Code != http.StatusForbidden || decodeProblem(t, rec).Code != gen.Forbidden {
				t.Errorf("%s %s with %s = %d, want 403", r.method, r.path, scope, rec.Code)
			}
		}
	}
	if checked != 17+2*5+1 {
		t.Errorf("allowed combinations = %d", checked)
	}
	want(t, f.send(t, call{method: http.MethodPost, path: "/mcp", bearer: tokens[auth.ScopeManage], body: `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`}), http.StatusForbidden)
	for table, rows := range before {
		if diff := cmp.Diff(rows, f.rows(t, table)); diff != "" {
			t.Errorf("a refused request changed %s: %s", table, diff)
		}
	}
	if len(f.telegram.sent()) != 0 {
		t.Error("a refused test sent a message")
	}
}

// Any member issues a manage token, and a person outside the organization does not.
func TestManageTokenIsIssuedByMembers(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	body := map[string]any{"name": "Provisioning", "scope": "manage"}
	refused(t, b.send(t, http.MethodPost, a.path("tokens"), body), http.StatusNotFound, gen.NotFound)
	if _, err := f.pool.Exec(t.Context(), `INSERT INTO memberships (organization_id, user_id, role)
		SELECT $1, user_id, 'member' FROM memberships WHERE organization_id = $2`, a.org, b.org); err != nil {
		t.Fatal(err)
	}
	made := decode[gen.TokenSecret](t, b.send(t, http.MethodPost, a.path("tokens"), body), http.StatusCreated)
	if made.Token.Scope != gen.TokenScopeManage {
		t.Errorf("scope = %s", made.Token.Scope)
	}
	refused(t, b.send(t, http.MethodPost, a.path("tokens"), map[string]any{"name": "x", "scope": "admin"}), http.StatusBadRequest, gen.InvalidRequest)
	m := f.with(made.Value)
	want(t, m.send(t, http.MethodGet, a.path("sources"), nil), http.StatusOK)
	want(t, a.send(t, http.MethodDelete, a.path("tokens", made.Token.Id.String()), nil), http.StatusNoContent)
	refused(t, m.send(t, http.MethodPost, a.path("sources"), collections["sources"]("x")), http.StatusUnauthorized, gen.Unauthenticated)
	if got := f.rows(t, "sources"); got != "[]" {
		t.Errorf("a revoked token created %s", got)
	}
}

// A create that is repeated with a token leaves one entry and names it.
func TestManageCreatesANameOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	first, second, foreign := f.with(a.token(t, auth.ScopeManage)), f.with(a.token(t, auth.ScopeManage)), f.with(b.token(t, auth.ScopeManage))
	for _, c := range names() {
		body := collections[c]
		taken := func(rec *httptest.ResponseRecorder, id uuid.UUID) {
			t.Helper()
			p := refused(t, rec, http.StatusConflict, gen.Conflict)
			if p.ExistingId == nil || *p.ExistingId != id {
				t.Errorf("%s: existing_id = %v, want %s", c, p.ExistingId, id)
			}
		}
		e := created(t, c, first.send(t, http.MethodPost, a.path(c), body("Shared")))
		taken(first.send(t, http.MethodPost, a.path(c), body("Shared")), e.ID)
		taken(second.send(t, http.MethodPost, a.path(c), body("  Shared ")), e.ID)
		// Another case is another name, and another organization has names of its own.
		created(t, c, first.send(t, http.MethodPost, a.path(c), body("shared")))
		created(t, c, foreign.send(t, http.MethodPost, b.path(c), body("Shared")))
		// A person may use a name twice. The oldest entry answers.
		twin := created(t, c, a.send(t, http.MethodPost, a.path(c), body("Shared")))
		taken(first.send(t, http.MethodPost, a.path(c), body("Shared")), e.ID)
		// A rename is free, and a deleted entry does not count.
		want(t, first.send(t, http.MethodPatch, a.path(c, e.ID.String()), map[string]any{"name": "Renamed"}), http.StatusOK)
		taken(first.send(t, http.MethodPost, a.path(c), body("Shared")), twin.ID)
		taken(first.send(t, http.MethodPost, a.path(c), body("Renamed")), e.ID)
		want(t, first.send(t, http.MethodPatch, a.path(c, twin.ID.String()), map[string]any{"name": "Renamed"}), http.StatusOK)
		want(t, first.send(t, http.MethodDelete, a.path(c, e.ID.String()), nil), http.StatusNoContent)
		taken(first.send(t, http.MethodPost, a.path(c), body("Renamed")), twin.ID)
		if again := created(t, c, first.send(t, http.MethodPost, a.path(c), body("Shared"))); again.ID == e.ID {
			t.Errorf("%s: a new entry has the ID of the deleted one", c)
		}
	}
	// The kind of a source does not make another name.
	refused(t, first.send(t, http.MethodPost, a.path("sources"), map[string]any{"kind": "uptime_kuma", "name": "Shared"}), http.StatusConflict, gen.Conflict)
}

// Two servers on one database are two processes for the lock.
func TestManageCreatesANameOnceAtTheSameTime(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	handlers := []http.Handler{f.handler, f.build(ada, grace)}
	tokens := []string{p.token(t, auth.ScopeManage), p.token(t, auth.ScopeManage)}
	for _, c := range names() {
		const callers = 8
		raw, err := json.Marshal(collections[c]("Same"))
		if err != nil {
			t.Fatal(err)
		}
		recs := make([]*httptest.ResponseRecorder, callers)
		var wg sync.WaitGroup
		for i := range callers {
			wg.Go(func() {
				req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, apiURL+p.path(c), strings.NewReader(string(raw)))
				req.Header.Set("Authorization", "Bearer "+tokens[i/2%2])
				recs[i] = httptest.NewRecorder()
				handlers[i%2].ServeHTTP(recs[i], req)
			})
		}
		wg.Wait()
		var id uuid.UUID
		for _, rec := range recs {
			if rec.Code == http.StatusCreated {
				if id != uuid.Nil {
					t.Fatalf("%s: created twice", c)
				}
				id = created(t, c, rec).ID
			}
		}
		for _, rec := range recs {
			if rec.Code != http.StatusCreated {
				if got := refused(t, rec, http.StatusConflict, gen.Conflict).ExistingId; got == nil || *got != id {
					t.Errorf("%s: existing_id = %v, want %s", c, got, id)
				}
			}
		}
	}
}

// An item has the same fields as in the list, on every page, and reading changes nothing.
func TestItemsAreLikeTheirLists(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	m := f.with(a.token(t, auth.ScopeManage))
	type list struct {
		Items      []json.RawMessage `json:"items"`
		NextCursor string            `json:"next_cursor"`
	}
	for _, c := range names() {
		var ids []uuid.UUID
		for i := range 5 {
			ids = append(ids, created(t, c, m.send(t, http.MethodPost, a.path(c), collections[c]("n"+strconv.Itoa(i)))).ID)
		}
		before := f.rows(t, c)
		var listed []uuid.UUID
		for cursor, pages := "", 0; ; pages++ {
			got := decode[list](t, m.send(t, http.MethodGet, a.path(c)+"?limit=2"+cursor, nil), http.StatusOK)
			for _, raw := range got.Items {
				var e entry
				if err := json.Unmarshal(raw, &e); err != nil {
					t.Fatal(err)
				}
				if !e.SecretSet || e.SecretRenewedAt != nil {
					t.Errorf("%s: metadata of a new entry = %+v", c, e)
				}
				listed = append(listed, e.ID)
				for _, by := range []actor{m, a.actor()} {
					item := by.send(t, http.MethodGet, a.path(c, e.ID.String()), nil)
					want(t, item, http.StatusOK)
					if diff := cmp.Diff(string(raw), strings.TrimSpace(item.Body.String())); diff != "" {
						t.Errorf("%s as %s: %s", c, by.name, diff)
					}
				}
			}
			if got.NextCursor == "" {
				if pages != 2 {
					t.Errorf("%s: pages = %d", c, pages+1)
				}
				break
			}
			cursor = "&cursor=" + got.NextCursor
		}
		if diff := cmp.Diff(ids, listed); diff != "" {
			t.Errorf("%s: %s", c, diff)
		}
		if diff := cmp.Diff(before, f.rows(t, c)); diff != "" {
			t.Errorf("reading changed %s: %s", c, diff)
		}

		// The entry of another organization below the own path, one without a row and a deleted one.
		other := f.with(b.token(t, auth.ScopeManage))
		want(t, m.send(t, http.MethodDelete, a.path(c, ids[4].String()), nil), http.StatusNoContent)
		before = f.rows(t, c)
		for _, missing := range []struct {
			by   actor
			path string
		}{{other, b.path(c, ids[0].String())}, {b.actor(), b.path(c, ids[0].String())}, {m, a.path(c, uuid.NewString())}, {m, a.path(c, ids[4].String())}} {
			refused(t, missing.by.send(t, http.MethodGet, missing.path, nil), http.StatusNotFound, gen.NotFound)
			refused(t, missing.by.send(t, http.MethodPatch, missing.path, map[string]any{"name": "x"}), http.StatusNotFound, gen.NotFound)
			refused(t, missing.by.send(t, http.MethodDelete, missing.path, nil), http.StatusNotFound, gen.NotFound)
			if c != "channels" {
				refused(t, missing.by.send(t, http.MethodPost, missing.path+"/token", nil), http.StatusNotFound, gen.NotFound)
			}
		}
		if diff := cmp.Diff(before, f.rows(t, c)); diff != "" {
			t.Errorf("a refused request changed %s: %s", c, diff)
		}
	}
}

// secretKind is a collection whose secret a caller may supply.
type secretKind struct {
	collection, prefix string
	// value reads the secret of an answer, works says whether it is accepted.
	value func(t *testing.T, rec *httptest.ResponseRecorder, status int) string
	works func(t *testing.T, f *fixture, value string) bool
}

var secretKinds = []secretKind{
	{
		"sources", token.PrefixSource,
		func(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
			t.Helper()
			return decode[gen.SourceSecret](t, rec, status).Token
		},
		func(t *testing.T, f *fixture, value string) bool {
			t.Helper()
			rec := f.send(t, call{method: http.MethodPost, path: "/v1/intake/alertmanager", bearer: value, body: fire("f1", "firing", f.clock.Now(), f.clock.Now())})
			if rec.Code != http.StatusNoContent && rec.Code != http.StatusUnauthorized {
				t.Fatalf("intake = %d: %s", rec.Code, rec.Body)
			}
			return rec.Code == http.StatusNoContent
		},
	},
	{
		"heartbeats", token.PrefixPing,
		func(t *testing.T, rec *httptest.ResponseRecorder, status int) string {
			t.Helper()
			return strings.TrimPrefix(decode[gen.HeartbeatSecret](t, rec, status).PingUrl, apiURL+"/v1/pings/")
		},
		func(t *testing.T, f *fixture, value string) bool {
			t.Helper()
			rec := f.send(t, call{method: http.MethodPost, path: "/v1/pings/" + value})
			if rec.Code != http.StatusNoContent && rec.Code != http.StatusNotFound {
				t.Fatalf("ping = %d: %s", rec.Code, rec.Body)
			}
			return rec.Code == http.StatusNoContent
		},
	},
}

func TestSuppliedSecrets(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	for _, k := range secretKinds {
		for _, by := range []actor{a.actor(), f.with(a.token(t, auth.ScopeManage))} {
			t.Run(k.collection+" by "+by.name, func(t *testing.T) {
				var secrets []string
				fresh := func() string {
					v := token.New(k.prefix)
					secrets = append(secrets, v)
					return v
				}
				body := func(name string, value any) map[string]any {
					out := collections[k.collection](name + " of " + by.name)
					if value != nil {
						out["token"] = value
					}
					return out
				}
				path := a.path(k.collection)
				item := func(id uuid.UUID) entry {
					t.Helper()
					return decode[entry](t, by.send(t, http.MethodGet, path+"/"+id.String(), nil), http.StatusOK)
				}
				conflict := func(rec *httptest.ResponseRecorder) {
					t.Helper()
					p := refused(t, rec, http.StatusConflict, gen.Conflict)
					named := slices.ContainsFunc(secrets, func(v string) bool { return strings.Contains(rec.Body.String(), v) })
					if p.ExistingId != nil || named {
						t.Errorf("the conflict of a secret says %s", rec.Body)
					}
				}

				one := fresh()
				rec := by.send(t, http.MethodPost, path, body("one", one))
				e := created(t, k.collection, rec)
				if k.value(t, rec, http.StatusCreated) != one || !k.works(t, f, one) {
					t.Fatal("the supplied secret does not work")
				}
				generated := k.value(t, by.send(t, http.MethodPost, path, body("generated", nil)), http.StatusCreated)
				if !token.Valid(k.prefix, generated) || !k.works(t, f, generated) {
					t.Fatal("the generated secret does not work")
				}

				for name, value := range map[string]string{
					"empty": "", "short": k.prefix + "0123456789abcdef", "long": k.prefix + strings.Repeat("0123456789abcdef", 9),
					"repeated": k.prefix + strings.Repeat("0", 50), "another prefix": "abr_" + strings.Repeat("0123456789abcdef", 3),
				} {
					before := f.rows(t, k.collection)
					for _, rec := range []*httptest.ResponseRecorder{
						by.send(t, http.MethodPost, path, body("invalid", value)),
						by.send(t, http.MethodPost, path+"/"+e.ID.String()+"/token", map[string]any{"token": value}),
					} {
						refused(t, rec, http.StatusBadRequest, gen.InvalidRequest)
						if value != "" && strings.Contains(rec.Body.String(), value) {
							t.Errorf("%s: the answer repeats the value", name)
						}
					}
					if before != f.rows(t, k.collection) {
						t.Errorf("%s: a refused value changed a row", name)
					}
				}

				// A value in use is refused, also when another organization uses it.
				conflict(by.send(t, http.MethodPost, path, body("copy", one)))
				theirs := fresh()
				want(t, b.send(t, http.MethodPost, b.path(k.collection), body("theirs", theirs)), http.StatusCreated)
				conflict(by.send(t, http.MethodPost, path, body("copy", theirs)))
				replace := path + "/" + e.ID.String() + "/token"
				conflict(by.send(t, http.MethodPost, replace, map[string]any{"token": theirs}))
				conflict(by.send(t, http.MethodPost, replace, map[string]any{"token": one}))
				if got := item(e.ID); got.SecretRenewedAt != nil || !k.works(t, f, one) {
					t.Errorf("a refused replacement counts: %+v", got)
				}

				// Every body that names no token lets the server generate one.
				current := one
				for _, none := range []any{nil, "", "{}", `{"token":null}`} {
					f.clock.Advance(time.Second)
					next := k.value(t, by.send(t, http.MethodPost, replace, none), http.StatusOK)
					if k.works(t, f, current) || !k.works(t, f, next) {
						t.Fatalf("body %v: the old secret works or the new one does not", none)
					}
					current = next
					secrets = append(secrets, next)
				}
				renewed := item(e.ID).SecretRenewedAt
				if renewed == nil || renewed.Sub(f.clock.Now()).Abs() > time.Minute {
					t.Fatalf("secret_renewed_at = %v", renewed)
				}
				want(t, by.send(t, http.MethodPost, replace, "{"), http.StatusBadRequest)
				f.clock.Advance(time.Minute)
				two := fresh()
				if got := k.value(t, by.send(t, http.MethodPost, replace, map[string]any{"token": two}), http.StatusOK); got != two || k.works(t, f, current) || !k.works(t, f, two) {
					t.Fatal("the supplied replacement does not work")
				}
				last := item(e.ID)
				if !last.SecretRenewedAt.After(*renewed) || last.ID != e.ID {
					t.Errorf("after a replacement: %+v", last)
				}
				f.clock.Advance(time.Minute)
				want(t, by.send(t, http.MethodPatch, path+"/"+e.ID.String(), map[string]any{"name": "New name of " + by.name}), http.StatusOK)
				if got := item(e.ID); !got.SecretRenewedAt.Equal(*last.SecretRenewedAt) {
					t.Errorf("an edit moved secret_renewed_at to %s", got.SecretRenewedAt)
				}

				// After the delete the secret ends, and it can be used again.
				want(t, by.send(t, http.MethodDelete, path+"/"+e.ID.String(), nil), http.StatusNoContent)
				if k.works(t, f, two) {
					t.Fatal("the secret of a deleted entry works")
				}
				again := created(t, k.collection, by.send(t, http.MethodPost, path, body("again", two)))
				if again.ID == e.ID || !k.works(t, f, two) {
					t.Error("the secret of a deleted entry cannot be used again")
				}
				for _, value := range append(secrets, generated) {
					if strings.Contains(f.log.String(), value) || strings.Contains(f.rows(t, k.collection), value) {
						t.Error("the log or the table holds a secret")
					}
				}
			})
		}
	}
}

func TestChannelSecretMetadata(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	m := f.with(p.token(t, auth.ScopeManage))
	c := created(t, "channels", m.send(t, http.MethodPost, p.path("channels"), collections["channels"]("Chat")))
	path := p.path("channels", c.ID.String())
	stored := func() (out string) {
		t.Helper()
		if err := f.pool.QueryRow(t.Context(), "SELECT encode(bot_token, 'hex') FROM channels WHERE id = $1", c.ID).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	sealed := stored()
	want(t, m.send(t, http.MethodPatch, path, map[string]any{"chat_id": "-200"}), http.StatusOK)
	if got := decode[entry](t, m.send(t, http.MethodGet, path, nil), http.StatusOK); got.SecretRenewedAt != nil || stored() != sealed {
		t.Errorf("an edit without a bot token renewed it: %+v", got)
	}
	// A failed message shows in the item and stays in the answer of an edit.
	f.telegram.answer(http.StatusForbidden)
	want(t, f.deliver(t, p.source(t, "alertmanager", true), fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	f.sendDue(t)
	const next = "654321:BBBB-another-secret-bot-token"
	want(t, m.send(t, http.MethodPatch, path, map[string]any{"bot_token": "nonsense value"}), http.StatusBadRequest)
	rec := m.send(t, http.MethodPatch, path, map[string]any{"bot_token": next})
	changed := decode[gen.Channel](t, rec, http.StatusOK)
	if changed.SecretRenewedAt == nil || !changed.SecretSet || stored() == sealed || changed.LastError == nil || changed.LastErrorAt == nil {
		t.Errorf("after a new bot token: %s", rec.Body)
	}
	item := m.send(t, http.MethodGet, path, nil)
	if diff := cmp.Diff(rec.Body.String(), item.Body.String()); diff != "" {
		t.Errorf("the item differs from the answer of the edit: %s", diff)
	}
	for _, value := range []string{next, botToken, "nonsense value"} {
		if strings.Contains(f.log.String(), value) || strings.Contains(item.Body.String(), value) {
			t.Error("the log or an answer holds a bot token")
		}
	}
}

// Every stored change of the setup has one log line that names who made it.
func TestSetupChangesAreLogged(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	me := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK)
	secret := decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "Provisioning", "scope": "manage"}), http.StatusCreated)
	by := map[string]actor{"user": p.actor(), "token": f.with(secret.Value)}
	ids := map[string]string{"user": me.Id.String(), "token": secret.Token.Id.String()}
	events := func() (out []map[string]any) {
		for _, line := range f.logLines(t) {
			if line["msg"] == "setup changed" {
				out = append(out, line)
			}
		}
		return out
	}
	seen := 0
	for kind, who := range by {
		for _, c := range names() {
			resource := strings.TrimSuffix(c, "s")
			expect := func(operation string, id uuid.UUID, rec *httptest.ResponseRecorder) {
				t.Helper()
				if rec.Code >= http.StatusMultipleChoices {
					t.Fatalf("%s = %d: %s", operation, rec.Code, rec.Body)
				}
				all := events()
				if len(all) != seen+1 {
					t.Fatalf("%s %s: %d new events, want 1", operation, c, len(all)-seen)
				}
				seen++
				got := all[len(all)-1]
				delete(got, "time")
				wanted := map[string]any{
					"level": "INFO", "msg": "setup changed", "request_id": rec.Header().Get("X-Request-Id"), "operation": operation,
					"organization_id": p.org.String(), "resource_type": resource, "resource_id": id.String(), "actor_type": kind, "actor_id": ids[kind],
				}
				if kind == "token" {
					wanted["token_name"] = "Provisioning"
				}
				if diff := cmp.Diff(wanted, got); diff != "" {
					t.Errorf("%s %s: %s", operation, c, diff)
				}
			}
			rec := who.send(t, http.MethodPost, p.path(c), collections[c]("Logged by "+kind))
			e := created(t, c, rec)
			expect("create", e.ID, rec)
			path := p.path(c, e.ID.String())
			expect("update", e.ID, who.send(t, http.MethodPatch, path, map[string]any{"name": "Changed by " + kind}))
			if c != "channels" {
				expect("replace_secret", e.ID, who.send(t, http.MethodPost, path+"/token", nil))
			}
			// Reads and refusals are no change.
			want(t, who.send(t, http.MethodGet, path, nil), http.StatusOK)
			want(t, who.send(t, http.MethodPost, p.path(c), map[string]any{"name": ""}), http.StatusBadRequest)
			want(t, who.send(t, http.MethodPatch, p.path(c, uuid.NewString()), map[string]any{"name": "x"}), http.StatusNotFound)
			if kind == "token" {
				want(t, who.send(t, http.MethodPost, p.path(c), collections[c]("Changed by "+kind)), http.StatusConflict)
			}
			if got := len(events()); got != seen {
				t.Errorf("%s: a read or a refusal is logged as a change", c)
			}
			expect("delete", e.ID, who.send(t, http.MethodDelete, path, nil))
		}
	}
	for _, value := range []string{secret.Value, botToken, token.PrefixSource, token.PrefixPing, "token_hash"} {
		if strings.Contains(f.log.String(), value) {
			t.Errorf("the log holds %q", value)
		}
	}
}

func TestManageWriteBudget(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	one, two := f.with(p.token(t, auth.ScopeManage)), f.with(p.token(t, auth.ScopeManage))
	// Refused writes to other routes do not count: the budget comes after the access.
	refused(t, one.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "x"}), http.StatusForbidden, gen.Forbidden)
	missing := p.path("sources", uuid.NewString())
	for i := range 120 {
		if rec := one.send(t, http.MethodDelete, missing, nil); rec.Code != http.StatusNotFound {
			t.Fatalf("write %d = %d", i+1, rec.Code)
		}
	}
	rec := one.send(t, http.MethodPost, p.path("sources"), collections["sources"]("Late"))
	refused(t, rec, http.StatusTooManyRequests, gen.RateLimited)
	if s, err := strconv.Atoi(rec.Header().Get("Retry-After")); err != nil || s < 1 || s > 61 {
		t.Errorf("Retry-After = %q", rec.Header().Get("Retry-After"))
	}
	if got := f.rows(t, "sources"); got != "[]" {
		t.Errorf("a limited write stored %s", got)
	}
	want(t, one.send(t, http.MethodGet, p.path("sources"), nil), http.StatusOK)
	refused(t, one.send(t, http.MethodPost, p.path("tokens"), nil), http.StatusForbidden, gen.Forbidden)
	want(t, two.send(t, http.MethodDelete, missing, nil), http.StatusNotFound)
	want(t, p.send(t, http.MethodDelete, missing, nil), http.StatusNotFound)
	f.clock.Advance(time.Minute + time.Second)
	want(t, one.send(t, http.MethodPost, p.path("sources"), collections["sources"]("Late")), http.StatusCreated)
}

func invalidDetail(t *testing.T, rec *httptest.ResponseRecorder, detail string) {
	t.Helper()
	problem := refused(t, rec, http.StatusBadRequest, gen.InvalidRequest)
	if problem.Detail == nil || *problem.Detail != detail {
		t.Fatalf("expected refusal reason %q, got %+v", detail, problem)
	}
}

func TestOpsgenieManagement(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	m := f.with(p.token(t, auth.ScopeManage))
	list := p.path("sources")
	s := p.source(t, "opsgenie", false)
	export := p.send(t, http.MethodGet, "/v1/me/export", nil)
	want(t, export, http.StatusOK)
	if strings.Contains(export.Body.String(), s.Source.Id.String()) || strings.Contains(export.Body.String(), s.Token) || strings.Contains(export.Body.String(), "opsgenie") {
		t.Fatal("organization source in personal export")
	}
	item := list + "/" + s.Source.Id.String()
	for _, path := range []string{list, item} {
		rec := m.send(t, http.MethodGet, path, nil)
		want(t, rec, http.StatusOK)
		raw := rec.Body.String()
		if strings.Contains(raw, s.Token) || strings.Contains(raw, "token_hash") || !strings.Contains(raw, apiURL+"/v1/intake/opsgenie") || !strings.Contains(raw, `"default_severity":"warning"`) {
			t.Fatal("wrong management projection")
		}
		problem := refused(t, f.with(p.token(t, auth.ScopeRead)).send(t, http.MethodGet, path, nil), http.StatusForbidden, gen.Forbidden)
		if problem.Detail == nil || *problem.Detail != "An API token of this scope may not do this." {
			t.Fatal("wrong scope refusal")
		}
	}
	want(t, m.send(t, http.MethodPatch, item, `{"default_severity":"critical"}`), http.StatusOK)
	edited := decode[gen.Source](t, m.send(t, http.MethodPatch, item, `{"name":"NAS"}`), http.StatusOK)
	if edited.DefaultSeverity == nil || *edited.DefaultSeverity != "critical" {
		t.Fatal("lost severity")
	}
	const reason = "default_severity must be critical, warning or info and applies only to Opsgenie sources."
	invalidDetail(t, m.send(t, http.MethodPatch, item, `{"default_severity":"unknown"}`), reason)
	other := p.source(t, "uptime_kuma", false)
	invalidDetail(t, m.send(t, http.MethodPatch, list+"/"+other.Source.Id.String(), `{"default_severity":"warning"}`), reason)
	invalidDetail(t, m.send(t, http.MethodPost, list, `{"kind":"alertmanager","name":"wrong","default_severity":"info"}`), reason)
	for kind, path := range map[string]string{"opsgenie": item, "uptime_kuma": list + "/" + other.Source.Id.String()} {
		t.Run(kind, func(t *testing.T) {
			invalidDetail(t, m.send(t, http.MethodPost, list, map[string]any{"name": "new", "kind": kind, "default_severity": nil}), reason)
			invalidDetail(t, m.send(t, http.MethodPatch, path, `{"default_severity":null}`), reason)
			got := decode[gen.Source](t, m.send(t, http.MethodPatch, path, `{"notify":true}`), http.StatusOK)
			if kind == "opsgenie" && (got.DefaultSeverity == nil || *got.DefaultSeverity != "critical") || kind == "uptime_kuma" && got.DefaultSeverity != nil {
				t.Fatal("unexpected severity after omitted field")
			}
		})
	}
}
