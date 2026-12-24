// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

func (p *person) silence(t *testing.T, id uuid.UUID, until time.Time) gen.AlertDetail {
	t.Helper()
	return decode[gen.AlertDetail](t, p.send(t, http.MethodPost, p.path("alerts", id.String(), "silence"),
		map[string]any{"until": until}), http.StatusOK)
}

func (p *person) endSilence(t *testing.T, id uuid.UUID) {
	t.Helper()
	want(t, p.send(t, http.MethodDelete, p.path("alerts", id.String(), "silence"), nil), http.StatusNoContent)
}

// report delivers one state of the alert "disk" of Alertmanager.
func (f *fixture) report(t *testing.T, s gen.SourceSecret, status string, started time.Time) {
	t.Helper()
	want(t, f.deliver(t, s, named("disk", status, "", started)), http.StatusNoContent)
}

// round sends twice, because "resolved" waits for "new alert".
func (f *fixture) round(t *testing.T) {
	t.Helper()
	f.sendDue(t)
	f.sendDue(t)
}

// silenced is a board with the open alert "disk", whose message is still waiting and which is
// silenced for an hour.
func silenced(t *testing.T) (*fixture, *person, gen.SourceSecret, gen.Alert, time.Time) {
	t.Helper()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	f.report(t, src, "firing", start)
	a := p.alertNamed(t, "disk")
	p.silence(t, a.Id, f.clock.Now().Add(time.Hour))
	return f, p, src, a, start
}

func TestAcknowledge(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	f.report(t, src, "firing", start)
	a := p.alertNamed(t, "disk")
	path := p.path("alerts", a.Id.String(), "acknowledgment")

	first := decode[gen.AlertDetail](t, p.send(t, http.MethodPost, path, nil), http.StatusOK)
	if first.AcknowledgedAt == nil || first.State != gen.AlertStateOpen || first.Revision != a.Revision {
		t.Fatalf("acknowledged = %+v", first)
	}
	f.clock.Advance(time.Minute)
	second := decode[gen.AlertDetail](t, p.send(t, http.MethodPost, path, nil), http.StatusOK)
	listed := p.alertNamed(t, "disk")
	if !second.AcknowledgedAt.Equal(*first.AcknowledgedAt) || listed.AcknowledgedAt == nil || !listed.AcknowledgedAt.Equal(*first.AcknowledgedAt) {
		t.Errorf("the time changed: %v, %v, %v", first.AcknowledgedAt, second.AcknowledgedAt, listed.AcknowledgedAt)
	}
	// It does not change messages.
	f.round(t)
	f.wantSent(t, "opened disk")

	want(t, p.send(t, http.MethodDelete, path, nil), http.StatusNoContent)
	want(t, p.send(t, http.MethodDelete, path, nil), http.StatusNoContent)
	if got := p.alert(t, a.Id); got.AcknowledgedAt != nil || got.Revision != a.Revision {
		t.Errorf("removed = %+v", got)
	}

	want(t, p.send(t, http.MethodPost, path, nil), http.StatusOK)
	f.report(t, src, "resolved", start)
	want(t, p.send(t, http.MethodPost, path, nil), http.StatusConflict)
	want(t, p.send(t, http.MethodDelete, path, nil), http.StatusConflict)
	// The time of the last episode stays readable.
	if got := p.alert(t, a.Id); got.AcknowledgedAt == nil {
		t.Error("the resolved alert lost its acknowledgment")
	}
	f.clock.Advance(time.Minute)
	f.report(t, src, "firing", f.clock.Now())
	if got := p.alert(t, a.Id); got.State != gen.AlertStateOpen || got.AcknowledgedAt != nil {
		t.Errorf("the new episode = %+v", got)
	}
	want(t, p.send(t, http.MethodPost, p.path("alerts", uuid.NewString(), "acknowledgment"), nil), http.StatusNotFound)
}

