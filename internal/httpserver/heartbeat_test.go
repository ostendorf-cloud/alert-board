// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

func (p *person) beat(t *testing.T) gen.Heartbeat {
	t.Helper()
	list := decode[gen.HeartbeatList](t, p.send(t, http.MethodGet, p.path("heartbeats"), nil), http.StatusOK)
	if len(list.Items) != 1 {
		t.Fatalf("Heartbeats = %d", len(list.Items))
	}
	return list.Items[0]
}

func ping(t *testing.T, f *fixture, hb gen.HeartbeatSecret, method string) {
	t.Helper()
	path := strings.TrimPrefix(hb.PingUrl, apiURL)
	want(t, f.send(t, call{method: method, path: path, body: "ignored"}), http.StatusNoContent)
}

// run checks every 15 seconds for as long as d, like the server does.
func run(t *testing.T, f *fixture, d time.Duration) {
	t.Helper()
	for range int(d / (15 * time.Second)) {
		f.clock.Advance(15 * time.Second)
		f.check(t)
	}
}

func TestHeartbeatMissedAndBack(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	hb := p.heartbeat(t, "Uptime Kuma")

	// Before the first ping there is nothing to miss.
	run(t, f, 10*time.Minute)
	if got := p.beat(t); got.State != gen.Waiting || len(p.alerts(t, "")) != 0 {
		t.Fatalf("before the first ping: %s", got.State)
	}
	ping(t, f, hb, http.MethodGet)
	run(t, f, time.Minute)
	if got := p.beat(t); got.State != gen.Up || len(p.alerts(t, "")) != 0 {
		t.Fatalf("within interval and grace: %s", got.State)
	}
	run(t, f, time.Minute)
	a := only(t, p, "")
	if p.beat(t).State != gen.Down || a.State != gen.AlertStateOpen || a.Severity != gen.Critical ||
		a.Title != "Uptime Kuma" || a.Source.Kind != gen.AlertSourceKindHeartbeat {
		t.Fatalf("missed: %+v", a)
	}
	run(t, f, time.Minute)
	ping(t, f, hb, http.MethodPost)
	b := only(t, p, "")
	if p.beat(t).State != gen.Up || b.State != gen.AlertStateResolved {
		t.Fatalf("back: %s", b.State)
	}
	// One round for the start and one for the end, which waits for it.
	f.sendDue(t)
	f.sendDue(t)
	if sent := f.telegram.sent(); len(sent) != 2 {
		t.Errorf("messages = %q, want one for the start and one for the end", sent)
	}
	run(t, f, 3*time.Minute)
	c := only(t, p, "")
	if diff := cmp.Diff([]string{"open", "resolved"}, endings(c)); diff != "" {
		t.Errorf("missed again: %s", diff)
	}
}

func TestHeartbeatPaused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	hb := p.heartbeat(t, "Job")
	path := p.path("heartbeats", hb.Heartbeat.Id.String())
	ping(t, f, hb, http.MethodGet)
	run(t, f, 3*time.Minute)
	want(t, p.send(t, http.MethodPatch, path, map[string]any{"paused": true}), http.StatusOK)
	if a := only(t, p, ""); a.State != gen.AlertStateStale || *a.Episodes[0].Ending != gen.EndingRemoved {
		t.Fatalf("paused: %s %v", a.State, endings(a))
	}
	ping(t, f, hb, http.MethodGet)
	run(t, f, 5*time.Minute)
	if got := p.beat(t); got.State != gen.Paused || len(p.alerts(t, "?state=open")) != 0 {
		t.Fatalf("paused: %s", got.State)
	}
	want(t, p.send(t, http.MethodPatch, path, map[string]any{"paused": false}), http.StatusOK)
	run(t, f, 5*time.Minute)
	if got := p.beat(t); got.State != gen.Waiting {
		t.Fatalf("continued: %s", got.State)
	}
	ping(t, f, hb, http.MethodGet)
	run(t, f, 3*time.Minute)
	if a := only(t, p, ""); a.State != gen.AlertStateOpen {
		t.Errorf("missed after the pause: %s", a.State)
	}
	want(t, p.send(t, http.MethodDelete, path, nil), http.StatusNoContent)
	want(t, f.do(t, http.MethodGet, strings.TrimPrefix(hb.PingUrl, apiURL), nil), http.StatusNotFound)
	if a := only(t, p, ""); a.State != gen.AlertStateStale {
		t.Errorf("deleted: %s", a.State)
	}
}

// Downtime of alert-board itself raises nothing: a ping that was due meanwhile gets a new interval
// and grace period.
func TestHeartbeatOwnDowntime(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	hb := p.heartbeat(t, "Job")
	ping(t, f, hb, http.MethodGet)
	f.check(t)

	f.clock.Advance(time.Hour)
	f.check(t)
	if got := p.beat(t); got.State != gen.Up || len(p.alerts(t, "")) != 0 {
		t.Fatalf("right after the downtime: %s", got.State)
	}
	run(t, f, time.Minute)
	if got := p.beat(t); got.State != gen.Up {
		t.Fatalf("within the new time: %s", got.State)
	}
	run(t, f, time.Minute)
	if got := p.beat(t); got.State != gen.Down {
		t.Fatalf("after the new time: %s", got.State)
	}
	// One that was down stays down.
	f.clock.Advance(time.Hour)
	f.check(t)
	if got := p.beat(t); got.State != gen.Down || len(p.alerts(t, "?state=open")) != 1 {
		t.Errorf("down through a downtime: %s", got.State)
	}
}

