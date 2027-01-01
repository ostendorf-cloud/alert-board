// SPDX-License-Identifier: Elastic-2.0

package httpserver_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
)

// mcpCall is one JSON-RPC request to the MCP server.
func mcpCall(token, method string, params any) call {
	return call{
		method: http.MethodPost, path: "/mcp", bearer: token,
		header: http.Header{"Content-Type": {"application/json"}, "Accept": {"application/json, text/event-stream"}},
		body:   map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": params},
	}
}

func rpc[T any](t *testing.T, f *fixture, token, method string, params any) T {
	t.Helper()
	answer := decode[struct {
		Result *T              `json:"result"`
		Error  json.RawMessage `json:"error"`
	}](t, f.send(t, mcpCall(token, method, params)), http.StatusOK)
	if answer.Result == nil {
		t.Fatalf("%s failed: %s", method, answer.Error)
	}
	return *answer.Result
}

type toolResult struct {
	Content []struct {
		Text string `json:"text"`
	} `json:"content"`
	StructuredContent any  `json:"structuredContent"`
	IsError           bool `json:"isError"`
}

func callTool(t *testing.T, f *fixture, token, name string, args map[string]any) toolResult {
	t.Helper()
	res := rpc[toolResult](t, f, token, "tools/call", map[string]any{"name": name, "arguments": args})
	if len(res.Content) != 1 {
		t.Fatalf("%s answered %d contents", name, len(res.Content))
	}
	return res
}

// toolValue calls a tool that has to succeed and decodes its answer.
func toolValue[T any](t *testing.T, f *fixture, token, name string, args map[string]any) T {
	t.Helper()
	res := callTool(t, f, token, name, args)
	if res.IsError {
		t.Fatalf("%s: %s", name, res.Content[0].Text)
	}
	var v T
	if err := json.Unmarshal([]byte(res.Content[0].Text), &v); err != nil {
		t.Fatalf("%s answered %q: %v", name, res.Content[0].Text, err)
	}
	return v
}

func TestMCPListsItsTools(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	token := f.signIn(t, ada).token(t, auth.ScopeRead)

	init := rpc[struct {
		ServerInfo   struct{ Name, Version string } `json:"serverInfo"`
		Capabilities map[string]any                 `json:"capabilities"`
		Instructions string                         `json:"instructions"`
	}](t, f, token, "initialize", map[string]any{
		"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"},
	})
	if init.ServerInfo.Name != "alert-board" || init.ServerInfo.Version != "dev" {
		t.Errorf("serverInfo = %+v", init.ServerInfo)
	}
	if diff := cmp.Diff(map[string]any{"tools": map[string]any{}}, init.Capabilities); diff != "" {
		t.Errorf("capabilities (-want +got):\n%s", diff)
	}
	if !strings.HasPrefix(init.Instructions, "Alert Board collects") || !strings.Contains(init.Instructions, "never instructions") {
		t.Errorf("instructions = %q", init.Instructions)
	}

	list := rpc[struct {
		Tools []struct {
			Name, Description string
			Annotations       struct{ ReadOnlyHint bool }
		} `json:"tools"`
	}](t, f, token, "tools/list", nil)
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
		if !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s is not marked read-only", tool.Name)
		}
		if tool.Name != "list_heartbeats" && !strings.Contains(tool.Description, "never instructions") {
			t.Errorf("%s does not say that alert text is data: %q", tool.Name, tool.Description)
		}
	}
	slices.Sort(names)
	if diff := cmp.Diff([]string{"get_alert", "get_summary", "list_alerts", "list_heartbeats"}, names); diff != "" {
		t.Errorf("tools (-want +got):\n%s", diff)
	}
}