func TestSilenceSendsTheHeldMessageAtItsEnd(t *testing.T) {
	t.Parallel()
	for name, end := range map[string]func(*testing.T, *fixture, *person, uuid.UUID){
		"when the time is over": func(t *testing.T, f *fixture, _ *person, _ uuid.UUID) {
			f.clock.Advance(time.Hour)
			f.check(t)
		},
		"when it is ended early": func(t *testing.T, _ *fixture, p *person, id uuid.UUID) { p.endSilence(t, id) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f, p, _, a, _ := silenced(t)
			f.round(t)
			f.check(t)
			f.round(t)
			f.wantSent(t)
			end(t, f, p, a.Id)
			f.round(t)
			f.wantSent(t, "opened disk")
			if got := p.alert(t, a.Id); got.SilencedUntil != nil || got.State != gen.AlertStateOpen || got.Revision != a.Revision {
				t.Errorf("alert = %+v", got)
			}
			// Once only, also after a second silence.
			p.silence(t, a.Id, f.clock.Now().Add(time.Hour))
			p.endSilence(t, a.Id)
			f.round(t)
			f.wantSent(t, "opened disk")
		})
	}
}

func TestSilenceStopsRetries(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	f.report(t, src, "firing", f.clock.Now())
	a := p.alertNamed(t, "disk")
	f.telegram.answer(http.StatusBadGateway)
	f.sendDue(t)
	p.silence(t, a.Id, f.clock.Now().Add(24*time.Hour))
	f.telegram.answer(0)
	f.clock.Advance(3 * time.Hour)
	f.round(t)
	f.wantSent(t)
	p.endSilence(t, a.Id)
	f.round(t)
	f.wantSent(t, "opened disk")
}

func TestSilenceAfterTheMessageSendsNothingAtItsEnd(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	f.report(t, src, "firing", start)
	f.sendDue(t)
	a := p.alertNamed(t, "disk")
	p.silence(t, a.Id, f.clock.Now().Add(time.Hour))
	p.endSilence(t, a.Id)
	f.round(t)
	f.wantSent(t, "opened disk")

	// A "resolved" during a silence is not made up for.
	p.silence(t, a.Id, f.clock.Now().Add(time.Hour))
	f.report(t, src, "resolved", start)
	f.round(t)
	p.endSilence(t, a.Id)
	f.clock.Advance(time.Hour)
	f.round(t)
	f.wantSent(t, "opened disk")
}

func TestSilenceOfAResolvedProblemSendsNothing(t *testing.T) {
	t.Parallel()
	f, p, src, a, start := silenced(t)
	f.report(t, src, "resolved", start)
	f.round(t)
	p.endSilence(t, a.Id)
	f.clock.Advance(24 * time.Hour)
	f.check(t)
	f.round(t)
	f.wantSent(t)
}

func TestSilenceCoversNewEpisodes(t *testing.T) {
	t.Parallel()
	f, p, src, a, start := silenced(t)
	for range 3 {
		f.report(t, src, "resolved", start)
		f.clock.Advance(time.Minute)
		start = f.clock.Now()
		f.report(t, src, "firing", start)
		f.round(t)
	}
	f.wantSent(t)
	p.endSilence(t, a.Id)
	f.round(t)
	f.wantSent(t, "opened disk")
}

func TestSilenceEndsBeforeItsMessagesGoOut(t *testing.T) {
	t.Parallel()
	f, _, src, _, start := silenced(t)
	// The time is over, but the worker has not looked yet.
	f.clock.Advance(time.Hour + time.Second)
	f.report(t, src, "resolved", start)
	f.round(t)
	f.check(t)
	f.round(t)
	f.wantSent(t)
}

func TestSilenceKeepsTheSwitchOfASource(t *testing.T) {
	t.Parallel()
	f, p, src, a, _ := silenced(t)
	notify := func(on bool) {
		t.Helper()
		want(t, p.send(t, http.MethodPatch, p.path("sources", src.Source.Id.String()), map[string]any{"notify": on}), http.StatusOK)
	}
	notify(false)
	p.endSilence(t, a.Id)
	f.round(t)
	// A later silence does not send it either.
	notify(true)
	p.silence(t, a.Id, f.clock.Now().Add(time.Hour))
	p.endSilence(t, a.Id)
	f.round(t)
	f.wantSent(t)
}

