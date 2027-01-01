// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
)

type syntheticRecorder struct{ calls int }

func (s *syntheticRecorder) Execute(_ context.Context, c ai.Choice, r ai.Request) (ai.Result, error) {
	s.calls++
	if c.Source != ai.Own || c.Model.Name != "example" || len(r.Messages) != 1 || r.Messages[0].Content != "Return a JSON object with only the integer field value set to 7." || r.Schema == nil || len(r.Tools) > 0 {
		return ai.Result{}, errors.New("unexpected synthetic request")
	}
	return ai.Result{Finish: ai.Finished, Answer: `{"value":7}`}, nil
}

func TestModelSettings(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	ctx := t.Context()
	locks, err := pgxpool.NewWithConfig(ctx, f.pool.Config())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(locks.Close)
	if err := ai.Migrate(ctx, f.pool); err != nil {
		t.Fatal(err)
	}
	recorder := &syntheticRecorder{}
	f.models = &judge.Models{Locks: locks, Pool: f.pool, Config: ai.Config{AllowOwn: true, Executor: recorder}, Store: ai.Postgres{Pool: f.pool}, Key: ai.NewSecret(strings.Repeat("x", 32))}
	f.handler = f.build(ada, grace)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	path := a.path("model-settings")
	get := func() gen.ModelSettings {
		t.Helper()
		return decode[gen.ModelSettings](t, a.send(t, http.MethodGet, path, nil), 200)
	}
	want(t, f.send(t, call{method: http.MethodGet, path: path}), 401)
	want(t, b.send(t, http.MethodGet, path, nil), 404)
	language := map[string]string{"judgment_language": "de-DE"}
	want(t, f.send(t, call{method: http.MethodPut, path: path + "/language", body: language}), 401)
	want(t, b.send(t, http.MethodPut, path+"/language", language), 404)
	if get().JudgmentLanguage != "en-US" {
		t.Fatal("refused language change altered the preference")
	}
	for _, scope := range []string{"read", "judge"} {
		token := a.token(t, scope)
		want(t, f.send(t, call{method: http.MethodPut, path: path + "/language", bearer: token}), 403)
		response := f.send(t, call{method: http.MethodGet, path: path, bearer: token})
		if p := decode[gen.Problem](t, response, 403); p.Code != gen.Forbidden {
			t.Fatal("unexpected token refusal")
		}
	}
	// Membership management has no endpoint yet.
	if _, err := f.pool.Exec(ctx, "INSERT INTO memberships (organization_id,user_id,role) SELECT $1,user_id,'member' FROM memberships WHERE organization_id=$2", a.org, b.org); err != nil {
		t.Fatal(err)
	}
	for _, op := range []struct{ method, suffix string }{{http.MethodPut, ""}, {http.MethodDelete, ""}, {http.MethodPut, "/language"}, {http.MethodPut, "/activation"}, {http.MethodPost, "/test"}} {
		response := b.send(t, op.method, path+op.suffix, nil)
		if p := decode[gen.Problem](t, response, 403); p.Code != gen.Forbidden {
			t.Fatal("unexpected membership refusal")
		}
	}
	want(t, f.send(t, call{method: http.MethodDelete, path: path, cookie: a.cookies}), 403)
	draft := map[string]any{"country": "DE", "protocol": "openai", "endpoint": "https://model.example.org/v1", "name": "example", "retain": false, "key": "sample-private-value"}
	test := decode[gen.ModelDiagnostic](t, a.send(t, http.MethodPost, path+"/test", map[string]any{"draft": draft}), 200)
	if v := get(); test.Result != "supported" || v.Enabled || v.OwnSaved || !v.Edit || recorder.calls != 1 {
		t.Fatal("draft changed settings or failed")
	}
	want(t, a.send(t, http.MethodPut, path, draft), 204)
	v := get()
	member := decode[gen.ModelSettings](t, b.send(t, http.MethodGet, path, nil), 200)
	if member.Edit || member.Endpoint != nil || !member.HasKey {
		t.Fatal("member saw owner controls or private endpoint")
	}
	if !v.HasKey || v.Enabled || v.Selection == nil || v.Source != "own" {
		t.Fatal("unexpected saved settings")
	}
	want(t, a.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: true, Selection: v.Selection}), 204)
	if get().JudgmentLanguage != "en-US" {
		t.Fatal("wrong default")
	}
	want(t, a.send(t, http.MethodPut, path+"/language", map[string]string{"judgment_language": "de"}), 400)
	want(t, a.send(t, http.MethodPut, path+"/language", map[string]string{"judgment_language": "de-DE"}), 204)
	if get().JudgmentLanguage != "de-DE" || !get().Enabled || recorder.calls != 1 {
		t.Fatal("activation failed or sent a request")
	}
	// The draft above and saved model tests share one allowance.
	saved := map[string]any{"selection": v.Selection}
	for range 9 {
		want(t, a.send(t, http.MethodPost, path+"/test", saved), 200)
	}
	for _, body := range []map[string]any{saved, {"draft": draft}} {
		response := a.send(t, http.MethodPost, path+"/test", body)
		if p := decode[gen.Problem](t, response, 429); p.Code != gen.RateLimited || recorder.calls != 10 {
			t.Fatalf("got %s and %d provider calls", p.Code, recorder.calls)
		}
	}
	want(t, b.send(t, http.MethodPost, b.path("model-settings/test"), map[string]any{"draft": draft}), 200)
	f.models.Key = ai.NewSecret(strings.Repeat("y", 32))
	if unavailable := get(); unavailable.Enabled || !unavailable.OwnSaved || unavailable.Selection != nil {
		t.Fatal("unreadable key authorized a recipient")
	}
	want(t, a.send(t, http.MethodDelete, path, nil), 204)
	want(t, a.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: true, Selection: v.Selection}), 409)
	if after := get(); after.OwnSaved || after.Enabled || strings.Contains(f.log.String(), "sample-private-value") {
		t.Fatal("removal or redaction failed")
	}
}

