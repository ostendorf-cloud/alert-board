// SPDX-License-Identifier: Elastic-2.0

package ai

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// OpenAICompatible calls the chat completions API of an OpenAI compatible address.
type OpenAICompatible struct {
	baseURL string
	key     secret.String
	client  *http.Client
}

// NewOpenAICompatible builds the provider. The base URL is the address before /chat/completions,
// for example https://example.org/v1. The key can be empty.
func NewOpenAICompatible(client *http.Client, baseURL string, key secret.String) *OpenAICompatible {
	return &OpenAICompatible{baseURL: strings.TrimRight(baseURL, "/"), key: key, client: client}
}

// The request names no schema: servers differ there.
type openAIRequest struct {
	Model     string        `json:"model"`
	MaxTokens int           `json:"max_tokens"`
	Messages  []chatMessage `json:"messages"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int64 `json:"prompt_tokens"`
		CompletionTokens int64 `json:"completion_tokens"`
	} `json:"usage"`
}

// Complete implements Provider.
func (o *OpenAICompatible) Complete(ctx context.Context, req Request) (Response, error) {
	body := openAIRequest{Model: req.Model, MaxTokens: req.MaxTokens}
	if req.System != "" {
		body.Messages = append(body.Messages, chatMessage{Role: "system", Content: req.System})
	}
	body.Messages = append(body.Messages, chatMessage{Role: "user", Content: req.User})
	headers := map[string]string{}
	if o.key != "" {
		headers["Authorization"] = "Bearer " + o.key.Reveal()
	}
	var out openAIResponse
	if err := postJSON(ctx, o.client, o.baseURL+"/chat/completions", headers, body, &out); err != nil {
		return Response{}, err
	}
	resp := Response{Usage: Usage{Input: out.Usage.PromptTokens, Output: out.Usage.CompletionTokens}}
	if len(out.Choices) == 0 {
		return resp, fmt.Errorf("%w: it has no choice", ErrAnswer)
	}
	resp.Text = out.Choices[0].Message.Content
	return resp, nil
}
