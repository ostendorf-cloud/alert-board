// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/summary"
)

// problem is one alert of Alertmanager under the same key, whatever its title and severity are.
func problem(title, severity, status string, started, ended time.Time) map[string]any {
	return map[string]any{"version": "4", "alerts": []any{map[string]any{
		"status": status, "fingerprint": "f1", "startsAt": started, "endsAt": ended,
		"labels":      map[string]string{"alertname": "Test", "severity": severity},
		"annotations": map[string]string{"summary": title},
	}}}
}

// kuma is a message of Uptime Kuma about one monitor. A zero time is left out.
func kuma(status int, at time.Time) map[string]any {
	beat := map[string]any{"status": status, "msg": "timeout"}
	if !at.IsZero() {
		beat["time"] = at.UTC().Format("2006-01-02 15:04:05.000")
	}
	return map[string]any{"msg": "Website", "heartbeat": beat, "monitor": map[string]any{"id": 7, "name": "Website"}}
}

const (
	down = 0
	up   = 1
)

// An episode whose ID is ahead of the clock, as one of a pod with a fast clock, is not the latest.
func TestEpisodeWithAnIDFromTheFuture(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	start := f.clock.Now().Add(-time.Hour)
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, src, fire("f1", "resolved", start, start.Add(time.Minute))), http.StatusNoContent)
	if _, err := f.pool.Exec(t.Context(), "UPDATE alert_episodes SET id = 'ffffffff-ffff-7fff-bfff-ffffffffffff'"); err != nil {
		t.Fatal(err)
	}

	want(t, f.deliver(t, src, fire("f1", "firing", start.Add(10*time.Minute), time.Time{})), http.StatusNoContent)
	a := only(t, p, "")
	if diff := cmp.Diff([]string{"open", "resolved"}, endings(a)); diff != "" || a.EndedAt != nil {
		t.Fatalf("after it fired again: ended at %v, %s", a.EndedAt, diff)
	}
	want(t, p.send(t, http.MethodPost, p.path("alerts", a.Id.String(), "resolve"), nil), http.StatusOK)
	if diff := cmp.Diff([]string{"manual", "resolved"}, endings(only(t, p, ""))); diff != "" {
		t.Fatalf("after it was resolved by hand (-want +got):\n%s", diff)
	}
	want(t, f.deliver(t, src, fire("f1", "firing", start.Add(20*time.Minute), time.Time{})), http.StatusNoContent)
	if diff := cmp.Diff([]string{"open", "manual", "resolved"}, endings(only(t, p, ""))); diff != "" {
		t.Errorf("after the third firing (-want +got):\n%s", diff)
	}
}

// The clock of the database is the start of the transaction, so a change that commits later can
// carry an earlier time than one before it.
func TestOrderOfMessagesDoesNotDependOnTheClock(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Hour)
	tx, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback(t.Context()) })
	// The first query fixes the time of the transaction.
	if _, err := tx.Exec(t.Context(), "SELECT now()"); err != nil {
		t.Fatal(err)
	}
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	err = alert.NewRecorder(sqlcgen.New(tx), p.org, f.clock.Now()).Apply(t.Context(), alert.Report{
		SourceID: &src.Source.Id, Key: "f1", Title: "Test", Severity: alert.SeverityCritical,
		Started: start, Ended: start.Add(time.Minute), Notify: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		f.sendDue(t)
	}
	if diff := cmp.Diff([]string{"opened Test", "resolved Test"}, titles(f.telegram.sent())); diff != "" {
		t.Errorf("messages (-want +got):\n%s", diff)
	}
}

