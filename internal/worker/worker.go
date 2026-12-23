// SPDX-License-Identifier: Elastic-2.0

// Package worker runs what happens without a request: the check of the Heartbeats, the end of
// alerts that are no longer reported and the sending of messages.
package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/heartbeat"
	"github.com/ostendorf-cloud/alert-board/internal/metrics"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
)

// sendInterval is how often the queue of messages is read.
const sendInterval = 2 * time.Second

func every(ctx context.Context, interval time.Duration, do func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		do()
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Run works until ctx ends.
func Run(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, heartbeats *heartbeat.Service, messages *notify.Service, counters *metrics.Metrics) {
	report := func(what string, err error) {
		if err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, what, "error", err)
		}
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		every(ctx, heartbeat.CheckInterval, func() {
			changed, err := heartbeats.Check(ctx)
			report("checking the Heartbeats failed", err)
			counters.Changes(ctx, changed)
			stale, err := alert.ExpireStale(ctx, pool, time.Now())
			report("ending stale alerts failed", err)
			counters.Changes(ctx, map[string]int{alert.EndingStale: stale})
		})
	})
	wg.Go(func() {
		every(ctx, sendInterval, func() {
			out, err := messages.SendDue(ctx, logger)
			report("sending messages failed", err)
			counters.Messages(ctx, out.Sent, out.Retried, out.Failed)
		})
	})
	wg.Wait()
}
