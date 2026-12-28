// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"context"
	"errors"
	"net/http"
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
	want(t, f.send(t, call{method: http.MethodDelete, path: path, cookie: a.cookies}), 403)
	draft := map[string]any{"country": "DE", "protocol": "openai", "endpoint": "https://model.example.org/v1", "name": "example", "retain": false, "key": "sample-private-value"}
	test := decode[gen.ModelDiagnostic](t, a.send(t, http.MethodPost, path+"/test", map[string]any{"draft": draft}), 200)
	if v := get(); test.Result != "supported" || v.Enabled || v.OwnSaved || !v.Edit || recorder.calls != 1 {
		t.Fatal("draft changed settings or failed")
	}
	want(t, a.send(t, http.MethodPut, path, draft), 204)
	v := get()
	if !v.HasKey || v.Enabled || v.Selection == nil || v.Source != "own" {
		t.Fatal("unexpected saved settings")
	}
	want(t, a.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: true, Selection: v.Selection}), 204)
	if !get().Enabled || recorder.calls != 1 {
		t.Fatal("activation failed or sent a request")
	}
	want(t, a.send(t, http.MethodDelete, path, nil), 204)
	want(t, a.send(t, http.MethodPut, path+"/activation", gen.ModelActivation{Enabled: true, Selection: v.Selection}), 409)
	if after := get(); after.OwnSaved || after.Enabled || strings.Contains(f.log.String(), "sample-private-value") {
		t.Fatal("removal or redaction failed")
	}
}
