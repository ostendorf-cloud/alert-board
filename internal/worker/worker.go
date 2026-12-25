// SPDX-License-Identifier: Elastic-2.0

// Package worker runs what happens without a request: the check of the Heartbeats, the end of
// alerts that are no longer reported and of silences, the judging of alerts, the daily summary and the sending of
// messages.
package worker

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/heartbeat"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
	"github.com/ostendorf-cloud/alert-board/internal/metrics"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
	"github.com/ostendorf-cloud/alert-board/internal/summary"
)

const (
	// sendInterval is how often the queues of messages and of judgments are read.
	sendInterval = 2 * time.Second
	// summaryInterval is how often the worker looks whether the daily summary is due.
	summaryInterval = time.Minute
)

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

// Run works until ctx ends. sorting is nil while it is off. summaryTime is the time of the day in
// UTC at which the daily summary is sent.
func Run(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, heartbeats *heartbeat.Service, messages *notify.Service, counters *metrics.Metrics, sorting *judge.Service, summaryTime time.Duration) {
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
			_, err = alert.EndSilences(ctx, pool, time.Now())
			report("ending silences failed", err)
		})
	})
	wg.Go(func() {
		every(ctx, sendInterval, func() {
			out, err := messages.SendDue(ctx, logger)
			report("sending messages failed", err)
			counters.Messages(ctx, out.Sent, out.Retried, out.Failed)
		})
	})
	if sorting != nil {
		wg.Go(func() {
			every(ctx, sendInterval, func() {
				report("judging alerts failed", sorting.JudgeDue(ctx))
			})
		})
	}
	// It runs also while sorting is off, for what a model held before. An old pod of a rolling update
	// can still hold a message, so it looks again every time.
	wg.Go(func() {
		every(ctx, summaryInterval, func() {
			// First, so that a released message goes out before a summary would list its alert.
			if sorting == nil {
				report("releasing the held messages failed", judge.ReleaseHeld(ctx, pool, time.Now()))
			}
			report("queuing the daily summary failed", summary.Queue(ctx, pool, time.Now(), summaryTime, sorting != nil))
		})
	})
	wg.Wait()
}
