// SPDX-License-Identifier: Apache-2.0

package client

import (
	"context"
	"io"
	"net/http"
	"strconv"
	"time"
)

const (
	maxRetries = 4
	firstWait  = time.Second
	// The server counts writes per minute. A longer wait is no limit of Alert Board.
	longestWait = 2 * time.Minute
)

// retrying repeats a request that the server did not carry out. A 429 says so for every method.
// After a network error or a 502, 503 or 504 only a GET is safe: a POST may have created something.
type retrying struct {
	client *http.Client
	now    func() time.Time
	sleep  func(context.Context, time.Duration) error
}

// Do implements HttpRequestDoer.
func (r *retrying) Do(req *http.Request) (*http.Response, error) {
	for try := 0; ; try++ {
		if try > 0 && req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, err
			}
			req.Body = body
		}
		resp, err := r.client.Do(req) //nolint:gosec // The address is the endpoint that the user configured.
		if try == maxRetries || req.Context().Err() != nil {
			return resp, err
		}
		wait, again := r.wait(req.Method, resp, err, firstWait<<try)
		if !again {
			return resp, err
		}
		if resp != nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBody))
			_ = resp.Body.Close()
		}
		if err := r.sleep(req.Context(), wait); err != nil {
			return nil, err
		}
	}
}

// wait says whether to send the request again, and after which time.
func (r *retrying) wait(method string, resp *http.Response, err error, backoff time.Duration) (time.Duration, bool) {
	if err != nil {
		return backoff, method == http.MethodGet
	}
	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		wait := r.retryAfter(resp.Header.Get("Retry-After"), backoff)
		return wait, wait <= longestWait
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return backoff, method == http.MethodGet
	default:
		return 0, false
	}
}

// retryAfter reads both forms of the header, seconds and a date.
func (r *retrying) retryAfter(header string, fallback time.Duration) time.Duration {
	if seconds, err := strconv.Atoi(header); err == nil && seconds >= 0 {
		return time.Duration(min(seconds, 1<<20)) * time.Second
	}
	if at, err := http.ParseTime(header); err == nil {
		return max(at.Sub(r.now()), 0)
	}
	return fallback
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
