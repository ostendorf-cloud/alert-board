// SPDX-License-Identifier: Elastic-2.0

package ai_test

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/ai"
)

const key = "sk-very-secret"

type received struct {
	path   string
	header http.Header
	body   map[string]any
}

// server answers every call with status and body, and keeps what it got.
func server(t *testing.T, status int, body string, got *received) string {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.path, got.header = r.URL.Path, r.Header
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &got.body)
		if status >= 300 && status < 400 {
			w.Header().Set("Location", "http://127.0.0.1:1/elsewhere")
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(s.Close)
	return s.URL
}

func request() ai.Request {
	return ai.Request{Model: "m", System: "s", User: "u", MaxTokens: 4096, Schema: json.RawMessage(`{"type":"object"}`)}
}

func TestClaude(t *testing.T) {
	t.Parallel()
	var got received
	url := server(t, http.StatusOK, `{"stop_reason":"end_turn","content":[{"type":"thinking","thinking":""},{"type":"text","text":"{}"}],
		"usage":{"input_tokens":7,"output_tokens":3}}`, &got)
	resp, err := ai.NewClaude(ai.NewHTTPClient(), url+"/", key).Complete(t.Context(), request())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Text != "{}" || resp.Usage != (ai.Usage{Input: 7, Output: 3}) {
		t.Errorf("response = %+v", resp)
	}
	if got.path != "/v1/messages" || got.header.Get("x-api-key") != key || got.header.Get("anthropic-version") != "2026-10-21" {
		t.Errorf("request = %s %v", got.path, got.header)
	}
	want := map[string]any{
		"model": "m", "max_tokens": float64(4096), "system": "s",
		"messages":      []any{map[string]any{"role": "user", "content": "u"}},
		"output_config": map[string]any{"format": map[string]any{"type": "json_schema", "schema": map[string]any{"type": "object"}}},
	}
	// No sampling, thinking or effort settings.
	if diff := cmp.Diff(want, got.body); diff != "" {
		t.Errorf("body:\n%s", diff)
	}
}

func TestClaudeAcceptsOnlyAnEndedAnswer(t *testing.T) {
	t.Parallel()
	for _, reason := range []string{"max_tokens", "refusal", "tool_use", ""} {
		var got received
		url := server(t, http.StatusOK, `{"stop_reason":"`+reason+`","content":[{"type":"text","text":"{}"}],"usage":{"input_tokens":7}}`, &got)
		resp, err := ai.NewClaude(ai.NewHTTPClient(), url, key).Complete(t.Context(), request())
		if !errors.Is(err, ai.ErrAnswer) || resp.Usage.Input != 7 {
			t.Errorf("stop_reason %q: %+v, %v", reason, resp, err)
		}
	}
}

func TestOpenAICompatible(t *testing.T) {
	t.Parallel()
	var got received
	url := server(t, http.StatusOK, `{"choices":[{"message":{"content":"{}"}}],"usage":{"prompt_tokens":5,"completion_tokens":2}}`, &got)
	resp, err := ai.NewOpenAICompatible(ai.NewHTTPClient(), url+"/v1", key).Complete(t.Context(), request())
	if err != nil || resp.Text != "{}" || resp.Usage != (ai.Usage{Input: 5, Output: 2}) {
		t.Fatalf("response = %+v, %v", resp, err)
	}
	if got.path != "/v1/chat/completions" || got.header.Get("Authorization") != "Bearer "+key {
		t.Errorf("request = %s %v", got.path, got.header)
	}
	want := map[string]any{
		"model": "m", "max_tokens": float64(4096),
		"messages": []any{map[string]any{"role": "system", "content": "s"}, map[string]any{"role": "user", "content": "u"}},
	}
	// The schema is not sent: servers differ there.
	if diff := cmp.Diff(want, got.body); diff != "" {
		t.Errorf("body:\n%s", diff)
	}
	// A local server needs no key.
	if _, err := ai.NewOpenAICompatible(ai.NewHTTPClient(), url, "").Complete(t.Context(), request()); err != nil || got.header.Get("Authorization") != "" {
		t.Errorf("without a key: %v %q", err, got.header.Get("Authorization"))
	}
}

func TestProviderFailures(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		status int
		body   string
		is     error
		text   string
	}{
		"refused key":  {http.StatusUnauthorized, `{"error":{"type":"authentication_error","message":"bad key ` + key + `"}}`, ai.ErrProvider, "status 401, authentication_error"},
		"odd type":     {http.StatusBadRequest, `{"error":{"type":"` + key + `","message":"x"}}`, ai.ErrProvider, "status 400"},
		"redirect":     {http.StatusTemporaryRedirect, "", ai.ErrProvider, "status 307"},
		"not JSON":     {http.StatusOK, "<html>", ai.ErrAnswer, "not valid JSON"},
		"no choice":    {http.StatusOK, `{"choices":[]}`, ai.ErrAnswer, "no choice"},
		"server error": {http.StatusInternalServerError, key, ai.ErrProvider, "status 500"},
	} {
		var got received
		url := server(t, tc.status, tc.body, &got)
		_, err := ai.NewOpenAICompatible(ai.NewHTTPClient(), url, key).Complete(t.Context(), request())
		if !errors.Is(err, tc.is) || !strings.Contains(err.Error(), tc.text) {
			t.Errorf("%s: error = %v", name, err)
		}
		if err != nil && strings.Contains(err.Error(), key) {
			t.Errorf("%s: the error holds the key: %v", name, err)
		}
	}
	// No answer at all: the address is not quoted.
	client := &http.Client{Timeout: time.Second}
	_, err := ai.NewClaude(client, "http://127.0.0.1:1/secret-path", key).Complete(t.Context(), request())
	if !errors.Is(err, ai.ErrProvider) || strings.Contains(err.Error(), "secret-path") || strings.Contains(err.Error(), key) {
		t.Errorf("unreachable: %v", err)
	}
}