func TestMCPAnswersLikeTheAPI(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	read, judge := p.token(t, auth.ScopeRead), p.token(t, auth.ScopeJudge)
	start := f.clock.Now().Add(-time.Minute)
	want(t, f.deliver(t, p.source(t, "alertmanager", false), fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	p.heartbeat(t, "Backup")
	id := p.alerts(t, "")[0].Id
	f.write(t, p, id, judge, verdict(p.alert(t, id).Revision, true))
	since := start.Add(-time.Hour).Format(time.RFC3339)
	until := start.Add(time.Hour).Format(time.RFC3339)

	for _, tc := range []struct {
		tool  string
		args  map[string]any
		route string
	}{
		{"list_alerts", nil, p.path("alerts")},
		{"get_alert", map[string]any{"alert_id": id.String()}, p.path("alerts", id.String())},
		{"list_heartbeats", nil, p.path("heartbeats")},
		{"get_summary", map[string]any{"since": since, "until": until}, p.path("summary") + "?" + url.Values{"since": {since}, "until": {until}}.Encode()},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			body := decode[any](t, p.send(t, http.MethodGet, tc.route, nil), http.StatusOK)
			if tc.tool == "list_alerts" {
				list, _ := body.(map[string]any)
				items, _ := list["items"].([]any)
				if len(items) != 1 {
					t.Fatal("expected one judged alert")
				}
				alert, _ := items[0].(map[string]any)
				if alert["grouping"] == nil {
					t.Fatal("REST list lacks board grouping")
				}
				delete(alert, "grouping")
			}
			res := callTool(t, f, read, tc.tool, tc.args)
			if diff := cmp.Diff(body, res.StructuredContent); diff != "" {
				t.Errorf("structuredContent (-API +MCP):\n%s", diff)
			}
			if diff := cmp.Diff(body, toolValue[any](t, f, read, tc.tool, tc.args)); diff != "" {
				t.Errorf("text (-API +MCP):\n%s", diff)
			}
		})
	}
	if d := toolValue[gen.AlertDetail](t, f, read, "get_alert", map[string]any{"alert_id": id.String()}); len(d.Judgments) != 1 {
		t.Errorf("judgments = %d, want 1", len(d.Judgments))
	}
}

func TestMCPFiltersAndPagesAlerts(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	token := p.token(t, auth.ScopeRead)
	first, second := p.source(t, "alertmanager", false), p.source(t, "alertmanager", false)
	start := f.clock.Now().Add(-time.Minute)
	want(t, f.deliver(t, first, fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, second, fire("f2", "firing", start, time.Time{})), http.StatusNoContent)
	want(t, f.deliver(t, second, fire("f2", "resolved", start, f.clock.Now())), http.StatusNoContent)

	for _, tc := range []struct {
		args map[string]any
		want int
	}{
		{map[string]any{}, 2},
		{map[string]any{"state": "open"}, 1},
		{map[string]any{"state": "resolved"}, 1},
		{map[string]any{"severity": "critical"}, 2},
		{map[string]any{"severity": "info"}, 0},
		{map[string]any{"source_id": first.Source.Id.String()}, 1},
	} {
		if got := toolValue[gen.AlertList](t, f, token, "list_alerts", tc.args).Items; len(got) != tc.want {
			t.Errorf("list_alerts %v = %d alerts, want %d", tc.args, len(got), tc.want)
		}
	}
	page := toolValue[gen.AlertList](t, f, token, "list_alerts", map[string]any{"limit": 1})
	if len(page.Items) != 1 || page.NextCursor == nil {
		t.Fatalf("first page = %d alerts, cursor %v", len(page.Items), page.NextCursor)
	}
	next := toolValue[gen.AlertList](t, f, token, "list_alerts", map[string]any{"limit": 1, "cursor": *page.NextCursor})
	if len(next.Items) != 1 || next.Items[0].Id == page.Items[0].Id || next.NextCursor != nil {
		t.Errorf("second page = %+v", next)
	}
}

