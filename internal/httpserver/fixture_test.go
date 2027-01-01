// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	accounts "github.com/ostendorf-cloud/accounts-go"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
	"github.com/ostendorf-cloud/alert-board/internal/config"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
	"github.com/ostendorf-cloud/alert-board/internal/events"
	"github.com/ostendorf-cloud/alert-board/internal/github"
	"github.com/ostendorf-cloud/alert-board/internal/heartbeat"
	"github.com/ostendorf-cloud/alert-board/internal/httpserver"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
	"github.com/ostendorf-cloud/alert-board/internal/metrics"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
	"github.com/ostendorf-cloud/alert-board/internal/oidcstub"
	"github.com/ostendorf-cloud/alert-board/internal/seal"
	"github.com/ostendorf-cloud/alert-board/internal/telemetry"
	"github.com/ostendorf-cloud/alert-board/internal/ticket"
	"github.com/ostendorf-cloud/alert-board/internal/windkraft"
)

func TestMain(m *testing.M) { os.Exit(dbtest.Run(m)) }

const (
	apiURL = "https://api.example.com"
	appURL = "https://app.example.com"
	ada    = "ada@example.com"
	grace  = "grace@example.com"
)

// lockedBuffer is a bytes.Buffer that several goroutines may write to.
type lockedBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// clock is the time of a test: the real one, moved forward by hand.
type clock struct {
	mu     sync.Mutex
	offset time.Duration
}

func (c *clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return time.Now().Add(c.offset).UTC()
}

func (c *clock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.offset += d
}

// telegramStub answers the Bot API and keeps the messages.
type telegramStub struct {
	mu       sync.Mutex
	status   int
	messages []string
	// during runs once, while the next message is answered.
	during func()
}

func (s *telegramStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Text string `json:"text"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	s.mu.Lock()
	during := s.during
	s.during = nil
	s.mu.Unlock()
	if during != nil {
		during()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != 0 {
		w.WriteHeader(s.status)
		// A provider that repeats the token in its error must not get it into a log.
		_, _ = w.Write([]byte(`{"description":"failed for ` + r.URL.Path + `"}`)) //nolint:gosec // A test of what is done with it.
		return
	}
	s.messages = append(s.messages, body.Text)
}

func (s *telegramStub) answer(status int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = status
}

func (s *telegramStub) sent() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.messages...)
}

// modelStub is a fake provider with the interface of an OpenAI compatible server. It judges by the
// title: an alert with "harmless" in it needs no person.
type modelStub struct {
	mu sync.Mutex
	// status, when set, is the answer to every call.
	status int
	// content, when set, replaces the judgment.
	content string
	// tokens is what a call reports as used.
	tokens int
	// slow keeps every call waiting until the caller gives up.
	slow bool
	// during runs once, while the next call is answered.
	during func()
	inputs []string
}

func (s *modelStub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Messages []struct {
			Content string `json:"content"`
		} `json:"messages"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	input := body.Messages[len(body.Messages)-1].Content
	s.mu.Lock()
	s.inputs = append(s.inputs, input)
	status, content, tokens, slow, during := s.status, s.content, s.tokens, s.slow, s.during
	s.during = nil
	s.mu.Unlock()
	if during != nil {
		during()
	}
	if slow {
		<-r.Context().Done()
		return
	}
	if status != 0 {
		w.WriteHeader(status)
		// A provider that repeats the key or the alert in its error must not get them into a log.
		_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": r.Header.Get("Authorization") + input}})
		return
	}
	if content == "" {
		var in struct {
			Alert struct {
				Title string `json:"title"`
			} `json:"alert"`
			Others []struct {
				Number int `json:"number"`
			} `json:"other_open_alerts"`
		}
		_ = json.Unmarshal([]byte(input), &in)
		related := []int{99}
		for _, o := range in.Others {
			related = append(related, o.Number)
		}
		numbers, _ := json.Marshal(related)
		raw, _ := json.Marshal(map[string]any{
			"relevant": true, "needs_person": !strings.Contains(in.Alert.Title, "harmless"), "auto_resolvable": true, "fixable": true, "fix_reason": "Wrong port.",
			"flapping": false, "reason": "Reason of the model.", "related": string(numbers),
		})
		content = string(raw)
	}
	_ = json.NewEncoder(w).Encode(map[string]any{
		"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]any{"role": "assistant", "content": content}}},
		"usage":   map[string]any{"prompt_tokens": tokens, "completion_tokens": 0},
	})
}

