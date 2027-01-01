// SPDX-License-Identifier: Elastic-2.0

// Package worker runs what happens without a request: the check of the Heartbeats, the end of
// alerts that are no longer reported and of silences, the judging of alerts, the daily summary and the sending of
// messages.
package worker

import (
	"context"
	"errors"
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
// UTC at which the daily summary is sent. monitor is nil while no address outside is set.
func Run(ctx context.Context, logger *slog.Logger, pool *pgxpool.Pool, heartbeats *heartbeat.Service, messages *notify.Service, counters *metrics.Metrics, sorting *judge.Service, summaryTime time.Duration, monitor *Monitor, tasks ...func(context.Context) error) {
	report := func(what string, err error) error {
		if err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, what, "error", err)
		}
		return err
	}
	var wg sync.WaitGroup
	var jobs rounds
	start := func(job string, interval time.Duration, round func() error) {
		jobs.expect(job)
		wg.Go(func() {
			every(ctx, interval, func() {
				if round() == nil {
					jobs.set(job, time.Now())
				}
			})
		})
	}
	start("checks", heartbeat.CheckInterval, func() error {
		changed, err := heartbeats.Check(ctx)
		failed := report("checking the Heartbeats failed", err)
		counters.Changes(ctx, changed)
		stale, err := alert.ExpireStale(ctx, pool, time.Now())
		failed = errors.Join(failed, report("ending stale alerts failed", err))
		counters.Changes(ctx, map[string]int{alert.EndingStale: stale})
		_, err = alert.EndSilences(ctx, pool, time.Now())
		return errors.Join(failed, report("ending silences failed", err))
	})
	start("messages", sendInterval, func() error {
		out, err := messages.SendDue(ctx, logger)
		counters.Messages(ctx, out.Sent, out.Retried, out.Failed)
		return report("sending messages failed", err)
	})
	if sorting != nil {
		for _, dispatch := range tasks {
			start("windkraft", sendInterval, func() error { return report("creating automatic tasks failed", dispatch(ctx)) })
		}
		start("judging", sendInterval, func() error {
			return report("judging alerts failed", sorting.JudgeDue(ctx))
		})
	}
	// It runs also while sorting is off, for what a model held before. An old pod of a rolling update
	// can still hold a message, so it looks again every time.
	start("summary", summaryInterval, func() error {
		active, err := sorting.Active(ctx)
		if err != nil {
			return report("checking model consent failed", err)
		}
		now := time.Now()
		failed := report("releasing the held messages failed", judge.ReleaseHeld(ctx, pool, now, active))
		return errors.Join(failed, report("queuing the daily summary failed", summary.Queue(ctx, pool, now, summaryTime, active)))
	})
	if monitor != nil {
		wg.Go(func() { monitor.run(ctx, logger, &jobs, heartbeats.LastCheck) })
	}
	wg.Wait()
}
