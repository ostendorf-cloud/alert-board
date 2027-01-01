// SPDX-License-Identifier: Elastic-2.0

package notify

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/summary"
)

// MaxTries is how often a message is tried before it counts as failed.
const MaxTries = 5

// backoff is the pause after the n-th failed try.
var backoff = []time.Duration{time.Minute, 5 * time.Minute, 30 * time.Minute, 2 * time.Hour}

const (
	claimBatch = 20
	// lease hides a claimed message from the other pods. It is longer than a batch can take.
	lease = 5 * time.Minute
)

// The states of a queued message.
const (
	statePending = "pending"
	stateSent    = "sent"
	stateFailed  = "failed"
	// stateSkipped is a summary with nothing to report.
	stateSkipped = "skipped"
)

// errNotDue says that a claimed message is not sent: the claim no longer counts, or the source has
// messages off.
var errNotDue = errors.New("the message is not due")

// Outcome counts what one round did.
type Outcome struct {
	Sent, Retried, Failed int
}

// result is what became of one claimed message.
type result struct {
	state   string
	tries   int32
	next    time.Time
	failure string
}

// attempt counts one try of a message and decides what becomes of it. stop says that the process
// stops: the lease ends and another one sends it.
func (s *Service) attempt(ctx context.Context, logger *slog.Logger, id uuid.UUID, tried int32, err error, out *Outcome) (r result, stop bool) {
	r = result{state: stateSent, tries: tried + 1, next: s.now()}
	var sendErr *SendError
	switch {
	case err == nil:
		out.Sent++
	case ctx.Err() != nil:
		return r, true
	default:
		r.failure = err.Error()
		if r.tries >= MaxTries || (errors.As(err, &sendErr) && sendErr.Permanent) {
			r.state = stateFailed
			out.Failed++
		} else {
			r.state = statePending
			r.next = s.now().Add(backoff[min(int(tried), len(backoff)-1)])
			out.Retried++
		}
		logger.WarnContext(ctx, "a message was not sent", "notification_id", id, "try", r.tries, "state", r.state, "error", err)
	}
	return r, false
}

// SendDue claims the due messages and sends them: those about alerts and the daily summaries.
func (s *Service) SendDue(ctx context.Context, logger *slog.Logger) (Outcome, error) {
	var out Outcome
	q := sqlcgen.New(s.pool)
	now := s.now()
	claimed, err := q.ClaimNotifications(ctx, sqlcgen.ClaimNotificationsParams{Now: now, LeaseUntil: now.Add(lease), MaxRows: claimBatch})
	if err != nil {
		return out, fmt.Errorf("claim the messages: %w", err)
	}
	// UPDATE ... RETURNING gives no order. The oldest change goes first.
	slices.SortFunc(claimed, func(a, b sqlcgen.ClaimNotificationsRow) int {
		return cmp.Compare(a.Sequence, b.Sequence)
	})
	for _, n := range claimed {
		named := false
		delivered := s.deliver(ctx, q, n, &named)
		// The message was held, released or skipped: there is no result to store or count.
		if errors.Is(delivered, errNotDue) {
			continue
		}
		r, stop := s.attempt(ctx, logger, n.ID, n.Tries, delivered, &out)
		if stop {
			return out, nil
		}
		if named && r.state == stateSent {
			if err := q.NamedTask(ctx, sqlcgen.NamedTaskParams{OrganizationID: n.OrganizationID, ChannelID: n.ChannelID, EpisodeID: &n.EpisodeID}); err != nil {
				return out, err
			}
		}
		err := q.MarkNotification(ctx, sqlcgen.MarkNotificationParams{
			OrganizationID: n.OrganizationID, ID: n.ID, State: r.state, Tries: r.tries, NextTryAt: r.next, LastError: r.failure, Claim: n.Claim,
		})
		if err != nil {
			return out, fmt.Errorf("store the result of a message: %w", err)
		}
		if r.state == stateSent && !named {
			if err := q.QueueTaskReferences(ctx, sqlcgen.QueueTaskReferencesParams{OrganizationID: n.OrganizationID, EpisodeID: &n.EpisodeID, Now: s.now()}); err != nil {
				return out, err
			}
		}
	}
	if err := s.sendSummaries(ctx, logger, q, &out); err != nil {
		return out, err
	}
	return out, s.sendNotices(ctx, logger, q, &out)
}