func (s *modelStub) set(change func(*modelStub)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change(s)
}

func (s *modelStub) calls() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.inputs)
}

// fixture is the whole server on a database of its own, with a log that the test can read.
type fixture struct {
	windkraft  windkraft.Options
	mail       *accounts.MailConfig
	handler    http.Handler
	auth       *auth.Service
	telemetry  telemetry.Telemetry
	lifecycle  *httpserver.Lifecycle
	log        *lockedBuffer
	logger     *slog.Logger
	pool       *pgxpool.Pool
	stub       *oidcstub.Stub
	stubURL    string
	telegram   *telegramStub
	clock      *clock
	heartbeats *heartbeat.Service
	notify     *notify.Service
	bus        *events.Bus
	// sorting, judge and model are set by sort.
	sorting bool
	models  *judge.Models
	// github is the fake of the GitHub App. noApp builds a server without one.
	github *githubStub
	app    *github.Client
	cipher *seal.Cipher
	noApp  bool
	// finishTimeout bounds the return from GitHub, zero is the default.
	finishTimeout time.Duration
	judge         *judge.Service
	model         *modelStub
	budget        int64
}

const modelKey = "sk-very-secret-model-key"

// newSortingFixture is a server whose alerts a fake model sorts.
func newSortingFixture(t *testing.T) *fixture {
	t.Helper()
	return newSortingFixtureOn(t, dbtest.NewMigrated(t))
}

func newSortingFixtureOn(t *testing.T, database string) *fixture {
	t.Helper()
	f := newFixtureOn(t, database)
	f.model = &modelStub{tokens: 100}
	server := httptest.NewServer(f.model)
	t.Cleanup(server.Close)
	counters, err := metrics.New(t.Context(), f.telemetry.MeterProvider)
	if err != nil {
		t.Fatal(err)
	}
	locks, err := pgxpool.NewWithConfig(t.Context(), f.pool.Config())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(locks.Close)
	if err := ai.Migrate(t.Context(), f.pool); err != nil {
		t.Fatal(err)
	}
	store := ai.Postgres{Pool: f.pool}
	f.budget = 1000000
	f.models = &judge.Models{Locks: locks, Pool: f.pool, Store: store, Config: ai.Config{AllowLocalOperator: true, Operator: &ai.Credentials{Model: ai.Model{Provider: ai.OpenAI, Name: "test-model", Endpoint: server.URL}, Key: ai.NewSecret(modelKey)}}, Policy: config.ModelPolicy{ProviderName: "Example", ProviderCountry: "local"}, Admission: ai.Admission{Store: store, OperatorLimit: &f.budget}}
	f.judge = judge.New(judge.Options{Pool: f.pool, Models: f.models, Counter: counters, Logger: f.logger, Now: f.clock.Now, CallTimeout: 2 * time.Second})
	f.sorting = true
	f.handler = f.build(ada, grace)
	return f
}

