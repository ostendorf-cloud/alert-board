// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
)

func (p *person) switchMessages(t *testing.T, s gen.SourceSecret, on bool) {
	t.Helper()
	want(t, p.send(t, http.MethodPatch, p.path("sources", s.Source.Id.String()), map[string]any{"notify": on}), http.StatusOK)
}

// count returns the one number that a query reads.
func (f *fixture) count(t *testing.T, query string, args ...any) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(t.Context(), query, args...).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// within polls until done says so.
func within(t *testing.T, what string, done func() bool) {
	t.Helper()
	deadline := time.After(15 * time.Second)
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for !done() {
		select {
		case <-deadline:
			t.Fatalf("timed out: %s", what)
		case <-tick.C:
		}
	}
}

// summaryNames sends the summary that is due and says whether a new message names the title.
func (f *fixture) summaryNames(t *testing.T, at time.Duration, title string) bool {
	t.Helper()
	before := len(f.telegram.sent())
	f.queueSummary(t, at)
	f.sendDue(t)
	for _, m := range f.telegram.sent()[before:] {
		if strings.Contains(m, title) {
			return true
		}
	}
	return false
}

func TestSummaryLeavesOutASourceWithMessagesOff(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	loud, quiet := p.source(t, "alertmanager", true), p.source(t, "alertmanager", false)
	hb := p.heartbeat(t, "beat")
	want(t, f.do(t, http.MethodPost, strings.TrimPrefix(hb.PingUrl, apiURL), nil), http.StatusNoContent)
	f.clock.Advance(2 * time.Minute)
	f.check(t)
	want(t, f.deliver(t, loud, named("harmless loud", "firing", "", f.clock.Now())), http.StatusNoContent)
	want(t, f.deliver(t, quiet, named("harmless quiet", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened beat")

	f.queueSummary(t, f.nextDay())
	f.sendDue(t)
	sent := f.telegram.sent()
	if len(sent) != 2 {
		t.Fatalf("messages = %q", sent)
	}
	for _, part := range []string{"harmless loud", "Opened: 2\n", "Open now: 2\n", "Without a message: 1\n"} {
		if !strings.Contains(sent[1], part) {
			t.Errorf("the summary misses %q: %s", part, sent[1])
		}
	}
	if strings.Contains(sent[1], "harmless quiet") {
		t.Errorf("the summary names a source with messages off: %s", sent[1])
	}
	// The API counts the whole board.
	got := decode[gen.Summary](t, p.send(t, http.MethodGet, p.path("summary")+"?since="+
		f.clock.Now().Add(-48*time.Hour).Format("2006-01-02T15:04:05Z"), nil), http.StatusOK)
	if got.Counts.Opened != 3 || got.Counts.OpenNow != 3 || got.Counts.NotSent != 2 {
		t.Errorf("counts = %+v", got.Counts)
	}
}

func TestSwitchOffAfterIntakeSendsNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	f.report(t, src, "firing", start)
	p.switchMessages(t, src, false)
	f.round(t)
	f.wantSent(t)
	p.switchMessages(t, src, true)
	f.report(t, src, "resolved", start)
	f.round(t)
	f.wantSent(t)
}

// An alert whose delivery commits after the summary of its period is in the next one.
func TestSummaryListsAnAlertThatWasStoredLate(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	tx, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	if _, err := tx.Exec(t.Context(), "SELECT 1 FROM sources FOR UPDATE"); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	body := named("harmless late", "firing", "", f.clock.Now())
	go func() {
		defer close(done)
		if rec := f.deliver(t, src, body); rec.Code != http.StatusNoContent {
			t.Errorf("delivery = %d: %s", rec.Code, rec.Body)
		}
	}()
	within(t, "the delivery waits for the source", func() bool {
		return f.count(t, "SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'") > 0
	})
	// The end of the period is after the delivery arrived.
	f.clock.Advance(10 * time.Second)
	cut := f.clock.Now().Add(-5 * time.Second)
	at := cut.Sub(cut.Truncate(24 * time.Hour))
	f.queueSummary(t, at)
	f.sendDue(t)
	if got := f.summaryStates(t); got != "skipped" {
		t.Fatalf("states = %s", got)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	<-done
	f.judgeDue(t)

	f.clock.Advance(24 * time.Hour)
	if !f.summaryNames(t, at, "harmless late") {
		t.Errorf("the next summary misses the alert: %q", f.telegram.sent())
	}
	if !strings.Contains(strings.Join(f.telegram.sent(), "\n"), p.alertNamed(t, "harmless late").Judgments[0].Reason) {
		t.Error("missing reason in summary")
	}
	f.clock.Advance(24 * time.Hour)
	if f.summaryNames(t, at, "harmless late") {
		t.Error("the summary after that lists it again")
	}
}

func TestSummaryListsWhatNoSummaryListed(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		before, after func(*testing.T, *fixture, *person)
	}{
		"the summary failed": {
			before: func(_ *testing.T, f *fixture, _ *person) { f.telegram.answer(http.StatusForbidden) },
			after:  func(_ *testing.T, f *fixture, _ *person) { f.telegram.answer(0) },
		},
		"the alert was silenced": {
			before: func(t *testing.T, f *fixture, p *person) {
				p.silence(t, p.alertNamed(t, "harmless").Id, f.clock.Now().Add(48*time.Hour))
			},
			after: func(t *testing.T, _ *fixture, p *person) { p.endSilence(t, p.alertNamed(t, "harmless").Id) },
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newSortingFixture(t)
			p, src := f.board(t)
			want(t, f.deliver(t, src, named("harmless", "firing", "", f.clock.Now())), http.StatusNoContent)
			f.judgeDue(t)
			at := f.nextDay()
			c.before(t, f, p)
			if f.summaryNames(t, at, "harmless") {
				t.Fatalf("the first summary went out: %q", f.telegram.sent())
			}
			c.after(t, f, p)
			f.clock.Advance(24 * time.Hour)
			if !f.summaryNames(t, at, "harmless") {
				t.Errorf("the next summary misses the alert: %q", f.telegram.sent())
			}
			f.clock.Advance(24 * time.Hour)
			if f.summaryNames(t, at, "harmless") {
				t.Error("the summary after that lists it again")
			}
		})
	}
}

// A control: what a summary listed while it waited for its judgment is not listed again.
func TestSummaryListsAWaitingAlertOnce(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	want(t, f.deliver(t, src, named("harmless", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.clock.Advance(10 * time.Second)
	cut := f.clock.Now().Add(-5 * time.Second)
	at := cut.Sub(cut.Truncate(24 * time.Hour))
	if !f.summaryNames(t, at, "harmless") {
		t.Fatalf("messages = %q", f.telegram.sent())
	}
	f.judgeDue(t)
	f.clock.Advance(24 * time.Hour)
	if f.summaryNames(t, at, "harmless") {
		t.Error("the next summary lists it again")
	}
}

// twoClaimed is a board whose two messages are claimed together. While the first is sent, during
// gets the second alert.
func twoClaimed(t *testing.T, during func(*fixture, *person, gen.SourceSecret, gen.Alert, time.Time)) *fixture {
	t.Helper()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	for _, title := range []string{"first", "second"} {
		want(t, f.deliver(t, src, named(title, "firing", "", start)), http.StatusNoContent)
	}
	second := p.alertNamed(t, "second")
	f.telegram.mu.Lock()
	f.telegram.during = func() { during(f, p, src, second, start) }
	f.telegram.mu.Unlock()
	return f
}

func TestARevokedClaimSendsNothing(t *testing.T) {
	t.Parallel()
	f := twoClaimed(t, func(f *fixture, p *person, src gen.SourceSecret, second gen.Alert, start time.Time) {
		p.silence(t, second.Id, f.clock.Now().Add(time.Hour))
		want(t, f.deliver(t, src, named("second", "resolved", "", start)), http.StatusNoContent)
		p.endSilence(t, second.Id)
	})
	f.round(t)
	f.wantSent(t, "opened first")
}

func TestAReleasedMessageIsSentOnce(t *testing.T) {
	t.Parallel()
	f := twoClaimed(t, func(f *fixture, p *person, _ gen.SourceSecret, second gen.Alert, _ time.Time) {
		p.silence(t, second.Id, f.clock.Now().Add(time.Hour))
		p.endSilence(t, second.Id)
		// Another sender takes it while the first one still holds its old claim.
		if _, err := f.notify.SendDue(t.Context(), f.logger); err != nil {
			t.Error(err)
		}
	})
	f.round(t)
	f.wantSent(t, "opened first", "opened second")
}

// A control: what Telegram took stays sent, also when a silence began meanwhile.
func TestSilenceWhileTelegramTakesTheMessage(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	f.report(t, src, "firing", f.clock.Now())
	a := p.alertNamed(t, "disk")
	f.telegram.mu.Lock()
	f.telegram.during = func() { p.silence(t, a.Id, f.clock.Now().Add(time.Hour)) }
	f.telegram.mu.Unlock()
	if out := f.sendDue(t); out != (notify.Outcome{Sent: 1}) {
		t.Fatalf("outcome = %+v", out)
	}
	p.endSilence(t, a.Id)
	f.round(t)
	f.wantSent(t, "opened disk")
}

func TestEveryChannelIsTold(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	_, err := f.pool.Exec(t.Context(), `INSERT INTO channels (id, organization_id, kind, name, chat_id, language, bot_token, key_id)
		SELECT gen_random_uuid(), organization_id, kind, name, chat_id, language, bot_token, key_id FROM channels, generate_series(1, 500)`)
	if err != nil {
		t.Fatal(err)
	}
	deliver := func(title, status string) {
		t.Helper()
		want(t, f.deliver(t, src, named(title, status, "", f.clock.Now())), http.StatusNoContent)
	}
	check := func(query string, wanted int) {
		t.Helper()
		if got := f.count(t, "SELECT count(*) FROM notifications WHERE "+query); got != wanted {
			t.Errorf("messages with %s = %d, want %d", query, got, wanted)
		}
	}
	deliver("harmless", "firing")
	f.judgeDue(t)
	check("state = 'held'", 501)
	deliver("harmless", "resolved")
	check("kind = 'resolved'", 0)

	deliver("serious", "firing")
	deliver("serious", "resolved")
	check("kind = 'opened' AND state = 'pending'", 501)
	check("kind = 'resolved'", 501)
}
