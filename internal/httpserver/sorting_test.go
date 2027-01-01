// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// named is one alert of Alertmanager with a title of its own.
func named(title, status, description string, started time.Time) map[string]any {
	return map[string]any{"version": "4", "alerts": []any{map[string]any{
		"status": status, "fingerprint": title, "startsAt": started, "endsAt": started.Add(4 * time.Minute),
		"labels":      map[string]string{"alertname": title, "severity": "critical"},
		"annotations": map[string]string{"description": description},
	}}}
}

// titles returns the titles that the messages name, in the order they were sent.
func titles(messages []string) []string {
	out := []string{}
	for _, m := range messages {
		lines := strings.Split(m, "\n")
		head := "opened "
		if strings.HasPrefix(lines[0], "<b>Resolved") {
			head = "resolved "
		}
		out = append(out, head+lines[1])
	}
	return out
}

func (f *fixture) wantSent(t *testing.T, want ...string) {
	t.Helper()
	got := titles(f.telegram.sent())
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("messages = %q, want %q", got, want)
	}
}

// board is a signed-in person with a channel and a source that sends messages.
func (f *fixture) board(t *testing.T) (*person, gen.SourceSecret) {
	t.Helper()
	p := f.signIn(t, ada)
	p.channel(t)
	return p, p.source(t, "alertmanager", true)
}

func (p *person) alertNamed(t *testing.T, title string) gen.Alert {
	t.Helper()
	for _, a := range p.alerts(t, "") {
		if a.Title == title {
			return a
		}
	}
	t.Fatalf("no alert %q", title)
	return gen.Alert{}
}

func (p *person) token(t *testing.T, scope string) string {
	t.Helper()
	return decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"),
		map[string]any{"name": "Model " + scope, "scope": scope}), http.StatusCreated).Value
}

func verdict(revision int64, needsPerson bool) map[string]any {
	return map[string]any{
		"revision": revision, "relevant": true, "needs_person": needsPerson, "auto_resolvable": false,
		"flapping": false, "reason": "Reason of the external model.",
	}
}

func (f *fixture) write(t *testing.T, p *person, id uuid.UUID, token string, body any) gen.Judgment {
	t.Helper()
	return decode[gen.Judgment](t, f.send(t, call{
		method: http.MethodPost, path: p.path("alerts", id.String(), "judgments"), bearer: token, body: body,
	}), http.StatusOK)
}

func TestSortingSendsWhatNeedsAPerson(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	for _, title := range []string{"serious", "harmless"} {
		want(t, f.deliver(t, src, named(title, "firing", "text of "+title, start)), http.StatusNoContent)
	}
	// A message waits for the model.
	f.sendDue(t)
	f.wantSent(t)
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened serious")

	harmless, serious := p.alertNamed(t, "harmless"), p.alertNamed(t, "serious")
	if harmless.Grouping == nil || harmless.Grouping.NeedsPerson || serious.Grouping == nil || !serious.Grouping.NeedsPerson {
		t.Fatal("current judgments missing from board")
	}
	if !strings.Contains(f.telegram.sent()[0], serious.Judgments[0].Reason) {
		t.Error("missing reason in immediate message")
	}
	if len(harmless.Judgments) != 1 {
		t.Fatalf("judgments = %+v", harmless.Judgments)
	}
	j := harmless.Judgments[0]
	// The number 99 names no alert and is dropped.
	if j.NeedsPerson || !j.Relevant || !j.AutoResolvable || j.Judge.Kind != gen.Builtin || j.Judge.Name != "test-model" ||
		j.Revision != 1 || !slices.Equal(j.RelatedAlertIds, []uuid.UUID{serious.Id}) {
		t.Errorf("judgment = %+v", j)
	}
	if detail := p.alert(t, harmless.Id); len(detail.Judgments) != 1 {
		t.Errorf("detail = %+v", detail.Judgments)
	}

	// Held also after the time a message waits, and no "resolved" message.
	f.clock.Advance(2 * time.Minute)
	for _, title := range []string{"serious", "harmless"} {
		want(t, f.deliver(t, src, named(title, "resolved", "text of "+title, start)), http.StatusNoContent)
	}
	f.sendDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened serious", "resolved serious")

	got := decode[gen.Summary](t, p.send(t, http.MethodGet, p.path("summary"), nil), http.StatusOK)
	if got.Counts != (gen.SummaryCounts{Opened: 2, Resolved: 2, NotSent: 1}) || len(got.Items) != 2 {
		t.Fatalf("summary = %+v", got)
	}
	for _, item := range got.Items {
		if item.Sent != (item.Title == "serious") || item.Ending == nil || *item.Ending != gen.EndingResolved || len(item.Judgments) != 1 {
			t.Errorf("item = %+v", item)
		}
	}
	// A repeat and an end cause no call.
	if n := f.model.calls(); n != 2 {
		t.Errorf("calls = %d, want 2", n)
	}
	for _, secretText := range []string{modelKey, "text of harmless", "Reason of the model."} {
		if strings.Contains(f.log.String(), secretText) {
			t.Errorf("the log holds %q", secretText)
		}
	}
	for _, field := range []string{`"input_tokens":100`, `"result":"ok"`} {
		if !strings.Contains(f.log.String(), field) {
			t.Errorf("the log misses %s", field)
		}
	}
}

