// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

func TestHello(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		query      string
		wantStatus int
		wantBody   string
		wantTitle  string
	}{
		{name: "no name greets the world", query: "", wantStatus: http.StatusOK, wantBody: `{"message":"Hello, world!"}`},
		{name: "a name", query: "?name=Ada", wantStatus: http.StatusOK, wantBody: `{"message":"Hello, Ada!"}`},
		{name: "a name with a space and an umlaut", query: "?name=" + url.QueryEscape("Zoë Ann"), wantStatus: http.StatusOK, wantBody: `{"message":"Hello, Zoë Ann!"}`},
		{name: "the longest name", query: "?name=" + strings.Repeat("a", 64), wantStatus: http.StatusOK, wantBody: `{"message":"Hello, ` + strings.Repeat("a", 64) + `!"}`},
		{name: "an empty name", query: "?name=", wantStatus: http.StatusBadRequest, wantTitle: "The name is not valid"},
		{name: "a name that is too long", query: "?name=" + strings.Repeat("a", 65), wantStatus: http.StatusBadRequest, wantTitle: "The name is not valid"},
		{name: "a name given twice", query: "?name=a&name=b", wantStatus: http.StatusBadRequest, wantTitle: "The request is not valid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, nil)
			rec := f.do(t, http.MethodGet, "/api/v1/hello"+tt.query, nil)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d, body %s", rec.Code, tt.wantStatus, rec.Body)
			}
			if tt.wantStatus == http.StatusOK {
				if got := rec.Header().Get("Content-Type"); got != "application/json" {
					t.Errorf("Content-Type = %q, want application/json", got)
				}
				if got := strings.TrimSpace(rec.Body.String()); got != tt.wantBody {
					t.Errorf("body = %s, want %s", got, tt.wantBody)
				}
				return
			}
			p := decodeProblem(t, rec)
			if diff := cmp.Diff(tt.wantStatus, p.Status); diff != "" {
				t.Errorf("Problem.Status mismatch (-want +got):\n%s", diff)
			}
			if p.Title != tt.wantTitle {
				t.Errorf("Problem.Title = %q, want %q", p.Title, tt.wantTitle)
			}
		})
	}
}

func TestUnknownRoutesAreProblems(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		method     string
		target     string
		wantStatus int
		wantAllow  string
	}{
		{"unknown path", http.MethodGet, "/nothing", http.StatusNotFound, ""},
		{"wrong method on a known path", http.MethodPost, "/api/v1/hello", http.StatusMethodNotAllowed, "GET"},
		{"wrong method on a probe", http.MethodPost, "/healthz", http.StatusMethodNotAllowed, "GET"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, nil)
			rec := f.do(t, tt.method, tt.target, nil)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if p := decodeProblem(t, rec); p.Status != tt.wantStatus {
				t.Errorf("Problem.Status = %d, want %d", p.Status, tt.wantStatus)
			}
			if got := rec.Header().Get("Allow"); !strings.Contains(got, tt.wantAllow) {
				t.Errorf("Allow = %q, want it to hold %q", got, tt.wantAllow)
			}
		})
	}
}

// panicAPI is an API whose only operation panics.
type panicAPI struct{}

func (panicAPI) GetHello(context.Context, gen.GetHelloRequestObject) (gen.GetHelloResponseObject, error) {
	panic("boom")
}

// failingAPI is an API whose only operation fails with a text that must not leave the server.
type failingAPI struct{}

func (failingAPI) GetHello(context.Context, gen.GetHelloRequestObject) (gen.GetHelloResponseObject, error) {
	return nil, context.DeadlineExceeded
}

func TestFailuresAreGenericProblems(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		api  gen.StrictServerInterface
	}{
		{"a panic", panicAPI{}},
		{"an error of the operation", failingAPI{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, tt.api)
			rec := f.do(t, http.MethodGet, "/api/v1/hello", nil)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500", rec.Code)
			}
			p := decodeProblem(t, rec)
			if p.Title != "Internal error" || p.Detail != nil {
				t.Errorf("Problem = %+v, want the generic internal error", p)
			}
			if strings.Contains(rec.Body.String(), "boom") || strings.Contains(rec.Body.String(), "deadline") {
				t.Errorf("the body leaks the cause: %s", rec.Body)
			}
			// The next request still works.
			if rec := f.do(t, http.MethodGet, "/healthz", nil); rec.Code != http.StatusOK {
				t.Errorf("healthz after the failure = %d, want 200", rec.Code)
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   string
	}{
		{"a new ID", "", "generated-1"},
		{"the ID of the caller", "caller-42", "caller-42"},
		{"an ID with a line break is replaced", "bad\nid", "generated-1"},
		{"an ID that is too long is replaced", strings.Repeat("a", 65), "generated-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, nil)
			header := http.Header{}
			if tt.header != "" {
				header.Set("X-Request-ID", tt.header)
			}
			rec := f.do(t, http.MethodGet, "/api/v1/hello?name=Ada", header)
			if got := rec.Header().Get("X-Request-ID"); got != tt.want {
				t.Errorf("X-Request-ID = %q, want %q", got, tt.want)
			}
			lines := f.logLines(t)
			if len(lines) != 1 {
				t.Fatalf("got %d log lines, want 1: %s", len(lines), f.log.String())
			}
			want := map[string]any{
				"msg": "request", "level": "INFO", "request_id": tt.want, "method": "GET",
				"route": "GET /api/v1/hello", "path": "/api/v1/hello", "status": float64(200),
			}
			for key, value := range want {
				if lines[0][key] != value {
					t.Errorf("log field %s = %v, want %v", key, lines[0][key], value)
				}
			}
			if strings.Contains(f.log.String(), "Ada") {
				t.Errorf("the log holds the query: %s", f.log.String())
			}
		})
	}
}

func TestRequestLogLevels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		want   string
	}{
		{"a probe is debug", "/healthz", "DEBUG"},
		{"a success is info", "/api/v1/hello", "INFO"},
		{"a client error is warn", "/api/v1/hello?name=", "WARN"},
		{"an unknown path is warn", "/nothing", "WARN"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, nil)
			f.do(t, http.MethodGet, tt.target, nil)
			lines := f.logLines(t)
			if got := lines[len(lines)-1]["level"]; got != tt.want {
				t.Errorf("level = %v, want %s", got, tt.want)
			}
		})
	}
}
