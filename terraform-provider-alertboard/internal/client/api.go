// SPDX-License-Identifier: Apache-2.0

// Package client calls the API of Alert Board. client.gen.go comes from the OpenAPI file, the other
// files add the authorization, the retries and the errors.
package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"
)

const (
	pageSize = 200
	maxBody  = 4 << 20
	timeout  = 30 * time.Second
)

// ID is the ID of an organization or of an entry.
type ID = openapi_types.UUID

// ParseID reads an ID in the form of a UUID.
func ParseID(value string) (ID, error) {
	var id ID
	err := id.UnmarshalText([]byte(value))
	return id, err
}

// Options are the inputs of an API.
type Options struct {
	Endpoint       string
	Token          string
	OrganizationID ID
	// UserAgent names the program and its version.
	UserAgent string
	// Now and Sleep replace the clock in a test.
	Now   func() time.Time
	Sleep func(context.Context, time.Duration) error
}

// API calls Alert Board for one organization.
type API struct {
	raw          *Client
	organization ID
	token        string
}

// New builds an API. It sends no request.
func New(o Options) (*API, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Sleep == nil {
		o.Sleep = sleep
	}
	doer := &retrying{
		client: &http.Client{
			Timeout: timeout,
			// A redirect would send the body, which can hold a secret, to another address.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		now: o.Now, sleep: o.Sleep,
	}
	raw, err := NewClient(o.Endpoint, WithHTTPClient(doer), WithRequestEditorFn(func(_ context.Context, r *http.Request) error {
		r.Header.Set("Authorization", "Bearer "+o.Token)
		r.Header.Set("User-Agent", o.UserAgent)
		r.Header.Set("Accept", "application/json, application/problem+json")
		return nil
	}))
	if err != nil {
		return nil, fmt.Errorf("make the client: %w", err)
	}
	return &API{raw: raw, organization: o.OrganizationID, token: o.Token}, nil
}

// Check reads one page of sources with one entry. It proves the address, the token, its scope and
// the organization.
func (a *API) Check(ctx context.Context) error {
	limit := 1
	_, err := answer[SourceList](a, "listSources", func() (*http.Response, error) {
		return a.raw.ListSources(ctx, a.organization, &ListSourcesParams{Limit: &limit})
	})
	return err
}

// ListSources reads every page.
func (a *API) ListSources(ctx context.Context) ([]Source, error) {
	return pages(func(limit *int, cursor *string) ([]Source, *string, error) {
		list, err := answer[SourceList](a, "listSources", func() (*http.Response, error) {
			return a.raw.ListSources(ctx, a.organization, &ListSourcesParams{Limit: limit, Cursor: cursor})
		})
		return list.Items, list.NextCursor, err
	})
}

// CreateSource creates a source.
func (a *API) CreateSource(ctx context.Context, body SourceCreate) (Source, error) {
	made, err := answer[SourceSecret](a, "createSource", func() (*http.Response, error) {
		return a.raw.CreateSource(ctx, a.organization, body)
	}, body.Token)
	return made.Source, err
}

// GetSource reads a source.
func (a *API) GetSource(ctx context.Context, id ID) (Source, error) {
	return answer[Source](a, "getSource", func() (*http.Response, error) {
		return a.raw.GetSource(ctx, a.organization, id)
	})
}

// UpdateSource changes the fields that the body names.
func (a *API) UpdateSource(ctx context.Context, id ID, body SourceUpdate) (Source, error) {
	return answer[Source](a, "updateSource", func() (*http.Response, error) {
		return a.raw.UpdateSource(ctx, a.organization, id, body)
	})
}

// DeleteSource deletes a source.
func (a *API) DeleteSource(ctx context.Context, id ID) error {
	return done(a, "deleteSource", func() (*http.Response, error) {
		return a.raw.DeleteSource(ctx, a.organization, id)
	})
}

// ReplaceSourceToken replaces the token of a source with the given one.
func (a *API) ReplaceSourceToken(ctx context.Context, id ID, token string) error {
	return done(a, "replaceSourceToken", func() (*http.Response, error) {
		return a.raw.ReplaceSourceToken(ctx, a.organization, id, SourceTokenReplace{Token: &token})
	}, &token)
}

// ListHeartbeats reads every page.
func (a *API) ListHeartbeats(ctx context.Context) ([]Heartbeat, error) {
	return pages(func(limit *int, cursor *string) ([]Heartbeat, *string, error) {
		list, err := answer[HeartbeatList](a, "listHeartbeats", func() (*http.Response, error) {
			return a.raw.ListHeartbeats(ctx, a.organization, &ListHeartbeatsParams{Limit: limit, Cursor: cursor})
		})
		return list.Items, list.NextCursor, err
	})
}

// CreateHeartbeat creates a Heartbeat.
func (a *API) CreateHeartbeat(ctx context.Context, body HeartbeatCreate) (Heartbeat, error) {
	made, err := answer[HeartbeatSecret](a, "createHeartbeat", func() (*http.Response, error) {
		return a.raw.CreateHeartbeat(ctx, a.organization, body)
	}, body.Token)
	return made.Heartbeat, err
}

// GetHeartbeat reads a Heartbeat.
func (a *API) GetHeartbeat(ctx context.Context, id ID) (Heartbeat, error) {
	return answer[Heartbeat](a, "getHeartbeat", func() (*http.Response, error) {
		return a.raw.GetHeartbeat(ctx, a.organization, id)
	})
}

// UpdateHeartbeat changes the fields that the body names.
func (a *API) UpdateHeartbeat(ctx context.Context, id ID, body HeartbeatUpdate) (Heartbeat, error) {
	return answer[Heartbeat](a, "updateHeartbeat", func() (*http.Response, error) {
		return a.raw.UpdateHeartbeat(ctx, a.organization, id, body)
	})
}

// DeleteHeartbeat deletes a Heartbeat.
func (a *API) DeleteHeartbeat(ctx context.Context, id ID) error {
	return done(a, "deleteHeartbeat", func() (*http.Response, error) {
		return a.raw.DeleteHeartbeat(ctx, a.organization, id)
	})
}

// ReplaceHeartbeatToken replaces the secret of the ping address with the given one.
func (a *API) ReplaceHeartbeatToken(ctx context.Context, id ID, token string) error {
	return done(a, "replaceHeartbeatToken", func() (*http.Response, error) {
		return a.raw.ReplaceHeartbeatToken(ctx, a.organization, id, HeartbeatTokenReplace{Token: &token})
	}, &token)
}

// ListChannels reads every page.
func (a *API) ListChannels(ctx context.Context) ([]Channel, error) {
	return pages(func(limit *int, cursor *string) ([]Channel, *string, error) {
		list, err := answer[ChannelList](a, "listChannels", func() (*http.Response, error) {
			return a.raw.ListChannels(ctx, a.organization, &ListChannelsParams{Limit: limit, Cursor: cursor})
		})
		return list.Items, list.NextCursor, err
	})
}

// CreateChannel creates a channel.
func (a *API) CreateChannel(ctx context.Context, body ChannelCreate) (Channel, error) {
	return answer[Channel](a, "createChannel", func() (*http.Response, error) {
		return a.raw.CreateChannel(ctx, a.organization, body)
	}, body.BotToken)
}

// GetChannel reads a channel.
func (a *API) GetChannel(ctx context.Context, id ID) (Channel, error) {
	return answer[Channel](a, "getChannel", func() (*http.Response, error) {
		return a.raw.GetChannel(ctx, a.organization, id)
	})
}

// UpdateChannel changes the fields that the body names.
func (a *API) UpdateChannel(ctx context.Context, id ID, body ChannelUpdate) (Channel, error) {
	return answer[Channel](a, "updateChannel", func() (*http.Response, error) {
		return a.raw.UpdateChannel(ctx, a.organization, id, body)
	}, body.BotToken)
}

// DeleteChannel deletes a channel.
func (a *API) DeleteChannel(ctx context.Context, id ID) error {
	return done(a, "deleteChannel", func() (*http.Response, error) {
		return a.raw.DeleteChannel(ctx, a.organization, id)
	})
}

func pages[T any](fetch func(limit *int, cursor *string) ([]T, *string, error)) ([]T, error) {
	var (
		all    []T
		cursor *string
	)
	limit := pageSize
	for {
		items, next, err := fetch(&limit, cursor)
		if err != nil {
			return nil, err
		}
		all = append(all, items...)
		if next == nil || *next == "" {
			return all, nil
		}
		if cursor != nil && *next == *cursor {
			return nil, errors.New("the server names the same page as the next one again")
		}
		cursor = next
	}
}

// answer sends a request and decodes its successful answer. Every other answer is an Error. The
// secrets of the request never appear in it.
func answer[T any](a *API, operation string, send func() (*http.Response, error), secrets ...*string) (T, error) {
	var out T
	raw, err := a.call(operation, send, secrets)
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		// The error of the decoder stays out, because it can quote the answer.
		return out, fmt.Errorf("%s: the answer is not the JSON of Alert Board. Check the endpoint", operation)
	}
	return out, nil
}

// done is answer for a request whose answer nobody reads.
func done(a *API, operation string, send func() (*http.Response, error), secrets ...*string) error {
	_, err := a.call(operation, send, secrets)
	return err
}

func (a *API) call(operation string, send func() (*http.Response, error), secrets []*string) ([]byte, error) {
	resp, err := send()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", operation, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, newError(operation, resp, raw, append(secrets, &a.token))
	}
	if err != nil {
		return nil, fmt.Errorf("%s: read the answer: %w", operation, err)
	}
	return raw, nil
}
