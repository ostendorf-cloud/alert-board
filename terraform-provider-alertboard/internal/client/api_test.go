// SPDX-License-Identifier: Apache-2.0

package client_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/terraform-provider-alertboard/internal/client"
)

const (
	apiToken = "abr_api-token-of-the-test" //nolint:gosec // A made-up value.
	secret   = "abs_secret-of-the-test"    //nolint:gosec // A made-up value.
	orgText  = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5e"
	idText   = "0199f3a2-7c10-7b3e-9d52-3f6a1c2b4d5f"
	source   = `{"id":"` + idText + `","kind":"alertmanager","name":"Cluster","notify":true,"stale_after_hours":24,` +
		`"intake_url":"https://api.example.com/v1/intake/alertmanager","secret_set":true,"created_at":"2026-01-01T10:00:00Z"}`
)

// reply is one answer of the board. A status of 0 cuts the connection without an answer.
type reply struct {
	status int
	header map[string]string
	body   string
}

// board answers the calls that a test expects, in their order, and refuses every other one.
type board struct {
	mu       sync.Mutex
	expected []call
	bodies   []string
	unknown  []string
}

type call struct {
	request string
	reply   reply
}

func (b *board) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	defer b.mu.Unlock()
	raw, _ := io.ReadAll(r.Body)
	got := r.Method + " " + strings.TrimPrefix(r.URL.RequestURI(), "/v1/organizations/"+orgText)
	if len(b.expected) == 0 || b.expected[0].request != got || r.Header.Get("Authorization") != "Bearer "+apiToken ||
		r.Header.Get("User-Agent") != "test/1.2.3" {
		b.unknown = append(b.unknown, got)
		w.WriteHeader(http.StatusTeapot)
		return
	}
	answer := b.expected[0].reply
	b.expected, b.bodies = b.expected[1:], append(b.bodies, string(raw))
	if answer.status == 0 {
		panic(http.ErrAbortHandler)
	}
	for name, value := range answer.header {
		w.Header().Set(name, value)
	}
	w.WriteHeader(answer.status)
	_, _ = io.WriteString(w, answer.body)
}

type fixture struct {
	api   *client.API
	board *board
	slept []time.Duration
}

var now = time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)

func newFixture(t *testing.T, expected ...call) *fixture {
	t.Helper()
	f := &fixture{board: &board{expected: expected}}
	server := httptest.NewServer(f.board)
	t.Cleanup(func() {
		server.Close()
		if len(f.board.unknown) > 0 {
			t.Errorf("unexpected calls: %v", f.board.unknown)
		}
		if len(f.board.expected) > 0 {
			t.Errorf("%d expected calls did not come, the first is %s", len(f.board.expected), f.board.expected[0].request)
		}
	})
	f.api = newAPI(t, server.URL, func(_ context.Context, d time.Duration) error {
		f.slept = append(f.slept, d)
		return nil
	})
	return f
}

func newAPI(t *testing.T, endpoint string, sleep func(context.Context, time.Duration) error) *client.API {
	t.Helper()
	api, err := client.New(client.Options{
		Endpoint: endpoint, Token: apiToken, OrganizationID: id(t, orgText), UserAgent: "test/1.2.3",
		Now: func() time.Time { return now }, Sleep: sleep,
	})
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func id(t *testing.T, value string) client.ID {
	t.Helper()
	parsed, err := client.ParseID(value)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func body() client.SourceCreate {
	value := secret
	return client.SourceCreate{Kind: client.Alertmanager, Name: "Cluster", Token: &value}
}

var (
	limited = reply{status: http.StatusTooManyRequests, header: map[string]string{"Retry-After": "7"}}
	made    = reply{status: http.StatusCreated, body: `{"source":` + source + `,"token":"` + secret + `"}`}
)

func TestTooManyRequestsIsRepeatedForEveryMethod(t *testing.T) {
	t.Parallel()
	f := newFixture(t,
		call{"POST /sources", limited},
		call{"POST /sources", reply{status: 429, header: map[string]string{"Retry-After": now.Add(3 * time.Second).Format(http.TimeFormat)}}},
		call{"POST /sources", reply{status: 429}},
		call{"POST /sources", made},
		call{"DELETE /sources/" + idText, limited},
		call{"DELETE /sources/" + idText, reply{status: 204}},
	)
	got, err := f.api.CreateSource(t.Context(), body())
	if err != nil || got.Id != id(t, idText) {
		t.Fatalf("create = %v, %v", got, err)
	}
	if err := f.api.DeleteSource(t.Context(), id(t, idText)); err != nil {
		t.Fatal(err)
	}
	want := []time.Duration{7 * time.Second, 3 * time.Second, 4 * time.Second, 7 * time.Second}
	if diff := cmp.Diff(want, f.slept); diff != "" {
		t.Error(diff)
	}
	for _, sent := range f.board.bodies[:4] {
		var b client.SourceCreate
		if err := json.Unmarshal([]byte(sent), &b); err != nil || b.Token == nil || *b.Token != secret {
			t.Errorf("a repeated request sent %q", sent)
		}
	}
}

func TestTooManyRequestsEnds(t *testing.T) {
	t.Parallel()
	expected := make([]call, 5)
	for i := range expected {
		expected[i] = call{"POST /sources", limited}
	}
	f := newFixture(t, expected...)
	if _, err := f.api.CreateSource(t.Context(), body()); client.StatusOf(err) != 429 {
		t.Errorf("err = %v, want 429", err)
	}
}

func TestALongLimitIsNotWaitedFor(t *testing.T) {
	t.Parallel()
	f := newFixture(t, call{"POST /sources", reply{status: 429, header: map[string]string{"Retry-After": "86400"}}})
	if _, err := f.api.CreateSource(t.Context(), body()); client.StatusOf(err) != 429 || len(f.slept) != 0 {
		t.Errorf("err = %v after %v", err, f.slept)
	}
}

// The board may have created the source before the answer was lost, so nothing sends it again.
func TestAWriteWithoutAnAnswerIsNotRepeated(t *testing.T) {
	t.Parallel()
	for _, lost := range []int{0, 502, 503, 504} {
		t.Run(fmt.Sprint(lost), func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, call{"POST /sources", reply{status: lost}})
			_, err := f.api.CreateSource(t.Context(), body())
			if err == nil || client.StatusOf(err) != lost || !strings.Contains(err.Error(), "createSource") {
				t.Errorf("err = %v", err)
			}
		})
	}
}

