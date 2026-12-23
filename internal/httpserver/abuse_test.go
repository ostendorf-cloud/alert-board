// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

// Behind a proxy without API_TRUSTED_PROXY_HEADER all clients share one address, so what a
// stranger sends must not stop what comes with a valid token.
func TestWrongTokensDoNotStopValidOnes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	token := decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "Model"}), http.StatusCreated)
	wrong := src
	wrong.Token = "wrong"
	delivery := fire("f1", "firing", f.clock.Now(), time.Time{})
	read := call{method: http.MethodGet, path: p.path("alerts"), bearer: token.Value}
	badRead := call{method: http.MethodGet, path: p.path("alerts"), bearer: "wrong"}

	for range 30 {
		want(t, f.deliver(t, wrong, delivery), http.StatusUnauthorized)
	}
	want(t, f.deliver(t, wrong, delivery), http.StatusTooManyRequests)
	want(t, f.send(t, badRead), http.StatusTooManyRequests)

	want(t, f.deliver(t, src, delivery), http.StatusNoContent)
	want(t, f.send(t, read), http.StatusOK)
}

func TestUnknownPingsDoNotStopValidOnes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	hb := p.heartbeat(t, "Backup")
	unknown := call{method: http.MethodPost, path: "/v1/pings/unknown"}

	for range 600 {
		want(t, f.send(t, unknown), http.StatusNotFound)
	}
	want(t, f.send(t, unknown), http.StatusTooManyRequests)

	ping(t, f, hb, http.MethodPost)
}

// Go cannot write a year outside 0 to 9999 as JSON, so such a time would break the list of alerts.
func TestExtremeTimes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	src := p.source(t, "alertmanager", false)
	kuma := p.source(t, "uptime_kuma", false)
	send := func(body string) {
		t.Helper()
		want(t, f.deliver(t, src, []byte(body)), http.StatusNoContent)
	}
	before := f.clock.Now().Truncate(time.Microsecond)
	for name, value := range map[string]string{"late": "9999-12-31T23:59:59-10:00", "early": "0000-01-01T00:00:00+10:00"} {
		alert := `{"version":"4","alerts":[{"fingerprint":"` + name + `","labels":{},"status":"STATUS","startsAt":"` + value + `","endsAt":"` + value + `"}]}`
		send(strings.Replace(alert, "STATUS", "firing", 1))
		send(strings.Replace(alert, "STATUS", "resolved", 1))
		// An alert that is new and already over stores both times.
		send(strings.Replace(strings.Replace(alert, "STATUS", "resolved", 1), name, name+"-over", 1))
	}
	want(t, f.deliver(t, kuma, []byte(`{"msg":"down","heartbeat":{"status":0,"time":"0000-01-01 00:00:00"},"monitor":{"id":1,"name":"Web"}}`)), http.StatusNoContent)

	alerts := p.alerts(t, "")
	if len(alerts) != 5 {
		t.Fatalf("alerts = %d", len(alerts))
	}
	for _, a := range alerts {
		if got := p.alert(t, a.Id); got.StartedAt.Before(before) || got.StartedAt.After(f.clock.Now()) {
			t.Errorf("%s: started %v, want the time of receipt", got.Title, got.StartedAt)
		}
	}
}
