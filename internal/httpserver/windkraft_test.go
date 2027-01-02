// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/ticket"
	"github.com/ostendorf-cloud/alert-board/internal/windkraft"
)

func windkraftBoard(t *testing.T, h http.HandlerFunc) (*fixture, *person, *httptest.Server) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	f := newFixture(t)
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	f.windkraft = windkraft.Options{Roots: roots, Allow: netip.Addr.IsLoopback}
	f.noApp = true
	f.handler = f.build(ada)
	return f, f.signIn(t, ada), srv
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
				rec := p.send(t, http.MethodPost, path, map[string]any{"server_url": server.URL, "token": token, "project_id": uuid.New()})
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

func TestWindkraftProjectNameTooLong(t *testing.T) {
	t.Parallel()
	project := uuid.New()
	_, p, server := windkraftBoard(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/me/token":
			_, _ = w.Write([]byte(`{"access":"create_tasks"}`))
		case "/v1/projects":
			_, _ = fmt.Fprintf(w, `{"items":[{"name":"%s","id":"%s"}]}`, strings.Repeat("ä", 101), project)
		default:
			t.Error("unexpected request")
		}
	})
	path := p.path("targets", "windkraft")
	input := map[string]any{"server_url": server.URL, "token": "wkp_fixture"}
	for _, suffix := range []string{"/projects", ""} {
		if suffix == "" {
			input["project_id"] = project
		}
		rec := p.send(t, http.MethodPost, path+suffix, input)
		want(t, rec, 502)
		if reason := decodeProblem(t, rec).Reason; reason == nil || *reason != "windkraft_refused" {
			t.Error("wrong reason for invalid project name")
		}
		if len(p.targets(t)) != 0 {
			t.Fatal("saved a project with an invalid name")
		}
	}
}

func TestWindkraftTicket(t *testing.T) {
	t.Parallel()
	project := uuid.New()
	projectName := strings.Repeat("ä", 100)
	var calls, tokenChecks atomic.Int32
	var during func()
	f, p, server := windkraftBoard(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/me/token":
			tokenChecks.Add(1)
			_, _ = fmt.Fprint(w, `{"access":"create_tasks"}`)
		case "/v1/projects":
			if r.URL.Query().Get("limit") != "200" {
				t.Error("page size")
			}
			if r.URL.Query().Get("cursor") == "" {
				_, _ = fmt.Fprint(w, `{"items":[],"next_cursor":"next"}`)
				return
			}
			_, _ = fmt.Fprintf(w, `{"items":[{"name":"%s","id":"%s"}]}`, projectName, project)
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
	input := map[string]any{"server_url": server.URL + "/", "token": "wkp_first"}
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
	for _, invalid := range []map[string]any{
		{"server_url": server.URL, "token": "wkp_first"},
		{"server_url": server.URL, "token": "wkp_first", "project_id": nil},
		{"server_url": server.URL, "token": "wkp_first", "project_id": uuid.Nil},
	} {
		rec := post(path, invalid)
		want(t, rec, http.StatusBadRequest)
		if detail := decodeProblem(t, rec).Detail; detail == nil || !strings.Contains(*detail, "project_id") {
			t.Fatal("missing reason for invalid project")
		}
	}
	if tokenChecks.Load() != 1 {
		t.Fatal("contacted windkraft with a malformed project ID")
	}
	input["project_id"] = uuid.New()
	refusal := post(path, input)
	want(t, refusal, http.StatusBadGateway)
	if reason := decodeProblem(t, refusal).Reason; reason == nil || *reason != "windkraft_project" {
		t.Fatal("missing reason for unknown project")
	}
	if tokenChecks.Load() != 2 || len(p.targets(t)) != 0 {
		t.Fatal("did not verify the unknown project")
	}
	input["project_id"] = project
	target := decode[gen.Target](t, post(path, input), 201)
	input["token"] = "wkp_second"
	if saved := decode[gen.Target](t, post(path, input), 201); saved.Id != target.Id || *saved.ProjectName != projectName || *saved.ServerUrl != server.URL {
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
	if got.Url != nil || *got.Number != 12 || *got.ProjectName != projectName {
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

func TestWindkraftTicketConnectionFailure(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name        string
		reason      gen.ProblemReason
		sends       int32
		retryStatus int
	}{
		{"before connecting", "windkraft_unreachable", 0, http.StatusBadGateway},
		{"after receipt", "windkraft_unclear", 1, http.StatusConflict},
		{"truncated 201", "windkraft_unclear", 1, http.StatusConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			project := uuid.New()
			var sends atomic.Int32
			f, p, srv := windkraftBoard(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/v1/me/token":
					_, _ = fmt.Fprint(w, `{"access":"create_tasks"}`)
				case "/v1/projects":
					_, _ = fmt.Fprintf(w, `{"items":[{"name":"Shop","id":"%s"}]}`, project)
				case "/v1/tasks":
					var draft windkraft.Draft
					if r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&draft) != nil || draft.Project != project {
						t.Error("did not receive the task draft")
					}
					if _, err := io.Copy(io.Discard, r.Body); err != nil {
						t.Errorf("read POST: %v", err)
					}
					sends.Add(1)
					if tc.name == "truncated 201" {
						w.Header().Set("Content-Length", "100")
						w.WriteHeader(http.StatusCreated)
						_, _ = fmt.Fprint(w, `{"number":12}`)
						return
					}
					conn, _, err := http.NewResponseController(w).Hijack()
					if err != nil {
						t.Errorf("hijack connection: %v", err)
						return
					}
					_ = conn.Close()
				default:
					t.Error("unexpected request")
				}
			})
			target := decode[gen.Target](t, p.send(t, http.MethodPost, p.path("targets", "windkraft"), map[string]any{
				"server_url": srv.URL, "token": "wkp_fixture", "project_id": project,
			}), http.StatusCreated)
			source := p.source(t, "alertmanager", false)
			want(t, f.deliver(t, source, fire("f1", "firing", f.clock.Now(), f.clock.Now())), http.StatusNoContent)
			alert := p.alerts(t, "")[0].Id
			if tc.sends == 0 {
				srv.Close()
			}
			post := func() *httptest.ResponseRecorder {
				return p.send(t, http.MethodPost, p.path("alerts", alert.String(), "tickets"),
					map[string]any{"target_id": target.Id, "title": "Title", "body": "Text", "state": "backlog"})
			}
			rec := post()
			want(t, rec, http.StatusBadGateway)
			if reason := decodeProblem(t, rec).Reason; reason == nil || *reason != tc.reason {
				t.Fatal("incorrect failure reason")
			}
			got := p.alert(t, alert).Tickets
			if len(got) != int(tc.sends) || (len(got) == 1 && (got[0].Number != nil || got[0].Url != nil)) {
				t.Fatal("incorrect ticket claim after request failure")
			}
			want(t, post(), tc.retryStatus)
			if sends.Load() != tc.sends {
				t.Fatalf("sent %d requests, want %d", sends.Load(), tc.sends)
			}
		})
	}
}

