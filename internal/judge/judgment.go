// SPDX-License-Identifier: Elastic-2.0

// Package judge holds the judgments of alerts: the built-in model writes them for the queued
// alerts, external models write them through the API, and both decide what is sent.
package judge

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/events"
)

// The kinds of judges.
const (
	KindBuiltin  = "builtin"
	KindAPIToken = "api_token"
)

// The limits of a judgment.
const (
	MaxReason  = 500
	MaxRelated = 20
	// perEpisode is how many judgments of one episode are read.
	perEpisode = 10
)

// Verdict is what a judge says about an alert.
type Verdict struct {
	contextIDs     []uuid.UUID
	Fixable        *bool
	FixReason      *string
	Relevant       bool
	NeedsPerson    bool
	AutoResolvable bool
	Flapping       bool
	Reason         string
	Related        []uuid.UUID
}

// Judgment is a stored verdict.
type Judgment struct {
	Verdict
	// Kind is KindBuiltin or KindAPIToken.
	Kind string
	// Name is the model or the name of the token.
	Name     string
	Revision int64
	JudgedAt time.Time
}

// ForEpisodes returns the judgments of each episode, one for each judge, newest first.
func ForEpisodes(ctx context.Context, q *sqlcgen.Queries, organizationID uuid.UUID, episodes []uuid.UUID) (map[uuid.UUID][]Judgment, error) {
	out := map[uuid.UUID][]Judgment{}
	if len(episodes) == 0 {
		return out, nil
	}
	rows, err := q.ListJudgments(ctx, sqlcgen.ListJudgmentsParams{OrganizationID: organizationID, EpisodeIds: episodes, PerEpisode: perEpisode})
	if err != nil {
		return nil, fmt.Errorf("list the judgments: %w", err)
	}
	for _, r := range rows {
		j := Judgment{
			Verdict: Verdict{
				Relevant: r.Relevant, NeedsPerson: r.NeedsPerson, AutoResolvable: r.AutoResolvable, Flapping: r.Flapping,
				Fixable: r.Fixable, FixReason: r.FixReason, Reason: r.Reason, Related: r.RelatedAlertIds,
			},
			Kind: KindBuiltin, Name: r.Model, Revision: r.Revision, JudgedAt: r.JudgedAt,
		}
		if r.ApiTokenID != nil {
			j.Kind, j.Name = KindAPIToken, r.TokenName
		}
		out[r.EpisodeID] = append(out[r.EpisodeID], j)
	}
	return out, nil
}

// store writes the judgment of one judge about an episode, in place of its earlier one.
func store(ctx context.Context, q *sqlcgen.Queries, p sqlcgen.UpsertJudgmentParams, related []uuid.UUID) error {
	p.ID = uuid.Must(uuid.NewV7())
	id, err := q.UpsertJudgment(ctx, p)
	if err != nil {
		return fmt.Errorf("store the judgment: %w", err)
	}
	err = q.DeleteRelatedAlerts(ctx, sqlcgen.DeleteRelatedAlertsParams{OrganizationID: p.OrganizationID, JudgmentID: id})
	if err != nil {
		return fmt.Errorf("replace the related alerts: %w", err)
	}
	if len(related) == 0 {
		return nil
	}
	err = q.InsertRelatedAlerts(ctx, sqlcgen.InsertRelatedAlertsParams{OrganizationID: p.OrganizationID, JudgmentID: id, AlertIds: related})
	if err != nil {
		return fmt.Errorf("store the related alerts: %w", err)
	}
	return nil
}

// release makes the held and the waiting messages of an episode due.
func release(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Alert, episodeID uuid.UUID, now time.Time) error {
	on, err := alert.Notifies(ctx, q, row)
	if err != nil || !on {
		return err
	}
	err = q.ReleaseMessages(ctx, sqlcgen.ReleaseMessagesParams{
		OrganizationID: row.OrganizationID, EpisodeID: episodeID, Now: now, WaitingUntil: now.Add(alert.JudgmentWait),
	})
	if err != nil {
		return fmt.Errorf("release the messages: %w", err)
	}
	return alert.HoldIfSilenced(ctx, q, row)
}

// heldBatch is how many alerts one transaction releases.
const heldBatch = 200

