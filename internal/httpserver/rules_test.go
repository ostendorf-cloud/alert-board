// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

// Alertmanager resolves an alert by timeout when Prometheus cannot reach it, and reports it again
// afterwards with the start it had before.
func TestFiringAgainWithTheSameStart(t *testing.T) {
	t.Parallel()
	for name, shift := range map[string]time.Duration{"same start": 0, "start before the end": time.Minute} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			p := f.signIn(t, ada)
			p.channel(t)
			src := p.source(t, "alertmanager", true)
			start := f.clock.Now().Add(-time.Hour)
			end := start.Add(10 * time.Minute)
			again := fire("f1", "firing", start.Add(shift), time.Time{})
			want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
			f.sendDue(t)
			want(t, f.deliver(t, src, fire("f1", "resolved", start, end)), http.StatusNoContent)
			f.sendDue(t)

			// Right after the end it is a late delivery.
			f.clock.Advance(30 * time.Second)
			want(t, f.deliver(t, src, again), http.StatusNoContent)
			if a := only(t, p, ""); a.State != gen.AlertStateResolved {
				t.Fatalf("after a late delivery: %s", a.State)
			}
			// Later it says that the problem is back.
			f.clock.Advance(5 * time.Minute)
			back := f.clock.Now()
			want(t, f.deliver(t, src, again), http.StatusNoContent)
			a := only(t, p, "")
			if diff := cmp.Diff([]string{"open", "resolved"}, endings(a)); diff != "" || a.State != gen.AlertStateOpen {
				t.Fatalf("after it came back: %s %s", a.State, diff)
			}
			if a.Episodes[0].StartedAt.Before(back.Truncate(time.Microsecond)) {
				t.Errorf("the new episode starts at %v, want the time of receipt %v", a.Episodes[0].StartedAt, back)
			}
			if out := f.sendDue(t); out.Sent != 1 {
				t.Errorf("messages = %+v, want one for the new episode", out)
			}
			// A repeat counts, and a second copy of the old end does not close the new episode.
			f.clock.Advance(time.Hour)
			want(t, f.deliver(t, src, again), http.StatusNoContent)
			want(t, f.deliver(t, src, fire("f1", "resolved", start, end)), http.StatusNoContent)
			b := only(t, p, "")
			if b.State != gen.AlertStateOpen || !b.LastSeenAt.After(a.LastSeenAt) {
				t.Fatalf("after a repeat: %s, last seen %v", b.State, b.LastSeenAt)
			}
			want(t, f.deliver(t, src, fire("f1", "resolved", start, f.clock.Now())), http.StatusNoContent)
			if c := only(t, p, ""); c.State != gen.AlertStateResolved || len(c.Episodes) != 2 {
				t.Errorf("after the next end: %s %v", c.State, endings(c))
			}
		})
	}
}

func TestLateEndOfAnEarlierFiring(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	first := f.clock.Now().Add(-time.Hour)
	second := first.Add(20 * time.Minute)
	want(t, f.deliver(t, src, fire("f1", "firing", first, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, src, fire("f1", "firing", second, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, src, fire("f1", "resolved", first, first.Add(10*time.Minute))), http.StatusNoContent)
	if a := only(t, p, ""); a.State != gen.AlertStateOpen {
		t.Fatalf("after the late end: %s", a.State)
	}
	want(t, f.deliver(t, src, fire("f1", "resolved", second, second.Add(10*time.Minute))), http.StatusNoContent)
	if a := only(t, p, ""); a.State != gen.AlertStateResolved || len(a.Episodes) != 1 {
		t.Errorf("after its end: %s %v", a.State, endings(a))
	}
}

// The ping may come from a pod whose clock is behind the one that found the ping missing.
func TestPingFromAClockThatIsBehind(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	hb := p.heartbeat(t, "Job")
	ping(t, f, hb, http.MethodGet)
	// The check at the deadline opens the alert, then the ping arrives with an earlier time.
	run(t, f, 75*time.Second)
	f.clock.Advance(16 * time.Second)
	f.check(t)
	f.clock.Advance(-time.Second)
	ping(t, f, hb, http.MethodGet)
	a := only(t, p, "")
	if p.beat(t).State != gen.Up || a.State != gen.AlertStateResolved {
		t.Fatalf("after the ping: %s, alert %s", p.beat(t).State, a.State)
	}
	// The next miss opens it again.
	run(t, f, 3*time.Minute)
	if got := only(t, p, ""); got.State != gen.AlertStateOpen || len(got.Episodes) != 2 {
		t.Errorf("after the next miss: %s %v", got.State, endings(got))
	}
}

func TestResolvedNeverOvertakesNew(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	src := p.source(t, "alertmanager", true)
	start := f.clock.Now().Add(-time.Hour)
	f.telegram.answer(http.StatusInternalServerError)
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	if out := f.sendDue(t); out.Retried != 1 {
		t.Fatalf("first try = %+v", out)
	}
	f.telegram.answer(0)
	want(t, f.deliver(t, src, fire("f1", "resolved", start, f.clock.Now())), http.StatusNoContent)
	// A second episode of the same alert waits behind the first.
	want(t, f.deliver(t, src, fire("f1", "firing", f.clock.Now().Add(time.Second), time.Time{})), http.StatusNoContent)
	for range 5 {
		f.sendDue(t)
	}
	if sent := f.telegram.sent(); len(sent) != 0 {
		t.Fatalf("sent before the first message: %q", sent)
	}
	f.clock.Advance(2 * time.Minute)
	for range 5 {
		f.sendDue(t)
	}
	var heads []string
	for _, m := range f.telegram.sent() {
		head, _, _ := strings.Cut(m, "\n")
		heads = append(heads, head)
	}
	wanted := []string{"<b>New alert: critical</b>", "<b>Resolved: critical</b>", "<b>New alert: critical</b>"}
	if diff := cmp.Diff(wanted, heads); diff != "" {
		t.Errorf("messages (-want +got):\n%s", diff)
	}
}