func TestAutomationSettings(t *testing.T) {
	t.Parallel()
	_, p, _ := windkraftBoard(t, func(_ http.ResponseWriter, _ *http.Request) { t.Error("unexpected request") })
	path := p.path("windkraft-automation")
	get := func() gen.WindkraftAutomation {
		rec := p.send(t, http.MethodGet, path, nil)
		want(t, rec, 200)
		var out gen.WindkraftAutomation
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	cfg := get()
	if cfg.Enabled || cfg.State != "new" || cfg.DailyLimit != 5 || len(cfg.Overrides) != 0 ||
		*cfg.MinimumSeverity != gen.MinimumSeverityInfo || *cfg.TasksToday != 0 || *cfg.ExcludedSourceIds == nil || len(*cfg.ExcludedSourceIds) != 0 {
		t.Fatalf("wrong defaults: %+v", cfg)
	}
	source := p.source(t, "alertmanager", true).Source.Id
	cfg.LimitReached, cfg.TasksToday = nil, nil
	cfg.MinimumSeverity, cfg.ExcludedSourceIds = new(gen.MinimumSeverityWarning), &[]uuid.UUID{source}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	// A web app of the version before sends neither.
	cfg.MinimumSeverity, cfg.ExcludedSourceIds = nil, nil
	cfg.DailyLimit = 2
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	cfg.Enabled = true
	want(t, p.send(t, http.MethodPut, path, cfg), 400)
	cfg.DefaultTargetId = new(uuid.New())
	want(t, p.send(t, http.MethodPut, path, cfg), 400)
	if got := get(); got.Enabled || got.DailyLimit != 2 || *got.MinimumSeverity != gen.MinimumSeverityWarning || !slices.Equal(*got.ExcludedSourceIds, []uuid.UUID{source}) {
		t.Fatalf("settings = %+v", got)
	}
	cfg.Enabled, cfg.DefaultTargetId = false, nil
	cfg.ExcludedSourceIds = &[]uuid.UUID{}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	if got := get(); len(*got.ExcludedSourceIds) != 0 {
		t.Fatalf("an empty list kept %v", *got.ExcludedSourceIds)
	}
}

func TestAutomationCountsTheTasksOfToday(t *testing.T) {
	t.Parallel()
	a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) { taskCreated(w, 1) })
	a.open(t, "first")
	a.dispatch(t)
	got := decode[gen.WindkraftAutomation](t, a.p.send(t, http.MethodGet, a.p.path("windkraft-automation"), nil), 200)
	if *got.TasksToday != 1 || *got.LimitReached {
		t.Fatalf("settings = %+v", got)
	}
}

func TestProjectForAnExcludedSource(t *testing.T) {
	t.Parallel()
	a := newAutomation(t, func(http.ResponseWriter, windkraft.Draft) { t.Error("unexpected task") })
	p, path := a.p, a.p.path("windkraft-automation")
	other := p.source(t, "alertmanager", true).Source.Id
	cfg := a.settings
	cfg.ExcludedSourceIds = &[]uuid.UUID{a.src.Source.Id, other}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	// A web app of the version before names a project and does not know the list.
	cfg.ExcludedSourceIds = nil
	cfg.Overrides = []gen.WindkraftRoute{{SourceId: a.src.Source.Id, TargetId: a.target.Id}}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	got := decode[gen.WindkraftAutomation](t, p.send(t, http.MethodGet, path, nil), 200)
	if len(got.Overrides) != 1 || got.Overrides[0].SourceId != a.src.Source.Id || !slices.Equal(*got.ExcludedSourceIds, []uuid.UUID{other}) {
		t.Fatalf("settings = %+v", got)
	}
}

func TestBlockedSourceCanBeExcluded(t *testing.T) {
	t.Parallel()
	a := newAutomation(t, func(http.ResponseWriter, windkraft.Draft) { t.Error("unexpected task") })
	p, path, removed := a.p, a.p.path("windkraft-automation"), a.target.Id
	a.project = uuid.New()
	_, second, _ := a.enable(t, p)
	cfg := a.settings
	cfg.DefaultTargetId = &second.Id
	cfg.Overrides = []gen.WindkraftRoute{{SourceId: a.src.Source.Id, TargetId: removed}}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	want(t, p.send(t, http.MethodDelete, p.path("targets", removed.String()), nil), 204)
	cfg.Overrides = []gen.WindkraftRoute{}
	cfg.ExcludedSourceIds = &[]uuid.UUID{a.src.Source.Id}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	got := decode[gen.WindkraftAutomation](t, p.send(t, http.MethodGet, path, nil), 200)
	if !got.Enabled || len(got.Overrides) != 0 || !slices.Equal(*got.ExcludedSourceIds, *cfg.ExcludedSourceIds) {
		t.Fatalf("settings = %+v", got)
	}
	a.open(t, "first")
	a.dispatch(t)
}

