// SPDX-License-Identifier: Elastic-2.0

// Package summary says what happened in a period and how it ended, for the API and for the daily
// message. It is made of stored facts only, without a model.
package summary

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
	"github.com/ostendorf-cloud/alert-board/internal/page"
)

// Listed is how many alerts a daily message names at most.
const Listed = 15

// channelBatch is how many channels one query of the schedule reads.
const channelBatch = 500

// Counts are the numbers of a period.
type Counts struct {
	Opened, Resolved, Manual, Stale, Removed, NotSent, OpenNow int64
}

// Episode is one time an alert was open.
type Episode struct {
	EpisodeID     uuid.UUID
	TaskReference string
	AlertID       uuid.UUID
	Reason        string
	Title         string
	Severity      string
	SourceID      uuid.UUID
	SourceKind    string
	SourceName    string
	StartedAt     time.Time
	EndedAt       *time.Time
	// Ending is empty while the episode lasts.
	Ending string
	// Sent says whether a message about it went out.
	Sent      bool
	Judgments []judge.Judgment
}

// Summary is one page of the episodes of a period with the counts of the whole period.
type Summary struct {
	Counts     Counts
	Episodes   []Episode
	NextCursor string
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// count counts the whole board, or with a message what that daily summary says.
func count(ctx context.Context, q *sqlcgen.Queries, organizationID uuid.UUID, since, until time.Time, message *uuid.UUID) (Counts, error) {
	c, err := q.CountPeriod(ctx, sqlcgen.CountPeriodParams{
		OrganizationID: organizationID, Since: since, Until: until, SummaryMessageID: message,
	})
	if err != nil {
		return Counts{}, fmt.Errorf("count the period: %w", err)
	}
	return Counts(c), nil
}

// Read returns what opened or ended from since until before until, the newest first.
func Read(ctx context.Context, pool *pgxpool.Pool, organizationID uuid.UUID, since, until time.Time, p page.Request) (Summary, error) {
	q := sqlcgen.New(pool)
	counts, err := count(ctx, q, organizationID, since, until, nil)
	if err != nil {
		return Summary{}, err
	}
	before := p.Cursor
	if before == uuid.Nil {
		before = uuid.Max
	}
	rows, err := q.ListPeriodEpisodes(ctx, sqlcgen.ListPeriodEpisodesParams{
		OrganizationID: organizationID, Since: since, Until: until, Before: before, MaxRows: p.Rows(),
	})
	if err != nil {
		return Summary{}, fmt.Errorf("list the episodes: %w", err)
	}
	rows, next := page.Cut(p, rows, func(r sqlcgen.ListPeriodEpisodesRow) uuid.UUID { return r.EpisodeID })
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.EpisodeID
	}
	judgments, err := judge.ForEpisodes(ctx, q, organizationID, ids)
	if err != nil {
		return Summary{}, err
	}
	out := Summary{Counts: counts, Episodes: make([]Episode, len(rows)), NextCursor: next}
	for i, r := range rows {
		out.Episodes[i] = Episode{
			AlertID: r.AlertID, Title: r.Title, Severity: r.Severity, SourceID: r.SourceID, SourceKind: r.SourceKind,
			SourceName: r.SourceName, StartedAt: r.StartedAt, EndedAt: r.EndedAt, Ending: deref(r.Ending), Sent: r.Sent,
			Judgments: judgments[r.EpisodeID],
		}
	}
	return out, nil
}

// Message is one daily summary of one channel.
type Message struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	ChannelID      uuid.UUID
	Since, Until   time.Time
}

// Unsent returns what a daily message says: the counts, and at most Listed of the most severe alerts
// for which no message went out. These are the alerts of its period and the held ones of the channel
// that no summary listed yet, which it takes over. Sources with messages off and silenced alerts are
// left out.
func Unsent(ctx context.Context, pool *pgxpool.Pool, m Message) (Counts, []Episode, error) {
	err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		err := q.ReleaseCarried(ctx, sqlcgen.ReleaseCarriedParams{OrganizationID: m.OrganizationID, SummaryMessageID: m.ID})
		if err != nil {
			return fmt.Errorf("release the carried alerts: %w", err)
		}
		err = q.CarryHeld(ctx, sqlcgen.CarryHeldParams{
			OrganizationID: m.OrganizationID, ChannelID: m.ChannelID, SummaryMessageID: m.ID, Since: m.Since, Until: m.Until,
		})
		if err != nil {
			return fmt.Errorf("carry the held alerts: %w", err)
		}
		return nil
	})
	if err != nil {
		return Counts{}, nil, err
	}
	q := sqlcgen.New(pool)
	counts, err := count(ctx, q, m.OrganizationID, m.Since, m.Until, &m.ID)
	if err != nil || counts.NotSent == 0 {
		return counts, nil, err
	}
	rows, err := q.ListUnsentEpisodes(ctx, sqlcgen.ListUnsentEpisodesParams{
		OrganizationID: m.OrganizationID, Since: m.Since, Until: m.Until, MaxRows: Listed, SummaryMessageID: m.ID,
	})
	if err != nil {
		return counts, nil, fmt.Errorf("list the episodes without a message: %w", err)
	}
	out := make([]Episode, len(rows))
	for i, r := range rows {
		out[i] = Episode{
			EpisodeID: r.EpisodeID, AlertID: r.AlertID, Reason: r.Reason, Title: r.Title, Severity: r.Severity, SourceName: r.SourceName, StartedAt: r.StartedAt, EndedAt: r.EndedAt,
			Ending: deref(r.Ending),
		}
	}
	return counts, out, nil
}

// LastDue returns the newest moment, at or before now, at which a daily summary is due. at is the
// time of the day in UTC.
func LastDue(now time.Time, at time.Duration) time.Time {
	now = now.UTC()
	due := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Add(at)
	if due.After(now) {
		due = due.Add(-24 * time.Hour)
	}
	return due
}

// Queue queues the daily summary of every channel that has none for the last due moment. The period
// is the 24 hours before it. A server that was down queues it late, once. While sorting is off, only
// a channel with a held alert that no summary listed yet, and that one would list now, gets one.
func Queue(ctx context.Context, pool *pgxpool.Pool, now time.Time, at time.Duration, active []uuid.UUID) error {
	now = now.UTC().Truncate(time.Microsecond)
	end := LastDue(now, at)
	q := sqlcgen.New(pool)
	for {
		channels, err := q.ListChannelsWithoutSummary(ctx, sqlcgen.ListChannelsWithoutSummaryParams{PeriodEnd: end, Active: active, MaxRows: channelBatch})
		if err != nil {
			return fmt.Errorf("find the channels without a summary: %w", err)
		}
		for _, c := range channels {
			err := q.InsertSummaryMessage(ctx, sqlcgen.InsertSummaryMessageParams{
				ID: uuid.Must(uuid.NewV7()), OrganizationID: c.OrganizationID, ChannelID: c.ID,
				PeriodStart: end.Add(-24 * time.Hour), PeriodEnd: end, Now: now,
			})
			if err != nil {
				return fmt.Errorf("queue a summary: %w", err)
			}
		}
		if len(channels) < channelBatch {
			return nil
		}
	}
}
