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

// Sorting is what runs only while a model sorts the alerts.
type Sorting struct {
	Judge *judge.Service
	// SummaryTime is the time of the day in UTC at which the daily summary is sent.
	SummaryTime time.Duration
}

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

// Run works until ctx ends. sorting is nil while it is off.
func Run(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, heartbeats *heartbeat.Service, messages *notify.Service, counters *metrics.Metrics, sorting *Sorting) {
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
				report("judging alerts failed", sorting.Judge.JudgeDue(ctx))
			})
		})
		wg.Go(func() {
			every(ctx, summaryInterval, func() {
				report("queuing the daily summary failed", summary.Queue(ctx, pool, time.Now(), sorting.SummaryTime))
			})
		})
	}
	wg.Wait()
}