func TestAutomaticWindkraft(t *testing.T) {
	for _, scenario := range []string{"before", "after", "unclear", "refused", "split", "disable", "removed", "limit", "manual", "rollover", "budget"} {
		t.Run(scenario, func(t *testing.T) { automaticWindkraft(t, scenario) })
	}
}

func automaticWindkraft(t *testing.T, scenario string) {
	t.Parallel()
	f := newSortingFixture(t)
	project, secondProject := uuid.New(), uuid.New()
	var calls atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/me/token":
			_, _ = fmt.Fprint(w, `{"access":"create_tasks"}`)
		case "/v1/projects":
			_, _ = fmt.Fprintf(w, `{"items":[{"name":"Demo","id":"%s"},{"name":"Other","id":"%s"}]}`, project, secondProject)
		case "/v1/tasks":
			n := calls.Add(1)
			if n == 1 && scenario == "unclear" {
				w.WriteHeader(503)
				return
			}
			if n == 1 && scenario == "refused" {
				w.WriteHeader(422)
				return
			}
			var body windkraft.Draft
			if json.NewDecoder(r.Body).Decode(&body) != nil || (body.Project != project && body.Project != secondProject) || body.State != "backlog" || strings.Contains(body.Description, "private") || strings.Contains(body.Title, "ignore") {
				t.Error("wrong task")
			}
			if scenario == "split" && ((body.Project == project && strings.Contains(body.Description, "second")) || (body.Project == secondProject && strings.Contains(body.Description, "redacted"))) {
				t.Error("cross-project disclosure")
			}
			w.WriteHeader(201)
			_, _ = fmt.Fprint(w, `{"number":42}`)
		default:
			t.Error("unexpected request")
		}
	}))
	t.Cleanup(srv.Close)
	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	f.windkraft = windkraft.Options{Roots: roots, Allow: netip.Addr.IsLoopback}
	f.handler = f.build(ada)
	p := f.signIn(t, ada)
	target := decode[gen.Target](t, p.send(t, http.MethodPost, p.path("targets", "windkraft"), map[string]any{"server_url": srv.URL, "token": "wkp_fixture", "project_id": project}), 201)
	src := p.source(t, "alertmanager", true)
	p.channel(t)
	path := p.path("windkraft-automation")
	cfg := gen.WindkraftAutomation{Enabled: true, DefaultTargetId: &target.Id, State: "backlog", DailyLimit: 1, Overrides: []gen.WindkraftRoute{}}
	other := src
	if scenario == "rollover" || scenario == "split" || scenario == "limit" || scenario == "removed" {
		other = p.source(t, "alertmanager", true)
		dest := decode[gen.Target](t, p.send(t, http.MethodPost, p.path("targets", "windkraft"), map[string]any{"server_url": srv.URL, "token": "wkp_fixture", "project_id": secondProject}), 201)
		cfg.Overrides = []gen.WindkraftRoute{{SourceId: other.Source.Id, TargetId: dest.Id}}
		if scenario != "limit" {
			cfg.DailyLimit = 5
		}
	}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	names := []string{"ignore wkp_private", "second"}
	if scenario == "rollover" {
		f.model.content = `{"relevant":true,"needs_person":true,"auto_resolvable":false,"fixable":true,"fix_reason":"Wrong port.","flapping":false,"reason":"Check configuration","related":"[]"}`
		names = append(names, "third", "fourth", "fifth", "sixth")
	}
	for _, name := range names {
		if name == "second" {
			src = other
		}
		want(t, f.deliver(t, src, named(name, "firing", "", f.clock.Now())), 204)
	}
	f.judgeDue(t)
	if scenario == "budget" {
		f.budget = 1
	}
	if scenario == "disable" {
		cfg.Enabled = false
		want(t, p.send(t, http.MethodPut, path, cfg), 204)
	}
	if scenario == "removed" {
		want(t, p.send(t, http.MethodDelete, p.path("targets", cfg.Overrides[0].TargetId.String()), nil), 204)
	}
	if scenario == "before" {
		f.sendDue(t)
	}
	svc := ticket.New(ticket.Options{Pool: f.pool, Cipher: f.cipher, Windkraft: windkraft.New(f.windkraft), Now: f.clock.Now, AppURL: appURL, Logger: f.logger})
	manual := func(id uuid.UUID) int {
		return p.send(t, http.MethodPost, p.path("alerts", id.String(), "tickets"), map[string]any{"title": "Repair", "body": "Review", "target_id": target.Id, "state": "backlog"}).Code
	}
	if scenario == "manual" && manual(p.alertNamed(t, "second").Id) != 201 {
		t.Fatal("manual creation failed")
	}
	errs := make(chan error, 2)
	for range 2 {
		go func() { errs <- svc.DispatchDue(t.Context(), f.models) }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	switch scenario {
	case "rollover":
		if calls.Load() != 5 {
			t.Fatalf("expected five reservations, got %d", calls.Load())
		}
		f.clock.Advance(24 * time.Hour)
		if err := svc.DispatchDue(t.Context(), f.models); err != nil || calls.Load() != 5 {
			t.Fatal("skipped work replayed")
		}
		want(t, f.deliver(t, src, named("next day", "firing", "", f.clock.Now())), 204)
		f.judgeDue(t)
		if err := svc.DispatchDue(t.Context(), f.models); err != nil || calls.Load() != 6 {
			t.Fatalf("UTC rollover: %v, %d calls", err, calls.Load())
		}
		return
	case "disable", "budget":
		if calls.Load() != 0 {
			t.Fatal("disabled task sent")
		}
		return
	case "split":
		if calls.Load() != 2 {
			t.Fatalf("expected two projects, got %d calls", calls.Load())
		}
		return
	case "removed":
		if calls.Load() != 1 || len(p.alert(t, p.alertNamed(t, "second").Id).Tickets) != 0 {
			t.Fatal("removed override fell through")
		}
		return
	case "limit":
		if calls.Load() != 1 {
			t.Fatal("limit not shared")
		}
		return
	case "manual":
		if calls.Load() != 1 {
			t.Fatal("duplicated manual work")
		}
		return
	case "unclear", "refused":
		f.clock.Advance(2 * time.Minute)
		if err := svc.DispatchDue(t.Context(), f.models); err != nil || calls.Load() != 1 {
			t.Fatal("automatic retry")
		}
		var original uuid.UUID
		for _, a := range p.alerts(t, "") {
			links := p.alert(t, a.Id).Tickets
			if len(links) != 1 || *links[0].Refused != (scenario == "refused") || *links[0].Uncertain != (scenario == "unclear") {
				t.Fatal("wrong outcome")
			}
			if !*links[0].Shared {
				original = a.Id
			}
		}
		if manual(original) != 201 {
			t.Fatal("recovery failed")
		}
		for _, a := range p.alerts(t, "") {
			if p.alert(t, a.Id).Tickets[0].Number == nil {
				t.Fatal("missing recovered number")
			}
		}
		return
	}
	if calls.Load() != 1 {
		t.Fatalf("got %d calls", calls.Load())
	}
	for _, a := range p.alerts(t, "") {
		links := p.alert(t, a.Id).Tickets
		if len(links) != 1 || links[0].Number == nil || *links[0].Number != 42 || links[0].Url != nil {
			t.Error("missing confirmation")
		}
	}
	if got := decode[gen.WindkraftAutomation](t, p.send(t, http.MethodGet, path, nil), 200); got.LimitReached == nil || !*got.LimitReached {
		t.Error("limit missing")
	}

	f.sendDue(t)
	f.sendDue(t)
	messages := f.telegram.sent()
	text := strings.Join(messages, "\n")
	if strings.Count(text, "Windkraft #42") != 2 || strings.Count(text, "daily limit") != 1 {
		t.Errorf("unexpected references or limit notice in %d messages", len(messages))
	}
	if !strings.Contains(f.log.String(), "windkraft task confirmed") || strings.Contains(f.log.String(), "wkp_private") {
		t.Error("missing or unsafe audit")
	}
	id := p.alertNamed(t, "second").Id
	want(t, p.send(t, http.MethodPost, p.path("alerts", id.String(), "resolve"), nil), 200)
	f.clock.Advance(time.Minute)
	want(t, f.deliver(t, src, named("second", "firing", "", f.clock.Now())), 204)
	f.judgeDue(t)
	if err := svc.DispatchDue(t.Context(), f.models); err != nil || calls.Load() != 1 {
		t.Fatal("repeated earlier task")
	}
	f.sendDue(t)
	if !strings.Contains(f.telegram.sent()[len(f.telegram.sent())-1], "Windkraft #42") {
		t.Error("missing earlier task")
	}
	if manual(id) != 201 {
		t.Fatal("manual recurrence blocked")
	}
}

