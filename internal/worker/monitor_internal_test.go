// SPDX-License-Identifier: Elastic-2.0

package worker

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"go.opentelemetry.io/otel/metric/noop"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/dbtest"
	"github.com/ostendorf-cloud/alert-board/internal/heartbeat"
	"github.com/ostendorf-cloud/alert-board/internal/metrics"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

func TestMain(m *testing.M) { os.Exit(dbtest.Run(m)) }

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

const address = "https://uptime.example.com/api/push/hunter2?status=up&msg=OK"

// TestMonitorStopsWithAJob runs an hour on a fake clock. From minute 20 on something stops.
func TestMonitorStopsWithAJob(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		hang, fail, noCheck, checkFails bool
		first, last                     time.Duration
	}{
		"all work":                  {first: time.Minute, last: time.Hour},
		"a job hangs":               {hang: true, first: time.Minute, last: 29 * time.Minute},
		"a job fails":               {fail: true, first: time.Minute, last: 29 * time.Minute},
		"no pod checks":             {noCheck: true, first: time.Minute, last: 29 * time.Minute},
		"the database is not there": {checkFails: true, first: time.Minute, last: 19 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithTimeout(t.Context(), time.Hour+time.Second)
				defer cancel()
				start := time.Now()
				broken := func() bool { return time.Since(start) >= 20*time.Minute-time.Second }
				var jobs rounds
				for _, job := range []string{"good", "bad"} {
					jobs.expect(job)
					go every(ctx, 15*time.Second, func() {
						if job == "bad" && broken() {
							if tc.hang {
								<-ctx.Done()
								return
							}
							if tc.fail {
								return
							}
						}
						jobs.set(job, time.Now())
					})
				}
				var calls []time.Duration
				m := NewMonitor(address)
				m.client.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
					if r.URL.String() != address || r.Method != http.MethodGet {
						t.Errorf("%s %s", r.Method, r.URL)
					}
					calls = append(calls, time.Since(start))
					return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"ok":true}`))}, nil
				})
				m.run(ctx, slog.New(slog.DiscardHandler), &jobs, func(context.Context) (time.Time, error) {
					switch {
					case broken() && tc.checkFails:
						return time.Time{}, errors.New("no database")
					case broken() && tc.noCheck:
						return start.Add(20*time.Minute - 15*time.Second), nil
					}
					return time.Now(), nil
				})
				if len(calls) == 0 || calls[0] != tc.first || calls[len(calls)-1] != tc.last || len(calls) != int((tc.last-tc.first)/time.Minute)+1 {
					t.Errorf("%d calls: %v", len(calls), calls)
				}
			})
		})
	}
}

func TestMonitorKeepsTheAddressSecret(t *testing.T) {
	t.Parallel()
	followed := false
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { followed = true }))
	defer target.Close()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("do") {
		case "redirect":
			http.Redirect(w, r, target.URL, http.StatusFound)
		case "slow":
			<-r.Context().Done()
		case "hangup":
			panic(http.ErrAbortHandler)
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = io.WriteString(w, "no monitor hunter2")
		}
	}))
	defer server.Close()
	for name, tc := range map[string]struct{ address, want string }{
		"refused":     {server.URL + "/hunter2", "answered 404"},
		"redirect":    {server.URL + "/hunter2?do=redirect", "answered 302"},
		"slow":        {server.URL + "/hunter2?do=slow", "in time"},
		"unreachable": {server.URL + "/hunter2?do=hangup", "could not be reached"},
		"not valid":   {"http://hunter2\x7f/", "could not be built"},
	} {
		var out bytes.Buffer
		m := NewMonitor(secret.String(tc.address))
		m.interval = 10 * time.Millisecond
		m.client.Timeout = 200 * time.Millisecond
		var jobs rounds
		ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
		m.run(ctx, slog.New(slog.NewJSONHandler(&out, nil)), &jobs, func(context.Context) (time.Time, error) { return time.Now(), nil })
		cancel()
		if !strings.Contains(out.String(), tc.want) || strings.Contains(out.String(), "hunter2") {
			t.Errorf("%s: log = %s", name, out.String())
		}
	}
	if followed {
		t.Error("a redirect was followed")
	}
}

// TestRunCallsTheMonitor runs the real jobs. Another process then holds the lock of the check and hangs.
func TestRunCallsTheMonitor(t *testing.T) {
	t.Parallel()
	pool, err := db.Connect(t.Context(), dbtest.NewMigrated(t))
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	counters, err := metrics.New(t.Context(), noop.NewMeterProvider())
	if err != nil {
		t.Fatal(err)
	}
	var calls atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { calls.Add(1) }))
	defer server.Close()
	m := NewMonitor(secret.String(server.URL))
	m.interval = 20 * time.Millisecond

	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }()
	if _, err := tx.Exec(t.Context(), "SELECT pg_advisory_xact_lock($1)", int64(0x616c657274)); err != nil {
		t.Fatal(err)
	}
	run := func(d time.Duration, done func() bool) {
		ctx, cancel := context.WithTimeout(t.Context(), d)
		defer cancel()
		go func() {
			for ctx.Err() == nil && !done() {
				time.Sleep(5 * time.Millisecond)
			}
			cancel()
		}()
		Run(ctx, slog.New(slog.DiscardHandler), pool, heartbeat.New(pool, nil), notify.New(notify.Options{Pool: pool}), counters, nil, 0, m)
	}
	run(2*time.Second, func() bool { return calls.Load() > 0 })
	if calls.Load() != 0 {
		t.Fatal("called while no process checks the Heartbeats")
	}
	if err := tx.Rollback(t.Context()); err != nil {
		t.Fatal(err)
	}
	run(15*time.Second, func() bool { return calls.Load() > 1 })
	if calls.Load() < 2 {
		t.Errorf("calls = %d", calls.Load())
	}
}
