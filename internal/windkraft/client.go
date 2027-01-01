// SPDX-License-Identifier: Elastic-2.0

// Package windkraft lists projects and files tasks with a limited personal token.
package windkraft

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// Options supplies test overrides for the public network policy.
type Options struct {
	// Tests can connect to a private TLS server.
	Allow    func(netip.Addr) bool
	Resolver *net.Resolver
	Roots    *x509.CertPool
}

// Client calls the windkraft API without a proxy or redirects.
type Client struct{ http *http.Client }

// New builds a client with a ten second limit per request.
func New(o Options) *Client {
	d := net.Dialer{Control: o.control, Resolver: o.Resolver}
	return &Client{http: &http.Client{
		Timeout:       10 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		Transport:     &http.Transport{DialContext: d.DialContext, DisableKeepAlives: true, TLSClientConfig: &tls.Config{RootCAs: o.Roots, MinVersion: tls.VersionTLS12}},
	}}
}

var tokenPattern = regexp.MustCompile(`^wkp_[a-zA-Z0-9_-]+$`)

// Server checks credentials and returns the canonical API base address.
func Server(raw string, token secret.String) (string, bool) {
	if len(token) > 200 || !tokenPattern.MatchString(token.Reveal()) || strings.Contains(raw, token.Reveal()) {
		return "", false
	}
	if utf8.RuneCountInString(raw) > 500 || strings.ContainsAny(raw, "?#\\") {
		return "", false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.Contains(u.Host, "%") {
		return "", false
	}
	u.Host = strings.ToLower(strings.TrimSuffix(u.Host, ":443"))
	return strings.TrimRight(u.String(), "/"), true
}

// Failure retains only the status and a fixed reason safe for display.
type Failure struct {
	Status int
	Reason string
}

func (f *Failure) Error() string { return f.Reason }

type (
	// Project identifies a destination the token can access.
	Project struct {
		ID   uuid.UUID `json:"id"`
		Name string    `json:"name"`
	}
	// Task identifies a confirmed task, even when its link is missing.
	Task struct {
		Number int64  `json:"number"`
		URL    string `json:"web_url"`
	}
)

// Projects checks the token before listing up to five pages.
func (c *Client) Projects(ctx context.Context, server string, token secret.String) ([]Project, error) {
	var access struct {
		Access string `json:"access"`
	}
	if f := c.call(ctx, server+"/v1/me/token", token, nil, &access); f != nil {
		if f.Status == 404 {
			f.Reason = "old"
		}
		return nil, f
	}
	if access.Access != "create_tasks" {
		return nil, &Failure{200, "access"}
	}
	var projects []Project
	query := url.Values{"limit": {"200"}}
	for range 5 {
		var page struct {
			Items []Project `json:"items"`
			Next  string    `json:"next_cursor"`
		}
		if f := c.call(ctx, server+"/v1/projects?"+query.Encode(), token, nil, &page); f != nil {
			return nil, f
		}
		if page.Items == nil || len(page.Items) > 200 || strings.Contains(page.Next, token.Reveal()) {
			return nil, &Failure{200, "refused"}
		}
		for _, p := range page.Items {
			if p.ID == uuid.Nil || p.Name == "" || utf8.RuneCountInString(p.Name) > 100 ||
				strings.ContainsRune(p.Name, 0) || strings.Contains(p.Name, token.Reveal()) {
				return nil, &Failure{200, "refused"}
			}
		}
		projects = append(projects, page.Items...)
		if page.Next == "" {
			break
		}
		query.Set("cursor", page.Next)
	}
	return projects, nil
}

// Draft contains only the fields needed to create a task.
type Draft struct {
	Project     uuid.UUID `json:"project_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	State       string    `json:"state"`
}

// Create never retries. The server has no idempotency key.
func (c *Client) Create(ctx context.Context, server string, token secret.String, d Draft) (Task, error) {
	data, err := json.Marshal(d)
	if err != nil {
		return Task{}, &Failure{0, "refused"}
	}
	var result struct {
		Number int64           `json:"number"`
		URL    json.RawMessage `json:"web_url"`
	}
	if f := c.call(ctx, server+"/v1/tasks", token, data, &result); f != nil {
		return Task{}, f
	}
	if result.Number <= 0 {
		return Task{}, &Failure{201, "unclear"}
	}
	task := Task{Number: result.Number}
	if json.Unmarshal(result.URL, &task.URL) != nil {
		return task, nil
	}
	u, err := url.Parse(task.URL)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || utf8.RuneCountInString(task.URL) > 2000 || strings.Contains(task.URL, token.Reveal()) {
		task.URL = ""
	}
	return task, nil
}

func (c *Client) call(ctx context.Context, address string, token secret.String, data []byte, out any) *Failure {
	method, want := http.MethodGet, 200
	if data != nil {
		method, want = http.MethodPost, 201
	}
	var connected atomic.Bool
	trace := &httptrace.ClientTrace{GotConn: func(httptrace.GotConnInfo) { connected.Store(true) }}
	req, err := http.NewRequestWithContext(httptrace.WithClientTrace(ctx, trace), method, address, bytes.NewReader(data))
	if err != nil {
		return &Failure{0, "unreachable"}
	}
	req.Header.Set("Authorization", "Bearer "+token.Reveal())
	if data != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req) //nolint:gosec // Each connection is checked by Options.control.
	if err != nil {
		if data != nil && connected.Load() {
			return &Failure{0, "unclear"}
		}
		return &Failure{0, "unreachable"}
	}
	defer func() { _ = res.Body.Close() }()
	status := res.StatusCode
	if status >= 400 && status < 500 {
		switch status {
		case 401:
			return &Failure{status, "invalid"}
		case 403:
			return &Failure{status, "forbidden"}
		case 429:
			return &Failure{status, "limited"}
		default:
			return &Failure{status, "refused"}
		}
	}
	const limit = 4 << 20
	body, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if status != want || err != nil || len(body) > limit || json.Unmarshal(body, out) != nil {
		if data != nil {
			return &Failure{status, "unclear"}
		}
		return &Failure{status, "unreachable"}
	}
	return nil
}