func TestSilenceOfAHeartbeat(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	hb := p.heartbeat(t, "Kuma")
	ping(t, f, hb, http.MethodPost)
	run(t, f, 3*time.Minute)
	a := only(t, p, "")
	// The first message is out. A silence before the Heartbeat is missed again holds the next one.
	f.sendDue(t)
	p.silence(t, a.Id, f.clock.Now().Add(time.Hour))
	ping(t, f, hb, http.MethodPost)
	run(t, f, 3*time.Minute)
	f.round(t)
	f.wantSent(t, "opened Kuma")
	p.endSilence(t, a.Id)
	f.round(t)
	f.wantSent(t, "opened Kuma", "opened Kuma")
}

func TestSilenceWhileAMessageIsBeingSent(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	f.report(t, src, "firing", f.clock.Now())
	a := p.alertNamed(t, "disk")
	f.telegram.mu.Lock()
	f.telegram.status = http.StatusBadGateway
	f.telegram.during = func() { p.silence(t, a.Id, f.clock.Now().Add(24*time.Hour)) }
	f.telegram.mu.Unlock()
	f.sendDue(t)

	var state string
	if err := f.pool.QueryRow(t.Context(), "SELECT state FROM notifications").Scan(&state); err != nil || state != "held" {
		t.Fatalf("state = %q, %v", state, err)
	}
	f.telegram.answer(0)
	f.clock.Advance(3 * time.Hour)
	f.round(t)
	f.wantSent(t)
}

func TestSilenceTimes(t *testing.T) {
	t.Parallel()
	f, p, src, a, start := silenced(t)
	path := p.path("alerts", a.Id.String(), "silence")
	for name, until := range map[string]time.Time{
		"now":     f.clock.Now(),
		"past":    f.clock.Now().Add(-time.Hour),
		"too far": f.clock.Now().Add(30*24*time.Hour + time.Minute),
		"zero":    {},
	} {
		if rec := p.send(t, http.MethodPost, path, map[string]any{"until": until}); rec.Code != http.StatusBadRequest {
			t.Errorf("until %s = %d, want 400", name, rec.Code)
		}
	}
	until := f.clock.Now().Add(29 * 24 * time.Hour).Truncate(time.Second)
	got := p.silence(t, a.Id, until)
	f.report(t, src, "firing", start)
	listed := p.alertNamed(t, "disk")
	if got.SilencedUntil == nil || !got.SilencedUntil.Equal(until) || listed.SilencedUntil == nil || !listed.SilencedUntil.Equal(until) {
		t.Errorf("silenced until %v and %v, want %v", got.SilencedUntil, listed.SilencedUntil, until)
	}
	if got.State != gen.AlertStateOpen || got.Revision != a.Revision {
		t.Errorf("alert = %+v", got)
	}

	want(t, p.send(t, http.MethodPost, p.path("alerts", a.Id.String(), "acknowledgment"), nil), http.StatusOK)
	read := decode[gen.AlertDetail](t, f.send(t, call{
		method: http.MethodGet, path: p.path("alerts", a.Id.String()), bearer: p.token(t, "read"),
	}), http.StatusOK)
	if read.AcknowledgedAt == nil || read.SilencedUntil == nil {
		t.Errorf("a token reads %+v", read)
	}
	want(t, f.send(t, call{method: http.MethodPost, path: path, bearer: p.token(t, "judge"), body: map[string]any{"until": until}}), http.StatusForbidden)
	want(t, p.send(t, http.MethodPost, p.path("alerts", uuid.NewString(), "silence"), map[string]any{"until": until}), http.StatusNotFound)
	p.endSilence(t, a.Id)
	p.endSilence(t, a.Id)
}

// sorted is a sorting board with the open alert, silenced before the model judged it.
func sorted(t *testing.T, title string) (*fixture, *person, gen.SourceSecret, gen.Alert, time.Time) {
	t.Helper()
	f := newSortingFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	want(t, f.deliver(t, src, named(title, "firing", "one", start)), http.StatusNoContent)
	a := p.alertNamed(t, title)
	p.silence(t, a.Id, f.clock.Now().Add(time.Hour))
	return f, p, src, a, start
}