func TestAnEndedEpisodeKeepsItsTitleAndSeverity(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Hour)
	want(t, f.deliver(t, src, problem("Previous", "critical", "firing", start, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, src, problem("Previous", "critical", "resolved", start, start.Add(time.Minute))), http.StatusNoContent)
	between := f.clock.Now()
	f.clock.Advance(time.Minute)
	want(t, f.deliver(t, src, problem("Next", "info", "firing", start.Add(2*time.Minute), time.Time{})), http.StatusNoContent)

	query := "?" + url.Values{
		"since": {between.Add(-time.Hour).Format(time.RFC3339Nano)}, "until": {between.Format(time.RFC3339Nano)},
	}.Encode()
	first := decode[gen.Summary](t, p.send(t, http.MethodGet, p.path("summary")+query, nil), http.StatusOK)
	if len(first.Items) != 1 || first.Items[0].Title != "Previous" || first.Items[0].Severity != gen.Critical {
		t.Errorf("the summary of the first period = %+v", first.Items)
	}

	for range 4 {
		f.sendDue(t)
	}
	var heads []string
	for _, m := range f.telegram.sent() {
		lines := strings.SplitN(m, "\n", 3)
		heads = append(heads, lines[0]+" "+lines[1])
	}
	wanted := []string{
		"<b>New alert: critical</b> Previous", "<b>Resolved: critical</b> Previous", "<b>New alert: info</b> Next",
	}
	if diff := cmp.Diff(wanted, heads); diff != "" {
		t.Errorf("messages (-want +got):\n%s", diff)
	}
}

func TestEpisodesWithoutAMessageKeepTheirTitleAndSeverity(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Hour)
	for i, c := range []struct{ title, severity string }{{"Previous", "critical"}, {"Next", "info"}} {
		at := start.Add(time.Duration(i) * 10 * time.Minute)
		want(t, f.deliver(t, src, problem(c.title, c.severity, "firing", at, time.Time{})), http.StatusNoContent)
		want(t, f.deliver(t, src, problem(c.title, c.severity, "resolved", at, at.Add(time.Minute))), http.StatusNoContent)
	}
	f.holdAll(t)
	f.queueSummary(t, f.nextDay())
	m := summary.Message{OrganizationID: p.org}
	err := f.pool.QueryRow(t.Context(), "SELECT id, channel_id, period_start, period_end FROM summary_messages").
		Scan(&m.ID, &m.ChannelID, &m.Since, &m.Until)
	if err != nil {
		t.Fatal(err)
	}
	_, episodes, err := summary.Unsent(t.Context(), f.pool, m)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, e := range episodes {
		got = append(got, e.Title+" "+e.Severity)
	}
	if diff := cmp.Diff([]string{"Previous critical", "Next info"}, got); diff != "" {
		t.Errorf("episodes without a message (-want +got):\n%s", diff)
	}
}

func TestReplayedAndOvertakenMessagesOfUptimeKuma(t *testing.T) {
	t.Parallel()
	type message struct {
		status int
		minute int
	}
	for name, c := range map[string]struct {
		messages []message
		endings  []string
	}{
		"the same down and up again": {[]message{{down, 0}, {up, 1}, {down, 0}, {up, 1}}, []string{"resolved"}},
		"a down at the time of up":   {[]message{{down, 0}, {up, 1}, {down, 1}}, []string{"resolved"}},
		"an up overtook its down":    {[]message{{up, 1}, {down, 0}}, []string{"resolved"}},
		"a down older than the up":   {[]message{{down, 0}, {up, 2}, {down, 1}}, []string{"resolved"}},
		"a down between two ups":     {[]message{{down, 0}, {up, 3}, {up, 1}, {down, 2}}, []string{"resolved"}},
		"a down after the last up":   {[]message{{down, 0}, {up, 1}, {down, 2}}, []string{"open", "resolved"}},
		"the up twice":               {[]message{{down, 0}, {up, 1}, {up, 1}, {down, 0}}, []string{"resolved"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			p := f.signIn(t, ada)
			src := p.source(t, "uptime_kuma", false)
			start := f.clock.Now().Add(-time.Hour)
			for _, m := range c.messages {
				f.clock.Advance(12 * time.Second)
				want(t, f.deliver(t, src, kuma(m.status, start.Add(time.Duration(m.minute)*time.Minute))), http.StatusNoContent)
			}
			if diff := cmp.Diff(c.endings, endings(only(t, p, ""))); diff != "" {
				t.Errorf("episodes (-want +got):\n%s", diff)
			}
		})
	}
}