func (f *fixture) judgeDue(t *testing.T) {
	t.Helper()
	if err := f.judge.JudgeDue(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	return newFixtureOn(t, dbtest.NewMigrated(t))
}

// newFixtureOn builds the server on a migrated database.
func newFixtureOn(t *testing.T, database string) *fixture {
	t.Helper()
	pool, err := pgxpool.New(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	stub, err := oidcstub.New(oidcstub.Options{
		ClientID: "client", ClientSecret: "client-secret", RedirectURLs: []string{appURL + auth.CallbackPath},
	})
	if err != nil {
		t.Fatal(err)
	}
	provider := httptest.NewServer(stub.Handler())
	t.Cleanup(provider.Close)
	stub.SetIssuer(provider.URL)

	telegram := &telegramStub{}
	telegramServer := httptest.NewServer(telegram)
	t.Cleanup(telegramServer.Close)

	noEnv := func(string) (string, bool) { return "", false }
	tel, err := telemetry.Setup(t.Context(), noEnv, "alert-board")
	if err != nil {
		t.Fatalf("set up the telemetry: %v", err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(context.Background()) })

	f := &fixture{
		telemetry: tel, lifecycle: httpserver.NewLifecycle(), log: &lockedBuffer{}, pool: pool,
		stub: stub, stubURL: provider.URL, telegram: telegram, clock: &clock{},
	}
	f.logger = slog.New(telemetry.NewLogHandler(slog.NewJSONHandler(f.log, &slog.HandlerOptions{Level: slog.LevelDebug})))
	cipher, err := seal.New(bytes.Repeat([]byte{1}, seal.KeySize))
	if err != nil {
		t.Fatal(err)
	}
	f.cipher = cipher
	f.github = newGitHubStub()
	githubServer := httptest.NewServer(f.github)
	t.Cleanup(githubServer.Close)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f.app = github.New(github.Options{
		Settings: github.Settings{Slug: "board", ClientID: "Iv1.example", ClientSecret: "app-secret", Key: key},
		WebURL:   githubServer.URL, APIURL: githubServer.URL, Now: f.clock.Now,
	})
	f.heartbeats = heartbeat.New(pool, f.clock.Now)
	f.notify = notify.New(notify.Options{Pool: pool, Cipher: cipher, AppURL: appURL, TelegramURL: telegramServer.URL, Now: f.clock.Now})
	f.bus = events.NewBus(pool, f.logger)
	f.handler = f.build(ada, grace)
	return f
}

// build makes a router that allows these addresses, on the database of the fixture.
func (f *fixture) build(allowed ...string) http.Handler {
	var mu sync.Mutex
	var n int
	counters, err := metrics.New(context.Background(), f.telemetry.MeterProvider)
	if err != nil {
		panic(err)
	}
	app := f.app
	if f.noApp {
		app = nil
	}
	signIn, err := auth.New(auth.Options{
		Mail: f.mail,
		Pool: f.pool, Logger: f.logger, Issuer: f.stubURL, ClientID: "client", ClientSecret: "client-secret", ProviderName: "Example",
		AllowedEmails: allowed, AppURL: appURL, TOTPKey: bytes.Repeat([]byte{2}, 32), SessionTTL: time.Hour * 24 * 7, Now: f.clock.Now,
	})
	if err != nil {
		panic(err)
	}
	f.auth = signIn
	return httpserver.New(httpserver.Options{
		Models:  f.models,
		Tickets: ticket.New(ticket.Options{Pool: f.pool, Cipher: f.cipher, GitHub: app, Windkraft: windkraft.New(f.windkraft), AppURL: appURL, Logger: f.logger, Now: f.clock.Now, FinishTimeout: f.finishTimeout}),
		Logger:  f.logger, MeterProvider: f.telemetry.MeterProvider, Lifecycle: f.lifecycle, Metrics: counters,
		NewID: func() string {
			mu.Lock()
			defer mu.Unlock()
			n++
			return "generated-" + strconv.Itoa(n)
		},
		Pool:       f.pool,
		Auth:       signIn,
		Heartbeats: f.heartbeats, Notify: f.notify, Events: f.bus, Now: f.clock.Now,
		PublicURL: apiURL, AppURL: appURL, AllowedHosts: []string{"api.example.com", "app.example.com"},
	})
}

// call is one request. Zero values are left out.
type call struct {
	method, path string
	body         any
	cookie       []*http.Cookie
	bearer       string
	origin       string
	host         string
	header       http.Header
}

func (f *fixture) send(t *testing.T, c call) *httptest.ResponseRecorder {
	t.Helper()
	var body io.Reader
	switch b := c.body.(type) {
	case nil:
	case io.Reader:
		body = b
	case string:
		body = strings.NewReader(b)
	case []byte:
		body = bytes.NewReader(b)
	default:
		raw, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		body = bytes.NewReader(raw)
	}
	req := httptest.NewRequestWithContext(t.Context(), c.method, apiURL+c.path, body)
	for key, values := range c.header {
		req.Header[http.CanonicalHeaderKey(key)] = values
	}
	for _, cookie := range c.cookie {
		req.AddCookie(cookie)
	}
	if c.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+c.bearer)
	}
	if c.origin != "" {
		req.Header.Set("Origin", c.origin)
	}
	if c.host != "" {
		req.Host = c.host
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

// do sends a request without a session.
func (f *fixture) do(t *testing.T, method, target string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	return f.send(t, call{method: method, path: target, header: header})
}

// atProvider follows the redirect of a started sign-in to the provider and returns the address
// that the provider sends the browser back to.
func atProvider(t *testing.T, target string) *url.URL {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	back, err := resp.Location()
	if err != nil {
		t.Fatalf("the provider answered %d without a redirect", resp.StatusCode)
	}
	return back
}

// jar is the cookies of one browser.
type jar map[string]*http.Cookie

func (j jar) take(rec *httptest.ResponseRecorder) {
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(j, c.Name)
		} else {
			j[c.Name] = c
		}
	}
}

