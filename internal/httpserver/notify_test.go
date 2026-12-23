// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
)

func TestMessages(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	p.channel(t)
	quiet := p.source(t, "alertmanager", false)
	loud := p.source(t, "alertmanager", true)
	start := f.clock.Now().Add(-time.Minute)

	// The switch of a source is off by default.
	want(t, f.deliver(t, quiet, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	if out := f.sendDue(t); out.Sent != 0 {
		t.Fatalf("a source that is off sent %+v", out)
	}
	for range 3 {
		want(t, f.deliver(t, loud, fire("<b>f2</b>", "firing", start, time.Time{})), http.StatusNoContent)
	}
	if out := f.sendDue(t); out.Sent != 1 {
		t.Fatalf("opened = %+v", out)
	}
	for range 2 {
		want(t, f.deliver(t, loud, fire("<b>f2</b>", "resolved", start, f.clock.Now())), http.StatusNoContent)
	}
	f.sendDue(t)
	sent := f.telegram.sent()
	if len(sent) != 2 || !strings.HasPrefix(sent[0], "<b>New alert: critical</b>") || !strings.HasPrefix(sent[1], "<b>Resolved: critical</b>") ||
		!strings.Contains(sent[0], appURL+"/en-US/alerts/") {
		t.Errorf("messages = %q", sent)
	}
}

func TestMessageRetries(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	ch := p.channel(t)
	src := p.source(t, "alertmanager", true)
	f.telegram.answer(http.StatusInternalServerError)
	want(t, f.deliver(t, src, fire("f1", "firing", f.clock.Now(), time.Time{})), http.StatusNoContent)

	for try := 1; try <= notify.MaxTries; try++ {
		out := f.sendDue(t)
		if try < notify.MaxTries && out.Retried != 1 {
			t.Fatalf("try %d = %+v, want a retry", try, out)
		}
		if try == notify.MaxTries && out.Failed != 1 {
			t.Fatalf("last try = %+v, want a failure", out)
		}
		// Not due again before the pause is over.
		if out := f.sendDue(t); out != (notify.Outcome{}) {
			t.Fatalf("at once again = %+v", out)
		}
		f.clock.Advance(3 * time.Hour)
	}
	list := decode[gen.ChannelList](t, p.send(t, http.MethodGet, p.path("channels"), nil), http.StatusOK)
	if list.Items[0].LastError == nil || !strings.HasPrefix(*list.Items[0].LastError, "Telegram answered 500") {
		t.Fatalf("channel = %+v", list.Items[0])
	}
	rec := p.send(t, http.MethodPost, p.path("channels", ch.Id.String(), "test"), nil)
	want(t, rec, http.StatusBadGateway)
	var stored string
	if err := f.pool.QueryRow(t.Context(), "SELECT last_error FROM notifications").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"log": f.log.String(), "database": stored, "answer": rec.Body.String(), "channels": *list.Items[0].LastError} {
		if strings.Contains(text, botToken) {
			t.Errorf("the %s holds the bot token: %s", name, text)
		}
	}
	// The token is stored encrypted.
	var sealed []byte
	if err := f.pool.QueryRow(t.Context(), "SELECT bot_token FROM channels").Scan(&sealed); err != nil || strings.Contains(string(sealed), "very-secret") {
		t.Errorf("stored token = %q, %v", sealed, err)
	}

	f.telegram.answer(0)
	want(t, p.send(t, http.MethodPost, p.path("channels", ch.Id.String(), "test"), nil), http.StatusNoContent)
}

func TestMessagePermanentFailureAndDeletedChannel(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	ch := p.channel(t)
	src := p.source(t, "alertmanager", true)
	f.telegram.answer(http.StatusForbidden)
	want(t, f.deliver(t, src, fire("f1", "firing", f.clock.Now(), time.Time{})), http.StatusNoContent)
	if out := f.sendDue(t); out.Failed != 1 {
		t.Fatalf("refused token = %+v", out)
	}
	f.telegram.answer(0)
	want(t, f.deliver(t, src, fire("f2", "firing", f.clock.Now(), time.Time{})), http.StatusNoContent)
	want(t, p.send(t, http.MethodDelete, p.path("channels", ch.Id.String()), nil), http.StatusNoContent)
	if out := f.sendDue(t); out.Failed != 1 || len(f.telegram.sent()) != 0 {
		t.Errorf("deleted channel = %+v", out)
	}
}

func TestEvents(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	other := f.signIn(t, grace)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	go f.bus.Run(ctx)

	server := httptest.NewServer(f.handler)
	// The stream ends with the shutdown, so the server can close.
	t.Cleanup(server.Close)
	t.Cleanup(f.lifecycle.Begin)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+p.path("events"), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = "api.example.com"
	for _, c := range p.cookies {
		req.AddCookie(c)
	}
	resp, err := server.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resp.Body.Close() })
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	lines := make(chan string, 100)
	go func() {
		defer close(lines)
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	waitFor := func(prefix string) {
		for {
			select {
			case line, ok := <-lines:
				if !ok {
					t.Fatalf("the stream ended before %q", prefix)
				}
				if strings.HasPrefix(line, prefix) {
					return
				}
			case <-ctx.Done():
				t.Fatalf("no %q in the stream", prefix)
			}
		}
	}
	// The stream is subscribed once it says so.
	waitFor(": connected")
	p.heartbeat(t, "Mine")
	waitFor("event: heartbeats")
	other.heartbeat(t, "Theirs")
	want(t, f.deliver(t, p.source(t, "alertmanager", false), fire("f1", "firing", f.clock.Now(), time.Time{})), http.StatusNoContent)
	waitFor("event: alerts")
}