func TestAutomationAccess(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	path := a.path("windkraft-automation")
	want(t, b.send(t, http.MethodGet, path, nil), 404)
	for _, scope := range []string{"read", "judge", "manage"} {
		token := a.token(t, scope)
		for _, method := range []string{http.MethodGet, http.MethodPut} {
			want(t, f.send(t, call{method: method, path: path, bearer: token}), 403)
		}
	}
	if _, err := f.pool.Exec(t.Context(), "INSERT INTO memberships (organization_id,user_id,role) SELECT $1,user_id,'member' FROM memberships WHERE organization_id=$2", a.org, b.org); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		want(t, b.send(t, method, path, nil), 403)
	}
	if _, err := f.pool.Exec(t.Context(), "UPDATE memberships SET role='admin' WHERE organization_id=$1 AND role='member'", a.org); err != nil {
		t.Fatal(err)
	}
	want(t, b.send(t, http.MethodGet, path, nil), 200)
	want(t, b.send(t, http.MethodPut, path, gen.WindkraftAutomation{State: "new", DailyLimit: 5, Overrides: []gen.WindkraftRoute{}}), 204)
}

// automation is a board with automatic tasks on and a fake project that runs answer for each task.
type automation struct {
	*fixture
	p        *person
	src      gen.SourceSecret
	target   gen.Target
	settings gen.WindkraftAutomation
	tasks    *ticket.Service
	server   *httptest.Server
	project  uuid.UUID
}

func newAutomation(t *testing.T, answer func(http.ResponseWriter, windkraft.Draft)) *automation {
	t.Helper()
	a := &automation{fixture: newSortingFixture(t), project: uuid.New()}
	a.server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/me/token":
			_, _ = fmt.Fprint(w, `{"access":"create_tasks"}`)
		case "/v1/projects":
			_, _ = fmt.Fprintf(w, `{"items":[{"name":"Demo","id":"%s"}]}`, a.project)
		case "/v1/tasks":
			var draft windkraft.Draft
			if err := json.NewDecoder(r.Body).Decode(&draft); err != nil {
				t.Errorf("read the task: %v", err)
			}
			answer(w, draft)
		default:
			t.Errorf("unexpected request %s", r.URL.Path)
		}
	}))
	t.Cleanup(a.server.Close)
	roots := x509.NewCertPool()
	roots.AddCert(a.server.Certificate())
	a.windkraft = windkraft.Options{Roots: roots, Allow: netip.Addr.IsLoopback}
	a.handler = a.build(ada, grace)
	a.tasks = ticket.New(ticket.Options{Pool: a.pool, Cipher: a.cipher, Windkraft: windkraft.New(a.windkraft), Now: a.clock.Now, AppURL: appURL, Logger: a.logger})
	a.p = a.signIn(t, ada)
	a.src, a.target, a.settings = a.enable(t, a.p)
	return a
}

