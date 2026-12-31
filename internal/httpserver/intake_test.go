// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

func fixtureFile(t *testing.T, name string) []byte {
	t.Helper()
	raw, err := os.ReadFile("../intake/testdata/" + name) //nolint:gosec // The tests name the file.
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func endings(a gen.AlertDetail) []string {
	out := []string{}
	for _, e := range a.Episodes {
		if e.Ending == nil {
			out = append(out, "open")
		} else {
			out = append(out, string(*e.Ending))
		}
	}
	return out
}

func only(t *testing.T, p *person, query string) gen.AlertDetail {
	t.Helper()
	list := p.alerts(t, query)
	if len(list) != 1 {
		t.Fatalf("alerts%s = %d, want 1", query, len(list))
	}
	return p.alert(t, list[0].Id)
}

func TestAlertmanagerDeliveries(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)

	want(t, f.deliver(t, src, fixtureFile(t, "alertmanager_firing.json")), http.StatusNoContent)
	if got := p.alerts(t, ""); len(got) != 2 {
		t.Fatalf("alerts = %d, want 2", len(got))
	}
	a := only(t, p, "?severity=warning")
	if a.Title != "Pod is crash looping." || a.State != gen.AlertStateOpen || a.Labels["namespace"] != "shop" || a.Revision != 1 ||
		a.Source.Kind != gen.AlertSourceKindAlertmanager || !strings.HasPrefix(*a.Link, "https://prometheus.example.com/") {
		t.Fatalf("alert = %+v", a)
	}
	watchdog := only(t, p, "?severity=unknown")
	if watchdog.Title != "Watchdog" {
		t.Errorf("title without a summary = %q", watchdog.Title)
	}

	// A repeat only moves "last seen".
	f.clock.Advance(time.Hour)
	want(t, f.deliver(t, src, fixtureFile(t, "alertmanager_firing.json")), http.StatusNoContent)
	b := only(t, p, "?severity=warning")
	if b.Revision != 1 || !b.LastSeenAt.After(a.LastSeenAt) || len(b.Episodes) != 1 {
		t.Errorf("after a repeat: revision %d, last seen %v, episodes %d", b.Revision, b.LastSeenAt, len(b.Episodes))
	}

	want(t, f.deliver(t, src, fixtureFile(t, "alertmanager_resolved.json")), http.StatusNoContent)
	c := only(t, p, "?severity=warning")
	if c.State != gen.AlertStateResolved || c.Revision != 2 || c.EndedAt == nil {
		t.Fatalf("after the end: %+v", c)
	}
	// A late delivery of the old firing and a second end change nothing.
	want(t, f.deliver(t, src, fixtureFile(t, "alertmanager_firing.json")), http.StatusNoContent)
	want(t, f.deliver(t, src, fixtureFile(t, "alertmanager_resolved.json")), http.StatusNoContent)
	d := only(t, p, "?severity=warning")
	if diff := cmp.Diff([]string{"resolved"}, endings(d)); diff != "" || d.State != gen.AlertStateResolved || d.Revision != 2 {
		t.Errorf("after late deliveries: revision %d, state %s, %s", d.Revision, d.State, diff)
	}

	// A new firing after the end is a new episode of the same alert, and an end of the old one
	// that arrives after it does not close it.
	start := time.Date(2026, 1, 2, 8, 0, 0, 0, time.UTC)
	want(t, f.deliver(t, src, fire("3b1a6f1c9d2e4a5b", "firing", start, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, src, fixtureFile(t, "alertmanager_resolved.json")), http.StatusNoContent)
	e := p.alert(t, c.Id)
	if diff := cmp.Diff([]string{"open", "resolved"}, endings(e)); diff != "" || e.State != gen.AlertStateOpen {
		t.Errorf("after a new firing: state %s, %s", e.State, diff)
	}
}

func TestEndBeforeStart(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", true)
	p.channel(t)
	start := f.clock.Now().Add(-time.Hour)
	want(t, f.deliver(t, src, fire("f1", "resolved", start, start.Add(time.Minute))), http.StatusNoContent)
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	a := only(t, p, "")
	if a.State != gen.AlertStateResolved || len(a.Episodes) != 1 {
		t.Errorf("state %s, episodes %v", a.State, endings(a))
	}
	if out := f.sendDue(t); out.Sent != 0 {
		t.Errorf("messages = %+v, want none", out)
	}
}

func TestUptimeKumaDeliveries(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "uptime_kuma", false)

	want(t, f.deliver(t, src, fixtureFile(t, "kuma_down.json")), http.StatusNoContent)
	a := only(t, p, "")
	if a.Title != "Website" || a.Severity != gen.Critical || a.Description != "timeout of 48000ms exceeded" ||
		*a.Link != "https://www.example.com/health" || a.Labels["type"] != "http" {
		t.Fatalf("alert = %+v", a)
	}
	// Pending and maintenance change nothing.
	for _, status := range []string{"2", "3"} {
		body := strings.Replace(string(fixtureFile(t, "kuma_down.json")), `"status": 0`, `"status": `+status, 1)
		want(t, f.deliver(t, src, body), http.StatusNoContent)
	}
	if got := only(t, p, ""); got.Revision != 1 || got.State != gen.AlertStateOpen {
		t.Errorf("after pending: %+v", got)
	}
	// A monitor never goes stale: Uptime Kuma reports a failure once.
	f.clock.Advance(100 * time.Hour)
	f.check(t)
	if got := only(t, p, ""); got.State != gen.AlertStateOpen {
		t.Errorf("state after 100 hours = %s", got.State)
	}
	want(t, f.deliver(t, src, fixtureFile(t, "kuma_up.json")), http.StatusNoContent)
	if got := only(t, p, ""); got.State != gen.AlertStateResolved {
		t.Errorf("state after up = %s", got.State)
	}
	// The messages without a monitor are alerts of their own, so a test is visible.
	want(t, f.deliver(t, src, fixtureFile(t, "kuma_test.json")), http.StatusNoContent)
	want(t, f.deliver(t, src, fixtureFile(t, "kuma_certificate.json")), http.StatusNoContent)
	info := p.alerts(t, "?severity=info")
	if len(info) != 2 || !strings.Contains(info[0].Title, "will expire in 7 days") || info[1].Title != "alert-board Testing" {
		t.Fatalf("messages = %+v", info)
	}
	f.clock.Advance(25 * time.Hour)
	f.check(t)
	if got := p.alerts(t, "?state=stale"); len(got) != 2 {
		t.Errorf("stale = %d, want 2", len(got))
	}
}