func TestSortingFailsOpen(t *testing.T) {
	t.Parallel()
	valid := `{"relevant":true,"needs_person":false,"auto_resolvable":false,"fixable":true,"fix_reason":"Wrong port.","flapping":false,"reason":"r","related":"[]"}`
	for name, tc := range map[string]struct {
		change func(*modelStub)
		budget int64
		result string
	}{
		"provider error":  {change: func(m *modelStub) { m.status = http.StatusInternalServerError }, result: "failed"},
		"wrong key":       {change: func(m *modelStub) { m.status = http.StatusUnauthorized }, result: "failed"},
		"timeout":         {change: func(m *modelStub) { m.slow = true }, result: "failed"},
		"not JSON":        {change: func(m *modelStub) { m.content = "It is fine." }, result: "invalid"},
		"in a code fence": {change: func(m *modelStub) { m.content = "```json\n" + valid + "\n```" }, result: "invalid"},
		"unknown field":   {change: func(m *modelStub) { m.content = strings.Replace(valid, "{", `{"x":1,`, 1) }, result: "invalid"},
		"missing field":   {change: func(m *modelStub) { m.content = `{"needs_person":false}` }, result: "invalid"},
		"two objects":     {change: func(m *modelStub) { m.content = valid + valid }, result: "invalid"},
		"text for a bool": {change: func(m *modelStub) { m.content = strings.Replace(valid, "false", `"false"`, 1) }, result: "invalid"},
		"field twice": {change: func(m *modelStub) {
			m.content = strings.Replace(valid, `"needs_person":false`, `"needs_person":true,"needs_person":false`, 1)
		}, result: "invalid"},
		"field twice in another spelling": {change: func(m *modelStub) {
			m.content = strings.Replace(valid, `"needs_person":false`, `"needs_person":true,"Needs_Person":false`, 1)
		}, result: "invalid"},
		"field in another spelling": {change: func(m *modelStub) { m.content = strings.Replace(valid, "needs_person", "Needs_Person", 1) }, result: "invalid"},
		"no reason":                 {change: func(m *modelStub) { m.content = strings.Replace(valid, `"r"`, `""`, 1) }, result: "invalid"},
		"missing fixability":        {change: func(m *modelStub) { m.content = strings.Replace(valid, `"fixable":true,`, "", 1) }, result: "invalid"},
		"blank fix reason":          {change: func(m *modelStub) { m.content = strings.Replace(valid, "Wrong port.", " ", 1) }, result: "invalid"},
		"used-up budget":            {change: func(*modelStub) {}, budget: 4095, result: "budget_exceeded"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newSortingFixture(t)
			p, src := f.board(t)
			f.model.set(tc.change)
			if tc.budget > 0 {
				f.budget = tc.budget
			}
			want(t, f.deliver(t, src, named("harmless", "firing", "secret text", f.clock.Now())), http.StatusNoContent)
			f.judgeDue(t)
			f.sendDue(t)
			f.wantSent(t, "opened harmless")
			if j := p.alertNamed(t, "harmless").Judgments; len(j) != 0 {
				t.Errorf("judgments = %+v", j)
			}
			// Not repeated for this revision.
			calls := f.model.calls()
			f.clock.Advance(time.Hour)
			f.judgeDue(t)
			if f.model.calls() != calls || (tc.budget > 0 && calls != 0) {
				t.Errorf("calls = %d, then %d", calls, f.model.calls())
			}
			log := f.log.String()
			if !strings.Contains(log, `"result":"`+tc.result+`"`) {
				t.Errorf("no result %s in the log", tc.result)
			}
			if name == "provider error" {
				for _, field := range []string{`"level":"WARN"`, `"organization_id":"` + p.org.String() + `"`, `"error":"provider rejected request"`} {
					if !strings.Contains(log, field) {
						t.Errorf("missing warning field %s", field)
					}
				}
			}
			if strings.Contains(log, f.models.Config.Operator.Model.Endpoint) || strings.Contains(log, modelKey) || strings.Contains(log, "secret text") {
				t.Errorf("the log holds the key or the alert: %s", log)
			}
		})
	}
}

