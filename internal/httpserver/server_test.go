// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	// The probes are called by address, so the Host header is not checked.
	want(t, f.send(t, call{method: http.MethodGet, path: "/healthz", host: "10.0.0.1:8080"}), http.StatusOK)
	want(t, f.send(t, call{method: http.MethodGet, path: "/readyz", host: "10.0.0.1:8080"}), http.StatusOK)
	f.pool.Close()
	want(t, f.do(t, http.MethodGet, "/readyz", nil), http.StatusServiceUnavailable)
	want(t, f.do(t, http.MethodGet, "/healthz", nil), http.StatusOK)
	// A failure of the database is a fixed text for the caller.
	rec := f.do(t, http.MethodPost, "/v1/pings/abp_x", nil)
	want(t, rec, http.StatusInternalServerError)
	if p := decodeProblem(t, rec); p.Title != "Internal error" || p.Detail != nil {
		t.Errorf("Problem = %+v, want the generic internal error", p)
	}
	f.lifecycle.Begin()
	want(t, f.do(t, http.MethodGet, "/readyz", nil), http.StatusServiceUnavailable)
}

func TestHostAndHeaders(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	want(t, f.send(t, call{method: http.MethodGet, path: "/v1/me", host: "evil.example.net"}), http.StatusMisdirectedRequest)
	rec := f.do(t, http.MethodGet, "/v1/me", nil)
	want(t, rec, http.StatusUnauthorized)
	for name, value := range map[string]string{
		"Content-Security-Policy": "default-src 'none'; frame-ancestors 'none'",
		"X-Content-Type-Options":  "nosniff",
		"Referrer-Policy":         "same-origin",
		"Cache-Control":           "no-store",
	} {
		if got := rec.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	preflight := f.send(t, call{method: http.MethodOptions, path: "/v1/me", origin: appURL, header: http.Header{"Access-Control-Request-Method": {"GET"}}})
	if preflight.Code == http.StatusNoContent && preflight.Header().Get("Access-Control-Allow-Origin") != appURL {
		t.Errorf("preflight without the origin: %v", preflight.Header())
	}
	foreign := f.send(t, call{method: http.MethodGet, path: "/v1/me", origin: "https://evil.example.net"})
	if got := foreign.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("a foreign origin got CORS: %q", got)
	}
}

func TestRequestIDAndLog(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	tests := []struct{ header, want string }{
		{"", "generated-1"},
		{"caller-42", "caller-42"},
		{"bad\nid", "generated-2"},
		{strings.Repeat("a", 65), "generated-3"},
	}
	for _, tt := range tests {
		header := http.Header{}
		if tt.header != "" {
			header.Set("X-Request-ID", tt.header)
		}
		rec := f.do(t, http.MethodGet, "/v1/me?secret=Ada", header)
		if got := rec.Header().Get("X-Request-ID"); got != tt.want {
			t.Errorf("X-Request-ID = %q, want %q", got, tt.want)
		}
	}
	line := f.logLines(t)[0]
	for key, value := range map[string]any{"msg": "request", "level": "WARN", "method": "GET", "route": "GET /v1/me", "status": float64(401)} {
		if line[key] != value {
			t.Errorf("log field %s = %v, want %v", key, line[key], value)
		}
	}
	if _, ok := line["path"]; ok || strings.Contains(f.log.String(), "Ada") {
		t.Errorf("the log holds the path or the query: %s", f.log.String())
	}
}
