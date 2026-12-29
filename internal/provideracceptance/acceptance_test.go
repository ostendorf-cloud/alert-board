// SPDX-License-Identifier: Elastic-2.0

//go:build provider_acceptance

// Package provideracceptance starts this Alert Board and runs the acceptance tests of the OpenTofu
// provider against it. The tests know nothing of this repository, so that they can move with the
// provider. The task check:provider-acceptance runs it.
package provideracceptance

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
	"github.com/ostendorf-cloud/alert-board/internal/oidcstub"
)

const (
	root          = "../.."
	providerDir   = root + "/terraform-provider-alertboard"
	clientID      = "client"
	clientSecret  = "secret"
	email         = "ada@example.com"
	duplicateName = "Used twice"
)

func TestProvider(t *testing.T) {
	address := freeAddress(t)
	// The web app and the API have one address, as behind the proxy of an installation.
	api := "http://" + address
	issuer := startIssuer(t, api)
	startServer(t, address, map[string]string{"API_PUBLIC_URL": api, "API_APP_URL": api, "API_OIDC_ISSUER": issuer})
	p := signIn(t, api)
	p.createDuplicates(t)
	run(t, api, p.organization, p.token(t))
}

// freeAddress returns a loopback address that nothing listens on. The server needs the port in its
// public address, so it cannot choose one itself.
func freeAddress(t *testing.T) string {
	t.Helper()
	l, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = l.Close() }()
	return l.Addr().String()
}

func startIssuer(t *testing.T, api string) string {
	t.Helper()
	stub, err := oidcstub.New(oidcstub.Options{
		ClientID: clientID, ClientSecret: clientSecret, RedirectURLs: []string{api + auth.CallbackPath},
		Claims: map[string]any{"sub": "ada", "email": email, "email_verified": true, "name": "Ada"},
	})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(stub.Handler())
	t.Cleanup(server.Close)
	stub.SetIssuer(server.URL)
	return server.URL
}

// startServer builds the server, migrates a new database and serves until the test ends.
func startServer(t *testing.T, address string, extra map[string]string) {
	t.Helper()
	binary := filepath.Join(t.TempDir(), "alert-board")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "./cmd/alert-board") //nolint:gosec // A path of this test.
	build.Dir = root
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build the server: %v\n%s", err, out)
	}

	database := dbtest.NewForRoles(t)
	env := map[string]string{
		"API_LISTEN_ADDR": address, "API_METRICS_ADDR": "127.0.0.1:0", "API_SHUTDOWN_TIMEOUT": "5s",
		"API_DATABASE_URL":   database,
		"API_OIDC_CLIENT_ID": clientID, "API_OIDC_CLIENT_SECRET": clientSecret,
		"API_ALLOWED_EMAILS": email, "API_SECRETS_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"API_TOTP_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)),
	}
	maps.Copy(env, extra)

	role := "runtime_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	owner, err := db.Connect(t.Context(), database)
	if err != nil {
		t.Fatal(err)
	}
	defer owner.Close()
	if _, err := owner.Exec(t.Context(), "CREATE ROLE "+role+" LOGIN PASSWORD 'runtime_test'"); err != nil {
		t.Fatal(err)
	}
	env["API_DATABASE_RUNTIME_ROLE"] = role
	migrate := exec.CommandContext(t.Context(), binary, "migrate") //nolint:gosec // The binary of this test.
	migrate.Env = list(env)
	if out, err := migrate.CombinedOutput(); err != nil {
		t.Fatalf("migrate: %v\n%s", err, out)
	}

	u, err := url.Parse(database)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(role, "runtime_test")
	env["API_DATABASE_URL"] = u.String()
	delete(env, "API_DATABASE_RUNTIME_ROLE")
	serve := exec.CommandContext(context.WithoutCancel(t.Context()), binary, "serve") //nolint:gosec // The binary of this test.
	serve.Env = list(env)
	var log bytes.Buffer
	serve.Stdout, serve.Stderr = &log, &log
	if err := serve.Start(); err != nil {
		t.Fatal(err)
	}
	exited := make(chan struct{})
	go func() {
		_ = serve.Wait()
		close(exited)
	}()
	// This runs before the database is dropped.
	t.Cleanup(func() {
		_ = serve.Process.Kill()
		<-exited
		if t.Failed() {
			t.Logf("the log of the server without the requests:\n%s", withoutRequests(log.Bytes()))
		}
	})
	waitReady(t, "http://"+address+"/readyz", exited)
}

// withoutRequests leaves out the line that the server logs for each request.
func withoutRequests(log []byte) string {
	var out strings.Builder
	for line := range bytes.Lines(log) {
		if !bytes.Contains(line, []byte(`"msg":"request"`)) {
			out.Write(line)
		}
	}
	return out.String()
}

func waitReady(t *testing.T, address string, exited <-chan struct{}) {
	t.Helper()
	deadline := time.After(30 * time.Second)
	tick := time.NewTicker(50 * time.Millisecond)
	defer tick.Stop()
	for {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, address, nil)
		if err != nil {
			t.Fatal(err)
		}
		if resp, err := http.DefaultClient.Do(req); err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		select {
		case <-exited:
			t.Fatal("the server exited before it was ready")
		case <-deadline:
			t.Fatal("the server is not ready after 30 seconds")
		case <-tick.C:
		}
	}
}

func list(env map[string]string) []string {
	out := []string{}
	for key, value := range env {
		out = append(out, key+"="+value)
	}
	return out
}

