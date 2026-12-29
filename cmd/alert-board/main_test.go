// SPDX-License-Identifier: Elastic-2.0

package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
)

func noEnv(string) (string, bool) { return "", false }

func TestUsage(t *testing.T) {
	t.Parallel()
	// No environment is set: a wrong call must not complain about it.
	for _, args := range [][]string{nil, {"nonsense"}, {"serve", "extra"}, {"serve", activateFlag}, {"migrate", "--other"}, {"migrate", activateFlag, "x"}} {
		var stderr bytes.Buffer
		if got := run(args, noEnv, &bytes.Buffer{}, &stderr); got != 2 {
			t.Errorf("run(%v) = %d, want 2", args, got)
		}
		if !strings.Contains(stderr.String(), "usage:") {
			t.Errorf("run(%v) printed %q, want the usage", args, stderr.String())
		}
	}
}

func TestVersionNeedsNoConfiguration(t *testing.T) {
	t.Parallel()
	for _, arg := range []string{"version", "--version"} {
		var stdout bytes.Buffer
		if got := run([]string{arg}, noEnv, &stdout, &bytes.Buffer{}); got != 0 {
			t.Errorf("run(%s) = %d, want 0", arg, got)
		}
		if want := program + " dev (unknown)\n"; stdout.String() != want {
			t.Errorf("run(%s) printed %q, want %q", arg, stdout.String(), want)
		}
	}
}

func TestBadConfigurationExitsWithOne(t *testing.T) {
	t.Parallel()
	env := func(key string) (string, bool) { return "loud", key == "API_LOG_LEVEL" }
	var stdout bytes.Buffer
	if got := run([]string{"serve"}, env, &stdout, &bytes.Buffer{}); got != 1 {
		t.Errorf("run(serve) = %d, want 1", got)
	}
	if !strings.Contains(stdout.String(), "API_LOG_LEVEL") {
		t.Errorf("the log %q does not name the setting", stdout.String())
	}
}

func TestHealthcheck(t *testing.T) {
	t.Parallel()
	ok := func(addr string) func(string) (string, bool) {
		return func(key string) (string, bool) { return addr, key == "API_LISTEN_ADDR" }
	}
	if got := run([]string{"healthcheck"}, ok("127.0.0.1:1"), &bytes.Buffer{}, &bytes.Buffer{}); got != 1 {
		t.Errorf("run(healthcheck) with nothing listening = %d, want 1", got)
	}
}

