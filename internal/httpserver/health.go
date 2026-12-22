// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// healthz says the process lives. It checks nothing else.
func healthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

// readyz says the process can serve. It fails once the shutdown has begun, so a load balancer
// stops sending requests while the running ones finish. A service with a database pings it here.
func readyz(lc *Lifecycle) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		select {
		case <-lc.Done():
			WriteProblem(w, http.StatusServiceUnavailable, "Not ready", "The server is shutting down.")
			return
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ready"}`))
	}
}

// HealthcheckWithin calls Healthcheck again every half second until it passes or the wait is over.
// A pod that has just started can wait a moment before the network policy lets it through, so the
// probe of the chart test sets a wait. Without a wait it is Healthcheck.
func HealthcheckWithin(ctx context.Context, listenAddr string, wait time.Duration) error {
	deadline := time.Now().Add(wait)
	for {
		err := Healthcheck(ctx, listenAddr)
		if err == nil || !time.Now().Before(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(500 * time.Millisecond):
		}
	}
}

// Healthcheck calls /healthz of the server that listens on listenAddr. It is the container health
// check: the image has no shell and no curl.
func Healthcheck(ctx context.Context, listenAddr string) error {
	host, port, err := net.SplitHostPort(listenAddr)
	if err != nil {
		return fmt.Errorf("parse listen address: %w", err)
	}
	if ip := net.ParseIP(host); host == "" || (ip != nil && ip.IsUnspecified()) {
		host = "127.0.0.1"
	}

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+net.JoinHostPort(host, port)+"/healthz", nil)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("call healthz: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz answered %d", resp.StatusCode)
	}
	return nil
}
