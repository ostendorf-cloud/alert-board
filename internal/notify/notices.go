// SPDX-License-Identifier: Elastic-2.0

package notify

import (
	"context"
	"errors"
	"fmt"
	"html"
	"log/slog"
	"net/url"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

func taskReference(ctx context.Context, q *sqlcgen.Queries, org, alert uuid.UUID) (string, error) {
	ref, err := q.TaskReference(ctx, sqlcgen.TaskReferenceParams{OrganizationID: org, AlertID: alert})
	if db.IsNoRows(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	label := fmt.Sprintf("Windkraft #%d", *ref.Number)
	if ref.Url != nil {
		u, err := url.Parse(*ref.Url)
		if err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" {
			return fmt.Sprintf(`<a href="%s">%s</a>`, html.EscapeString(*ref.Url), label), nil
		}
	}
	return label, nil
}

func (s *Service) sendNotices(ctx context.Context, logger *slog.Logger, q *sqlcgen.Queries, out *Outcome) error {
	now := s.now()
	rows, err := q.ClaimNotices(ctx, sqlcgen.ClaimNoticesParams{Now: now, LeaseUntil: now.Add(lease), MaxRows: claimBatch})
	if err != nil {
		return err
	}
	for _, n := range rows {
		channel, token, err := s.channel(ctx, n.OrganizationID, n.ChannelID)
		message := "Alert Board reached the daily limit for automatic Windkraft tasks."
		if channel.Language == "de-DE" {
			message = "Alert Board hat das Tageslimit für automatische Windkraft-Aufgaben erreicht."
		}
		if err == nil && n.EpisodeID != nil {
			var alert uuid.UUID
			alert, err = q.NoticeAlert(ctx, sqlcgen.NoticeAlertParams{OrganizationID: n.OrganizationID, ID: n.ID, Now: s.now()})
			if err == nil {
				message, err = taskReference(ctx, q, n.OrganizationID, alert)
				message += "\n" + html.EscapeString(s.appURL+"/"+localeOf(channel.Language)+"/alerts/"+alert.String())
			}
		}
		r := result{state: stateFailed, next: now, tries: n.Tries}
		if !db.IsNoRows(err) && !errors.Is(err, ErrNotFound) {
			if err == nil {
				err = s.telegram.send(ctx, token, channel.ChatID, message)
			}
			var stop bool
			r, stop = s.attempt(ctx, logger, n.ID, n.Tries, err, out)
			if stop {
				return nil
			}
		}
		if err := q.FinishNotice(ctx, sqlcgen.FinishNoticeParams{OrganizationID: n.OrganizationID, ID: n.ID, State: r.state, Tries: r.tries, NextTryAt: r.next}); err != nil {
			return err
		}
	}
	return nil
}