func TestDownWithoutATime(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "uptime_kuma", false)
	want(t, f.deliver(t, src, kuma(down, f.clock.Now().Add(-time.Hour))), http.StatusNoContent)
	want(t, f.deliver(t, src, kuma(up, f.clock.Now().Add(time.Hour))), http.StatusNoContent)
	f.clock.Advance(12 * time.Second)
	want(t, f.deliver(t, src, kuma(down, time.Time{})), http.StatusNoContent)
	if a := only(t, p, ""); a.State != gen.AlertStateOpen {
		t.Errorf("state = %s", a.State)
	}
}

// The clock of Uptime Kuma was an hour ahead and is set right. A Down then has an earlier time than
// the last Up. It opens nothing for a few minutes only.
func TestClockOfUptimeKumaSetBack(t *testing.T) {
	t.Parallel()
	for name, byHand := range map[string]bool{"resolved by up": false, "resolved by hand": true} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			p := f.signIn(t, ada)
			src := p.source(t, "uptime_kuma", false)
			send := func(status int, at time.Time) {
				t.Helper()
				want(t, f.deliver(t, src, kuma(status, at)), http.StatusNoContent)
			}
			ahead := f.clock.Now().Add(time.Hour)
			send(down, ahead)
			send(up, ahead.Add(time.Minute))
			before := []string{"resolved"}
			if byHand {
				send(down, ahead.Add(2*time.Minute))
				a := only(t, p, "")
				want(t, p.send(t, http.MethodPost, p.path("alerts", a.Id.String(), "resolve"), nil), http.StatusOK)
				before = []string{"manual", "resolved"}
			}

			f.clock.Advance(time.Minute)
			send(down, f.clock.Now())
			if diff := cmp.Diff(before, endings(only(t, p, ""))); diff != "" {
				t.Fatalf("right after the up (-want +got):\n%s", diff)
			}
			f.clock.Advance(5 * time.Minute)
			start := f.clock.Now()
			send(down, start)
			opened := append([]string{"open"}, before...)
			if diff := cmp.Diff(opened, endings(only(t, p, ""))); diff != "" {
				t.Fatalf("after the window (-want +got):\n%s", diff)
			}

			// Its up resolves it, and a copy of both opens nothing again.
			f.clock.Advance(time.Minute)
			end := f.clock.Now()
			send(up, end)
			resolved := append([]string{"resolved"}, before...)
			if diff := cmp.Diff(resolved, endings(only(t, p, ""))); diff != "" {
				t.Fatalf("after its up (-want +got):\n%s", diff)
			}
			f.clock.Advance(12 * time.Second)
			send(down, start)
			send(up, end)
			if diff := cmp.Diff(resolved, endings(only(t, p, ""))); diff != "" {
				t.Errorf("after a copy of both (-want +got):\n%s", diff)
			}
		})
	}
}

// A person resolves the alert that a Down from the clock that was ahead opened. The start stored
// for it must not hide the next Down until the clock has caught up.
func TestClockOfUptimeKumaSetBackAndResolvedByHand(t *testing.T) {
	t.Parallel()
	for name, steps := range map[string][]string{
		"an up, then by hand": {"up", "resolve"},
		"by hand, then an up": {"resolve", "up"},
		"by hand without up":  {"resolve"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			p := f.signIn(t, ada)
			src := p.source(t, "uptime_kuma", false)
			send := func(status int, at time.Time) {
				t.Helper()
				want(t, f.deliver(t, src, kuma(status, at)), http.StatusNoContent)
			}
			wantEndings := func(when string, wanted ...string) {
				t.Helper()
				if diff := cmp.Diff(wanted, endings(only(t, p, ""))); diff != "" {
					t.Fatalf("%s (-want +got):\n%s", when, diff)
				}
			}
			ahead := f.clock.Now().Add(time.Hour)
			send(down, ahead)
			for _, step := range steps {
				f.clock.Advance(time.Minute)
				if step == "up" {
					send(up, f.clock.Now())
					continue
				}
				a := only(t, p, "")
				want(t, p.send(t, http.MethodPost, p.path("alerts", a.Id.String(), "resolve"), nil), http.StatusOK)
			}

			f.clock.Advance(12 * time.Second)
			send(down, ahead)
			wantEndings("after a copy of the old down", "manual")
			f.clock.Advance(20 * time.Minute)
			send(down, ahead)
			wantEndings("after a late copy of the old down", "manual")
			send(down, f.clock.Now())
			wantEndings("after the next down", "open", "manual")
		})
	}
}

