// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

// The docs name what leaves the installation, so this holds the whole input of one judgment.
func TestSortingWhatGoesToTheModel(t *testing.T) {
	t.Parallel()
	f := newSortingFixture(t)
	p, src := f.board(t)
	other := f.signIn(t, grace)
	want(t, f.deliver(t, other.source(t, "alertmanager", false), named("theirs", "firing", "", f.clock.Now())), http.StatusNoContent)

	// Twelve earlier episodes of the alert, two more than the model gets.
	var starts []string
	for range 12 {
		started := f.clock.Now().UTC().Truncate(time.Second)
		starts = append(starts, started.Format(time.RFC3339))
		want(t, f.deliver(t, src, named("subject", "firing", "text", started)), http.StatusNoContent)
		f.clock.Advance(10 * time.Minute)
		want(t, f.deliver(t, src, named("subject", "resolved", "text", started)), http.StatusNoContent)
		f.clock.Advance(time.Hour)
	}
	// Two more open alerts than the model gets.
	for i := range 52 {
		want(t, f.deliver(t, src, named(fmt.Sprintf("open %d", i), "firing", "text of another", f.clock.Now())), http.StatusNoContent)
	}
	// A call for each request, 8 at a time.
	for range 8 {
		f.judgeDue(t)
	}
	f.model.set(func(m *modelStub) { m.inputs = nil })

	const link = "https://prometheus.example.com/graph"
	started := f.clock.Now().UTC().Truncate(time.Second)
	body := named("subject", "firing", "text of the subject", started)
	body["alerts"].([]any)[0].(map[string]any)["generatorURL"] = link
	want(t, f.deliver(t, src, body), http.StatusNoContent)
	// More alerts than a page of the list holds by default.
	listed := p.alerts(t, "?limit=100")
	i := slices.IndexFunc(listed, func(a gen.Alert) bool { return a.Title == "subject" })
	if i < 0 || listed[i].Link == nil || *listed[i].Link != link {
		t.Fatalf("the link of the subject is not stored: %d", i)
	}
	f.judgeDue(t)

	f.model.mu.Lock()
	inputs := slices.Clone(f.model.inputs)
	f.model.mu.Unlock()
	if len(inputs) != 1 {
		t.Fatalf("calls = %d, want 1", len(inputs))
	}
	var got struct {
		Alert   map[string]any   `json:"alert"`
		History []map[string]any `json:"history"`
		Others  []map[string]any `json:"other_open_alerts"`
	}
	if err := json.Unmarshal([]byte(inputs[0]), &got); err != nil {
		t.Fatal(err)
	}
	wantAlert := map[string]any{
		"title": "subject", "description": "text of the subject", "severity": "critical",
		"labels":     map[string]any{"alertname": "subject", "severity": "critical"},
		"source":     map[string]any{"kind": "alertmanager", "name": "alertmanager"},
		"started_at": started.Format(time.RFC3339),
	}
	if diff := cmp.Diff(wantAlert, got.Alert); diff != "" {
		t.Errorf("alert (-want +got):\n%s", diff)
	}

	var history []string
	for _, e := range got.History {
		if len(e) != 3 || e["ended_at"] == nil || e["ending"] != "resolved" {
			t.Errorf("episode = %v", e)
		}
		history = append(history, fmt.Sprint(e["started_at"]))
	}
	slices.Sort(history)
	if diff := cmp.Diff(starts[2:], history); diff != "" {
		t.Errorf("history without the current episode (-want +got):\n%s", diff)
	}

	if len(got.Others) != 50 {
		t.Errorf("other open alerts = %d, want 50", len(got.Others))
	}
	for _, o := range got.Others {
		title := fmt.Sprint(o["title"])
		if len(o) != 5 || !strings.HasPrefix(title, "open ") || o["number"] == nil || o["severity"] != "critical" ||
			o["source"] != "alertmanager" || o["started_at"] == nil {
			t.Errorf("other alert = %v", o)
		}
	}
	for _, private := range []string{link, "theirs", "text of another"} {
		if strings.Contains(inputs[0], private) {
			t.Errorf("the input holds %q", private)
		}
	}
}
