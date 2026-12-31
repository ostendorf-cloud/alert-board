// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"bytes"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/windkraft"
)

func windkraftBoard(t *testing.T, h http.HandlerFunc) (*fixture, *person, string) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	f := newFixture(t)
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	f.windkraft = windkraft.Options{Roots: roots, Allow: netip.Addr.IsLoopback}
	f.noApp = true
	f.handler = f.build(ada)
	return f, f.signIn(t, ada), srv.URL
}

func TestWindkraftAccess(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		status       int
		body, reason string
	}{
		{200, `{"access":"full"}`, "access"}, {200, `{"access":"read"}`, "access"}, {200, `{"access":"other"}`, "access"}, {200, "<html>", "unreachable"}, {404, "", "old"}, {401, "", "invalid"}, {302, "", "unreachable"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			t.Parallel()
			const token = "wkp_fixture"
			f, p, server := windkraftBoard(t, func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/v1/me/token" {
					t.Error("unexpected request")
				}
				w.Header().Set("Location", "/"+token)
				w.WriteHeader(tc.status)
				if tc.body == "" {
					_, _ = w.Write([]byte(token))
				} else {
					_, _ = w.Write([]byte(tc.body))
				}
			})
			for _, path := range []string{p.path("targets", "windkraft"), p.path("targets", "windkraft", "projects")} {
				rec := p.send(t, http.MethodPost, path, map[string]any{"server_url": server, "token": token, "project_id": uuid.New()})
				want(t, rec, 502)
				problem := decodeProblem(t, rec)
				if problem.Reason == nil || string(*problem.Reason) != "windkraft_"+tc.reason || strings.Contains(rec.Body.String(), token) {
					t.Error("wrong refusal or exposed credential")
				}
			}
			if len(p.targets(t)) != 0 || strings.Contains(f.log.String(), token) {
				t.Error("unexpected target or log")
			}
		})
	}
}

func TestWindkraftTicket(t *testing.T) {
	t.Parallel()
	project := uuid.New()
	var calls atomic.Int32
	var during func()
	f, p, server := windkraftBoard(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/me/token":
			_, _ = fmt.Fprint(w, `{"access":"create_tasks"}`)
		case "/v1/projects":
			if r.URL.Query().Get("limit") != "200" {
				t.Error("page size")
			}
			if r.URL.Query().Get("cursor") == "" {
				_, _ = fmt.Fprint(w, `{"items":[],"next_cursor":"next"}`)
				return
			}
			_, _ = fmt.Fprintf(w, `{"items":[{"name":"Shop","id":"%s"}]}`, project)
		case "/v1/tasks":
			if r.Header.Get("Authorization") != "Bearer wkp_second" {
				t.Error("did not use renewed token")
			}
			var body map[string]string
			if json.NewDecoder(r.Body).Decode(&body) != nil || len(body) != 4 || body["project_id"] != project.String() || body["title"] != "Title" || body["description"] != "Text" {
				t.Error("wrong task")
			}
			switch calls.Add(1) {
			case 1:
				w.WriteHeader(422)
			case 2:
				w.WriteHeader(503)
			case 3:
				if body["state"] != "backlog" {
					t.Error("wrong state")
				}
				during()
				w.WriteHeader(201)
				_, _ = fmt.Fprint(w, `{"number":12}`)
			default:
				if body["state"] != "new" {
					t.Error("wrong state")
				}
				w.WriteHeader(201)
				_, _ = fmt.Fprint(w, `{"number":13,"web_url":"https://example.org/tasks/13"}`)
			}
		default:
			t.Error("unexpected request")
		}
	})
	source := p.source(t, "alertmanager", false)
	want(t, f.deliver(t, source, fire("f1", "firing", f.clock.Now(), f.clock.Now())), 204)
	alert := p.alerts(t, "")[0].Id
	path := p.path("targets", "windkraft")
	input := map[string]any{"server_url": server + "/", "token": "wkp_first"}
	post := func(path string, data map[string]any) *httptest.ResponseRecorder {
		rec := p.send(t, http.MethodPost, path, data)
		if strings.Contains(rec.Body.String(), "wkp_") || strings.Contains(f.log.String(), "wkp_") {
			t.Fatal("exposed credential")
		}
		return rec
	}
	list := decode[gen.WindkraftProjects](t, post(path+"/projects", input), 200)
	if len(list.Items) != 1 || list.Items[0].Id != project || len(p.targets(t)) != 0 {
		t.Fatal("project discovery")
	}
	input["project_id"] = uuid.New()
	want(t, post(path, input), 502)
	input["project_id"] = project
	target := decode[gen.Target](t, post(path, input), 201)
	input["token"] = "wkp_second"
	if saved := decode[gen.Target](t, post(path, input), 201); saved.Id != target.Id || *saved.ProjectName != "Shop" || *saved.ServerUrl != server {
		t.Fatal("upsert")
	}
	checkStored := func(removed bool) {
		var token []byte
		var key *string
		err := f.pool.QueryRow(t.Context(), "SELECT token,key_id FROM targets WHERE id=$1", target.Id).Scan(&token, &key)
		if err != nil || (token == nil) != removed || (key == nil) != removed || bytes.Contains(token, []byte("wkp_")) {
			t.Fatal("credential storage")
		}
	}
	checkStored(false)
	route := p.path("alerts", alert.String(), "tickets")
	draft := map[string]any{"target_id": target.Id, "title": "Title", "body": "Text"}
	want(t, post(route, draft), 400)
	draft["state"] = "backlog"
	draft["title"] = strings.Repeat("a", 201)
	want(t, post(route, draft), 400)
	draft["title"] = "Title"
	want(t, post(route, draft), 502)
	if len(p.alert(t, alert).Tickets) != 0 {
		t.Fatal("refusal kept claim")
	}
	want(t, post(route, draft), 502)
	if got := p.alert(t, alert).Tickets; len(got) != 1 || got[0].Number != nil {
		t.Fatal("unclear claim")
	}
	want(t, post(route, draft), 409)
	f.clock.Advance(2 * time.Minute)
	during = func() {
		if p.send(t, http.MethodPost, route, draft).Code != 409 {
			t.Error("parallel claim")
		}
	}
	got := decode[gen.Ticket](t, post(route, draft), 201)
	if got.Url != nil || *got.Number != 12 || *got.ProjectName != "Shop" {
		t.Fatal("linkless confirmation")
	}
	f.clock.Advance(2 * time.Minute)
	want(t, post(route, draft), 409)
	want(t, p.send(t, http.MethodPost, p.path("alerts", alert.String(), "resolve"), nil), 200)
	want(t, f.deliver(t, source, fire("f1", "firing", f.clock.Now(), f.clock.Now())), 204)
	draft["state"] = "new"
	if next := decode[gen.Ticket](t, post(route, draft), 201); next.Url == nil || *next.Number != 13 || calls.Load() != 4 {
		t.Fatal("second episode")
	}
	want(t, p.send(t, http.MethodDelete, p.path("targets", target.Id.String()), nil), 204)
	checkStored(true)
	want(t, post(route, draft), 404)
	if len(p.alert(t, alert).Tickets) != 2 {
		t.Fatal("lost history")
	}
	if revived := decode[gen.Target](t, post(path, input), 201); revived.Id != target.Id {
		t.Fatal("revive")
	}
	checkStored(false)
}