// ReleaseHeld makes the messages due that only a judgment holds back. It runs while sorting is off,
// when nothing judges these alerts anymore. A silence still holds its messages.
func ReleaseHeld(ctx context.Context, pool *pgxpool.Pool, now time.Time, active []uuid.UUID) error {
	now = now.UTC().Truncate(time.Microsecond)
	for {
		var count int
		err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
			rows, err := q.LockHeldAlerts(ctx, sqlcgen.LockHeldAlertsParams{MaxRows: heldBatch, Active: active})
			if err != nil {
				return fmt.Errorf("find the held alerts: %w", err)
			}
			for _, row := range rows {
				if err := release(ctx, q, row.Alert, row.EpisodeID, now); err != nil {
					return err
				}
			}
			count = len(rows)
			return nil
		})
		if err != nil || count < heldBatch {
			return err
		}
	}
}

var (
	// ErrRevision says that the judged revision is not the current one.
	ErrRevision = errors.New("the alert has another revision")
	// ErrVerdict says that a judgment breaks a rule.
	ErrVerdict = errors.New("the judgment is not valid")
)

// Token is the API token that writes a judgment.
type Token struct {
	ID   uuid.UUID
	Name string
}

// ValidReason reports whether a reason has 1 to MaxReason characters.
func ValidReason(reason string) bool {
	n := utf8.RuneCountInString(reason)
	return n >= 1 && n <= MaxReason && utf8.ValidString(reason) && !strings.ContainsRune(reason, 0)
}

// Write stores the judgment of an external model about the given revision of an alert. It can
// release a message that waits or is held, and never holds one back. It returns alert.ErrNotFound,
// ErrRevision or an error that wraps ErrVerdict.
func Write(ctx context.Context, pool *pgxpool.Pool, organizationID, alertID uuid.UUID, token Token, revision int64, v Verdict, now time.Time) (Judgment, error) {
	now = now.UTC().Truncate(time.Microsecond)
	v.Reason = strings.TrimSpace(v.Reason)
	if !ValidReason(v.Reason) {
		return Judgment{}, fmt.Errorf("%w: reason needs 1 to %d characters", ErrVerdict, MaxReason)
	}
	if len(v.Related) > MaxRelated {
		return Judgment{}, fmt.Errorf("%w: at most %d related alerts", ErrVerdict, MaxRelated)
	}
	// An alert is not related to itself, and each other one counts once.
	related := slices.DeleteFunc(slices.Clone(v.Related), func(id uuid.UUID) bool { return id == alertID })
	slices.SortFunc(related, func(a, b uuid.UUID) int { return slices.Compare(a[:], b[:]) })
	v.Related = slices.Compact(related)
	err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		row, err := q.LockAlert(ctx, sqlcgen.LockAlertParams{OrganizationID: organizationID, ID: alertID})
		if db.IsNoRows(err) {
			return alert.ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find the alert: %w", err)
		}
		if row.Revision != revision {
			return ErrRevision
		}
		if len(v.Related) > 0 {
			n, err := q.CountAlerts(ctx, sqlcgen.CountAlertsParams{OrganizationID: organizationID, AlertIds: v.Related})
			if err != nil {
				return fmt.Errorf("find the related alerts: %w", err)
			}
			if n != int64(len(v.Related)) {
				return fmt.Errorf("%w: a related alert is not one of the organization", ErrVerdict)
			}
		}
		episode, err := q.LatestEpisode(ctx, sqlcgen.LatestEpisodeParams{OrganizationID: organizationID, AlertID: alertID})
		if err != nil {
			return fmt.Errorf("find the last episode: %w", err)
		}
		err = store(ctx, q, sqlcgen.UpsertJudgmentParams{
			OrganizationID: organizationID, AlertID: alertID, EpisodeID: episode.ID, ApiTokenID: &token.ID, Revision: revision,
			Relevant: v.Relevant, NeedsPerson: v.NeedsPerson, AutoResolvable: v.AutoResolvable, Flapping: v.Flapping,
			Reason: v.Reason, JudgedAt: now,
		}, v.Related)
		if err != nil {
			return err
		}
		if v.NeedsPerson && row.State == alert.StateOpen {
			if err := release(ctx, q, row, episode.ID, now); err != nil {
				return err
			}
		}
		return events.Publish(ctx, q, organizationID, events.Alerts)
	})
	if err != nil {
		return Judgment{}, err
	}
	return Judgment{Verdict: v, Kind: KindAPIToken, Name: token.Name, Revision: revision, JudgedAt: now}, nil
}