func TestStale(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", true)
	p.channel(t)
	start := f.clock.Now()
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	f.sendDue(t)

	f.clock.Advance(23 * time.Hour)
	f.check(t)
	if a := only(t, p, ""); a.State != gen.AlertStateOpen {
		t.Fatalf("state after 23 hours = %s", a.State)
	}
	f.clock.Advance(2 * time.Hour)
	f.check(t)
	a := only(t, p, "")
	if a.State != gen.AlertStateStale || *a.Episodes[0].Ending != gen.EndingStale {
		t.Fatalf("state after 25 hours = %s %v", a.State, endings(a))
	}
	// An alert that ends as stale sends nothing.
	f.sendDue(t)
	if n := len(f.telegram.sent()); n != 1 {
		t.Errorf("messages = %d, want the one of the start", n)
	}
	// The source reports it again: it was never over.
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	b := only(t, p, "")
	if diff := cmp.Diff([]string{"open", "stale"}, endings(b)); diff != "" || b.State != gen.AlertStateOpen {
		t.Errorf("after it came back: %s %s", b.State, diff)
	}
}

func TestResolveByHand(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	start := f.clock.Now().Add(-time.Minute)
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	id := only(t, p, "").Id

	got := decode[gen.AlertDetail](t, p.send(t, http.MethodPost, p.path("alerts", id.String(), "resolve"), nil), http.StatusOK)
	if got.State != gen.AlertStateResolved || *got.Episodes[0].Ending != gen.EndingManual {
		t.Fatalf("after resolving: %s %v", got.State, endings(got))
	}
	want(t, p.send(t, http.MethodPost, p.path("alerts", id.String(), "resolve"), nil), http.StatusConflict)
	// The same firing again does not undo it, a new one opens the alert.
	want(t, f.deliver(t, src, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	if a := only(t, p, ""); a.State != gen.AlertStateResolved {
		t.Errorf("after a repeat: %s", a.State)
	}
	want(t, f.deliver(t, src, fire("f1", "firing", start.Add(time.Second), time.Time{})), http.StatusNoContent)
	if a := only(t, p, ""); a.State != gen.AlertStateOpen {
		t.Errorf("after a new firing: %s", a.State)
	}
}

func TestIntakeRefusals(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	kuma := p.source(t, "uptime_kuma", false)

	wrong := src
	wrong.Token = "abs_wrong"
	want(t, f.deliver(t, wrong, fixtureFile(t, "alertmanager_firing.json")), http.StatusUnauthorized)
	other := src
	other.Token = kuma.Token
	want(t, f.deliver(t, other, fixtureFile(t, "alertmanager_firing.json")), http.StatusUnauthorized)
	want(t, f.send(t, call{method: http.MethodPost, path: "/v1/intake/alertmanager", body: "{}"}), http.StatusUnauthorized)
	for _, body := range []string{"nonsense", "{}", `{"version":"3","alerts":[{}]}`} {
		want(t, f.deliver(t, src, body), http.StatusBadRequest)
	}
	// One bad alert refuses the whole batch.
	bad := strings.Replace(string(fixtureFile(t, "alertmanager_firing.json")), `"fingerprint": "e5f6a7b8c9d0e1f2"`, `"fingerprint": ""`, 1)
	want(t, f.deliver(t, src, bad), http.StatusBadRequest)
	want(t, f.deliver(t, src, strings.Repeat(" ", 1<<20+1)), http.StatusRequestEntityTooLarge)
	if got := p.alerts(t, ""); len(got) != 0 {
		t.Errorf("alerts = %d, want none", len(got))
	}
	// A deleted source and a replaced token are refused.
	replaced := decode[gen.SourceSecret](t, p.send(t, http.MethodPost, p.path("sources", src.Source.Id.String(), "token"), nil), http.StatusOK)
	want(t, f.deliver(t, src, fixtureFile(t, "alertmanager_firing.json")), http.StatusUnauthorized)
	want(t, f.deliver(t, replaced, fixtureFile(t, "alertmanager_firing.json")), http.StatusNoContent)
	want(t, p.send(t, http.MethodDelete, p.path("sources", src.Source.Id.String()), nil), http.StatusNoContent)
	if !strings.Contains(scrape(t, f), `change="removed"`) {
		t.Error("the metrics do not count the removed episodes")
	}
	want(t, f.deliver(t, replaced, fixtureFile(t, "alertmanager_firing.json")), http.StatusUnauthorized)
	for _, a := range p.alerts(t, "") {
		if a.State != gen.AlertStateStale {
			t.Errorf("alert of a deleted source = %s", a.State)
		}
	}
	if strings.Contains(f.log.String(), replaced.Token) || strings.Contains(f.log.String(), "crash looping") {
		t.Error("the log holds a token or the content of a delivery")
	}
}

func TestDeliveriesAtOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	start := f.clock.Now()
	var wg sync.WaitGroup
	codes := make([]int, 8)
	for i := range codes {
		wg.Go(func() { codes[i] = f.deliver(t, src, fire("f1", "firing", start, time.Time{})).Code })
	}
	wg.Wait()
	for _, c := range codes {
		if c != http.StatusNoContent {
			t.Errorf("status = %d", c)
		}
	}
	if a := only(t, p, ""); len(a.Episodes) != 1 {
		t.Errorf("episodes = %d", len(a.Episodes))
	}
}

func TestPages(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	for _, key := range []string{"a", "b", "c"} {
		want(t, f.deliver(t, src, fire(key, "firing", f.clock.Now(), time.Time{})), http.StatusNoContent)
	}
	first := decode[gen.AlertList](t, p.send(t, http.MethodGet, p.path("alerts")+"?limit=2", nil), http.StatusOK)
	if len(first.Items) != 2 || first.NextCursor == nil {
		t.Fatalf("first page = %+v", first)
	}
	rest := decode[gen.AlertList](t, p.send(t, http.MethodGet, p.path("alerts")+"?limit=2&cursor="+*first.NextCursor, nil), http.StatusOK)
	if len(rest.Items) != 1 || rest.NextCursor != nil {
		t.Errorf("second page = %+v", rest)
	}
	for _, q := range []string{"?limit=0", "?limit=201", "?cursor=x", "?state=gone", "?severity=bad", "?source_id=x"} {
		want(t, p.send(t, http.MethodGet, p.path("alerts")+q, nil), http.StatusBadRequest)
	}
}

func genieCall(key, suffix string, body any) call {
	method := http.MethodPost
	if suffix != "" {
		method = http.MethodDelete
	}
	return call{method: method, path: "/v1/intake/opsgenie/v2/alerts" + suffix, header: http.Header{"Authorization": {"GenieKey " + key}, "Content-Type": {"application/json"}}, body: body}
}

type rotatingBody struct {
	*strings.Reader
	rotate func()
}

func (b rotatingBody) Read(buf []byte) (int, error) {
	b.rotate()
	return b.Reader.Read(buf)
}

func TestOpsgenieRotationDuringDelivery(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "opsgenie", false)
	const body = `{"message":"Quota","alias":"storage"}`
	var next gen.SourceSecret
	request := rotatingBody{
		Reader: strings.NewReader(body),
		rotate: sync.OnceFunc(func() {
			path := p.path("sources", src.Source.Id.String(), "token")
			next = decode[gen.SourceSecret](t, p.send(t, http.MethodPost, path, nil), http.StatusOK)
		}),
	}
	refused(t, f.send(t, genieCall(src.Token, "", request)), http.StatusUnauthorized, gen.Unauthenticated)
	if f.count(t, "SELECT count(*) FROM alerts") != 0 || f.count(t, "SELECT count(*) FROM sources WHERE last_delivery_at IS NOT NULL") != 0 {
		t.Fatal("refused request changed alerts or delivery time")
	}
	want(t, f.send(t, genieCall(next.Token, "", body)), http.StatusNoContent)
	if f.count(t, "SELECT count(*) FROM alerts") != 1 {
		t.Fatal("retry did not create exactly one alert")
	}
}