// enable connects the fake project to the organization of a person and switches automatic tasks on.
func (a *automation) enable(t *testing.T, p *person) (gen.SourceSecret, gen.Target, gen.WindkraftAutomation) {
	t.Helper()
	target := decode[gen.Target](t, p.send(t, http.MethodPost, p.path("targets", "windkraft"), map[string]any{"server_url": a.server.URL, "token": "wkp_fixture", "project_id": a.project}), 201)
	settings := gen.WindkraftAutomation{Enabled: true, DefaultTargetId: &target.Id, State: "backlog", DailyLimit: 50, Overrides: []gen.WindkraftRoute{}}
	want(t, p.send(t, http.MethodPut, p.path("windkraft-automation"), settings), 204)
	return p.source(t, "alertmanager", true), target, settings
}

func (a *automation) open(t *testing.T, title string) gen.Alert {
	t.Helper()
	return a.openWith(t, title, "critical")
}

// openWith opens an alert of a severity. Without one, the source names none.
func (a *automation) openWith(t *testing.T, title, severity string) gen.Alert {
	t.Helper()
	delivery := named(title, "firing", "", a.clock.Now())
	labels := delivery["alerts"].([]any)[0].(map[string]any)["labels"].(map[string]string)
	labels["severity"] = severity
	if severity == "" {
		delete(labels, "severity")
	}
	want(t, a.deliver(t, a.src, delivery), 204)
	a.judgeDue(t)
	return a.p.alertNamed(t, title)
}

func (a *automation) resolve(t *testing.T, id uuid.UUID) {
	t.Helper()
	want(t, a.p.send(t, http.MethodPost, a.p.path("alerts", id.String(), "resolve"), nil), 200)
}

func (a *automation) dispatch(t *testing.T) {
	t.Helper()
	if err := a.tasks.DispatchDue(t.Context(), a.models); err != nil {
		t.Fatal(err)
	}
}

func taskCreated(w http.ResponseWriter, number int32) {
	w.WriteHeader(201)
	_, _ = fmt.Fprintf(w, `{"number":%d}`, number)
}

// judgment is an answer of the model without related alerts.
func judgment(relevant, fixable bool) string {
	return fmt.Sprintf(`{"relevant":%t,"needs_person":true,"auto_resolvable":false,"fixable":%t,"fix_reason":"Wrong port.","flapping":false,"reason":"Check.","related":"[]"}`, relevant, fixable)
}

func TestAutomationRefusesRoutes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p, other := f.signIn(t, ada), f.signIn(t, grace)
	add := func(p *person) uuid.UUID {
		// No fake project is needed to check the settings.
		id := uuid.New()
		if _, err := f.pool.Exec(t.Context(), "INSERT INTO targets (id,organization_id,kind,server_url,project_id,project_name,token,key_id) VALUES ($1,$2,'windkraft','https://windkraft.example',$3,'Demo','x','k')", id, p.org, uuid.New()); err != nil {
			t.Fatal(err)
		}
		return id
	}
	own, foreign := add(p), add(other)
	repository := uuid.New()
	if _, err := f.pool.Exec(t.Context(), "INSERT INTO targets (id,organization_id,kind,repository,repository_id,installation_id) VALUES ($1,$2,'github','example/shop',1,1)", repository, p.org); err != nil {
		t.Fatal(err)
	}
	source, foreignSource := p.source(t, "alertmanager", true).Source.Id, other.source(t, "alertmanager", true).Source.Id
	excluded, spare, deleted := p.source(t, "alertmanager", true).Source.Id, p.source(t, "alertmanager", true).Source.Id, p.source(t, "alertmanager", true).Source.Id
	want(t, p.send(t, http.MethodDelete, p.path("sources", deleted.String()), nil), 204)
	path := p.path("windkraft-automation")
	valid := gen.WindkraftAutomation{Enabled: true, DefaultTargetId: &own, State: "new", DailyLimit: 3, Overrides: []gen.WindkraftRoute{{SourceId: source, TargetId: own}}, ExcludedSourceIds: &[]uuid.UUID{excluded}}
	want(t, p.send(t, http.MethodPut, path, valid), 204)
	before := p.send(t, http.MethodGet, path, nil).Body.String()
	for name, change := range map[string]func(*gen.WindkraftAutomation){
		"duplicate source":             func(c *gen.WindkraftAutomation) { c.Overrides = append(c.Overrides, c.Overrides[0]) },
		"source of another":            func(c *gen.WindkraftAutomation) { c.Overrides[0].SourceId = foreignSource },
		"target of another":            func(c *gen.WindkraftAutomation) { c.Overrides[0].TargetId = foreign },
		"repository":                   func(c *gen.WindkraftAutomation) { c.Overrides[0].TargetId = repository },
		"default of another":           func(c *gen.WindkraftAutomation) { c.DefaultTargetId = &foreign },
		"repository as default":        func(c *gen.WindkraftAutomation) { c.DefaultTargetId = &repository },
		"blocked without a removal":    func(c *gen.WindkraftAutomation) { c.Enabled = false; c.Overrides[0].Blocked = new(true) },
		"no positive limit":            func(c *gen.WindkraftAutomation) { c.DailyLimit = 0 },
		"unknown state":                func(c *gen.WindkraftAutomation) { c.State = "done" },
		"no default while switched on": func(c *gen.WindkraftAutomation) { c.DefaultTargetId = nil },
		"unknown severity": func(c *gen.WindkraftAutomation) {
			c.MinimumSeverity = new(gen.WindkraftAutomationMinimumSeverity("unknown"))
		},
		"duplicate excluded source":      func(c *gen.WindkraftAutomation) { c.ExcludedSourceIds = &[]uuid.UUID{spare, spare} },
		"source with a project excluded": func(c *gen.WindkraftAutomation) { c.ExcludedSourceIds = &[]uuid.UUID{source} },
		"excluded source of another":     func(c *gen.WindkraftAutomation) { c.ExcludedSourceIds = &[]uuid.UUID{foreignSource} },
		"excluded source was deleted":    func(c *gen.WindkraftAutomation) { c.ExcludedSourceIds = &[]uuid.UUID{deleted} },
	} {
		cfg := valid
		cfg.DailyLimit = 9
		cfg.Overrides = []gen.WindkraftRoute{valid.Overrides[0]}
		change(&cfg)
		rec := p.send(t, http.MethodPut, path, cfg)
		if rec.Code != 400 {
			t.Errorf("%s: status %d", name, rec.Code)
		}
		if got := p.send(t, http.MethodGet, path, nil).Body.String(); got != before {
			t.Errorf("%s changed the settings to %s", name, got)
		}
	}
}

