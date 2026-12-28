// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
	"github.com/ostendorf-cloud/alert-board/internal/summary"
)

// nextDay moves the clock most of a day ahead and returns the time of the day it then is, so that
// what was stored until now is in the period of the summary that is due.
func (f *fixture) nextDay() time.Duration {
	f.clock.Advance(23 * time.Hour)
	now := f.clock.Now()
	return now.Sub(now.Truncate(24 * time.Hour))
}

func (f *fixture) queueSummary(t *testing.T, at time.Duration) {
	t.Helper()
	if err := summary.Queue(t.Context(), f.pool, f.clock.Now(), at, f.active(t)); err != nil {
		t.Fatal(err)
	}
}

// holdAll holds every queued message, as a model that finds no alert worth one.
func (f *fixture) holdAll(t *testing.T) {
	t.Helper()
	if _, err := f.pool.Exec(t.Context(), "UPDATE notifications SET state = 'held'"); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) summaryStates(t *testing.T) string {
	t.Helper()
	var states string
	err := f.pool.QueryRow(t.Context(), "SELECT coalesce(string_agg(state, ',' ORDER BY state), '') FROM summary_messages").Scan(&states)
	if err != nil {
		t.Fatal(err)
	}
	return states
}

func TestDailySummary(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	decode[gen.Channel](t, p.send(t, http.MethodPost, p.path("channels"),
		map[string]any{"name": "Chat DE", "chat_id": "-200", "language": "de-DE", "bot_token": botToken}), http.StatusCreated)
	// The minute of the start is in the past, so that the whole minutes of the period are.
	start := f.clock.Now().Add(-time.Hour)
	want(t, f.deliver(t, src, named("harmless <b>&\nbold", "firing", "", start)), http.StatusNoContent)
	f.judgeDue(t)
	want(t, f.deliver(t, src, named("harmless <b>&\nbold", "resolved", "", start)), http.StatusNoContent)
	want(t, f.deliver(t, src, named("harmless open", "firing", "", start)), http.StatusNoContent)
	f.judgeDue(t)
	want(t, f.deliver(t, src, named("serious", "firing", "", start)), http.StatusNoContent)
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened serious", "opened serious")

	// Late, for example after a server was down, and by two workers: one message for each channel.
	at := (f.nextDay() + 23*time.Hour) % (24 * time.Hour)
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			if err := summary.Queue(t.Context(), f.pool, f.clock.Now(), at, f.active(t)); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	for range 2 {
		wg.Go(func() {
			if _, err := f.notify.SendDue(t.Context(), f.logger); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	f.queueSummary(t, at)
	f.sendDue(t)
	sent := f.telegram.sent()[2:]
	if len(sent) != 2 {
		t.Fatalf("summaries = %q", sent)
	}
	for _, message := range sent {
		english := strings.HasPrefix(message, "<b>Daily summary of Alert Board</b>")
		wants := []string{
			"Opened: 3", "Resolved by the source: 1", "Without a message: 2", "Open now: 2",
			"harmless &lt;b&gt;&amp; bold", "resolved by the source after 4 min", "still open", appURL + "/en-US\">Open the board",
		}
		if !english {
			wants = []string{
				"<b>Tägliche Übersicht von Alert Board</b>", "Neu: 3", "Ohne Nachricht: 2", "harmless &lt;b&gt;&amp; bold",
				"von der Quelle nach 4 Min. behoben", "noch offen", "<b>kritisch</b>", appURL + "/de-DE\">Board öffnen",
			}
		}
		for _, part := range wants {
			if !strings.Contains(message, part) {
				t.Errorf("the message misses %q: %s", part, message)
			}
		}
		if strings.Contains(message, "serious") || strings.Contains(message, "and 0 more") {
			t.Errorf("message = %s", message)
		}
	}
	if got := f.summaryStates(t); got != "sent,sent" {
		t.Errorf("states = %s", got)
	}

	// A channel that is created after a period gets none for it.
	decode[gen.Channel](t, p.send(t, http.MethodPost, p.path("channels"),
		map[string]any{"name": "Late", "chat_id": "-300", "language": "en-US", "bot_token": botToken}), http.StatusCreated)
	if _, err := f.pool.Exec(t.Context(), "UPDATE channels SET created_at = $1 WHERE chat_id = '-300'", f.clock.Now()); err != nil {
		t.Fatal(err)
	}
	f.queueSummary(t, at)
	if got := f.summaryStates(t); got != "sent,sent" {
		t.Errorf("states = %s", got)
	}
}

func TestDailySummarySkippedAndFailed(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	want(t, f.deliver(t, src, named("serious", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.judgeDue(t)
	f.sendDue(t)
	at := f.nextDay()
	f.queueSummary(t, at)
	if out := f.sendDue(t); out != (notify.Outcome{}) || len(f.telegram.sent()) != 1 || f.summaryStates(t) != "skipped" {
		t.Fatalf("outcome = %+v, states = %s", out, f.summaryStates(t))
	}

	// A summary shares the retries and the last error of a channel.
	want(t, f.deliver(t, src, named("harmless", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.judgeDue(t)
	at = f.nextDay()
	f.queueSummary(t, at)
	f.telegram.answer(http.StatusForbidden)
	if out := f.sendDue(t); out.Failed != 1 {
		t.Fatalf("outcome = %+v", out)
	}
	list := decode[gen.ChannelList](t, p.send(t, http.MethodGet, p.path("channels"), nil), http.StatusOK)
	if list.Items[0].LastError == nil || !strings.HasPrefix(*list.Items[0].LastError, "Telegram answered 403") {
		t.Errorf("channel = %+v", list.Items[0])
	}
}

func TestDailySummaryStaysBelowTheLimit(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	src := p.source(t, "alertmanager", true)
	alerts := make([]any, 200)
	for i := range alerts {
		title := strings.Repeat("<&😀", 160) + string(rune('A'+i%26)) + strings.Repeat("x", i%7)
		a := named(title, "firing", "", f.clock.Now())["alerts"].([]any)[0].(map[string]any)
		a["fingerprint"] = "f" + string(rune('A'+i%26)) + string(rune('A'+i/26))
		alerts[i] = a
	}
	want(t, f.deliver(t, src, map[string]any{"version": "4", "alerts": alerts}), http.StatusNoContent)
	f.holdAll(t)
	f.queueSummary(t, f.nextDay())
	f.sendDue(t)
	sent := f.telegram.sent()
	if len(sent) != 1 {
		t.Fatalf("messages = %d", len(sent))
	}
	if n := len(utf16.Encode([]rune(sent[0]))); n > 4096 {
		t.Errorf("the message has %d characters", n)
	}
	shown := strings.Count(sent[0], "<b>critical</b>")
	if shown == 0 || shown > 15 || !strings.Contains(sent[0], "Without a message: 200") || !strings.Contains(sent[0], " more\n") {
		t.Errorf("shown = %d: %s", shown, sent[0])
	}
}

func TestSummaryPeriodAndPaging(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	old := f.clock.Now()
	want(t, f.deliver(t, src, named("old", "firing", "", old)), http.StatusNoContent)
	f.clock.Advance(48 * time.Hour)
	for _, title := range []string{"a", "b"} {
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
	}
	// No longer reported is never counted as resolved.
	f.clock.Advance(25 * time.Hour)
	f.check(t)
	read := func(query string) gen.Summary {
		t.Helper()
		return decode[gen.Summary](t, p.send(t, http.MethodGet, p.path("summary")+query, nil), http.StatusOK)
	}
	stamp := func(at time.Time) string { return url.QueryEscape(at.UTC().Format(time.RFC3339Nano)) }

	day := read("")
	if day.Counts != (gen.SummaryCounts{Stale: 3, NotSent: 3}) || len(day.Items) != 3 || *day.Items[0].Ending != gen.EndingStale {
		t.Errorf("the last 24 hours = %+v", day)
	}
	if got := day.Until.Sub(day.Since); got != 24*time.Hour {
		t.Errorf("period = %s", got)
	}
	// The end of a period is not part of it.
	before := read("?since=" + stamp(old.Add(-time.Hour)) + "&until=" + stamp(old.Add(24*time.Hour)))
	if before.Counts != (gen.SummaryCounts{Opened: 1, NotSent: 1}) || len(before.Items) != 1 || before.Items[0].Title != "old" {
		t.Errorf("the first day = %+v", before)
	}
	if got := read("?until=" + stamp(old)); len(got.Items) != 0 {
		t.Errorf("until the first alert = %+v", got.Items)
	}

	first := read("?since=" + stamp(old.Add(-time.Hour)) + "&limit=2")
	if len(first.Items) != 2 || first.NextCursor == nil || first.Counts.Opened != 3 {
		t.Fatalf("first page = %+v", first)
	}
	second := read("?since=" + stamp(old.Add(-time.Hour)) + "&limit=2&cursor=" + *first.NextCursor)
	if len(second.Items) != 1 || second.NextCursor != nil || second.Items[0].Title != "old" || second.Counts != first.Counts {
		t.Errorf("second page = %+v", second)
	}
	for _, query := range []string{
		"?since=" + stamp(old) + "&until=" + stamp(old), "?since=" + stamp(old.Add(-32*24*time.Hour)),
		"?since=yesterday", "?limit=201", "?cursor=x",
	} {
		want(t, p.send(t, http.MethodGet, p.path("summary")+query, nil), http.StatusBadRequest)
	}
}

func (f *fixture) active(t *testing.T) []uuid.UUID {
	t.Helper()
	active, err := f.judge.Active(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return active
}