func TestSortingWithoutAWorkerSendsAfterTheWait(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	want(t, f.deliver(t, src, named("harmless", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.clock.Advance(50 * time.Second)
	f.sendDue(t)
	f.wantSent(t)
	// Changes in quick succession do not extend the wait.
	want(t, f.deliver(t, src, named("harmless", "firing", "more", f.clock.Now())), http.StatusNoContent)
	f.clock.Advance(11 * time.Second)
	f.sendDue(t)
	f.wantSent(t, "opened harmless")
	// A judgment that comes too late holds nothing back, and a sent message stays sent.
	f.judgeDue(t)
	var state string
	if err := f.pool.QueryRow(t.Context(), "SELECT state FROM notifications").Scan(&state); err != nil || state != "sent" {
		t.Errorf("state = %q, %v", state, err)
	}
}

func TestSortingHeartbeatsAreNotJudged(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	hb := p.heartbeat(t, "harmless")
	ping := strings.TrimPrefix(hb.PingUrl, apiURL)
	want(t, f.do(t, http.MethodPost, ping, nil), http.StatusNoContent)
	f.clock.Advance(2 * time.Minute)
	f.check(t)
	f.sendDue(t)
	f.wantSent(t, "opened harmless")
	f.judgeDue(t)
	if n := f.model.calls(); n != 0 {
		t.Errorf("calls = %d", n)
	}
}

func TestSortingJudgesAChangeAgain(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	start := f.clock.Now()
	deliver := func(description string) {
		t.Helper()
		want(t, f.deliver(t, src, named("harmless", "firing", description, start)), http.StatusNoContent)
	}
	deliver("one")
	f.judgeDue(t)
	f.clock.Advance(time.Hour)
	// A new "last seen" is no change.
	deliver("one")
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t)

	// The new content is judged again, and now it needs a person: the held message goes out.
	f.model.set(func(m *modelStub) {
		m.content = `{"relevant":true,"needs_person":true,"auto_resolvable":false,"fixable":true,"fix_reason":"Wrong port.","flapping":false,"reason":"worse","related":"[]"}`
	})
	deliver("two")
	f.sendDue(t)
	f.wantSent(t)
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened harmless")
	if j := p.alertNamed(t, "harmless").Judgments; len(j) != 1 || j[0].Reason != "worse" || j[0].Revision != 2 {
		t.Errorf("judgments = %+v", j)
	}
	if n := f.model.calls(); n != 2 {
		t.Errorf("calls = %d, want 2", n)
	}
}

func TestSortingFailedJudgmentOfAChangeSends(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	start := f.clock.Now()
	want(t, f.deliver(t, src, named("harmless", "firing", "one", start)), http.StatusNoContent)
	f.judgeDue(t)
	f.model.set(func(m *modelStub) { m.status = http.StatusBadGateway })
	want(t, f.deliver(t, src, named("harmless", "firing", "two", start)), http.StatusNoContent)
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened harmless")
}

func TestSortingIgnoresTheAnswerForAnOldRevision(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	start := f.clock.Now()
	want(t, f.deliver(t, src, named("harmless", "firing", "one", start)), http.StatusNoContent)
	f.model.set(func(m *modelStub) {
		m.during = func() { f.deliver(t, src, named("harmless", "firing", "two", start)) }
	})
	f.judgeDue(t)
	if j := p.alertNamed(t, "harmless").Judgments; len(j) != 0 {
		t.Fatalf("judgments of the old revision = %+v", j)
	}
	f.sendDue(t)
	f.wantSent(t)
	f.judgeDue(t)
	if j := p.alertNamed(t, "harmless").Judgments; len(j) != 1 || j[0].Revision != 2 {
		t.Errorf("judgments = %+v", j)
	}
}

func TestSortingAnAlertThatEndsBeforeItsJudgment(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	start := f.clock.Now().Add(-time.Minute)
	for _, title := range []string{"serious", "harmless"} {
		want(t, f.deliver(t, src, named(title, "firing", "", start)), http.StatusNoContent)
		want(t, f.deliver(t, src, named(title, "resolved", "", start)), http.StatusNoContent)
	}
	f.judgeDue(t)
	f.sendDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened serious", "resolved serious")
	f.clock.Advance(time.Hour)
	f.sendDue(t)
	f.wantSent(t, "opened serious", "resolved serious")
}

func TestSortingKeepsTheSwitchOfASource(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	src := p.source(t, "alertmanager", false)
	want(t, f.deliver(t, src, named("serious", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.judgeDue(t)
	a := p.alertNamed(t, "serious")
	f.write(t, p, a.Id, p.token(t, "judge"), verdict(a.Revision, true))
	f.clock.Advance(time.Hour)
	f.sendDue(t)
	f.wantSent(t)
	got := decode[gen.Summary](t, p.send(t, http.MethodGet, p.path("summary"), nil), http.StatusOK)
	if got.Counts.NotSent != 1 || len(got.Items) != 1 {
		t.Fatalf("summary = %+v", got)
	}
	if item := got.Items[0]; item.AlertId != a.Id || item.Sent || len(item.Judgments) != 2 {
		t.Errorf("item = %+v", item)
	}
}

func TestExternalJudgments(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	token := p.token(t, "judge")
	start := f.clock.Now()
	fire := func(title string) gen.Alert {
		t.Helper()
		want(t, f.deliver(t, src, named(title, "firing", "", start)), http.StatusNoContent)
		return p.alertNamed(t, title)
	}

	// It cannot hold a message back.
	waiting := fire("harmless waiting")
	j := f.write(t, p, waiting.Id, token, verdict(1, false))
	if j.Judge.Kind != gen.ApiToken || j.Judge.Name != "Model judge" {
		t.Errorf("judge = %+v", j.Judge)
	}
	f.clock.Advance(2 * time.Minute)
	f.sendDue(t)
	f.wantSent(t, "opened harmless waiting")

	// It releases a held one.
	held := fire("harmless held")
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened harmless waiting")
	f.write(t, p, held.Id, token, verdict(1, true))
	f.sendDue(t)
	f.wantSent(t, "opened harmless waiting", "opened harmless held")

	// It wins over a later "no" of the built-in model.
	early := fire("harmless early")
	f.write(t, p, early.Id, token, verdict(1, true))
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened harmless waiting", "opened harmless held", "opened harmless early")

	// A second judgment of the token replaces the first.
	second := verdict(1, false)
	second["reason"], second["related_alert_ids"] = "Second.", []uuid.UUID{held.Id, held.Id, early.Id}
	f.write(t, p, early.Id, token, second)
	got := p.alert(t, early.Id).Judgments
	if len(got) != 2 || got[0].Reason != "Second." || !slices.Equal(got[0].RelatedAlertIds, []uuid.UUID{held.Id}) || got[1].Judge.Kind != gen.Builtin {
		t.Errorf("judgments = %+v", got)
	}
}

func TestTokenScopes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	other := f.signIn(t, grace)
	want(t, f.deliver(t, src, named("serious", "firing", "", f.clock.Now())), http.StatusNoContent)
	a := p.alertNamed(t, "serious")
	want(t, f.deliver(t, other.source(t, "alertmanager", false), named("theirs", "firing", "", f.clock.Now())), http.StatusNoContent)
	theirs := other.alertNamed(t, "theirs")

	read, judge := p.token(t, "read"), p.token(t, "judge")
	path := p.path("alerts", a.Id.String(), "judgments")
	post := func(token, path string, body any) int {
		t.Helper()
		return f.send(t, call{method: http.MethodPost, path: path, bearer: token, body: body}).Code
	}
	foreign := verdict(1, true)
	foreign["related_alert_ids"] = []uuid.UUID{theirs.Id}
	missing := verdict(1, true)
	delete(missing, "needs_person")
	long := verdict(1, true)
	long["reason"] = strings.Repeat("x", 501)
	for name, tc := range map[string]struct {
		got, want int
	}{
		"read writes":           {post(read, path, verdict(1, true)), http.StatusForbidden},
		"session writes":        {p.send(t, http.MethodPost, path, verdict(1, true)).Code, http.StatusForbidden},
		"nobody writes":         {post("", path, verdict(1, true)), http.StatusUnauthorized},
		"another organization":  {post(judge, other.path("alerts", theirs.Id.String(), "judgments"), verdict(1, true)), http.StatusNotFound},
		"an alert of another":   {post(judge, p.path("alerts", theirs.Id.String(), "judgments"), verdict(1, true)), http.StatusNotFound},
		"a related of another":  {post(judge, path, foreign), http.StatusBadRequest},
		"a missing field":       {post(judge, path, missing), http.StatusBadRequest},
		"a long reason":         {post(judge, path, long), http.StatusBadRequest},
		"an old revision":       {post(judge, path, verdict(7, true)), http.StatusConflict},
		"judge resolves":        {post(judge, p.path("alerts", a.Id.String(), "resolve"), nil), http.StatusForbidden},
		"judge reads":           {f.send(t, call{method: http.MethodGet, path: p.path("alerts", a.Id.String()), bearer: judge}).Code, http.StatusOK},
		"judge reads a summary": {f.send(t, call{method: http.MethodGet, path: p.path("summary"), bearer: judge}).Code, http.StatusOK},
		"read reads a summary":  {f.send(t, call{method: http.MethodGet, path: p.path("summary"), bearer: read}).Code, http.StatusOK},
		"an unknown scope":      {p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "x", "scope": "write"}).Code, http.StatusBadRequest},
	} {
		if tc.got != tc.want {
			t.Errorf("%s = %d, want %d", name, tc.got, tc.want)
		}
	}
	listed := decode[gen.TokenList](t, p.send(t, http.MethodGet, p.path("tokens"), nil), http.StatusOK)
	if listed.Items[0].Scope != gen.TokenScopeRead || listed.Items[1].Scope != gen.TokenScopeJudge {
		t.Errorf("tokens = %+v", listed.Items)
	}
	plain := decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "plain"}), http.StatusCreated)
	if plain.Token.Scope != gen.TokenScopeRead {
		t.Errorf("default scope = %s", plain.Token.Scope)
	}
}