// client opens a new connection for every request. A kept connection that is still new for the
// server would hold the shutdown back, which says nothing about the code under test.
var client = &http.Client{
	Transport:     &http.Transport{DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func fetch(ctx context.Context, url string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	_ = resp.Body.Close()
	return resp.StatusCode, nil
}

const serveChild = "ALERT_BOARD_TEST_SERVE_CHILD"

func TestMain(m *testing.M) {
	if os.Getenv(serveChild) == "1" {
		os.Exit(run([]string{"serve"}, os.LookupEnv, os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}

func TestServeAnswersAndStopsOnSIGTERM(t *testing.T) {
	t.Parallel()
	if _, err := serveAndStop(t, nil); err != nil {
		t.Fatal(err)
	}
}

// A rejected final export must leave the exit code at zero.
func TestServeStopsWhenNothingTakesTheMetrics(t *testing.T) {
	t.Parallel()
	endpoint := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	t.Cleanup(endpoint.Close)
	log, err := serveAndStop(t, map[string]string{"OTEL_EXPORTER_OTLP_ENDPOINT": endpoint.URL})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(log, "telemetry flush failed") {
		t.Errorf("the log %q does not name the failed flush", log)
	}
}

func TestServeReportsOccupiedAddress(t *testing.T) {
	t.Parallel()
	var requests atomic.Int64
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(other.Close)
	addr := other.Listener.Addr().String()
	_, err := serveAndStop(t, map[string]string{"API_LISTEN_ADDR": addr})
	if err == nil {
		t.Fatal("serve succeeded on an occupied address")
	}
	for _, want := range []string{"startup: server exited", "exit status 1", "listen on " + addr, "address already in use"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q lacks %q", err, want)
		}
	}
	if got := requests.Load(); got != 0 {
		t.Errorf("unrelated server received %d probes, want 0", got)
	}
}

// The users of the version before wait for the word of the operator, and the server with them.
func TestServeWaitsForTheActivation(t *testing.T) {
	t.Parallel()
	const old = "WITH gone AS (DELETE FROM account_activations) INSERT INTO users (id, issuer, subject, email, name) VALUES ($1, 'https://id.example.com', 's', 'ada@example.com', 'Ada')"
	for _, activate := range []bool{false, true} {
		log, err := serveAndStop(t, nil, func(owner *pgxpool.Pool, migrate func(args ...string) int) {
			if _, err := owner.Exec(t.Context(), old, uuid.New()); err != nil {
				t.Fatal(err)
			}
			args := []string{"migrate"}
			if activate {
				args = append(args, activateFlag)
			}
			if code := migrate(args...); code != 0 {
				t.Fatalf("run(%v) = %d", args, code)
			}
		})
		if activate && err != nil {
			t.Errorf("after the activation: %v", err)
		}
		if !activate && (err == nil || !strings.Contains(log, activateFlag)) {
			t.Errorf("before the activation: error = %v, log %q", err, log)
		}
	}
}

func serveAndStop(t *testing.T, extra map[string]string, prepare ...func(owner *pgxpool.Pool, migrate func(args ...string) int)) (string, error) {
	t.Helper()
	// Config requires different strings. Both ports ask the kernel for a free port.
	database := dbtest.NewForRoles(t)
	env := map[string]string{
		"API_LISTEN_ADDR": "127.0.0.1:0", "API_METRICS_ADDR": "127.0.0.1:00", "API_SHUTDOWN_TIMEOUT": "5s",
		"API_DATABASE_URL": database, "API_PUBLIC_URL": "http://127.0.0.1:8080", "API_APP_URL": "http://127.0.0.1:3000",
		"API_OIDC_ISSUER": "http://127.0.0.1:1", "API_OIDC_CLIENT_ID": "client", "API_OIDC_CLIENT_SECRET": "secret",
		"API_ALLOWED_EMAILS": "ada@example.com", "API_SECRETS_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"API_TOTP_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)),
	}
	maps.Copy(env, extra)
	getenv := func(key string) (string, bool) { v, ok := env[key]; return v, ok }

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
	// The server does not migrate by itself.
	if code := run([]string{"migrate"}, getenv, io.Discard, io.Discard); code != 0 {
		t.Fatalf("run(migrate) = %d", code)
	}
	for _, f := range prepare {
		f(owner, func(args ...string) int { return run(args, getenv, io.Discard, io.Discard) })
	}

	u, err := url.Parse(database)
	if err != nil {
		t.Fatal(err)
	}
	u.User = url.UserPassword(role, "runtime_test")
	env["API_DATABASE_URL"] = u.String()
	delete(env, "API_DATABASE_RUNTIME_ROLE")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), exe) //nolint:gosec // os.Executable supplies the running test binary.
	cmd.Env = []string{serveChild + "=1"}
	for key, value := range env {
		cmd.Env = append(cmd.Env, key+"="+value)
	}
	stdout := &serverLog{listeners: make(chan string, 2)}
	var stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = stdout, &stderr
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("start serve: %w", err)
	}

	// Wait drains both streams before publishing the exit and canceling any probe.
	running, exited := context.WithCancel(t.Context())
	var waitErr error
	done := make(chan struct{})
	go func() {
		waitErr = cmd.Wait()
		close(done)
		exited()
	}()
	stop := func() {
		select {
		case <-done:
		default:
			_ = cmd.Process.Kill()
			<-done
		}
	}
	t.Cleanup(stop)

	err = probeAndSignal(running, cmd.Process, stdout.listeners)
	if err == nil {
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			err = fmt.Errorf("shutdown: still running 10s after SIGTERM")
		}
	}
	stop()
	log := stdout.buf.String() + stderr.String()
	if err != nil {
		return log, fmt.Errorf("%w (%s)\n%s", err, cmd.ProcessState, log)
	}
	if waitErr != nil {
		return log, fmt.Errorf("shutdown: %w\n%s", waitErr, log)
	}
	if !stdout.shuttingDown {
		return log, fmt.Errorf("shutdown: missing shutting down record (%s)\n%s", cmd.ProcessState, log)
	}
	return log, nil
}

// Only the stdout copier writes this log. The parent reads it after Wait.
type serverLog struct {
	buf          bytes.Buffer
	offset       int
	listeners    chan string
	shuttingDown bool
}

func (l *serverLog) Write(p []byte) (int, error) {
	n, err := l.buf.Write(p)
	for {
		line, _, ok := bytes.Cut(l.buf.Bytes()[l.offset:], []byte("\n"))
		if !ok {
			return n, err
		}
		l.offset += len(line) + 1
		var record struct{ Msg, Addr string }
		if json.Unmarshal(line, &record) != nil {
			continue
		}
		switch record.Msg {
		case "listening":
			select {
			case l.listeners <- record.Addr:
			default: // Keep draining even if the test stopped reading.
			}
		case "shutting down":
			l.shuttingDown = true
		}
	}
}

func probeAndSignal(ctx context.Context, child *os.Process, listeners <-chan string) error {
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	// httpserver.Run logs the API first and metrics second.
	var addresses [2]string
	for i := range addresses {
		select {
		case <-startup.Done():
			if ctx.Err() != nil {
				return fmt.Errorf("startup: server exited before listener %d", i+1)
			}
			return fmt.Errorf("startup: waiting for listener %d: %w", i+1, startup.Err())
		case addr := <-listeners:
			ap, err := netip.ParseAddrPort(addr)
			if err != nil || !ap.Addr().IsLoopback() || ap.Port() == 0 || ap.String() == addresses[0] {
				return fmt.Errorf("startup: invalid or duplicate listener %q", addr)
			}
			addresses[i] = ap.String()
		}
	}
	api, metrics := "http://"+addresses[0], "http://"+addresses[1]
	for _, url := range []string{api + "/healthz", api + "/readyz", metrics + "/metrics"} {
		probe, cancelProbe := context.WithTimeout(ctx, 5*time.Second)
		status, err := fetch(probe, url)
		cancelProbe()
		if err != nil {
			return fmt.Errorf("probe %s: %w", url, err)
		}
		if status != http.StatusOK {
			return fmt.Errorf("probe %s: got %d, want 200", url, status)
		}
	}
	if err := child.Signal(syscall.SIGTERM); err != nil {
		return fmt.Errorf("send SIGTERM: %w", err)
	}
	return nil
}
