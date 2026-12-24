// SPDX-License-Identifier: Elastic-2.0

package ai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// claudeVersion is the value of the header anthropic-version.
const claudeVersion = "2026-10-21"

// Claude calls the Messages API of Anthropic.
type Claude struct {
	baseURL string
	key     secret.String
	client  *http.Client
}

// NewClaude builds the provider.
func NewClaude(client *http.Client, baseURL string, key secret.String) *Claude {
	return &Claude{baseURL: strings.TrimRight(baseURL, "/"), key: key, client: client}
}

// The request names no sampling, thinking or effort settings: models differ in what they accept.
type claudeRequest struct {
	Model        string              `json:"model"`
	MaxTokens    int                 `json:"max_tokens"`
	System       string              `json:"system,omitempty"`
	Messages     []chatMessage       `json:"messages"`
	OutputConfig *claudeOutputConfig `json:"output_config,omitempty"`
}

type claudeOutputConfig struct {
	Format claudeFormat `json:"format"`
}

type claudeFormat struct {
	Type   string          `json:"type"`
	Schema json.RawMessage `json:"schema"`
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type claudeResponse struct {
	StopReason string `json:"stop_reason"`
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
	Usage struct {
		InputTokens  int64 `json:"input_tokens"`
		OutputTokens int64 `json:"output_tokens"`
	} `json:"usage"`
}

// Complete implements Provider. Only an answer that the model ended by itself is accepted.
func (c *Claude) Complete(ctx context.Context, req Request) (Response, error) {
	body := claudeRequest{
		Model: req.Model, MaxTokens: req.MaxTokens, System: req.System,
		Messages: []chatMessage{{Role: "user", Content: req.User}},
	}
	if req.Schema != nil {
		body.OutputConfig = &claudeOutputConfig{Format: claudeFormat{Type: "json_schema", Schema: req.Schema}}
	}
	var out claudeResponse
	headers := map[string]string{"x-api-key": c.key.Reveal(), "anthropic-version": claudeVersion}
	if err := postJSON(ctx, c.client, c.baseURL+"/v1/messages", headers, body, &out); err != nil {
		return Response{}, err
	}
	resp := Response{Usage: Usage{Input: out.Usage.InputTokens, Output: out.Usage.OutputTokens}}
	if out.StopReason != "end_turn" {
		return resp, fmt.Errorf("%w: the model did not end it", ErrAnswer)
	}
	var text strings.Builder
	for _, block := range out.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}
	resp.Text = text.String()
	return resp, nil
}
