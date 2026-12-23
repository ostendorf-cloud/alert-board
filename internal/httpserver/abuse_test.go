// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"net/http"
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