func TestHeartbeatShortRestart(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	hb := p.heartbeat(t, "Job")
	ping(t, f, hb, http.MethodGet)
	f.check(t)
	// Less than two minutes without a check is no downtime: the ping is missed.
	f.clock.Advance(110 * time.Second)
	f.check(t)
	if got := p.beat(t); got.State != gen.Down {
		t.Errorf("state = %s", got.State)
	}
}

func TestTwoCheckersAtOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	hb := p.heartbeat(t, "Job")
	ping(t, f, hb, http.MethodGet)
	f.check(t)
	f.clock.Advance(100 * time.Second)
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if _, err := f.heartbeats.Check(t.Context()); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if a := only(t, p, ""); len(a.Episodes) != 1 {
		t.Errorf("episodes = %d", len(a.Episodes))
	}
	if out := f.sendDue(t); out.Sent != 1 {
		t.Errorf("messages = %+v", out)
	}
}

// The ping address holds a secret. It must reach no log line and no metric.
func TestPingTokenStaysSecret(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	hb := p.heartbeat(t, "Job")
	secret := hb.PingUrl[strings.LastIndex(hb.PingUrl, "/")+1:]
	ping(t, f, hb, http.MethodGet)
	ping(t, f, hb, http.MethodPost)
	path := strings.TrimPrefix(hb.PingUrl, apiURL)
	f.do(t, http.MethodPut, path, nil)
	f.do(t, http.MethodGet, path+"/more", nil)
	f.send(t, call{method: http.MethodGet, path: path, host: "evil.example.net"})

	replaced := decode[gen.HeartbeatSecret](t, p.send(t, http.MethodPost, p.path("heartbeats", hb.Heartbeat.Id.String(), "token"), nil), http.StatusOK)
	want(t, f.do(t, http.MethodGet, path, nil), http.StatusNotFound)
	ping(t, f, replaced, http.MethodGet)

	if len(f.logLines(t)) < 5 || strings.Contains(f.log.String(), secret) {
		t.Errorf("the log holds the token: %s", f.log.String())
	}
	if metrics := scrape(t, f); strings.Contains(metrics, secret) {
		t.Error("the metrics hold the token")
	}
}

// lockHeartbeat locks the row of a Heartbeat, like a slow request, until the returned function runs.
func lockHeartbeat(t *testing.T, f *fixture, hb gen.HeartbeatSecret) func() {
	t.Helper()
	tx, err := f.pool.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	release := func() { _ = tx.Rollback(context.WithoutCancel(t.Context())) }
	t.Cleanup(release)
	if _, err := tx.Exec(t.Context(), "SELECT id FROM heartbeats WHERE id = $1 FOR UPDATE", hb.Heartbeat.Id); err != nil {
		t.Fatal(err)
	}
	return release
}

func TestLockedHeartbeatHoldsUpNoOther(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	locked, free := p.heartbeat(t, "locked"), p.heartbeat(t, "free")
	ping(t, f, locked, http.MethodGet)
	ping(t, f, free, http.MethodGet)
	f.check(t)
	f.clock.Advance(100 * time.Second)
	release := lockHeartbeat(t, f, locked)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	if _, err := f.heartbeats.Check(ctx); err != nil {
		t.Fatal(err)
	}
	if a := only(t, p, ""); a.Title != "free" {
		t.Fatalf("alert = %q", a.Title)
	}
	release()
	f.clock.Advance(15 * time.Second)
	f.check(t)
	if got := p.alerts(t, "?state=open"); len(got) != 2 {
		t.Errorf("open alerts = %d, want 2", len(got))
	}
}

// After downtime of alert-board, a check that cannot move the deadline of a locked Heartbeat gives
// up. The next one moves it, so nothing is blamed for the downtime.
func TestLockedHeartbeatAfterOwnDowntime(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	hb := p.heartbeat(t, "Job")
	ping(t, f, hb, http.MethodGet)
	f.check(t)
	f.clock.Advance(time.Hour)
	release := lockHeartbeat(t, f, hb)

	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	var pgErr *pgconn.PgError
	if _, err := f.heartbeats.Check(ctx); !errors.As(err, &pgErr) || pgErr.Code != "55P03" {
		t.Fatalf("Check = %v, want a lock timeout", err)
	}
	release()
	f.clock.Advance(15 * time.Second)
	f.check(t)
	if got := p.beat(t); got.State != gen.Up || len(p.alerts(t, "")) != 0 {
		t.Errorf("after the release: %s", got.State)
	}
}
