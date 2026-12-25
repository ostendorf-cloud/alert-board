// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/metrics"
	"github.com/ostendorf-cloud/alert-board/internal/summary"
	"github.com/ostendorf-cloud/alert-board/internal/worker"
)

// timeOfDay is the time of the day in UTC at a moment.
func timeOfDay(at time.Time) time.Duration {
	at = at.UTC()
	return at.Sub(at.Truncate(24 * time.Hour))
}

// workWithoutSorting runs the background jobs of a server without a model until done says so. They
// have stored their results when it returns.
func (f *fixture) workWithoutSorting(t *testing.T, summaryTime time.Duration, what string, done func() bool) {
	t.Helper()
	counters, err := metrics.New(t.Context(), f.telemetry.MeterProvider)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		worker.Run(ctx, f.logger, f.pool, f.heartbeats, f.notify, counters, nil, summaryTime, nil)
	}()
	defer func() {
		cancel()
		<-stopped
	}()
	deadline := time.After(15 * time.Second)
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for !done() {
		select {
		case <-deadline:
			// The caller says what is missing.
			t.Log("timed out: " + what)
			return
		case <-tick.C:
		}
	}
}

func TestSortingOffReleasesWhatTheModelHeld(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	quiet := p.source(t, "alertmanager", true)
	for _, title := range []string{"harmless open", "harmless silenced"} {
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
	}
	want(t, f.deliver(t, quiet, named("harmless off", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.judgeDue(t)
	silenced := p.alertNamed(t, "harmless silenced")
	p.silence(t, silenced.Id, f.clock.Now().Add(time.Hour))
	p.switchMessages(t, quiet, false)

	// The last summary was due before the channel was created, so none goes out here.
	f.workWithoutSorting(t, timeOfDay(time.Now().Add(time.Hour)), "a message is sent", func() bool {
		return f.count(t, "SELECT count(*) FROM notifications WHERE state = 'sent'") > 0
	})
	f.wantSent(t, "opened harmless open")

	p.endSilence(t, silenced.Id)
	f.round(t)
	f.wantSent(t, "opened harmless open", "opened harmless silenced")
}

func TestSortingOffStillSendsTheOutstandingSummary(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	start := f.clock.Now()
	want(t, f.deliver(t, src, named("harmless", "firing", "", start)), http.StatusNoContent)
	f.judgeDue(t)
	want(t, f.deliver(t, src, named("harmless", "resolved", "", start)), http.StatusNoContent)

	at := timeOfDay(time.Now())
	f.workWithoutSorting(t, at, "a summary is sent", func() bool {
		return f.count(t, "SELECT count(*) FROM summary_messages WHERE state = 'sent'") > 0
	})
	sent := f.telegram.sent()
	if len(sent) != 1 || !strings.Contains(sent[0], "harmless") {
		t.Fatalf("summaries = %q", sent)
	}
	// Nothing is outstanding anymore.
	if err := summary.Queue(t.Context(), f.pool, time.Now().Add(24*time.Hour), at, false); err != nil {
		t.Fatal(err)
	}
	if got := f.summaryStates(t); got != "sent" {
		t.Errorf("states = %s", got)
	}
}

// While sorting is off, a held alert that a summary would not list queues none.
func TestSortingOffQueuesNoSummaryForAnAlertItWouldLeaveOut(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		leaveOut, takeBack func(*testing.T, *fixture, *person, gen.SourceSecret)
		want               string
	}{
		"source with messages off": {
			leaveOut: func(t *testing.T, _ *fixture, p *person, src gen.SourceSecret) { p.switchMessages(t, src, false) },
			takeBack: func(t *testing.T, _ *fixture, p *person, src gen.SourceSecret) { p.switchMessages(t, src, true) },
			want:     "pending",
		},
		"silenced alert": {
			leaveOut: func(t *testing.T, f *fixture, p *person, _ gen.SourceSecret) {
				p.silence(t, p.alertNamed(t, "harmless").Id, f.clock.Now().Add(time.Hour))
			},
			takeBack: func(t *testing.T, _ *fixture, p *person, _ gen.SourceSecret) {
				p.endSilence(t, p.alertNamed(t, "harmless").Id)
			},
			want: "pending",
		},
		"alert that another channel got": {
			leaveOut: func(t *testing.T, f *fixture, _ *person, _ gen.SourceSecret) {
				_, err := f.pool.Exec(t.Context(), "UPDATE notifications SET state = 'sent' WHERE id = (SELECT id FROM notifications WHERE kind = 'opened' ORDER BY id LIMIT 1)")
				if err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newSortingFixture(t)
			p, src := f.board(t)
			p.channel(t)
			start := f.clock.Now()
			want(t, f.deliver(t, src, named("harmless", "firing", "", start)), http.StatusNoContent)
			f.judgeDue(t)
			c.leaveOut(t, f, p, src)
			want(t, f.deliver(t, src, named("harmless", "resolved", "", start)), http.StatusNoContent)

			queue := func() {
				t.Helper()
				now := f.clock.Now().Add(time.Second).Truncate(time.Second)
				if err := summary.Queue(t.Context(), f.pool, now, timeOfDay(now), false); err != nil {
					t.Fatal(err)
				}
			}
			queue()
			if got := f.summaryStates(t); got != "" {
				t.Errorf("states while left out = %s", got)
			}
			if c.takeBack == nil {
				return
			}
			c.takeBack(t, f, p, src)
			queue()
			if got := f.summaryStates(t); got != c.want+","+c.want {
				t.Errorf("states afterwards = %s", got)
			}
		})
	}
}
