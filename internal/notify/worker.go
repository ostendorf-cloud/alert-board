// SPDX-License-Identifier: Elastic-2.0

package notify

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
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
)

// Outcome counts what one round did.
type Outcome struct {
	Sent, Retried, Failed int
}

// SendDue claims the due messages and sends them.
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
		return cmp.Or(a.CreatedAt.Compare(b.CreatedAt), bytes.Compare(a.EpisodeID[:], b.EpisodeID[:]), cmp.Compare(a.Kind, b.Kind))
	})
	for _, n := range claimed {
		err := s.deliver(ctx, q, n)
		mark := sqlcgen.MarkNotificationParams{
			OrganizationID: n.OrganizationID, ID: n.ID, State: stateSent, Tries: n.Tries + 1, NextTryAt: s.now(),
		}
		var sendErr *SendError
		switch {
		case err == nil:
			out.Sent++
		case ctx.Err() != nil:
			// The process stops: the lease ends and another one sends it.
			return out, nil
		default:
			mark.LastError = err.Error()
			if mark.Tries >= MaxTries || (errors.As(err, &sendErr) && sendErr.Permanent) {
				mark.State = stateFailed
				out.Failed++
			} else {
				mark.State = statePending
				mark.NextTryAt = s.now().Add(backoff[min(int(n.Tries), len(backoff)-1)])
				out.Retried++
			}
			logger.WarnContext(ctx, "a message was not sent", "notification_id", n.ID, "try", mark.Tries, "state", mark.State, "error", err)
		}
		if err := q.MarkNotification(ctx, mark); err != nil {
			return out, fmt.Errorf("store the result of a message: %w", err)
		}
	}
	return out, nil
}

func (s *Service) deliver(ctx context.Context, q *sqlcgen.Queries, n sqlcgen.ClaimNotificationsRow) error {
	channel, token, err := s.channel(ctx, n.OrganizationID, n.ChannelID)
	if errors.Is(err, ErrNotFound) {
		return &SendError{msg: "the channel is deleted", Permanent: true}
	}
	if err != nil {
		return err
	}
	m, err := q.GetMessageFacts(ctx, sqlcgen.GetMessageFactsParams{OrganizationID: n.OrganizationID, EpisodeID: n.EpisodeID})
	if err != nil {
		return fmt.Errorf("read the alert: %w", err)
	}
	message := text(facts{
		Kind: n.Kind, AlertID: m.AlertID, Title: m.Title, Severity: m.Severity, Source: m.SourceName,
		Started: m.StartedAt, Ended: m.EndedAt,
	}, channel.Language, s.appURL)
	return s.telegram.send(ctx, token, channel.ChatID, message)
}