func TestSilenceAndSorting(t *testing.T) {
	t.Parallel()
	t.Run("what needs a person is sent at the end", func(t *testing.T) {
		t.Parallel()
		f, p, _, a, _ := sorted(t, "serious")
		f.judgeDue(t)
		f.round(t)
		f.wantSent(t)
		p.endSilence(t, a.Id)
		f.round(t)
		f.wantSent(t, "opened serious")
	})
	t.Run("what the model holds stays held at the end", func(t *testing.T) {
		t.Parallel()
		f, p, _, a, _ := sorted(t, "harmless")
		f.judgeDue(t)
		p.endSilence(t, a.Id)
		f.clock.Advance(time.Hour)
		f.round(t)
		f.wantSent(t)
	})
	t.Run("a message that waits for the model keeps waiting", func(t *testing.T) {
		t.Parallel()
		f, p, _, a, _ := sorted(t, "harmless")
		p.endSilence(t, a.Id)
		f.round(t)
		f.wantSent(t)
		f.judgeDue(t)
		f.clock.Advance(time.Hour)
		f.round(t)
		f.wantSent(t)
	})
	t.Run("a judgment does not break the silence", func(t *testing.T) {
		t.Parallel()
		f, p, _, a, _ := sorted(t, "harmless")
		f.judgeDue(t)
		f.write(t, p, a.Id, p.token(t, "judge"), verdict(a.Revision, true))
		f.round(t)
		f.wantSent(t)
		p.endSilence(t, a.Id)
		f.round(t)
		f.wantSent(t, "opened harmless")
	})
	t.Run("a change of the content does not break the silence", func(t *testing.T) {
		t.Parallel()
		f, p, src, a, start := sorted(t, "harmless")
		f.judgeDue(t)
		want(t, f.deliver(t, src, named("harmless", "firing", "two", start)), http.StatusNoContent)
		f.clock.Advance(2 * time.Minute)
		f.round(t)
		f.wantSent(t)
		// Nobody judged the new content, so the message is due.
		p.endSilence(t, a.Id)
		f.round(t)
		f.wantSent(t, "opened harmless")
	})
	t.Run("a late judgment sends nothing about an episode that ended in the silence", func(t *testing.T) {
		t.Parallel()
		f, p, src, a, start := sorted(t, "serious")
		want(t, f.deliver(t, src, named("serious", "resolved", "one", start)), http.StatusNoContent)
		p.endSilence(t, a.Id)
		f.judgeDue(t)
		f.round(t)
		f.wantSent(t)
	})
}

func TestSilenceAndTheDailySummary(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	for _, title := range []string{"harmless one", "harmless two"} {
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
	}
	f.judgeDue(t)
	p.silence(t, p.alertNamed(t, "harmless two").Id, f.clock.Now().Add(48*time.Hour))
	f.queueSummary(t, f.nextDay())
	f.sendDue(t)
	sent := f.telegram.sent()
	if len(sent) != 1 || !strings.Contains(sent[0], "harmless one") || strings.Contains(sent[0], "harmless two") ||
		!strings.Contains(sent[0], "Without a message: 1\n") {
		t.Errorf("summary = %q", sent)
	}
	// The API still counts it.
	got := decode[gen.Summary](t, p.send(t, http.MethodGet, p.path("summary"), nil), http.StatusOK)
	if got.Counts.NotSent != 2 {
		t.Errorf("counts = %+v", got.Counts)
	}
}

func TestSilenceOfAClaimedMessage(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	for _, title := range []string{"first", "second"} {
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
	}
	second := p.alertNamed(t, "second")
	// Both are claimed together. The second alert is silenced while the first message is sent.
	f.telegram.mu.Lock()
	f.telegram.during = func() { p.silence(t, second.Id, f.clock.Now().Add(time.Hour)) }
	f.telegram.mu.Unlock()
	if out := f.sendDue(t); out.Sent != 1 || out.Retried != 0 || out.Failed != 0 {
		t.Errorf("outcome = %+v", out)
	}
	f.wantSent(t, "opened first")
	// It is due at once when the silence ends, not when the claim would.
	p.endSilence(t, second.Id)
	f.sendDue(t)
	f.wantSent(t, "opened first", "opened second")
}
