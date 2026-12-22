// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/alert-board/internal/httpserver"
)

func scrape(t *testing.T, f *fixture) string {
	t.Helper()
	srv := httpserver.NewMetricsServer("127.0.0.1:0", f.telemetry.MetricsHandler)
	rec := httptest.NewRecorder()
	srv.Handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("Content-Type = %q, want the Prometheus text format", got)
	}
	return rec.Body.String()
}

func TestMetrics(t *testing.T) {
	t.Parallel()

	f := newFixture(t, nil)
	f.do(t, http.MethodGet, "/api/v1/hello?name=Ada", nil)
	f.do(t, http.MethodGet, "/api/v1/hello?name=Grace", nil)
	f.do(t, http.MethodGet, "/api/v1/hello?name=", nil)
	f.do(t, http.MethodGet, "/some/unknown/path/1", nil)
	f.do(t, http.MethodGet, "/some/unknown/path/2", nil)
	f.do(t, http.MethodPost, "/api/v1/hello", nil)
	f.do(t, "BREW", "/healthz", nil)

	body := scrape(t, f)
	for _, want := range []struct {
		labels []string
		count  string
	}{
		{[]string{`http_request_method="GET"`, `http_response_status_code="200"`, `http_route="/api/v1/hello"`}, "2"},
		{[]string{`http_request_method="GET"`, `http_response_status_code="400"`, `http_route="/api/v1/hello"`}, "1"},
		{[]string{`http_request_method="GET"`, `http_response_status_code="404"`}, "2"},
		{[]string{`http_request_method="POST"`, `http_response_status_code="405"`}, "1"},
		{[]string{`http_request_method="_OTHER"`, `http_response_status_code="405"`}, "1"},
	} {
		lines := series(body, "http_server_request_duration_seconds_count", want.labels...)
		if len(lines) != 1 || !strings.HasSuffix(lines[0], " "+want.count) {
			t.Errorf("series with %v = %q, want one with the count %s", want.labels, lines, want.count)
		}
	}
	for _, status := range []string{"404", "405"} {
		for _, line := range series(body, "http_server_request_duration_seconds_count", `http_response_status_code="`+status+`"`) {
			if strings.Contains(line, "http_route=") {
				t.Errorf("an unmatched request has a route: %s", line)
			}
		}
	}
	for _, want := range []string{
		`# TYPE http_server_request_duration_seconds histogram`,
		`go_goroutine_count`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("the metrics lack %q", want)
		}
	}
	// A label holds the route template, never the raw path or the Host header.
	for _, unwanted := range []string{"/some/unknown", "Ada", "example.com", "BREW"} {
		if strings.Contains(body, unwanted) {
			t.Errorf("a label holds %q", unwanted)
		}
	}
}

// series returns the lines of a metric that have every label.
func series(body, name string, labels ...string) []string {
	var found []string
next:
	for line := range strings.Lines(body) {
		if !strings.HasPrefix(line, name+"{") {
			continue
		}
		for _, label := range labels {
			if !strings.Contains(line, label) {
				continue next
			}
		}
		found = append(found, strings.TrimSpace(line))
	}
	return found
}

func TestMetricsCountAPanicAs500(t *testing.T) {
	t.Parallel()

	f := newFixture(t, panicAPI{})
	f.do(t, http.MethodGet, "/api/v1/hello", nil)

	lines := series(scrape(t, f), "http_server_request_duration_seconds_count",
		`http_response_status_code="500"`, `http_route="/api/v1/hello"`)
	if len(lines) != 1 || !strings.HasSuffix(lines[0], " 1") {
		t.Errorf("series of the panic = %q, want one with the count 1", lines)
	}
}

func TestRequestLogHasTheTraceOfTheCaller(t *testing.T) {
	t.Parallel()

	const traceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	f := newFixture(t, nil)
	header := http.Header{}
	header.Set("Traceparent", "00-"+traceID+"-00f067aa0ba902b7-01")
	f.do(t, http.MethodGet, "/api/v1/hello?name=Ada", header)

	lines := f.logLines(t)
	if len(lines) != 1 || lines[0]["trace_id"] != traceID || lines[0]["span_id"] == nil {
		t.Errorf("log = %s, want one line with trace_id %s and a span_id", f.log.String(), traceID)
	}
}

func TestMetricsServerServesOnlyMetrics(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	srv := httpserver.NewMetricsServer("127.0.0.1:0", f.telemetry.MetricsHandler)
	for _, target := range []string{"/healthz", "/api/v1/hello"} {
		rec := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s on the metrics port = %d, want 404", target, rec.Code)
		}
	}
}