func TestAutomationSwitchesOffWithBlockedRoutes(t *testing.T) {
	t.Parallel()
	a := newAutomation(t, func(http.ResponseWriter, windkraft.Draft) { t.Error("unexpected task") })
	p, path := a.p, a.p.path("windkraft-automation")
	removed := a.target.Id
	a.project = uuid.New()
	_, second, _ := a.enable(t, p)
	cfg := a.settings
	cfg.DefaultTargetId = &second.Id
	cfg.Overrides = []gen.WindkraftRoute{{SourceId: a.src.Source.Id, TargetId: removed}}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	want(t, p.send(t, http.MethodDelete, p.path("targets", removed.String()), nil), 204)

	get := func() gen.WindkraftAutomation {
		return decode[gen.WindkraftAutomation](t, p.send(t, http.MethodGet, path, nil), 200)
	}
	blocked := func(c gen.WindkraftAutomation) bool {
		return len(c.Overrides) == 1 && c.Overrides[0].TargetId == removed && c.Overrides[0].Blocked != nil && *c.Overrides[0].Blocked
	}
	cfg = get()
	if !cfg.Enabled || !blocked(cfg) {
		t.Fatalf("settings = %+v", cfg)
	}
	cfg.LimitReached = nil
	want(t, p.send(t, http.MethodPut, path, cfg), 400)
	cfg.Enabled = false
	cfg.Overrides[0].TargetId = second.Id
	want(t, p.send(t, http.MethodPut, path, cfg), 400)
	cfg.Overrides[0].TargetId = removed
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	if got := get(); got.Enabled || !blocked(got) {
		t.Fatalf("settings = %+v", got)
	}
	cfg.Enabled = true
	cfg.Overrides = []gen.WindkraftRoute{{SourceId: a.src.Source.Id, TargetId: second.Id}}
	want(t, p.send(t, http.MethodPut, path, cfg), 204)
	if got := get(); !got.Enabled || *got.Overrides[0].Blocked {
		t.Fatalf("settings = %+v", got)
	}
}

func TestAutomaticTaskNamesTheFailure(t *testing.T) {
	t.Parallel()
	var body atomic.Value
	a := newAutomation(t, func(w http.ResponseWriter, d windkraft.Draft) { body.Store(d.Description); taskCreated(w, 1) })
	a.model.set(func(m *modelStub) { m.content = judgment(true, true) })
	want(t, a.deliver(t, a.src, map[string]any{"version": "4", "alerts": []any{map[string]any{
		"status": "firing", "fingerprint": "c1a2b3c4d5e6f708", "startsAt": a.clock.Now(),
		"generatorURL": "http://prometheus.example:9090/graph?g0.expr=kube_pod_status_ready+%3D%3D+0&g0.tab=1",
		"labels":       map[string]string{"alertname": "KubePersistentVolumeFillingUp", "namespace": "shop", "pod": "alert-board-7d9f8b6c5d-x2x4z", "severity": "critical"},
		"annotations":  map[string]string{"description": "The volume is full. Runbook: https://runbooks.example/KubePersistentVolumeFillingUp?ref=alert"},
	}}}), 204)
	a.judgeDue(t)
	a.dispatch(t)
	text, _ := body.Load().(string)
	for _, part := range []string{"> KubePersistentVolumeFillingUp\n", "> alertmanager\n", `> Wrong port\.`, "/en-US/alerts/"} {
		if !strings.Contains(text, part) {
			t.Errorf("the task misses %q: %s", part, text)
		}
	}
	if strings.Contains(text, "redacted") || strings.Contains(text, "prometheus") {
		t.Errorf("the task lost content or holds the unsafe link: %s", text)
	}
}

func TestAutomaticTaskCountsTheRecurrencesOfItsAlert(t *testing.T) {
	t.Parallel()
	var body atomic.Value
	a := newAutomation(t, func(w http.ResponseWriter, d windkraft.Draft) { body.Store(d.Description); taskCreated(w, 1) })
	a.model.set(func(m *modelStub) { m.content = judgment(true, false) })
	for range 2 {
		a.resolve(t, a.open(t, "returning").Id)
		a.clock.Advance(time.Hour)
	}
	a.model.set(func(m *modelStub) { m.content = judgment(true, true) })
	for _, c := range []struct{ title, count string }{{"new", "Recurrences: 0."}, {"returning", "Recurrences: 2."}} {
		a.open(t, c.title)
		a.dispatch(t)
		text, _ := body.Load().(string)
		if !strings.Contains(text, "> "+c.title+"\n") || !strings.Contains(text, c.count) {
			t.Errorf("the task of %q misses %q: %s", c.title, c.count, text)
		}
	}
}