func TestOpsgenieEpisodes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	s := p.source(t, "opsgenie", true)
	send := func(suffix string, body any) {
		t.Helper()
		want(t, f.send(t, genieCall(s.Token, suffix, body)), http.StatusNoContent)
	}
	const end = "/Storage%2FQuota?identifierType=alias"
	const body = `{"message":"<b>Quota</b>","alias":"Storage/Quota","description":"Dataset full"}`
	send(end, nil)
	if f.count(t, "SELECT count(*) FROM alerts") != 0 {
		t.Fatal("unknown delete created an alert")
	}
	var group sync.WaitGroup
	codes := make([]int, 4)
	for i := range codes {
		group.Go(func() { codes[i] = f.send(t, genieCall(s.Token, "", body)).Code })
	}
	group.Wait()
	for _, code := range codes {
		if code != http.StatusNoContent {
			t.Fatalf("concurrent delivery status = %d", code)
		}
	}
	a := only(t, p, "")
	if a.Title != "<b>Quota</b>" || a.Description != "Dataset full" || a.Severity != gen.Warning || len(a.Episodes) != 1 {
		t.Fatal("initial episode")
	}
	want(t, p.send(t, http.MethodPatch, p.path("sources", s.Source.Id.String()), `{"default_severity":"info"}`), http.StatusOK)
	send("", body)
	if only(t, p, "").Severity != gen.Info {
		t.Fatal("edited fallback ignored")
	}
	send("", `{"alias":"Storage/Quota","message":"Exceeded","priority":"P1","source":"NAS","tags":["A,B"],"details":{"b":"2","a":"1"}}`)
	f.clock.Advance(100 * time.Hour)
	f.check(t)
	send("/storage%2FQuota?identifierType=alias", nil)
	if only(t, p, "").State != gen.AlertStateOpen {
		t.Fatal("unexpected end")
	}
	send(end, nil)
	send(end, nil)
	a = only(t, p, "?state=resolved")
	if a.Severity != gen.Critical || a.Title != "Exceeded" || a.Labels["opsgenie.source"] != "NAS" || a.Labels["opsgenie.tags"] != `["A,B"]` || a.Labels["opsgenie.details"] != `{"a":"1","b":"2"}` {
		t.Fatal("lost alert facts")
	}
	send("", body)
	if diff := cmp.Diff([]string{"open", "resolved"}, endings(only(t, p, ""))); diff != "" {
		t.Fatal(diff)
	}
	if got := f.count(t, "SELECT count(*) FROM notifications"); got != 3 {
		t.Fatalf("notifications = %d", got)
	}
	if f.count(t, "SELECT count(*) FROM alert_episodes WHERE title='Exceeded' AND severity='critical'") != 1 {
		t.Fatal("lost episode facts")
	}
	metrics := scrape(t, f)
	if strings.Contains(metrics, "Quota") || strings.Contains(metrics, s.Token) || len(series(metrics, "alertboard_deliveries_total", `source_kind="opsgenie"`, `result="stored"`)) != 1 {
		t.Error("wrong delivery labels")
	}
	if strings.Contains(f.log.String(), "Quota") || strings.Contains(f.log.String(), s.Token) {
		t.Fatal("logged delivery data")
	}
}