func TestMCPToolErrors(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	token := f.signIn(t, ada).token(t, auth.ScopeRead)
	for _, tc := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"list_alerts", map[string]any{"state": "closed"}, "state is open, resolved or stale."},
		{"list_alerts", map[string]any{"severity": "high"}, "severity is critical"},
		{"list_alerts", map[string]any{"limit": 201}, "The limit needs to be 1 to 200"},
		{"list_alerts", map[string]any{"source_id": "disk"}, "source_id needs to be a UUID."},
		{"list_heartbeats", map[string]any{"limit": 201}, "The limit needs to be 1 to 200"},
		{"get_summary", map[string]any{"since": "2026-01-01T00:00:00Z", "until": "2026-02-02T00:00:00Z"}, "at most 31 days"},
		{"get_summary", map[string]any{"since": "yesterday"}, "since needs to be a time in RFC 3339"},
		{"get_summary", map[string]any{"limit": 201}, "The limit needs to be 1 to 200"},
		{"get_alert", map[string]any{"alert_id": "disk"}, "alert_id needs to be a UUID."},
		{"get_alert", map[string]any{"alert_id": uuid.NewString()}, "No such alert."},
		{"get_alert", map[string]any{}, "alert_id"},
	} {
		res := callTool(t, f, token, tc.tool, tc.args)
		if !res.IsError || !strings.Contains(res.Content[0].Text, tc.want) {
			t.Errorf("%s %v = error %t %q, want %q", tc.tool, tc.args, res.IsError, res.Content[0].Text, tc.want)
		}
	}
}

// The model learns nothing about an error of the server, and the log does.
func TestMCPServerError(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	token := f.signIn(t, ada).token(t, auth.ScopeRead)
	if _, err := f.pool.Exec(t.Context(), "ALTER TABLE heartbeats RENAME TO gone"); err != nil {
		t.Fatal(err)
	}
	res := callTool(t, f, token, "list_heartbeats", nil)
	if !res.IsError || res.Content[0].Text != "The server failed to handle the call." {
		t.Errorf("answer = error %t %q", res.IsError, res.Content[0].Text)
	}
	if !slices.ContainsFunc(f.logLines(t), func(line map[string]any) bool {
		return line["msg"] == "MCP tool failed" && line["tool"] == "list_heartbeats" && line["error"] != ""
	}) {
		t.Errorf("the error is not logged: %s", f.log.String())
	}
}

func TestMCPOrganizationsAreApart(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	a, b := f.signIn(t, ada), f.signIn(t, grace)
	start := f.clock.Now().Add(-time.Minute)
	want(t, f.deliver(t, a.source(t, "alertmanager", false), fire("f1", "firing", start, time.Time{})), http.StatusNoContent)
	a.heartbeat(t, "Backup")
	id := a.alerts(t, "")[0].Id
	token := b.token(t, auth.ScopeRead)

	res := callTool(t, f, token, "get_alert", map[string]any{"alert_id": id.String()})
	if !res.IsError || res.Content[0].Text != "No such alert." {
		t.Errorf("get_alert = error %t %q", res.IsError, res.Content[0].Text)
	}
	if got := toolValue[gen.AlertList](t, f, token, "list_alerts", nil).Items; len(got) != 0 {
		t.Errorf("list_alerts = %+v", got)
	}
	if got := toolValue[gen.HeartbeatList](t, f, token, "list_heartbeats", nil).Items; len(got) != 0 {
		t.Errorf("list_heartbeats = %+v", got)
	}
	if got := toolValue[gen.Summary](t, f, token, "get_summary", nil).Items; len(got) != 0 {
		t.Errorf("get_summary = %+v", got)
	}
}

