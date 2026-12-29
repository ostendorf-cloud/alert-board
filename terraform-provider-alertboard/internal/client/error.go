// SPDX-License-Identifier: Apache-2.0

package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// Error is an answer that is not a success. It holds nothing of the request but its method and the
// name of the operation.
type Error struct {
	Method    string
	Operation string
	Status    int
	Code      ProblemCode
	Title     string
	Detail    string
	// ExistingID is the entry that already has the name. Nil when the server names none.
	ExistingID *ID
}

func (e *Error) Error() string {
	text := fmt.Sprintf("%s %s: %d", e.Method, e.Operation, e.Status)
	if e.Title != "" {
		text += " " + e.Title
	}
	if e.Detail != "" {
		text += ": " + e.Detail
	}
	return text
}

// StatusOf returns the status of an Error, and 0 for every other error.
func StatusOf(err error) int {
	var e *Error
	if errors.As(err, &e) {
		return e.Status
	}
	return 0
}

func newError(operation string, resp *http.Response, raw []byte, secrets []*string) *Error {
	e := &Error{Method: resp.Request.Method, Operation: operation, Status: resp.StatusCode}
	var p Problem
	// A proxy in front of the server answers with a page of its own, which says nothing useful.
	if json.Unmarshal(raw, &p) != nil || p.Title == "" {
		e.Title = http.StatusText(resp.StatusCode)
		return e
	}
	e.Code, e.ExistingID = p.Code, p.ExistingId
	e.Title = without(p.Title, secrets)
	if p.Detail != nil {
		e.Detail = without(*p.Detail, secrets)
	}
	return e
}

// without removes the secrets of a request from a text of the server.
func without(text string, secrets []*string) string {
	for _, s := range secrets {
		if s != nil && *s != "" {
			text = strings.ReplaceAll(text, *s, "(secret)")
		}
	}
	return text
}
