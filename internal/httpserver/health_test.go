// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/httpserver"
)

func TestHealth(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		target       string
		shuttingDown bool
		wantStatus   int
		wantBody     string
	}{
		{"liveness", "/healthz", false, http.StatusOK, `{"status":"ok"}`},
		{"liveness while shutting down", "/healthz", true, http.StatusOK, `{"status":"ok"}`},
		{"readiness", "/readyz", false, http.StatusOK, `{"status":"ready"}`},
		{"readiness fails while shutting down", "/readyz", true, http.StatusServiceUnavailable, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, nil)
			if tt.shuttingDown {
				f.lifecycle.Begin()
			}
			rec := f.do(t, http.MethodGet, tt.target, nil)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && rec.Body.String() != tt.wantBody {
				t.Errorf("body = %s, want %s", rec.Body, tt.wantBody)
			}
			if tt.wantStatus != http.StatusOK {
				if p := decodeProblem(t, rec); p.Status != tt.wantStatus {
					t.Errorf("Problem.Status = %d, want %d", p.Status, tt.wantStatus)
				}
			}
		})
	}
}

func TestHealthcheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		status  int
		wantErr bool
	}{
		{"healthy", http.StatusOK, false},
		{"unhealthy", http.StatusServiceUnavailable, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/healthz" {
					t.Errorf("path = %s, want /healthz", r.URL.Path)
				}
				w.WriteHeader(tt.status)
			}))
			t.Cleanup(srv.Close)
			err := httpserver.Healthcheck(context.Background(), strings.TrimPrefix(srv.URL, "http://"))
			if (err != nil) != tt.wantErr {
				t.Errorf("Healthcheck() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}

	t.Run("a bad address", func(t *testing.T) {
		t.Parallel()
		if err := httpserver.Healthcheck(context.Background(), "no-port"); err == nil {
			t.Error("Healthcheck() = nil, want an error")
		}
	})
	t.Run("nothing listens", func(t *testing.T) {
		t.Parallel()
		if err := httpserver.Healthcheck(context.Background(), "127.0.0.1:1"); err == nil {
			t.Error("Healthcheck() = nil, want an error")
		}
	})
}

func TestHealthcheckWithin(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
	}))
	t.Cleanup(srv.Close)
	addr := strings.TrimPrefix(srv.URL, "http://")

	if err := httpserver.HealthcheckWithin(context.Background(), addr, 10*time.Second); err != nil {
		t.Errorf("HealthcheckWithin() error = %v, want nil after the third call", err)
	}
	if got := calls.Load(); got != 3 {
		t.Errorf("calls = %d, want 3", got)
	}

	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	t.Cleanup(down.Close)
	if err := httpserver.HealthcheckWithin(context.Background(), strings.TrimPrefix(down.URL, "http://"), 0); err == nil {
		t.Error("HealthcheckWithin() without a wait: error = nil, want one")
	}
}