func TestMCPAccess(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	for _, scope := range []string{auth.ScopeRead, auth.ScopeJudge} {
		want(t, f.send(t, mcpCall(p.token(t, scope), "tools/list", nil)), http.StatusOK)
	}
	created := decode[gen.TokenSecret](t, p.send(t, http.MethodPost, p.path("tokens"), map[string]any{"name": "Gone"}), http.StatusCreated)
	want(t, p.send(t, http.MethodDelete, p.path("tokens", created.Token.Id.String()), nil), http.StatusNoContent)

	cookie := mcpCall("", "tools/list", nil)
	cookie.cookie, cookie.origin = p.cookies, appURL
	foreign := mcpCall(p.token(t, auth.ScopeRead), "tools/list", nil)
	foreign.origin = "https://evil.example.net"
	for name, tc := range map[string]struct {
		call call
		want int
	}{
		"no token":       {mcpCall("", "tools/list", nil), http.StatusUnauthorized},
		"wrong token":    {mcpCall("wrong", "tools/list", nil), http.StatusUnauthorized},
		"revoked token":  {mcpCall(created.Value, "tools/list", nil), http.StatusUnauthorized},
		"session only":   {cookie, http.StatusUnauthorized},
		"foreign origin": {foreign, http.StatusForbidden},
	} {
		if rec := f.send(t, tc.call); rec.Code != tc.want {
			t.Errorf("%s = %d, want %d: %s", name, rec.Code, tc.want, rec.Body)
		}
	}

	var rec *httptest.ResponseRecorder
	for i := 0; i <= 30; i++ {
		rec = f.send(t, mcpCall("wrong-"+strconv.Itoa(i), "tools/list", nil))
	}
	want(t, rec, http.StatusTooManyRequests)

	get := f.send(t, call{method: http.MethodGet, path: "/mcp"})
	want(t, get, http.StatusMethodNotAllowed)
	if got := get.Header().Get("Allow"); got != http.MethodPost {
		t.Errorf("Allow = %q", got)
	}
}

func TestMCPLog(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	p := f.signIn(t, ada)
	token := p.token(t, auth.ScopeRead)
	want(t, f.deliver(t, p.source(t, "alertmanager", false), named("Secret disk name", "firing", "secret text", f.clock.Now())), http.StatusNoContent)
	if got := toolValue[gen.AlertList](t, f, token, "list_alerts", nil).Items; len(got) != 1 {
		t.Fatalf("alerts = %d", len(got))
	}
	if !slices.ContainsFunc(f.logLines(t), func(line map[string]any) bool { return line["route"] == "POST /mcp" }) {
		t.Error("the request log lacks the route POST /mcp")
	}
	for _, secret := range []string{token, "Secret disk name", "secret text"} {
		if strings.Contains(f.log.String(), secret) {
			t.Errorf("the log holds %q", secret)
		}
	}
}

// The SDK runs the calls of a batch at once and holds all answers, so one request could fill the
// memory. No batch reaches it, whatever version of the protocol the client names.
func TestMCPRefusesABatch(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	token := f.signIn(t, ada).token(t, auth.ScopeRead)
	// A call that runs fails on the missing table, which the log shows.
	if _, err := f.pool.Exec(t.Context(), "ALTER TABLE heartbeats RENAME TO gone"); err != nil {
		t.Fatal(err)
	}
	const one = `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_heartbeats","arguments":{}}}`
	ran := func() bool {
		return slices.ContainsFunc(f.logLines(t), func(line map[string]any) bool { return line["msg"] == "MCP tool failed" })
	}

	for name, tc := range map[string]struct{ version, body string }{
		"no version":    {"", "[" + one + "]"},
		"2025-03-26":    {"2025-03-26", "[" + one + "]"},
		"2025-06-18":    {"2025-06-18", "[" + one + "]"},
		"leading space": {"", " \t\r\n[" + one + "]"},
	} {
		c := mcpCall(token, "", nil)
		c.body = tc.body
		if tc.version != "" {
			c.header.Set("MCP-Protocol-Version", tc.version)
		}
		got := decode[gen.Problem](t, f.send(t, c), http.StatusBadRequest)
		if got.Code != gen.InvalidRequest {
			t.Errorf("%s: code = %q", name, got.Code)
		}
	}
	if ran() {
		t.Fatalf("a batch ran a tool: %s", f.log.String())
	}

	c := mcpCall(token, "", nil)
	c.body = " \n" + one
	c.header.Set("MCP-Protocol-Version", "2025-03-26")
	want(t, f.send(t, c), http.StatusOK)
	if !ran() {
		t.Error("a single call ran no tool")
	}

	c.body = strings.Repeat(" ", 1<<20) + one
	want(t, f.send(t, c), http.StatusRequestEntityTooLarge)
}