// Without an Up, a Down with an earlier time counts only a few minutes after the end by hand.
func TestDownRightAfterTheEndByHand(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "uptime_kuma", false)
	start := f.clock.Now()
	want(t, f.deliver(t, src, kuma(down, start.Add(time.Hour))), http.StatusNoContent)
	a := only(t, p, "")
	want(t, p.send(t, http.MethodPost, p.path("alerts", a.Id.String(), "resolve"), nil), http.StatusOK)

	f.clock.Advance(4 * time.Minute)
	want(t, f.deliver(t, src, kuma(down, f.clock.Now())), http.StatusNoContent)
	if diff := cmp.Diff([]string{"manual"}, endings(only(t, p, ""))); diff != "" {
		t.Fatalf("within the window (-want +got):\n%s", diff)
	}
	f.clock.Advance(time.Minute)
	want(t, f.deliver(t, src, kuma(down, f.clock.Now())), http.StatusNoContent)
	if diff := cmp.Diff([]string{"open", "manual"}, endings(only(t, p, ""))); diff != "" {
		t.Errorf("after the window (-want +got):\n%s", diff)
	}
}

// The request to judge a problem waits when the end of a later one arrives, which replaces the
// content of the alert. The model must not judge that content for the problem before.
func TestNoJudgmentOfTheContentOfALaterProblem(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	start := f.clock.Now().Add(-time.Hour)
	want(t, f.deliver(t, src, problem("A", "critical", "firing", start, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, src, problem("A", "critical", "resolved", start, f.clock.Now())), http.StatusNoContent)
	f.clock.Advance(time.Minute)
	started := f.clock.Now()
	f.clock.Advance(time.Minute)
	want(t, f.deliver(t, src, problem("B", "warning", "resolved", started, f.clock.Now())), http.StatusNoContent)

	f.judgeDue(t)
	var judgments int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM judgments").Scan(&judgments); err != nil {
		t.Fatal(err)
	}
	if judgments != 0 {
		t.Errorf("judgments = %d", judgments)
	}
}

// Alertmanager reports the end of a later problem whose start did not arrive.
func TestEndOfALaterProblemWithoutItsStart(t *testing.T) {
	t.Parallel()
	for _, ending := range []string{"resolved", "manual", "stale"} {
		t.Run(ending, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			p, src := f.board(t)
			start := f.clock.Now().Add(-time.Hour)
			want(t, f.deliver(t, src, problem("A", "critical", "firing", start, time.Time{})), http.StatusNoContent)
			switch ending {
			case "resolved":
				want(t, f.deliver(t, src, problem("A", "critical", "resolved", start, f.clock.Now())), http.StatusNoContent)
			case "manual":
				a := only(t, p, "")
				want(t, p.send(t, http.MethodPost, p.path("alerts", a.Id.String(), "resolve"), nil), http.StatusOK)
			case "stale":
				f.clock.Advance(25 * time.Hour)
				f.check(t)
			}
			for range 2 {
				f.sendDue(t)
			}
			before := only(t, p, "")

			f.clock.Advance(time.Minute)
			started := f.clock.Now()
			f.clock.Advance(time.Minute)
			end := problem("B", "warning", "resolved", started, f.clock.Now())
			want(t, f.deliver(t, src, end), http.StatusNoContent)
			want(t, f.deliver(t, src, end), http.StatusNoContent)
			want(t, f.deliver(t, src, problem("B", "warning", "firing", started, time.Time{})), http.StatusNoContent)

			a := only(t, p, "")
			if diff := cmp.Diff([]string{"resolved", ending}, endings(a)); diff != "" {
				t.Errorf("episodes (-want +got):\n%s", diff)
			}
			if a.State != gen.AlertStateResolved || a.Title != "B" || a.Revision != before.Revision+1 {
				t.Errorf("alert = %s %q, revision %d after %d", a.State, a.Title, a.Revision, before.Revision)
			}
			f.sendDue(t)
			for _, m := range f.telegram.sent() {
				if strings.Contains(m, "\nB\n") {
					t.Errorf("a message about B: %q", m)
				}
			}
		})
	}
}