func TestOpsgenieIsolation(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	first := a.source(t, "opsgenie", false)
	for _, s := range []gen.SourceSecret{first, a.source(t, "opsgenie", false), b.source(t, "opsgenie", false)} {
		for _, tail := range []string{"a", "b"} {
			want(t, f.send(t, genieCall(s.Token, "", map[string]string{"alias": strings.Repeat("界", 511) + tail, "message": "busy"})), http.StatusNoContent)
		}
	}
	want(t, f.send(t, genieCall(first.Token, "/"+strings.Repeat("界", 511)+"a?identifierType=alias", nil)), http.StatusNoContent)
	if len(a.alerts(t, "?state=open")) != 3 || len(b.alerts(t, "?state=open")) != 2 {
		t.Fatal("distinct aliases merged")
	}
}

func TestReopenAtSameTime(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	for _, ending := range []string{alert.EndingResolved, alert.EndingManual} {
		t.Run(ending, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t)
			p := f.signIn(t, ada)
			src := p.source(t, "opsgenie", false)
			report := alert.Report{SourceID: &src.Source.Id, Key: "quota", Title: "Quota", Severity: alert.SeverityWarning, Started: now, Firing: true, ArrivalOrder: true}
			apply := func() {
				t.Helper()
				if err := db.InTx(t.Context(), f.pool, func(q *sqlcgen.Queries) error {
					return alert.NewRecorder(q, p.org, now).Apply(t.Context(), report)
				}); err != nil {
					t.Fatal(err)
				}
			}
			apply()
			id := only(t, p, "").Id
			if ending == alert.EndingManual {
				if err := alert.Resolve(t.Context(), f.pool, p.org, id, now); err != nil {
					t.Fatal(err)
				}
			} else {
				report.Firing = false
				apply()
			}
			report.Firing = true
			report.ArrivalOrder = false
			apply()
			if diff := cmp.Diff([]string{ending}, endings(p.alert(t, id))); diff != "" {
				t.Fatal(diff)
			}
			report.ArrivalOrder = true
			apply()
			if diff := cmp.Diff([]string{"open", ending}, endings(p.alert(t, id))); diff != "" {
				t.Fatal(diff)
			}
		})
	}
}

func TestOpsgenieUnicodeAlias(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "opsgenie", false)
	send := func(body string) {
		t.Helper()
		want(t, f.send(t, genieCall(src.Token, "", body)), http.StatusNoContent)
	}
	send(`{"alias":"�","message":"original"}`)
	original := only(t, p, "")
	for _, alias := range []string{`\uD800`, `\uDC00`} {
		invalidDetail(t, f.send(t, genieCall(src.Token, "", `{"alias":"`+alias+`","message":"changed"}`)), "the body is not a delivery of this kind of source")
		if diff := cmp.Diff(original, only(t, p, "")); diff != "" {
			t.Fatal(diff)
		}
	}
	send(`{"alias":"\uD83D\uDE80","message":"escaped"}`)
	send(`{"alias":"🚀","message":"literal"}`)
	if got := p.alerts(t, ""); len(got) != 2 || (got[0].Title != "literal" && got[1].Title != "literal") {
		t.Fatal("pair and literal did not update one alert")
	}
	send(`{"alias":"\\uD800","message":"literal backslash"}`)
}