func TestAReadIsRepeated(t *testing.T) {
	t.Parallel()
	const get = "GET /sources/" + idText
	f := newFixture(t, call{get, reply{}}, call{get, reply{status: 502}}, call{get, reply{status: 503}}, call{get, reply{status: 504}}, call{get, reply{status: 200, body: source}})
	got, err := f.api.GetSource(t.Context(), id(t, idText))
	if err != nil || got.Name != "Cluster" {
		t.Fatalf("get = %v, %v", got, err)
	}
	if diff := cmp.Diff([]time.Duration{time.Second, 2 * time.Second, 4 * time.Second, 8 * time.Second}, f.slept); diff != "" {
		t.Error(diff)
	}
}

func TestOtherErrorsAreNotRepeated(t *testing.T) {
	t.Parallel()
	f := newFixture(t, call{"GET /sources/" + idText, reply{status: 500}})
	if _, err := f.api.GetSource(t.Context(), id(t, idText)); client.StatusOf(err) != 500 {
		t.Errorf("err = %v, want 500", err)
	}
}

func TestACanceledContextEndsTheWait(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	t.Cleanup(server.Close)

	entered := make(chan time.Duration)
	api := newAPI(t, server.URL, func(waitCtx context.Context, d time.Duration) error {
		select {
		case entered <- d:
		case <-ctx.Done():
			return ctx.Err()
		}
		select {
		case <-waitCtx.Done():
			return waitCtx.Err()
		case <-time.After(5 * time.Second):
			return errors.New("retry wait did not receive cancellation")
		}
	})
	sourceID := id(t, idText)
	done := make(chan error, 1)
	go func() {
		_, err := api.GetSource(ctx, sourceID)
		done <- err
	}()

	select {
	case d := <-entered:
		if d != time.Minute {
			t.Errorf("wait = %v, want 1m", d)
		}
		cancel()
	case err := <-done:
		t.Fatalf("GetSource returned before the retry wait: %v", err)
	case <-ctx.Done():
		t.Fatal("retry wait never started")
	}
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, want the canceled context", err)
	}
	if got := requests.Load(); got != 1 {
		t.Errorf("requests = %d, want 1", got)
	}
}

func TestListReadsEveryPage(t *testing.T) {
	t.Parallel()
	f := newFixture(t,
		call{"GET /sources?limit=200", reply{status: 200, body: `{"items":[` + source + `],"next_cursor":"one"}`}},
		call{"GET /sources?limit=200&cursor=one", reply{status: 200, body: `{"items":[],"next_cursor":"two"}`}},
		call{"GET /sources?limit=200&cursor=two", reply{status: 200, body: `{"items":[` + source + `]}`}},
	)
	got, err := f.api.ListSources(t.Context())
	if err != nil || len(got) != 2 {
		t.Errorf("list = %v, %v", got, err)
	}
}

func TestListEndsWhenAPageNamesItself(t *testing.T) {
	t.Parallel()
	page := reply{status: 200, body: `{"items":[],"next_cursor":"one"}`}
	f := newFixture(t, call{"GET /sources?limit=200", page}, call{"GET /sources?limit=200&cursor=one", page})
	if _, err := f.api.ListSources(t.Context()); err == nil {
		t.Error("the list ended without an error")
	}
}