func TestSortingTwoWorkers(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	for _, title := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"} {
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Go(func() {
			for range 2 {
				if err := f.judge.JudgeDue(t.Context()); err != nil {
					t.Error(err)
				}
			}
		})
	}
	wg.Wait()
	if n := f.model.calls(); n != 12 {
		t.Errorf("calls = %d, want one for each of 12 requests", n)
	}
}

func TestBudgetPerOrganizationAndDay(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	other := f.signIn(t, grace)
	otherSrc := other.source(t, "alertmanager", false)
	f.budget = 20_000
	f.model.set(func(m *modelStub) { m.tokens = 15_000 })
	fire := func(s gen.SourceSecret, title string) {
		t.Helper()
		want(t, f.deliver(t, s, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
		f.judgeDue(t)
	}
	judged := func(who *person, title string) bool { return len(who.alertNamed(t, title).Judgments) == 1 }

	fire(src, "harmless 1")
	fire(src, "harmless 2")
	if !judged(p, "harmless 1") || judged(p, "harmless 2") {
		t.Fatal("the budget holds for one call")
	}
	fire(otherSrc, "harmless of another")
	if !judged(other, "harmless of another") {
		t.Error("the budget counts per organization")
	}
	// ai-go uses the real UTC clock. Move the populated rows to yesterday.
	for _, query := range []string{"UPDATE ai_subject_totals SET day=day-1", "UPDATE ai_reservations SET day=day-1"} {
		if _, err := f.pool.Exec(t.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	fire(src, "harmless 3")
	if !judged(p, "harmless 3") {
		t.Error("a new day starts at 0")
	}
}

// usage is what is booked for all organizations and days.
func (f *fixture) usage(t *testing.T) (tokens, calls int64) {
	t.Helper()
	err := f.pool.QueryRow(t.Context(), "SELECT coalesce(sum(coalesce(input_tokens + output_tokens,estimate)), 0)::bigint, count(*) FROM ai_reservations").Scan(&tokens, &calls)
	if err != nil {
		t.Fatal(err)
	}
	return tokens, calls
}

func TestBudgetCountsTheInput(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	f.budget = 20_000
	body := named("harmless", "firing", "", f.clock.Now())
	labels := body["alerts"].([]any)[0].(map[string]any)["labels"].(map[string]string)
	for i := range 40 {
		labels["label_"+strconv.Itoa(i)] = strings.Repeat("x", 500)
	}
	want(t, f.deliver(t, src, body), http.StatusNoContent)
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened harmless")
	if tokens, _ := f.usage(t); f.model.calls() != 0 || tokens != 0 {
		t.Errorf("calls = %d, booked = %d, want none", f.model.calls(), tokens)
	}
}

// A call that runs holds its tokens, and the reported usage replaces them.
func TestBudgetOfCallsAtTheSameTime(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	f.budget = 12_000
	fire := func(title string) {
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
		f.judgeDue(t)
	}
	f.model.set(func(m *modelStub) { m.during = func() { fire("harmless 2") } })
	fire("harmless 1")
	if n := f.model.calls(); n != 1 {
		t.Fatalf("calls = %d, want 1: the second has no room beside the first", n)
	}
	if tokens, calls := f.usage(t); tokens != 100 || calls != 1 {
		t.Errorf("booked = %d in %d calls, want 100 in 1", tokens, calls)
	}
	fire("harmless 3")
	if n := f.model.calls(); n != 2 {
		t.Errorf("calls = %d, want 2: the first freed what it did not use", n)
	}
}

func TestBudgetKeepsUnknownUsage(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	_, src := f.board(t)
	f.budget = 12_000
	f.model.set(func(m *modelStub) { m.status = http.StatusInternalServerError })
	want(t, f.deliver(t, src, named("harmless", "firing", "", f.clock.Now())), http.StatusNoContent)
	f.judgeDue(t)
	if tokens, calls := f.usage(t); f.model.calls() != 1 || tokens <= 0 || calls != 1 {
		t.Errorf("sent = %d, booked = %d in %d calls, want one pending charge", f.model.calls(), tokens, calls)
	}
}

func TestSortingEndsWithActivation(t *testing.T) {
	t.Parallel()
	for _, stage := range []string{"before intake", "before dispatch", "during call"} {
		t.Run(stage, func(t *testing.T) {
			t.Parallel()
			f := newSortingFixture(t)
			p, src := f.board(t)
			path := p.path("model-settings", "activation")
			disable := func() { want(t, p.send(t, http.MethodPut, path, gen.ModelActivation{}), 204) }
			if stage == "before intake" {
				disable()
			}
			want(t, f.deliver(t, src, named("harmless", "firing", "", f.clock.Now())), 204)
			calls := 0
			switch stage {
			case "before intake":
				f.sendDue(t)
			case "before dispatch":
				disable()
				v := decode[gen.ModelSettings](t, p.send(t, http.MethodGet, p.path("model-settings"), nil), 200)
				want(t, p.send(t, http.MethodPut, path, gen.ModelActivation{Enabled: true, Selection: v.Selection}), 204)
			case "during call":
				calls = 1
				f.model.set(func(m *modelStub) { m.during = disable })
			}
			f.judgeDue(t)
			f.sendDue(t)
			f.wantSent(t, "opened harmless")
			if f.model.calls() != calls || len(p.alertNamed(t, "harmless").Judgments) != 0 {
				t.Fatal("obsolete activation authorized a call or judgment")
			}
		})
	}
}

func TestGroupingUsesAllCurrentJudges(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now()
	deliver := func(title, state, description string, since time.Time) gen.Alert {
		t.Helper()
		want(t, f.deliver(t, src, named(title, state, description, since)), http.StatusNoContent)
		return p.alertNamed(t, title)
	}
	first := deliver("first", "firing", "one", start)
	target := deliver("target", "firing", "", start)
	token := p.token(t, "judge")
	v := verdict(first.Revision, true)
	v["related_alert_ids"] = []uuid.UUID{target.Id}
	f.write(t, p, first.Id, token, v)
	if g := p.alertNamed(t, "first").Grouping; g == nil || !g.External || !slices.Equal(g.RelatedAlertIds, []uuid.UUID{target.Id}) {
		t.Fatalf("missing current cause: %+v", g)
	}
	list := toolValue[gen.AlertList](t, f, p.token(t, "read"), "list_alerts", nil)
	if !slices.ContainsFunc(list.Items, func(item gen.Alert) bool {
		return item.Id == first.Id && item.Grouping == nil && len(item.Judgments) == 1
	}) {
		t.Fatal("MCP should return the judged alert without board grouping")
	}
	f.clock.Advance(10 * time.Minute)
	want(t, f.deliver(t, src, named("target", "resolved", "", start)), http.StatusNoContent)
	f.clock.Advance(time.Hour)
	deliver("target", "firing", "", f.clock.Now())
	if g := p.alertNamed(t, "first").Grouping; g == nil || len(g.RelatedAlertIds) != 0 {
		t.Fatalf("linked a later episode: %+v", g)
	}
	for range 10 {
		f.write(t, p, first.Id, p.token(t, "judge"), verdict(first.Revision, false))
	}
	got := p.alertNamed(t, "first")
	if len(got.Judgments) != 10 || got.Grouping == nil || !got.Grouping.NeedsPerson || !got.Grouping.Disputed {
		t.Fatalf("lost the oldest vote: %+v", got.Grouping)
	}
	if updated := deliver("first", "firing", "two", start); updated.Grouping != nil || len(updated.Judgments) == 0 {
		t.Fatal("a revision must keep the history and clear grouping")
	}
}

func TestGroupingAfterRevocation(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, src := f.board(t)
	start := f.clock.Now()
	fire := func(src gen.SourceSecret, owner *person, title string) gen.Alert {
		t.Helper()
		want(t, f.deliver(t, src, named(title, "firing", "", start)), http.StatusNoContent)
		return owner.alertNamed(t, title)
	}
	first := fire(src, p, "first")
	target := fire(src, p, "target")
	created := decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "old", "scope": "judge"}), http.StatusCreated)
	v := verdict(first.Revision, true)
	v["related_alert_ids"] = []uuid.UUID{target.Id}
	f.write(t, p, first.Id, created.Value, v)
	want(t, p.send(t, http.MethodDelete, p.path("tokens", created.Token.Id.String()), nil), http.StatusNoContent)
	want(t, f.send(t, call{method: http.MethodPost, path: p.path("alerts", first.Id.String(), "judgments"), bearer: created.Value, body: verdict(first.Revision, false)}), http.StatusUnauthorized)
	got := p.alertNamed(t, "first")
	if len(got.Judgments) != 1 || !got.Judgments[0].NeedsPerson || got.Grouping == nil || !got.Grouping.NeedsPerson || !slices.Equal(got.Grouping.RelatedAlertIds, []uuid.UUID{target.Id}) {
		t.Fatal("revocation changed history or grouping")
	}
	f.clock.Advance(time.Minute)
	for range 11 {
		f.write(t, p, first.Id, p.token(t, "judge"), verdict(first.Revision, false))
	}
	got = p.alertNamed(t, "first")
	g := got.Grouping
	if len(got.Judgments) != 10 || slices.ContainsFunc(got.Judgments, func(j gen.Judgment) bool { return j.NeedsPerson }) || g == nil || !g.NeedsPerson || !g.Disputed || !g.External || !g.Relevant || g.RelatedAlertIds == nil || len(g.RelatedAlertIds) != 0 {
		t.Fatalf("grouping outside history = %+v", g)
	}
	t.Logf("history: %d nonurgent, grouping: %+v", len(got.Judgments), g)
	active := p.token(t, "judge")
	for _, title := range []string{"second", "closed", "unrequested"} {
		a := fire(src, p, title)
		f.write(t, p, a.Id, active, verdict(a.Revision, false))
	}
	want(t, f.deliver(t, src, named("closed", "resolved", "", start)), http.StatusNoContent)
	other := f.signIn(t, grace)
	foreign := fire(other.source(t, "alertmanager", true), other, "foreign")
	f.write(t, other, foreign.Id, other.token(t, "judge"), verdict(foreign.Revision, true))
	q := sqlcgen.New(f.pool)
	episode := func(owner *person, a gen.Alert) uuid.UUID {
		t.Helper()
		e, err := q.LatestEpisode(t.Context(), sqlcgen.LatestEpisodeParams{OrganizationID: owner.org, AlertID: a.Id})
		if err != nil {
			t.Fatal(err)
		}
		return e.ID
	}
	second := p.alertNamed(t, "second")
	ids := []uuid.UUID{episode(p, first), episode(p, second), episode(p, target), episode(p, p.alertNamed(t, "closed")), episode(other, foreign)}
	rows, err := q.CurrentJudgments(t.Context(), sqlcgen.CurrentJudgmentsParams{OrganizationID: p.org, EpisodeIds: ids})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%d requested episodes, %d rows", len(ids), len(rows))
	expected := map[uuid.UUID]int64{ids[0]: first.Revision, ids[1]: second.Revision}
	for _, row := range rows {
		if rev, ok := expected[row.EpisodeID]; !ok || rev != row.Revision {
			t.Fatalf("unexpected or repeated key: %+v", row)
		}
		delete(expected, row.EpisodeID)
	}
	if len(expected) != 0 {
		t.Fatalf("missing rows: %v", expected)
	}
}

func TestGroupingAgreement(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	fire := func(title string) gen.Alert {
		t.Helper()
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), http.StatusNoContent)
		return p.alertNamed(t, title)
	}
	first := fire("harmless")
	f.judgeDue(t)
	active := p.token(t, "judge")
	f.write(t, p, first.Id, active, verdict(first.Revision, false))
	mixed := p.alertNamed(t, "harmless")
	if g := mixed.Grouping; len(mixed.Judgments) != 2 || g == nil || !g.External || g.Disputed || g.NeedsPerson || !g.Relevant || g.RelatedAlertIds == nil || len(g.RelatedAlertIds) != 0 {
		t.Fatalf("mixed judges with empty links: %+v", g)
	}
	second := fire("second")
	target := fire("target")
	v := verdict(second.Revision, false)
	v["related_alert_ids"] = []uuid.UUID{target.Id, first.Id}
	f.write(t, p, second.Id, p.token(t, "judge"), v)
	links := []uuid.UUID{first.Id, target.Id}
	slices.SortFunc(links, func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) })
	for _, tc := range []struct {
		name     string
		relevant bool
		related  []uuid.UUID
		disputed bool
	}{
		{"links only", true, []uuid.UUID{first.Id}, true},
		{"relevance only", false, []uuid.UUID{first.Id, target.Id}, true},
		{"agreement after replacement", true, []uuid.UUID{first.Id, target.Id}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v["relevant"], v["related_alert_ids"] = tc.relevant, tc.related
			f.write(t, p, second.Id, active, v)
			got := p.alertNamed(t, "second")
			wantLinks := links
			if tc.disputed {
				wantLinks = []uuid.UUID{}
			}
			if g := got.Grouping; len(got.Judgments) != 2 || g == nil || !g.Relevant || g.NeedsPerson || g.Disputed != tc.disputed || g.RelatedAlertIds == nil || !slices.Equal(g.RelatedAlertIds, wantLinks) {
				t.Fatalf("grouping = %+v, want disputed %t, links %v", g, tc.disputed, wantLinks)
			}
		})
	}
}