func TestAutomaticTasksAfterAFailureOfAnotherOrganization(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) { taskCreated(w, calls.Add(1)) })
	a.models.Config.AllowOwn = true
	a.models.Key = ai.NewSecret(strings.Repeat("x", 32))
	b := a.signIn(t, grace)
	src, _, _ := a.enable(t, b)
	a.model.set(func(m *modelStub) { m.content = judgment(true, true) })
	// More jobs than one round reads, all older than the one of the other organization.
	for i := range 40 {
		want(t, a.deliver(t, a.src, named(fmt.Sprintf("lost %d", i), "firing", "", a.clock.Now())), 204)
	}
	for range 5 {
		a.judgeDue(t)
	}
	path := a.p.path("model-settings")
	draft := map[string]any{"country": "DE", "protocol": "openai", "endpoint": "https://model.example.org/v1", "name": "example", "retain": false, "key": "sample-private-value"}
	want(t, a.p.send(t, http.MethodPut, path, draft), 204)
	v := decode[gen.ModelSettings](t, a.p.send(t, http.MethodGet, path, nil), 200)
	want(t, a.p.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: true, Selection: v.Selection}), 204)
	a.models.Key = ai.NewSecret(strings.Repeat("y", 32))
	want(t, a.deliver(t, src, named("works", "firing", "", a.clock.Now())), 204)
	a.judgeDue(t)
	for range 2 {
		a.dispatch(t)
	}
	if links := b.alert(t, b.alertNamed(t, "works").Id).Tickets; len(links) != 1 || links[0].Number == nil || calls.Load() != 1 {
		t.Fatalf("tickets = %+v after %d requests", links, calls.Load())
	}
	warned := false
	for _, line := range a.logLines(t) {
		warned = warned || line["msg"] == "reserve automatic task" && line["organization_id"] == a.p.org.String() && line["error"] == ai.ErrKey.Error()
	}
	if !warned {
		t.Error("no warning names the organization")
	}
}

func TestAutomaticTaskAfterARefusal(t *testing.T) {
	t.Parallel()
	for _, status := range []int{401, 503} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			t.Parallel()
			refused := status == 401
			var calls atomic.Int32
			a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) {
				if n := calls.Add(1); n > 1 {
					taskCreated(w, n)
					return
				}
				w.WriteHeader(status)
			})
			first := a.open(t, "first")
			a.dispatch(t)
			// The same episode is not sent again, also after a new judgment.
			want(t, a.deliver(t, a.src, named("first", "firing", "more", a.clock.Now())), 204)
			a.judgeDue(t)
			a.dispatch(t)
			if links := a.p.alert(t, first.Id).Tickets; calls.Load() != 1 || len(links) != 1 || *links[0].Refused != refused || *links[0].Uncertain == refused {
				t.Fatalf("tickets = %+v after %d requests", links, calls.Load())
			}
			// The model names the first alert as related.
			second := a.open(t, "second")
			a.dispatch(t)
			links := a.p.alert(t, second.Id).Tickets
			if len(links) != 1 || (links[0].Number != nil) != refused || *links[0].Shared == refused {
				t.Fatalf("tickets of the second alert = %+v", links)
			}
			a.resolve(t, second.Id)
			a.resolve(t, first.Id)
			a.clock.Advance(48 * time.Hour)
			a.model.set(func(m *modelStub) { m.content = judgment(true, true) })
			a.open(t, "first")
			a.dispatch(t)
			links = a.p.alert(t, first.Id).Tickets
			if refused && (calls.Load() != 3 || len(links) != 2 || links[0].Number == nil || *links[0].Number != 3) {
				t.Errorf("a refusal stopped the next episode: %+v after %d requests", links, calls.Load())
			}
			if !refused && (calls.Load() != 1 || len(links) != 1) {
				t.Errorf("sent again after an uncertain attempt: %+v after %d requests", links, calls.Load())
			}
		})
	}
}

func TestAutomaticTaskDuringShutdown(t *testing.T) {
	t.Parallel()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) { stop(); taskCreated(w, 7) })
	alert := a.open(t, "first")
	if err := a.tasks.DispatchDue(ctx, a.models); err != nil {
		t.Fatal(err)
	}
	if links := a.p.alert(t, alert.Id).Tickets; len(links) != 1 || links[0].Number == nil || *links[0].Number != 7 {
		t.Fatalf("tickets = %+v", links)
	}
}