func TestErrors(t *testing.T) {
	t.Parallel()
	const problem = `{"code":"conflict","status":409,"title":"The name is taken","detail":"Read the entry.","existing_id":"` + idText + `"}`
	cases := map[string]struct {
		reply reply
		want  string
	}{
		"a problem":         {reply{status: 409, body: problem}, "POST createSource: 409 The name is taken: Read the entry."},
		"a page of a proxy": {reply{status: 502, body: "<html>" + secret}, "POST createSource: 502 Bad Gateway"},
		"an echo of the secrets": {
			reply{status: 400, body: `{"code":"invalid_request","status":400,"title":"Bad ` + apiToken + `","detail":"Not ` + secret + `"}`},
			"POST createSource: 400 Bad (secret): Not (secret)",
		},
		// A followed redirect would send the secret to another address.
		"a redirect": {
			reply{status: 307, header: map[string]string{"Location": "/elsewhere"}},
			"POST createSource: 307 Temporary Redirect",
		},
		"no JSON": {
			reply{status: 201, body: "<html>" + secret},
			"createSource: the answer is not the JSON of Alert Board. Check the endpoint",
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, call{"POST /sources", c.reply})
			_, err := f.api.CreateSource(t.Context(), body())
			if err == nil || err.Error() != c.want {
				t.Fatalf("err = %v, want %s", err, c.want)
			}
			var e *client.Error
			if errors.As(err, &e) && e.Status == 409 && (e.ExistingID == nil || *e.ExistingID != id(t, idText)) {
				t.Errorf("existing ID = %v", e.ExistingID)
			}
		})
	}
}

// Every operation calls its own route and decodes its own answer.
func TestEveryOperation(t *testing.T) {
	t.Parallel()
	const (
		at        = `"id":"` + idText + `","name":"A","secret_set":true,"created_at":"2026-01-01T10:00:00Z"`
		heartbeat = `{` + at + `,"interval_seconds":60,"grace_seconds":30,"state":"up"}`
		channel   = `{` + at + `,"kind":"telegram","chat_id":"-100","language":"en-US"}`
	)
	entry := id(t, idText)
	value := secret
	name := "A"
	cases := []struct {
		call call
		run  func(context.Context, *client.API) (client.ID, error)
	}{
		{call{"GET /sources?limit=1", reply{status: 200, body: `{"items":[]}`}}, func(ctx context.Context, a *client.API) (client.ID, error) { return entry, a.Check(ctx) }},
		{call{"PATCH /sources/" + idText, reply{status: 200, body: source}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			s, err := a.UpdateSource(ctx, entry, client.SourceUpdate{Name: &name})
			return s.Id, err
		}},
		{call{"POST /sources/" + idText + "/token", reply{status: 200, body: `{"source":` + source + `,"token":"x"}`}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			return entry, a.ReplaceSourceToken(ctx, entry, value)
		}},
		{call{"GET /heartbeats?limit=200", reply{status: 200, body: `{"items":[` + heartbeat + `]}`}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			l, err := a.ListHeartbeats(ctx)
			return l[0].Id, err
		}},
		{call{"POST /heartbeats", reply{status: 201, body: `{"heartbeat":` + heartbeat + `,"ping_url":"x"}`}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			h, err := a.CreateHeartbeat(ctx, client.HeartbeatCreate{Name: name, IntervalSeconds: 60, GraceSeconds: 30, Token: &value})
			return h.Id, err
		}},
		{call{"GET /heartbeats/" + idText, reply{status: 200, body: heartbeat}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			h, err := a.GetHeartbeat(ctx, entry)
			return h.Id, err
		}},
		{call{"PATCH /heartbeats/" + idText, reply{status: 200, body: heartbeat}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			h, err := a.UpdateHeartbeat(ctx, entry, client.HeartbeatUpdate{Name: &name})
			return h.Id, err
		}},
		{call{"POST /heartbeats/" + idText + "/token", reply{status: 200, body: `{}`}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			return entry, a.ReplaceHeartbeatToken(ctx, entry, value)
		}},
		{call{"DELETE /heartbeats/" + idText, reply{status: 204}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			return entry, a.DeleteHeartbeat(ctx, entry)
		}},
		{call{"GET /channels?limit=200", reply{status: 200, body: `{"items":[` + channel + `]}`}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			l, err := a.ListChannels(ctx)
			return l[0].Id, err
		}},
		{call{"POST /channels", reply{status: 201, body: channel}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			c, err := a.CreateChannel(ctx, client.ChannelCreate{Name: name, ChatId: "-100", Language: client.EnUS, BotToken: &value})
			return c.Id, err
		}},
		{call{"GET /channels/" + idText, reply{status: 200, body: channel}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			c, err := a.GetChannel(ctx, entry)
			return c.Id, err
		}},
		{call{"PATCH /channels/" + idText, reply{status: 200, body: channel}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			c, err := a.UpdateChannel(ctx, entry, client.ChannelUpdate{BotToken: &value})
			return c.Id, err
		}},
		{call{"DELETE /channels/" + idText, reply{status: 204}}, func(ctx context.Context, a *client.API) (client.ID, error) {
			return entry, a.DeleteChannel(ctx, entry)
		}},
	}
	for _, c := range cases {
		t.Run(c.call.request, func(t *testing.T) {
			t.Parallel()
			f := newFixture(t, c.call)
			if got, err := c.run(t.Context(), f.api); err != nil || got != entry {
				t.Errorf("got %v, %v", got, err)
			}
		})
	}
}