// person is signed in like a browser.
type person struct {
	api          string
	client       *http.Client
	organization uuid.UUID
}

func signIn(t *testing.T, api string) *person {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	p := &person{api: api, client: &http.Client{
		Jar: jar, Timeout: 30 * time.Second,
		CheckRedirect: func(r *http.Request, _ []*http.Request) error {
			// The provider part ends at a page of the web app, which does not run here.
			if r.URL.String() == api+auth.Landing {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}}
	var started struct {
		URL     string    `json:"authorization_url"`
		Attempt uuid.UUID `json:"attempt_id"`
	}
	p.send(t, http.MethodPost, "/v1/sessions/oidc/start", map[string]any{"provider": auth.ProviderID, "redirect": true}, http.StatusOK, &started)
	p.visit(t, started.URL, api+auth.Landing)
	p.send(t, http.MethodPost, "/v1/oidc/results", map[string]any{"attempt_id": started.Attempt}, http.StatusOK, nil)
	var me gen.Me
	p.send(t, http.MethodGet, "/v1/me", nil, http.StatusOK, &me)
	if len(me.Organizations) == 0 {
		t.Fatal("the person has no organization")
	}
	p.organization = me.Organizations[0].Id
	return p
}

// visit opens the page of the provider, which sends the browser back to the API and then to landing.
func (p *person) visit(t *testing.T, page, landing string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, page, nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	if got := resp.Header.Get("Location"); resp.StatusCode != http.StatusSeeOther || got != landing {
		t.Fatalf("back from the provider = %d to %q, want %q", resp.StatusCode, got, landing)
	}
}

// csrf is the value of the cookie that every change repeats in a header.
func (p *person) csrf(t *testing.T) string {
	t.Helper()
	u, err := url.Parse(p.api)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range p.client.Jar.Cookies(u) {
		if c.Name == "alert-board_csrf" {
			return c.Value
		}
	}
	return ""
}

func (p *person) send(t *testing.T, method, path string, body any, status int, out any) {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), method, p.api+path, bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", p.api)
	req.Header.Set(auth.CSRFHeader, p.csrf(t))
	req.Header.Set("Content-Type", "application/json")
	resp, err := p.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	answer, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != status {
		t.Fatalf("%s %s = %d, want %d: %s %v", method, path, resp.StatusCode, status, answer, err)
	}
	if out != nil {
		if err := json.Unmarshal(answer, out); err != nil {
			t.Fatalf("%s %s: %v", method, path, err)
		}
	}
}

func (p *person) path(collection string) string {
	return "/v1/organizations/" + p.organization.String() + "/" + collection
}

func (p *person) token(t *testing.T) string {
	t.Helper()
	var made gen.TokenSecret
	p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "Provider", "scope": auth.ScopeManage}, http.StatusCreated, &made)
	return made.Value
}

// createDuplicates makes two entries of each kind with one name, which a token cannot do.
func (p *person) createDuplicates(t *testing.T) {
	t.Helper()
	for collection, body := range map[string]map[string]any{
		"sources":    {"name": duplicateName, "kind": "alertmanager"},
		"heartbeats": {"name": duplicateName, "interval_seconds": 60, "grace_seconds": 0},
		"channels":   {"name": duplicateName, "chat_id": "-100", "language": "en-US", "bot_token": "123456:example"},
	} {
		for range 2 {
			p.send(t, http.MethodPost, p.path(collection), body, http.StatusCreated, nil)
		}
	}
}

// run starts the acceptance tests in the module of the provider. It fails when one is skipped or
// when none passed, because both would look like a success.
func run(t *testing.T, api string, organization uuid.UUID, token string) {
	t.Helper()
	tofu, err := exec.LookPath("tofu")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-json", "./internal/provider")
	cmd.Dir = providerDir
	cmd.Env = append(os.Environ(),
		"TF_ACC=1", "TF_ACC_TERRAFORM_PATH="+tofu,
		"TF_ACC_PROVIDER_HOST=registry.opentofu.org", "TF_ACC_PROVIDER_NAMESPACE=ostendorf-cloud",
		"ALERTBOARD_ENDPOINT="+api, "ALERTBOARD_TOKEN="+token, "ALERTBOARD_ORGANIZATION_ID="+organization.String(),
		"ALERTBOARD_TEST_DUPLICATE_NAME="+duplicateName,
	)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	results, log := read(out)
	if err != nil {
		t.Errorf("the acceptance tests failed: %v\n%s%s", err, log, &stderr)
	}
	if len(results["skip"]) > 0 {
		t.Errorf("skipped tests: %s", strings.Join(results["skip"], ", "))
	}
	passed := slices.DeleteFunc(results["pass"], func(name string) bool { return !strings.HasPrefix(name, "TestAcc") })
	if len(passed) == 0 {
		t.Errorf("no acceptance test passed\n%s", log)
	}
	slices.Sort(passed)
	t.Logf("%d acceptance tests passed:\n%s", len(passed), strings.Join(passed, "\n"))
}

// read sorts the tests of `go test -json` by their result and returns the printed text.
func read(out []byte) (map[string][]string, string) {
	results := map[string][]string{}
	var log strings.Builder
	for line := range bytes.Lines(out) {
		var event struct{ Action, Test, Output string }
		if json.Unmarshal(line, &event) != nil {
			log.Write(line)
			continue
		}
		log.WriteString(event.Output)
		if event.Test != "" {
			results[event.Action] = append(results[event.Action], event.Test)
		}
	}
	return results, log.String()
}