func (j jar) list() []*http.Cookie { return slices.Collect(maps.Values(j)) }

const csrfCookie = "__Host-alert-board_csrf"

// post sends a request of the account pages.
func (f *fixture) post(t *testing.T, j jar, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return f.browse(t, j, http.MethodPost, path, body)
}

func (f *fixture) browse(t *testing.T, j jar, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	header := http.Header{}
	if c := j[csrfCookie]; c != nil {
		header.Set(auth.CSRFHeader, c.Value)
	}
	if body != nil {
		header.Set("Content-Type", "application/json")
	}
	rec := f.send(t, call{method: method, path: path, body: body, cookie: j.list(), origin: appURL, host: "app.example.com", header: header})
	j.take(rec)
	return rec
}

// started is a trip to the provider that the browser came back from, before the callback.
type started struct {
	callback string
	attempt  uuid.UUID
}

// start begins a trip to the provider.
func (f *fixture) start(t *testing.T, j jar, path string, body map[string]any) started {
	t.Helper()
	in := map[string]any{"provider": auth.ProviderID, "redirect": true}
	maps.Copy(in, body)
	got := decode[struct {
		URL     string    `json:"authorization_url"`
		Attempt uuid.UUID `json:"attempt_id"`
	}](t, f.post(t, j, path, in), http.StatusOK)
	return started{callback: atProvider(t, got.URL).RequestURI(), attempt: got.Attempt}
}

// finish follows the callback and fetches the outcome.
func (f *fixture) finish(t *testing.T, j jar, s started) *httptest.ResponseRecorder {
	t.Helper()
	rec := f.send(t, call{method: http.MethodGet, path: s.callback, cookie: j.list(), host: "app.example.com"})
	if loc := rec.Header().Get("Location"); rec.Code != http.StatusSeeOther || loc != appURL+auth.Landing {
		t.Fatalf("callback = %d to %q", rec.Code, loc)
	}
	j.take(rec)
	return f.post(t, j, "/v1/oidc/results", map[string]any{"attempt_id": s.attempt})
}

const loginStart = "/v1/sessions/oidc/start"

func claims(email string) map[string]any {
	return map[string]any{"sub": "sub-" + email, "email": email, "email_verified": true, "name": strings.Split(email, "@")[0]}
}

// person is a signed-in person of a test.
type person struct {
	f       *fixture
	jar     jar
	cookies []*http.Cookie
	org     uuid.UUID
}

func (f *fixture) signIn(t *testing.T, email string) *person {
	t.Helper()
	return f.signInWith(t, claims(email))
}

func (f *fixture) signInWith(t *testing.T, claims map[string]any) *person {
	t.Helper()
	f.stub.SetClaims(claims)
	j := jar{}
	if rec := f.finish(t, j, f.start(t, j, loginStart, nil)); rec.Code != http.StatusOK {
		t.Fatalf("sign-in = %d %s: %s", rec.Code, rec.Body, f.log.String())
	}
	p := &person{f: f, jar: j, cookies: j.list()}
	me := decode[gen.Me](t, p.send(t, http.MethodGet, "/v1/me", nil), http.StatusOK)
	p.org = me.Organizations[0].Id
	if f.sorting {
		selected, err := f.models.Selection(t.Context(), p.org)
		if err != nil || selected.ID == "" {
			t.Fatalf("missing selection: %v", err)
		}
		if err := f.models.Activate(t.Context(), p.org, selected.ID); err != nil {
			t.Fatal(err)
		}
	}
	return p
}

// send makes a request of the web app of a person.
func (p *person) send(t *testing.T, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	header := http.Header{auth.CSRFHeader: {p.csrf()}, "Content-Type": {"application/json"}}
	return p.f.send(t, call{method: method, path: path, body: body, cookie: p.cookies, origin: appURL, header: header})
}

