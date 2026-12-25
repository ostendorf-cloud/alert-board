// SPDX-License-Identifier: Elastic-2.0

package worker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

const (
	// monitorInterval is how often the monitor outside is called.
	monitorInterval = time.Minute
	// monitorWindow is how old the last good round of a job may be. It is longer than the slowest
	// normal round: 20 messages and 20 summaries, one after another, with 10 seconds each.
	monitorWindow = 10 * time.Minute
	// monitorTimeout bounds one call, and the question to the database before it.
	monitorTimeout = 10 * time.Second
)

// rounds holds when each job last finished a round without an error.
type rounds struct {
	mu   sync.Mutex
	last map[string]time.Time
}

// expect names a job before its first round, so that one that never finishes is late.
func (r *rounds) expect(job string) { r.set(job, time.Time{}) }

func (r *rounds) set(job string, at time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.last == nil {
		r.last = map[string]time.Time{}
	}
	r.last[job] = at
}

// late names the jobs without a good round since the given time.
func (r *rounds) late(since time.Time) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	var jobs []string
	for job, at := range r.last {
		if at.Before(since) {
			jobs = append(jobs, job)
		}
	}
	slices.Sort(jobs)
	return jobs
}

// Monitor calls an address outside while the background jobs work. The address holds a secret.
type Monitor struct {
	address  secret.String
	client   *http.Client
	interval time.Duration
	window   time.Duration
}

// NewMonitor builds a Monitor.
func NewMonitor(address secret.String) *Monitor {
	return &Monitor{
		address: address, interval: monitorInterval, window: monitorWindow,
		// A redirect would carry the address to another host, in the header Referer.
		client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}
}

// run calls the address in every interval in which no job is late. lastCheck is when any pod last
// checked the Heartbeats: a pod that does not get the lock of the check finishes its round without one.
func (m *Monitor) run(ctx context.Context, logger *slog.Logger, jobs *rounds, lastCheck func(context.Context) (time.Time, error)) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(m.interval):
	}
	every(ctx, m.interval, func() {
		if err := m.report(ctx, jobs, lastCheck); err != nil && ctx.Err() == nil {
			logger.WarnContext(ctx, "the monitor outside was not called or did not accept the call", "error", err)
		}
	})
}

func (m *Monitor) report(ctx context.Context, jobs *rounds, lastCheck func(context.Context) (time.Time, error)) error {
	ctx, cancel := context.WithTimeout(ctx, monitorTimeout)
	defer cancel()
	since := time.Now().Add(-m.window)
	if late := jobs.late(since); len(late) > 0 {
		return fmt.Errorf("background jobs without a good round for %s: %q", m.window, late)
	}
	checked, err := lastCheck(ctx)
	if err != nil {
		return err
	}
	if checked.Before(since) {
		return fmt.Errorf("no pod has checked the Heartbeats for %s", m.window)
	}
	return m.call(ctx)
}

// call never wraps an error of the request, because it holds the address.
func (m *Monitor) call(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, m.address.Reveal(), nil)
	if err != nil {
		return errors.New("the request to the monitor could not be built")
	}
	req.Header.Set("User-Agent", "alert-board")
	resp, err := m.client.Do(req)
	if err != nil {
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return errors.New("the monitor did not answer in time")
		}
		return errors.New("the monitor could not be reached")
	}
	defer func() { _ = resp.Body.Close() }()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("the monitor answered %d", resp.StatusCode)
	}
	return nil
}