func (s *Service) sendSummaries(ctx context.Context, logger *slog.Logger, q *sqlcgen.Queries, out *Outcome) error {
	now := s.now()
	claimed, err := q.ClaimSummaryMessages(ctx, sqlcgen.ClaimSummaryMessagesParams{Now: now, LeaseUntil: now.Add(lease), MaxRows: claimBatch})
	if err != nil {
		return fmt.Errorf("claim the summaries: %w", err)
	}
	for _, m := range claimed {
		skipped, err := s.deliverSummary(ctx, m)
		r := result{state: stateSkipped, tries: m.Tries, next: s.now()}
		if !skipped {
			var stop bool
			if r, stop = s.attempt(ctx, logger, m.ID, m.Tries, err, out); stop {
				return nil
			}
		}
		err = q.MarkSummaryMessage(ctx, sqlcgen.MarkSummaryMessageParams{
			OrganizationID: m.OrganizationID, ID: m.ID, State: r.state, Tries: r.tries, NextTryAt: r.next, LastError: r.failure,
		})
		if err != nil {
			return fmt.Errorf("store the result of a summary: %w", err)
		}
		if r.state == stateSent {
			if err := q.QueueTaskReferences(ctx, sqlcgen.QueueTaskReferencesParams{OrganizationID: m.OrganizationID, SummaryID: &m.ID, Now: s.now()}); err != nil {
				return err
			}
		}
	}
	return nil
}

// deliverSummary sends one daily summary. It is skipped when it has no alert without a message.
func (s *Service) deliverSummary(ctx context.Context, m sqlcgen.ClaimSummaryMessagesRow) (skipped bool, err error) {
	channel, token, err := s.channel(ctx, m.OrganizationID, m.ChannelID)
	if errors.Is(err, ErrNotFound) {
		return false, &SendError{msg: "the channel is deleted", Permanent: true}
	}
	if err != nil {
		return false, err
	}
	counts, episodes, err := summary.Unsent(ctx, s.pool, summary.Message{
		ID: m.ID, OrganizationID: m.OrganizationID, ChannelID: m.ChannelID, Since: m.PeriodStart, Until: m.PeriodEnd,
	})
	if err != nil {
		return false, err
	}
	if counts.NotSent == 0 {
		return true, nil
	}
	q := sqlcgen.New(s.pool)
	for i, e := range episodes {
		episodes[i].TaskReference, err = taskReference(ctx, q, m.OrganizationID, e.AlertID)
		if err != nil {
			return false, err
		}
	}
	message := summaryText(counts, episodes, channel.Language, s.appURL)
	if err := s.telegram.send(ctx, token, channel.ChatID, message); err != nil {
		return false, err
	}
	for _, e := range episodes {
		if e.TaskReference != "" && strings.Contains(message, e.TaskReference) {
			if err := q.NamedTask(ctx, sqlcgen.NamedTaskParams{OrganizationID: m.OrganizationID, ChannelID: m.ChannelID, EpisodeID: &e.EpisodeID}); err != nil {
				return false, err
			}
		}
	}
	return false, nil
}

func (s *Service) deliver(ctx context.Context, q *sqlcgen.Queries, n sqlcgen.ClaimNotificationsRow, named *bool) error {
	channel, token, err := s.channel(ctx, n.OrganizationID, n.ChannelID)
	if errors.Is(err, ErrNotFound) {
		return &SendError{msg: "the channel is deleted", Permanent: true}
	}
	if err != nil {
		return err
	}
	// Read just before sending: a hold, a release or another claim since this one revokes it.
	m, err := q.GetMessageFacts(ctx, sqlcgen.GetMessageFactsParams{OrganizationID: n.OrganizationID, ID: n.ID, Claim: n.Claim})
	if db.IsNoRows(err) {
		return errNotDue
	}
	if err != nil {
		return fmt.Errorf("read the alert: %w", err)
	}
	if !m.Notify {
		err := q.SkipNotifications(ctx, sqlcgen.SkipNotificationsParams{
			OrganizationID: n.OrganizationID, ChannelID: n.ChannelID, EpisodeID: n.EpisodeID,
		})
		if err != nil {
			return fmt.Errorf("skip the messages of a source with messages off: %w", err)
		}
		return errNotDue
	}
	message := text(facts{
		Kind: n.Kind, AlertID: m.AlertID, Reason: m.Reason, Title: m.Title, Severity: m.Severity, Source: m.SourceName,
		Started: m.StartedAt, Ended: m.EndedAt,
	}, channel.Language, s.appURL)
	ref, err := taskReference(ctx, q, n.OrganizationID, m.AlertID)
	if err == nil && ref != "" {
		message += "\n" + ref
		*named = true
	}
	return s.telegram.send(ctx, token, channel.ChatID, message)
}