func TestSharedKeylessCheck(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "" || r.Header.Get("X-Api-Key") != "" {
			t.Error("unexpected protocol or credential")
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": `{"value":7}`}}}, "usage": map[string]int{"prompt_tokens": 12, "completion_tokens": 4}})
	}))
	t.Cleanup(provider.Close)
	f.models.Config.Operator = &ai.Credentials{Model: ai.Model{Provider: ai.OpenAI, Endpoint: provider.URL + "/v1", Name: "local"}}
	f.sorting = false
	p := f.signIn(t, ada)
	path := p.path("model-settings")
	response := p.send(t, http.MethodGet, path, nil)
	if strings.Contains(response.Body.String(), provider.URL) {
		t.Fatal("operator URL disclosed")
	}
	v := decode[gen.ModelSettings](t, response, 200)
	if v.Selection == nil || v.Enabled || v.HasKey || !v.SharedEligible {
		t.Fatal("unexpected shared access")
	}
	request := gen.ModelTest{Selection: v.Selection}
	if d := decode[gen.ModelDiagnostic](t, p.send(t, http.MethodPost, path+"/test", request), 200); d.Result != "supported" {
		t.Fatalf("test: %s", d.Result)
	}
	if tokens, calls := f.usage(t); tokens != 16 || calls != 1 {
		t.Fatalf("charged %d for %d calls", tokens, calls)
	}
	f.budget = 16
	if d := decode[gen.ModelDiagnostic](t, p.send(t, http.MethodPost, path+"/test", request), 200); d.Result != "budget_denied" {
		t.Fatalf("budget: %s", d.Result)
	}
	if strings.Contains(f.log.String(), `"level":"WARN"`) {
		t.Error("budget denial caused a warning")
	}
	f.budget = 1000000
	if _, err := f.pool.Exec(t.Context(), "DROP TABLE ai_reservations"); err != nil {
		t.Fatal(err)
	}
	if d := decode[gen.ModelDiagnostic](t, p.send(t, http.MethodPost, path+"/test", request), 200); d.Result != "unclear" {
		t.Fatalf("reservation failure: %s", d.Result)
	}
	for _, line := range f.logLines(t) {
		if line["msg"] == "test model" && line["level"] == "WARN" && line["organization_id"] == p.org.String() && line["error"] == ai.ErrAccounting.Error() {
			return
		}
	}
	t.Error("missing accounting warning")
}

type languageRecorder struct {
	*ai.Script
	languages []string
}

func (l *languageRecorder) Execute(ctx context.Context, c ai.Choice, r ai.Request) (ai.Result, error) {
	l.languages = append(l.languages, r.Messages[0].Content)
	return l.Script.Execute(ctx, c, r)
}

