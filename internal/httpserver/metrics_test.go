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

	f := newFixture(t)
	f.do(t, http.MethodGet, "/v1/me", nil)
	f.do(t, http.MethodGet, "/v1/me", nil)
	f.do(t, http.MethodGet, "/some/unknown/path/1", nil)
	f.do(t, http.MethodGet, "/some/unknown/path/2", nil)
	f.do(t, http.MethodPut, "/v1/me", nil)
	f.do(t, "BREW", "/healthz", nil)
	f.do(t, http.MethodPost, "/v1/pings/abp_never-in-a-label", nil)

	body := scrape(t, f)
	for _, want := range []struct {
		labels []string
		count  string
	}{
		{[]string{`http_request_method="GET"`, `http_response_status_code="401"`, `http_route="/v1/me"`}, "2"},
		{[]string{`http_request_method="POST"`, `http_response_status_code="404"`, `http_route="/v1/pings/{token}"`}, "1"},
		{[]string{`http_request_method="GET"`, `http_response_status_code="404"`}, "2"},
		{[]string{`http_request_method="PUT"`, `http_response_status_code="405"`}, "1"},
		{[]string{`http_request_method="_OTHER"`, `http_response_status_code="405"`}, "1"},
	} {
		lines := series(body, "http_server_request_duration_seconds_count", want.labels...)
		if len(lines) != 1 || !strings.HasSuffix(lines[0], " "+want.count) {
			t.Errorf("series with %v = %q, want one with the count %s", want.labels, lines, want.count)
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
	for _, unwanted := range []string{"/some/unknown", "never-in-a-label", "example.com", "BREW"} {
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

	f := newFixture(t)
	// A router without the service of the Heartbeats panics in the ping.
	f.heartbeats = nil
	f.handler = f.build(ada)
	want(t, f.do(t, http.MethodGet, "/v1/pings/abp_x", nil), http.StatusInternalServerError)

	lines := series(scrape(t, f), "http_server_request_duration_seconds_count",
		`http_response_status_code="500"`, `http_route="/v1/pings/{token}"`)
	if len(lines) != 1 || !strings.HasSuffix(lines[0], " 1") {
		t.Errorf("series of the panic = %q, want one with the count 1", lines)
	}
}

func TestRequestLogHasTheTraceOfTheCaller(t *testing.T) {
	t.Parallel()

	const traceID = "4bf92f3577b34da6a3ce929d0e0e4736"
	f := newFixture(t)
	header := http.Header{}
	header.Set("Traceparent", "00-"+traceID+"-00f067aa0ba902b7-01")
	f.do(t, http.MethodGet, "/v1/me?name=Ada", header)

	lines := f.logLines(t)
	if len(lines) != 1 || lines[0]["trace_id"] != traceID || lines[0]["span_id"] == nil {
		t.Errorf("log = %s, want one line with trace_id %s and a span_id", f.log.String(), traceID)
	}
}

func TestMetricsServerServesOnlyMetrics(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	srv := httpserver.NewMetricsServer("127.0.0.1:0", f.telemetry.MetricsHandler)
	for _, target := range []string{"/healthz", "/v1/me"} {
		rec := httptest.NewRecorder()
		srv.Handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, target, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("GET %s on the metrics port = %d, want 404", target, rec.Code)
		}
	}
}

func TestMetricsOfSorting(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	want(t, f.deliver(t, src, named("harmless", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.judgeDue(t)
	f.queueSummary(t, f.nextDay())
	f.sendDue(t)
	body := scrape(t, f)
	for _, s := range []struct{ name, label, count string }{
		{"alertboard_judgments_total", `result="ok"`, "1"},
		{"alertboard_judgments_total", `result="failed"`, "0"},
		{"alertboard_judgments_total", `result="invalid"`, "0"},
		{"alertboard_judgments_total", `result="budget_exceeded"`, "0"},
		{"alertboard_ai_tokens_total", `direction="input"`, "100"},
		{"alertboard_ai_tokens_total", `direction="output"`, "0"},
	} {
		lines := series(body, s.name, s.label)
		if len(lines) != 1 || !strings.HasSuffix(lines[0], " "+s.count) {
			t.Errorf("%s{%s} = %q, want %s", s.name, s.label, lines, s.count)
		}
	}
}
