// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A server without a database panics in a tool. The call gets an error and the next one an answer.
func TestMCPRecoversFromAPanic(t *testing.T) {
	t.Parallel()
	var log strings.Builder
	handler := (&server{}).mcpHandler()
	ctx := context.WithValue(t.Context(), keyLogger, slog.New(slog.NewJSONHandler(&log, nil)))
	for range 2 {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/mcp",
			strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"list_alerts","arguments":{}}}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		if !strings.Contains(rec.Body.String(), mcpFailed) || !strings.Contains(rec.Body.String(), `"error"`) {
			t.Fatalf("answer = %d %s, want an internal error", rec.Code, rec.Body)
		}
	}
	for _, part := range []string{"panic in an MCP call", `"method":"tools/call"`, `"stack":`} {
		if !strings.Contains(log.String(), part) {
			t.Errorf("the log lacks %s: %s", part, log.String())
		}
	}
}