func TestSortingKeepsRecipientsSeparate(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	limit := int64(10000)
	f.models.Config.AllowOwn = true
	f.models.Key = ai.NewSecret(strings.Repeat("x", 32))
	f.models.Admission.OwnLimit = &limit
	input, output := 9000, 100
	step := ai.Step{Result: ai.Result{Finish: ai.Finished, Usage: ai.Usage{Input: &input, Output: &output}, Answer: `{"relevant":true,"needs_person":false,"auto_resolvable":false,"fixable":true,"fix_reason":"Wrong port.","flapping":false,"reason":"sample","related":"[]"}`}}
	script := &languageRecorder{Script: &ai.Script{Steps: []ai.Step{step, step}}}
	f.models.Config.Executor = script
	a, own := f.board(t)
	b := f.signIn(t, grace)
	shared := b.source(t, "alertmanager", true)
	path := a.path("model-settings")
	draft := map[string]any{"country": "CA", "protocol": "openai", "endpoint": "https://model.example.org/v1", "name": "custom", "retain": false, "key": "example"}
	want(t, a.send(t, http.MethodPut, path, draft), 204)
	v := decode[gen.ModelSettings](t, a.send(t, http.MethodGet, path, nil), 200)
	if v.Source != "own" || v.Enabled || !v.SharedEligible || v.Country == nil || *v.Country != "CA" {
		t.Fatal("unexpected recipient disclosure")
	}
	want(t, a.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: true, Selection: v.Selection}), 204)
	send := func(src gen.SourceSecret, title string) {
		t.Helper()
		want(t, f.deliver(t, src, named(title, "firing", "", f.clock.Now())), 204)
	}
	want(t, a.send(t, http.MethodPut, path+"/language", map[string]string{"judgment_language": "de-DE"}), 204)
	send(own, "one")
	f.judgeDue(t)
	send(own, "over budget")
	f.judgeDue(t)
	send(shared, "two")
	f.judgeDue(t)
	send(own, "waiting")
	f.models.Config.AllowOwn = false
	f.judgeDue(t)
	f.sendDue(t)
	f.wantSent(t, "opened over budget", "opened waiting")
	if len(script.Calls) != 2 || script.Calls[0].Source != ai.Own || script.Calls[0].Model.Name != "custom" || script.Calls[1].Source != ai.Operator || script.Calls[1].Model.Name != "test-model" {
		t.Fatal("unexpected model dispatch")
	}
	for _, prompt := range script.languages {
		if strings.Contains(prompt, "LANGUAGE") {
			t.Fatal("unreplaced language placeholder")
		}
	}
	if !strings.Contains(script.languages[0], "in German") || strings.Contains(script.languages[0], "in English") || !strings.Contains(script.languages[1], "in English") {
		t.Fatal("wrong organization language")
	}
	if tokens, calls := f.usage(t); tokens != 18200 || calls != 2 {
		t.Fatalf("charged %d for %d calls", tokens, calls)
	}
}

type unavailableStore struct{ ai.Store }

func (unavailableStore) Read(context.Context, string) (*ai.Record, error) {
	return nil, fmt.Errorf("private.example.com/%s: %w", modelKey, ai.ErrStorage)
}

func TestModelSettingsFailureLog(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p := f.signIn(t, ada)
	f.models.Config.AllowOwn = true
	f.models.Store = unavailableStore{f.models.Store}
	response := p.send(t, http.MethodGet, p.path("model-settings"), nil)
	want(t, response, http.StatusServiceUnavailable)
	log := f.log.String()
	for _, field := range []string{`"level":"WARN"`, p.org.String(), ai.ErrStorage.Error()} {
		if !strings.Contains(log, field) {
			t.Errorf("missing warning field %s", field)
		}
	}
	for _, value := range []string{modelKey, "private.example.com"} {
		if strings.Contains(log, value) || strings.Contains(response.Body.String(), value) {
			t.Error("disclosed model details")
		}
	}
}

func TestSortingLostKeyWarnings(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	f.models.Config.AllowOwn = true
	f.models.Key = ai.NewSecret(strings.Repeat("x", 32))
	p, source := f.board(t)
	path := p.path("model-settings")
	draft := map[string]any{"country": "DE", "protocol": "openai", "endpoint": "https://model.example.org/v1", "name": "example", "retain": false, "key": "sample-private-value"}
	want(t, p.send(t, http.MethodPut, path, draft), 204)
	v := decode[gen.ModelSettings](t, p.send(t, http.MethodGet, path, nil), 200)
	want(t, p.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: true, Selection: v.Selection}), 204)
	send := func(title string) {
		t.Helper()
		want(t, f.deliver(t, source, named(title, "firing", "", f.clock.Now())), 204)
	}
	send("queued")
	f.models.Key = ai.NewSecret(strings.Repeat("y", 32))
	f.judgeDue(t)
	send("new")
	if active, err := f.judge.Active(t.Context()); err != nil || len(active) != 0 {
		t.Fatal("expected no active organizations")
	}
	f.sendDue(t)
	f.wantSent(t, "opened queued", "opened new")
	want(t, p.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: false}), 204)
	send("disabled")
	for _, operation := range []string{"select model at intake", "select model for judgment", "select model for summary"} {
		count := 0
		for _, line := range f.logLines(t) {
			if line["msg"] == operation && line["level"] == "WARN" && line["organization_id"] == p.org.String() && line["error"] == ai.ErrKey.Error() {
				count++
			}
		}
		if count != 1 {
			t.Errorf("%s: got %d key warnings, want one", operation, count)
		}
	}
}