func (p *person) csrf() string {
	for _, c := range p.cookies {
		if c.Name == csrfCookie {
			return c.Value
		}
	}
	return ""
}

// path is a path below the organization of the person.
func (p *person) path(parts ...string) string {
	return "/v1/organizations/" + p.org.String() + "/" + strings.Join(parts, "/")
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder, status int) T {
	t.Helper()
	var v T
	if rec.Code != status {
		t.Fatalf("status = %d, want %d: %s", rec.Code, status, rec.Body)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("body %q: %v", rec.Body, err)
	}
	return v
}

func want(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d: %s", rec.Code, status, rec.Body)
	}
}

// source creates a source and returns it with its token.
func (p *person) source(t *testing.T, kind string, notifies bool) gen.SourceSecret {
	t.Helper()
	return decode[gen.SourceSecret](t, p.send(t, http.MethodPost, p.path("sources"),
		map[string]any{"kind": kind, "name": kind, "notify": notifies}), http.StatusCreated)
}

func (p *person) heartbeat(t *testing.T, name string) gen.HeartbeatSecret {
	t.Helper()
	return decode[gen.HeartbeatSecret](t, p.send(t, http.MethodPost, p.path("heartbeats"),
		map[string]any{"name": name, "interval_seconds": 60, "grace_seconds": 30}), http.StatusCreated)
}

func (p *person) alerts(t *testing.T, query string) []gen.Alert {
	t.Helper()
	return decode[gen.AlertList](t, p.send(t, http.MethodGet, p.path("alerts")+query, nil), http.StatusOK).Items
}

func (p *person) alert(t *testing.T, id uuid.UUID) gen.AlertDetail {
	t.Helper()
	return decode[gen.AlertDetail](t, p.send(t, http.MethodGet, p.path("alerts", id.String()), nil), http.StatusOK)
}

func (p *person) channel(t *testing.T) gen.Channel {
	t.Helper()
	return decode[gen.Channel](t, p.send(t, http.MethodPost, p.path("channels"),
		map[string]any{"name": "Chat", "chat_id": "-100", "language": "en-US", "bot_token": botToken}), http.StatusCreated)
}

const botToken = "123456:AAAA-very-secret-bot-token"

// deliver posts a body to the intake of a source.
func (f *fixture) deliver(t *testing.T, s gen.SourceSecret, body any) *httptest.ResponseRecorder {
	t.Helper()
	path := strings.TrimPrefix(s.Source.IntakeUrl, apiURL)
	return f.send(t, call{method: http.MethodPost, path: path, bearer: s.Token, body: body})
}

// fire is one alert of Alertmanager.
func fire(fingerprint, status string, started, ended time.Time) map[string]any {
	a := map[string]any{
		"status": status, "fingerprint": fingerprint, "startsAt": started, "endsAt": ended,
		"labels": map[string]string{"alertname": "Test", "severity": "critical"},
	}
	return map[string]any{"version": "4", "alerts": []any{a}}
}

// sendDue sends what is queued.
func (f *fixture) sendDue(t *testing.T) notify.Outcome {
	t.Helper()
	out, err := f.notify.SendDue(t.Context(), f.logger)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (f *fixture) check(t *testing.T) {
	t.Helper()
	if _, err := f.heartbeats.Check(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := alert.ExpireStale(t.Context(), f.pool, f.clock.Now()); err != nil {
		t.Fatal(err)
	}
	if _, err := alert.EndSilences(t.Context(), f.pool, f.clock.Now()); err != nil {
		t.Fatal(err)
	}
}

// logLines returns the log lines the server wrote as maps.
func (f *fixture) logLines(t *testing.T) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for raw := range strings.SplitSeq(strings.TrimSpace(f.log.String()), "\n") {
		if raw == "" {
			continue
		}
		var line map[string]any
		if err := json.Unmarshal([]byte(raw), &line); err != nil {
			t.Fatalf("log line %q is not JSON: %v", raw, err)
		}
		lines = append(lines, line)
	}
	return lines
}

func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder) gen.Problem {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != httpserver.ProblemContentType {
		t.Fatalf("Content-Type = %q, want %q", got, httpserver.ProblemContentType)
	}
	var p gen.Problem
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("body %q is not a Problem: %v", rec.Body.String(), err)
	}
	return p
}
