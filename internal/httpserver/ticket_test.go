// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

// githubStub is a fake of github.com and its API with one installation of the App.
type githubStub struct {
	mu sync.Mutex
	// repositories are those with the App, by owner/name.
	repositories map[string]int64
	// permissions are what an account may do, by login.
	permissions map[string]string
	// issueStatus, when set, is the answer to a new issue. drop closes the connection instead.
	issueStatus int
	drop        bool
	// delay is how long every answer takes.
	delay time.Duration
	// during runs once, while the next issue is created.
	during    func()
	issues    []string
	verifiers []string
}

func newGitHubStub() *githubStub {
	return &githubStub{
		repositories: map[string]int64{"example/shop": 1, "example/tools": 2},
		permissions:  map[string]string{"ada": "write", "grace": "admin", "eve": "read"},
	}
}

func (s *githubStub) set(change func(*githubStub)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change(s)
}

func (s *githubStub) created() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.issues)
}

func (s *githubStub) nameOf(id int64) string {
	for name, have := range s.repositories {
		if have == id {
			return name
		}
	}
	return ""
}

func (s *githubStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	during, delay := s.during, s.delay
	if strings.HasSuffix(r.URL.Path, "/issues") {
		s.during = nil
	} else {
		during = nil
	}
	s.mu.Unlock()
	if during != nil {
		during()
	}
	time.Sleep(delay)
	s.mu.Lock()
	defer s.mu.Unlock()
	bearer := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	answer := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch {
	case r.URL.Path == "/login/oauth/access_token":
		s.verifiers = append(s.verifiers, r.PostFormValue("code_verifier"))
		w.Header().Set("Content-Type", "application/json")
		answer(map[string]string{"access_token": "user-" + strings.TrimPrefix(r.PostFormValue("code"), "code-"), "token_type": "bearer"})
	case r.URL.Path == "/user":
		answer(map[string]string{"login": strings.TrimPrefix(bearer, "user-")})
	case len(parts) == 4 && parts[3] == "installation":
		if _, ok := s.repositories[parts[1]+"/"+parts[2]]; !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		answer(map[string]int{"id": 99})
	case strings.HasSuffix(r.URL.Path, "/access_tokens"):
		var in struct {
			Repositories []string `json:"repositories"`
			IDs          []int64  `json:"repository_ids"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		var id int64
		if len(in.IDs) == 1 {
			id = in.IDs[0]
		}
		for name, have := range s.repositories {
			if len(in.Repositories) == 1 && strings.HasSuffix(name, "/"+in.Repositories[0]) {
				id = have
			}
		}
		if s.nameOf(id) == "" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		answer(map[string]string{"token": "ghs_" + strconv.FormatInt(id, 10)})
	case r.URL.Path == "/installation/repositories":
		id, _ := strconv.ParseInt(strings.TrimPrefix(bearer, "ghs_"), 10, 64)
		answer(map[string]any{"repositories": []any{map[string]any{"id": id, "full_name": s.nameOf(id)}}})
	case len(parts) == 6 && parts[5] == "permission":
		permission, ok := s.permissions[parts[4]]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		answer(map[string]string{"permission": permission})
	case len(parts) == 4 && parts[3] == "issues":
		if s.drop {
			panic(http.ErrAbortHandler)
		}
		if s.issueStatus != 0 {
			w.WriteHeader(s.issueStatus)
			_, _ = io.WriteString(w, `{"message":"an answer that must not be shown"}`)
			return
		}
		body, _ := io.ReadAll(r.Body)
		s.issues = append(s.issues, parts[1]+"/"+parts[2]+" "+string(body))
		w.WriteHeader(http.StatusCreated)
		answer(map[string]any{"number": len(s.issues), "html_url": fmt.Sprintf("https://github.com/%s/%s/issues/%d", parts[1], parts[2], len(s.issues))})
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

// startAdd asks to add a repository and returns what GitHub would get.
func (p *person) startAdd(t *testing.T, repository string) url.Values {
	t.Helper()
	got := decode[gen.GitHubAuthorization](t, p.send(t, http.MethodPost, p.path("targets", "github"),
		map[string]any{"repository": repository, "locale": "de-DE"}), http.StatusOK)
	u, err := url.Parse(got.AuthorizeUrl)
	if err != nil {
		t.Fatal(err)
	}
	return u.Query()
}

// comeBack is the return from GitHub, without an Origin as a browser navigates. It returns the
// address of the web app.
func (p *person) comeBack(t *testing.T, query url.Values) string {
	t.Helper()
	rec := p.f.send(t, call{method: http.MethodGet, path: "/v1/github/callback?" + query.Encode(), cookie: p.cookies})
	want(t, rec, http.StatusFound)
	return rec.Header().Get("Location")
}

func (p *person) add(t *testing.T, repository, login string) string {
	t.Helper()
	q := p.startAdd(t, repository)
	return p.comeBack(t, url.Values{"state": {q.Get("state")}, "code": {"code-" + login}})
}

func (p *person) targets(t *testing.T) []gen.Target {
	t.Helper()
	return decode[gen.TargetList](t, p.send(t, http.MethodGet, p.path("targets"), nil), http.StatusOK).Items
}

const integrationsPage = appURL + "/de-DE/integrations?"

func TestAddRepository(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)

	list := decode[gen.TargetList](t, p.send(t, http.MethodGet, p.path("targets"), nil), http.StatusOK)
	if list.GithubInstallUrl == nil || !strings.HasSuffix(*list.GithubInstallUrl, "/apps/board/installations/new") {
		t.Errorf("install address = %v", list.GithubInstallUrl)
	}
	for _, repository := range []string{"shop", "example/", "example/..", "a/b/c", "example/shop?x=1"} {
		want(t, p.send(t, http.MethodPost, p.path("targets", "github"), map[string]any{"repository": repository}), http.StatusBadRequest)
	}

	q := p.startAdd(t, "example/shop")
	if q.Get("redirect_uri") != appURL+"/v1/github/callback" || q.Get("code_challenge_method") != "S256" {
		t.Errorf("authorize = %v", q)
	}
	if got := p.comeBack(t, url.Values{"state": {q.Get("state")}, "code": {"code-ada"}}); got != integrationsPage+"added=1" {
		t.Fatalf("back to %q: %s", got, f.log)
	}
	sum := sha256.Sum256([]byte(f.github.verifiers[0]))
	if base64.RawURLEncoding.EncodeToString(sum[:]) != q.Get("code_challenge") {
		t.Error("the verifier does not fit the challenge")
	}
	if got := p.add(t, "example/tools", "grace"); got != integrationsPage+"added=1" {
		t.Errorf("admin: %q", got)
	}
	if got := p.targets(t); len(got) != 2 || *got[0].Repository != "example/shop" {
		t.Fatalf("targets = %+v", got)
	}
	for _, leak := range []string{q.Get("state"), "code-ada", "user-ada", "ghs_"} {
		if strings.Contains(f.log.String(), leak) {
			t.Errorf("the log holds %q", leak)
		}
	}

	// A removed repository comes back with its row.
	id := p.targets(t)[0].Id
	want(t, p.send(t, http.MethodDelete, p.path("targets", id.String()), nil), http.StatusNoContent)
	want(t, p.send(t, http.MethodDelete, p.path("targets", id.String()), nil), http.StatusNotFound)
	if len(p.targets(t)) != 1 {
		t.Error("the target is still listed")
	}
	p.add(t, "example/shop", "ada")
	if got := p.targets(t); len(got) != 2 || got[0].Id != id {
		t.Errorf("revived = %+v", got)
	}
}

func TestAddRepositoryRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, other := f.signIn(t, ada), f.signIn(t, grace)

	for name, tc := range map[string]struct{ repository, login string }{
		"read only":       {"example/shop", "eve"},
		"no collaborator": {"example/shop", "mallory"},
		"no App":          {"example/private", "ada"},
	} {
		if got := p.add(t, tc.repository, tc.login); got != integrationsPage+"error=not_available" {
			t.Errorf("%s: %q", name, got)
		}
	}
	q := p.startAdd(t, "example/shop")
	if got := p.comeBack(t, url.Values{"state": {q.Get("state")}, "error": {"access_denied"}}); got != integrationsPage+"error=denied" {
		t.Errorf("not confirmed: %q", got)
	}

	const failed = appURL + "/en-US/integrations?error=failed"
	state := q.Get("state")
	changed := state[:len(state)-4] + "AAAA"
	if got := p.comeBack(t, url.Values{"state": {changed}, "code": {"code-ada"}}); got != failed {
		t.Errorf("changed state: %q", got)
	}
	// Another person, and the same person with another session.
	if got := other.comeBack(t, url.Values{"state": {state}, "code": {"code-grace"}}); got != failed {
		t.Errorf("another user: %q", got)
	}
	if got := f.signIn(t, ada).comeBack(t, url.Values{"state": {state}, "code": {"code-ada"}}); got != failed {
		t.Errorf("another session: %q", got)
	}
	f.clock.Advance(11 * time.Minute)
	if got := p.comeBack(t, url.Values{"state": {state}, "code": {"code-ada"}}); got != failed {
		t.Errorf("expired state: %q", got)
	}
	if len(p.targets(t))+len(other.targets(t)) != 0 {
		t.Error("a repository was added")
	}
}

func TestAddRepositoryIsLimited(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	var last url.Values
	for range 10 {
		last = p.startAdd(t, "example/shop")
	}
	want(t, p.send(t, http.MethodPost, p.path("targets", "github"), map[string]any{"repository": "example/shop"}), http.StatusTooManyRequests)
	back := url.Values{"state": {last.Get("state")}, "code": {"code-eve"}}
	for range 10 {
		p.comeBack(t, back)
	}
	back.Set("code", "code-ada")
	if got := p.comeBack(t, back); got != integrationsPage+"error=failed" {
		t.Errorf("the eleventh return: %q", got)
	}
}

// Every call to GitHub is quick enough on its own, all of them together are not.
func TestAddRepositoryWhenGitHubIsSlow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.finishTimeout = 500 * time.Millisecond
	f.handler = f.build(ada)
	p := f.signIn(t, ada)
	f.github.set(func(s *githubStub) { s.delay = 150 * time.Millisecond })
	if got := p.add(t, "example/shop", "ada"); got != integrationsPage+"error=failed" {
		t.Errorf("back to %q", got)
	}
	if got := p.targets(t); len(got) != 0 {
		t.Errorf("saved %+v", got)
	}
}

// boardWithAlert signs ada in with one open alert and the repository example/shop.
func boardWithAlert(t *testing.T) (f *fixture, p *person, source gen.SourceSecret, alert, target uuid.UUID) {
	t.Helper()
	f = newFixture(t)
	p = f.signIn(t, ada)
	source = p.source(t, "alertmanager", false)
	want(t, f.deliver(t, source, fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	p.add(t, "example/shop", "ada")
	return f, p, source, p.alerts(t, "")[0].Id, p.targets(t)[0].Id
}

func (p *person) createIssue(t *testing.T, alert, target uuid.UUID) *httptest.ResponseRecorder {
	t.Helper()
	return p.send(t, http.MethodPost, p.path("alerts", alert.String(), "tickets"),
		map[string]any{"target_id": target, "title": "An edited title", "body": "The edited text."})
}

func TestCreateIssue(t *testing.T) {
	t.Parallel()
	f, p, source, alert, target := boardWithAlert(t)

	rec := p.send(t, http.MethodPost, p.path("alerts", alert.String(), "tickets"),
		map[string]any{"target_id": target, "title": "Title", "body": "Text", "state": nil})
	want(t, rec, http.StatusBadRequest)
	if detail := decodeProblem(t, rec).Detail; detail == nil || !strings.Contains(*detail, "Omit state for GitHub.") {
		t.Fatal("missing explanation for refusing null state")
	}
	if len(f.github.created()) != 0 {
		t.Fatal("sent a GitHub issue with null state")
	}

	got := decode[gen.Ticket](t, p.createIssue(t, alert, target), http.StatusCreated)
	if got.Url == nil || *got.Url != "https://github.com/example/shop/issues/1" || *got.Number != 1 || *got.Repository != "example/shop" {
		t.Fatalf("ticket = %+v", got)
	}
	if sent := f.github.created(); len(sent) != 1 || !strings.Contains(sent[0], "An edited title") || !strings.Contains(sent[0], "The edited text.") {
		t.Errorf("sent = %v", sent)
	}
	want(t, p.createIssue(t, alert, target), http.StatusConflict)
	f.clock.Advance(2 * time.Minute)
	want(t, p.createIssue(t, alert, target), http.StatusConflict)

	// A new episode allows a new issue, and the old link stays.
	want(t, p.send(t, http.MethodPost, p.path("alerts", alert.String(), "resolve"), nil), http.StatusOK)
	want(t, f.deliver(t, source, fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
	want(t, p.createIssue(t, alert, target), http.StatusCreated)
	detail := p.alert(t, alert)
	if len(detail.Tickets) != 2 || *detail.Tickets[0].Number != 2 || detail.Tickets[0].EpisodeId != detail.Episodes[0].Id {
		t.Errorf("tickets = %+v", detail.Tickets)
	}

	// A token with read access sees them.
	token := decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "Model"}), http.StatusCreated)
	seen := decode[gen.AlertDetail](t, f.send(t, call{method: http.MethodGet, path: p.path("alerts", alert.String()), bearer: token.Value}), http.StatusOK)
	if len(seen.Tickets) != 2 {
		t.Errorf("a token sees %d tickets", len(seen.Tickets))
	}
	want(t, p.createIssue(t, uuid.New(), target), http.StatusNotFound)
	want(t, p.createIssue(t, alert, uuid.New()), http.StatusNotFound)
	for _, body := range []map[string]any{
		{"target_id": target, "title": " ", "body": ""},
		{"target_id": target, "title": strings.Repeat("a", 257), "body": ""},
		{"target_id": target, "title": "a", "body": "", "state": "new"},
		{"target_id": target, "title": "a", "body": strings.Repeat("a", 60001)},
	} {
		want(t, p.send(t, http.MethodPost, p.path("alerts", alert.String(), "tickets"), body), http.StatusBadRequest)
	}
}

func TestCreateIssueTwiceAtOnce(t *testing.T) {
	t.Parallel()
	f, p, _, alert, target := boardWithAlert(t)
	var second int
	f.github.set(func(s *githubStub) {
		s.during = func() { second = p.createIssue(t, alert, target).Code }
	})
	want(t, p.createIssue(t, alert, target), http.StatusCreated)
	if second != http.StatusConflict || len(f.github.created()) != 1 {
		t.Errorf("second = %d, issues = %d", second, len(f.github.created()))
	}
}

func TestCreateIssueRefusedByGitHub(t *testing.T) {
	t.Parallel()
	f, p, _, alert, target := boardWithAlert(t)
	for status, tc := range map[int]struct {
		reason gen.ProblemReason
		detail string
	}{
		http.StatusForbidden:           {gen.ProblemReasonNotPermitted, "may not create issues"},
		http.StatusNotFound:            {gen.ProblemReasonRepositoryUnavailable, "not available"},
		http.StatusGone:                {gen.ProblemReasonIssuesOff, "switched off"},
		http.StatusUnprocessableEntity: {gen.ProblemReasonRefused, "did not accept"},
	} {
		f.github.set(func(s *githubStub) { s.issueStatus = status })
		rec := p.createIssue(t, alert, target)
		want(t, rec, http.StatusBadGateway)
		problem := decodeProblem(t, rec)
		if problem.Code != gen.TargetFailed || problem.Detail == nil || !strings.Contains(*problem.Detail, tc.detail) ||
			problem.Reason == nil || *problem.Reason != tc.reason || strings.Contains(rec.Body.String(), "must not be shown") {
			t.Errorf("%d: %s", status, rec.Body)
		}
		if got := p.alert(t, alert).Tickets; len(got) != 0 {
			t.Errorf("%d left %+v", status, got)
		}
	}
	for _, leak := range []string{"An edited title", "The edited text.", "must not be shown"} {
		if strings.Contains(f.log.String(), leak) {
			t.Errorf("the log holds %q", leak)
		}
	}

	// The App lost the repository before the issue was sent.
	f.github.set(func(s *githubStub) { s.issueStatus = 0; delete(s.repositories, "example/shop") })
	want(t, p.createIssue(t, alert, target), http.StatusBadGateway)
	if got := p.alert(t, alert).Tickets; len(got) != 0 {
		t.Errorf("left %+v", got)
	}
}

// The refused retry removes the entry, so the open pages load the alert again.
func TestCreateIssueRefusedTellsOpenPages(t *testing.T) {
	t.Parallel()
	f, p, _, alert, target := boardWithAlert(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	changes := f.bus.Subscribe(ctx, p.org)
	go f.bus.Run(ctx)
	// The bus reports both topics once it listens. Then the changes of the setup are behind.
	<-changes
	<-changes
	for quiet := false; !quiet; {
		select {
		case <-changes:
		case <-time.After(200 * time.Millisecond):
			quiet = true
		}
	}
	f.github.set(func(s *githubStub) { s.issueStatus = http.StatusGone })
	want(t, p.createIssue(t, alert, target), http.StatusBadGateway)
	select {
	case <-changes:
	case <-time.After(5 * time.Second):
		t.Error("no change was announced")
	}
}

func TestCreateIssueWithoutAClearAnswer(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*githubStub){
		"no answer": func(s *githubStub) { s.drop = true },
		"500":       func(s *githubStub) { s.issueStatus = http.StatusInternalServerError },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, p, _, alert, target := boardWithAlert(t)
			f.github.set(change)
			rec := p.createIssue(t, alert, target)
			want(t, rec, http.StatusBadGateway)
			if reason := decodeProblem(t, rec).Reason; reason == nil || *reason != gen.ProblemReasonUnclear {
				t.Errorf("answer = %s", rec.Body)
			}
			got := p.alert(t, alert).Tickets
			if len(got) != 1 || got[0].Url != nil || got[0].Number != nil {
				t.Fatalf("tickets = %+v", got)
			}
			f.github.set(func(s *githubStub) { s.drop, s.issueStatus = false, 0 })
			want(t, p.createIssue(t, alert, target), http.StatusConflict)
			f.clock.Advance(61 * time.Second)
			want(t, p.createIssue(t, alert, target), http.StatusCreated)
			if after := p.alert(t, alert).Tickets; len(after) != 1 || after[0].Url == nil || after[0].Id != got[0].Id {
				t.Errorf("tickets = %+v", after)
			}
		})
	}
}

func TestCreateIssueInARenamedRepository(t *testing.T) {
	t.Parallel()
	f, p, _, alert, target := boardWithAlert(t)
	// The repository is renamed and another one takes its old name.
	f.github.set(func(s *githubStub) { s.repositories = map[string]int64{"example/store": 1, "example/shop": 5} })
	got := decode[gen.Ticket](t, p.createIssue(t, alert, target), http.StatusCreated)
	if *got.Repository != "example/store" || !strings.HasPrefix(f.github.created()[0], "example/store ") {
		t.Errorf("ticket = %+v", got)
	}
	if list := p.targets(t); *list[0].Repository != "example/store" {
		t.Errorf("target = %+v", list[0])
	}
}

func TestWithoutGitHubApp(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.noApp = true
	f.handler = f.build(ada)
	p := f.signIn(t, ada)
	list := decode[gen.TargetList](t, p.send(t, http.MethodGet, p.path("targets"), nil), http.StatusOK)
	if list.GithubInstallUrl != nil || len(list.Items) != 0 {
		t.Errorf("targets = %+v", list)
	}
	want(t, p.send(t, http.MethodPost, p.path("targets", "github"), map[string]any{"repository": "example/shop"}), http.StatusNotFound)
	want(t, p.send(t, http.MethodGet, "/v1/github/callback?state=x&code=y", nil), http.StatusNotFound)
	want(t, p.send(t, http.MethodPost, p.path("alerts", uuid.NewString(), "tickets"),
		map[string]any{"target_id": uuid.New(), "title": "a", "body": ""}), http.StatusNotFound)
}

// The routes of tickets are closed to both scopes of API tokens. TestProtectedRoutes covers the
// session and the origin, TestOrganizationsAreApart the other organization.
func TestTokensCreateNoIssue(t *testing.T) {
	t.Parallel()
	f, p, _, alert, target := boardWithAlert(t)
	for _, scope := range []string{"read", "judge"} {
		token := decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": scope, "scope": scope}), http.StatusCreated)
		for _, c := range []call{
			{method: http.MethodGet, path: p.path("targets")},
			{method: http.MethodPost, path: p.path("targets", "github"), body: map[string]any{"repository": "example/shop"}},
			{method: http.MethodPost, path: p.path("targets", "windkraft")},
			{method: http.MethodPost, path: p.path("targets", "windkraft", "projects")},
			{method: http.MethodDelete, path: p.path("targets", target.String())},
			{method: http.MethodPost, path: p.path("alerts", alert.String(), "tickets"), body: map[string]any{"target_id": target, "title": "a", "body": ""}},
			{method: http.MethodGet, path: "/v1/github/callback"},
		} {
			c.bearer = token.Value
			if rec := f.send(t, c); rec.Code != http.StatusForbidden {
				t.Errorf("%s %s with a %s token = %d", c.method, c.path, scope, rec.Code)
			}
		}
	}
	if len(f.github.created()) != 0 || len(p.targets(t)) != 1 {
		t.Error("something changed")
	}
}
