// SPDX-License-Identifier: Elastic-2.0

// Package ai calls a language model through one interface: the Claude API or an OpenAI compatible
// address. A Service takes the settings of an organization, holds its daily token budget and books
// what a call used.
//
// Nothing that a provider sends back as text becomes part of an error: it could repeat the key or
// the text of an alert.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

// The providers a setting can name.
const (
	ProviderClaude           = "claude"
	ProviderOpenAICompatible = "openai_compatible"
)

// The defaults of the Claude API.
const (
	DefaultClaudeBaseURL = "https://api.anthropic.com"
	DefaultClaudeModel   = "claude-haiku-5-5"
)

var (
	// ErrBudgetExceeded is returned, before anything is sent, when a call could use more tokens than are left.
	ErrBudgetExceeded = errors.New("the daily token budget of the organization is used up")
	// ErrAnswer is returned for an answer that cannot be used.
	ErrAnswer = errors.New("the answer of the AI provider cannot be used")
	// ErrProvider is the base of every failure to get an answer.
	ErrProvider = errors.New("the AI provider failed")
)

// errorType is the form of the name of an error. Anything else of a provider is left out.
var errorType = regexp.MustCompile(`^[a-z_]{1,64}$`)

// ProviderError is a call that got no answer. It never holds a request, a header or a text of the
// provider.
type ProviderError struct {
	// Status is the HTTP status. It is 0 when no answer came.
	Status int
	// Type is the name of the error that the provider reported, when it has the form of one.
	Type string
	// Err is the cause of a failure without an answer, such as a timeout.
	Err error
}

// Error returns a text without secrets.
func (e *ProviderError) Error() string {
	switch {
	case e.Status == 0 && e.Err != nil:
		return fmt.Sprintf("%v: %v", ErrProvider, e.Err)
	case e.Type != "":
		return fmt.Sprintf("%v: status %d, %s", ErrProvider, e.Status, e.Type)
	}
	return fmt.Sprintf("%v: status %d", ErrProvider, e.Status)
}

// Is makes errors.Is(err, ErrProvider) true.
func (e *ProviderError) Is(target error) bool { return target == ErrProvider }

// Unwrap returns the cause, when there is one.
func (e *ProviderError) Unwrap() error { return e.Err }

// Request is one text completion.
type Request struct {
	// Model is filled in from the settings by a Service. A provider uses what it gets.
	Model string
	// System is the system prompt. It can be empty.
	System string
	// User is the message.
	User string
	// MaxTokens is the most output tokens the model may produce, including thinking.
	MaxTokens int
	// Schema is the JSON schema of the answer. A provider that cannot hold a model to it ignores it.
	Schema json.RawMessage
}

// Usage counts tokens.
type Usage struct {
	Input  int64
	Output int64
}

// Response is the answer to a Request.
type Response struct {
	// Text is the reply.
	Text string
	// Usage is what the provider counted. It is also set for an answer that cannot be used.
	Usage Usage
	// Model is the model of the settings, filled in by a Service.
	Model string
}

// Provider is a model behind an API.
type Provider interface {
	// Complete sends one request and waits for the whole answer.
	Complete(ctx context.Context, req Request) (Response, error)
}
