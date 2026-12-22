// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/hello"
	"github.com/ostendorf-cloud/alert-board/internal/httpserver"
	"github.com/ostendorf-cloud/alert-board/internal/telemetry"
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

// fixture is a router with a log that the test can read.
type fixture struct {
	handler   http.Handler
	telemetry telemetry.Telemetry
	lifecycle *httpserver.Lifecycle
	log       *lockedBuffer
}

func newFixture(t *testing.T, api gen.StrictServerInterface) *fixture {
	t.Helper()
	noEnv := func(string) (string, bool) { return "", false }
	tel, err := telemetry.Setup(t.Context(), noEnv, "alert-board")
	if err != nil {
		t.Fatalf("set up the telemetry: %v", err)
	}
	t.Cleanup(func() { _ = tel.Shutdown(context.Background()) })
	f := &fixture{
		telemetry: tel,
		lifecycle: httpserver.NewLifecycle(),
		log:       &lockedBuffer{},
	}
	if api == nil {
		api = hello.Handlers{}
	}
	var n int
	f.handler = httpserver.New(httpserver.Options{
		Logger:        slog.New(telemetry.NewLogHandler(slog.NewJSONHandler(f.log, &slog.HandlerOptions{Level: slog.LevelDebug}))),
		MeterProvider: tel.MeterProvider,
		Lifecycle:     f.lifecycle,
		API:           api,
		NewID: func() string {
			n++
			return "generated-" + strconv.Itoa(n)
		},
	})
	return f
}

// do sends one request through the real router.
func (f *fixture) do(t *testing.T, method, target string, header http.Header) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(context.Background(), method, target, nil)
	for key, values := range header {
		req.Header[key] = values
	}
	rec := httptest.NewRecorder()
	f.handler.ServeHTTP(rec, req)
	return rec
}

// logLines returns the log lines the server wrote as maps.
func (f *fixture) logLines(t *testing.T) []map[string]any {
	t.Helper()
	var lines []map[string]any
	for _, raw := range strings.Split(strings.TrimSpace(f.log.String()), "\n") {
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