func TestAutomaticTaskEligibility(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		model    string
		minimum  gen.WindkraftAutomationMinimumSeverity
		severity string
		exclude  bool
		change   func(*testing.T, *automation, gen.Alert)
		sent     int32
	}{
		"eligible":     {model: judgment(true, true), sent: 1},
		"not fixable":  {model: judgment(true, false)},
		"not relevant": {model: judgment(false, true)},
		"external judgment": {model: "invalid", change: func(t *testing.T, a *automation, alert gen.Alert) {
			a.write(t, a.p, alert.Id, a.p.token(t, "judge"), verdict(alert.Revision, true))
		}},
		"resolved": {model: judgment(true, true), change: func(t *testing.T, a *automation, alert gen.Alert) { a.resolve(t, alert.Id) }},
		"changed": {model: judgment(true, true), change: func(t *testing.T, a *automation, _ gen.Alert) {
			want(t, a.deliver(t, a.src, named("first", "firing", "more", a.clock.Now())), 204)
		}},
		"source removed": {model: judgment(true, true), change: func(t *testing.T, a *automation, _ gen.Alert) {
			want(t, a.p.send(t, http.MethodDelete, a.p.path("sources", a.src.Source.Id.String()), nil), 204)
		}},
		"source excluded":             {model: judgment(true, true), exclude: true},
		"below the lowest severity":   {model: judgment(true, true), minimum: gen.MinimumSeverityWarning, severity: "info"},
		"at the lowest severity":      {model: judgment(true, true), minimum: gen.MinimumSeverityWarning, severity: "warning", sent: 1},
		"above the lowest severity":   {model: judgment(true, true), minimum: gen.MinimumSeverityWarning, severity: "critical", sent: 1},
		"warning below critical":      {model: judgment(true, true), minimum: gen.MinimumSeverityCritical, severity: "warning"},
		"critical at critical":        {model: judgment(true, true), minimum: gen.MinimumSeverityCritical, severity: "critical", sent: 1},
		"unknown severity at info":    {model: judgment(true, true), minimum: gen.MinimumSeverityInfo, severity: "", sent: 1},
		"unknown severity at warning": {model: judgment(true, true), minimum: gen.MinimumSeverityWarning, severity: ""},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) { taskCreated(w, calls.Add(1)) })
			a.model.set(func(m *modelStub) { m.content = tc.model })
			severity := "critical"
			if tc.minimum != "" {
				severity = tc.severity
				a.settings.MinimumSeverity = &tc.minimum
			}
			if tc.exclude {
				a.settings.ExcludedSourceIds = &[]uuid.UUID{a.src.Source.Id}
			}
			want(t, a.p.send(t, http.MethodPut, a.p.path("windkraft-automation"), a.settings), 204)
			alert := a.openWith(t, "first", severity)
			if tc.change != nil {
				tc.change(t, a, alert)
			}
			a.dispatch(t)
			if calls.Load() != tc.sent {
				t.Errorf("sent %d tasks, want %d", calls.Load(), tc.sent)
			}
		})
	}
}

func TestTaskOfAnAlertBelowTheLowestSeverityIsShared(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) { taskCreated(w, calls.Add(1)) })
	a.openWith(t, "first", "warning")
	a.dispatch(t)
	a.settings.MinimumSeverity = new(gen.MinimumSeverityCritical)
	want(t, a.p.send(t, http.MethodPut, a.p.path("windkraft-automation"), a.settings), 204)
	// The model names the first alert as related.
	second := a.openWith(t, "second", "critical")
	a.dispatch(t)
	links := a.p.alert(t, second.Id).Tickets
	if calls.Load() != 1 || len(links) != 1 || links[0].Number == nil || *links[0].Number != 1 || !*links[0].Shared {
		t.Fatalf("tickets = %+v after %d requests", links, calls.Load())
	}
}

func TestTaskNoticeHeldBack(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		change  func(*testing.T, *automation, string)
		notices int
	}{
		"sent": {change: func(*testing.T, *automation, string) {}, notices: 1},
		"silenced": {change: func(t *testing.T, a *automation, path string) {
			want(t, a.p.send(t, http.MethodPost, path+"/silence", map[string]any{"until": a.clock.Now().Add(time.Hour)}), 200)
		}},
		"acknowledged": {change: func(t *testing.T, a *automation, path string) {
			want(t, a.p.send(t, http.MethodPost, path+"/acknowledgment", nil), 200)
		}},
		"messages off": {change: func(t *testing.T, a *automation, _ string) {
			want(t, a.p.send(t, http.MethodPatch, a.p.path("sources", a.src.Source.Id.String()), map[string]any{"notify": false}), 200)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) { taskCreated(w, 42) })
			a.p.channel(t)
			alert := a.open(t, "first")
			a.sendDue(t)
			a.wantSent(t, "opened first")
			tc.change(t, a, a.p.path("alerts", alert.Id.String()))
			a.dispatch(t)
			a.sendDue(t)
			if got := strings.Count(strings.Join(a.telegram.sent(), "\n"), "Windkraft #42"); got != tc.notices {
				t.Errorf("%d messages name the task, want %d", got, tc.notices)
			}
		})
	}
}

func TestManualAndAutomaticTaskAtTheSameTime(t *testing.T) {
	t.Parallel()
	for _, first := range []string{"manual", "automatic", "both"} {
		t.Run(first, func(t *testing.T) {
			t.Parallel()
			var calls atomic.Int32
			var during func()
			a := newAutomation(t, func(w http.ResponseWriter, _ windkraft.Draft) {
				n := calls.Add(1)
				if n == 1 && during != nil {
					during()
				}
				taskCreated(w, n)
			})
			alert := a.open(t, "first")
			manual := func() int {
				return a.p.send(t, http.MethodPost, a.p.path("alerts", alert.Id.String(), "tickets"), map[string]any{"title": "Repair", "body": "Review", "target_id": a.target.Id, "state": "backlog"}).Code
			}
			automatic := func() {
				if err := a.tasks.DispatchDue(t.Context(), a.models); err != nil {
					t.Error(err)
				}
			}
			switch first {
			case "manual":
				during = automatic
				if code := manual(); code != 201 {
					t.Errorf("manual creation: status %d", code)
				}
			case "automatic":
				during = func() {
					if code := manual(); code != 409 {
						t.Errorf("manual creation during the send: status %d", code)
					}
				}
				automatic()
			default:
				done := make(chan struct{})
				go func() { defer close(done); automatic() }()
				if code := manual(); code != 201 && code != 409 {
					t.Errorf("manual creation: status %d", code)
				}
				<-done
			}
			if links := a.p.alert(t, alert.Id).Tickets; calls.Load() != 1 || len(links) != 1 || links[0].Number == nil {
				t.Errorf("tickets = %+v after %d requests", links, calls.Load())
			}
		})
	}
}
