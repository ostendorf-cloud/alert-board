// SPDX-License-Identifier: Elastic-2.0

package judge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/events"
)

// The results of a judgment of the built-in model, as the metrics name them.
const (
	ResultOK             = "ok"
	ResultFailed         = "failed"
	ResultInvalid        = "invalid"
	ResultBudgetExceeded = "budget_exceeded"
)

const (
	claimBatch = 8
	// lease hides a claimed request from the other pods. It is longer than a call can take.
	lease = 2 * time.Minute
	// maxTokens is the most output of one call, including thinking.
	maxTokens = 4096
	// historyLength and maxOthers bound what the model gets beside the alert.
	historyLength = 10
	maxOthers     = 50
)

// Counter counts what the judging does.
type Counter interface {
	Judgment(ctx context.Context, result string)
	Tokens(ctx context.Context, input, output int64)
}

// Options are the inputs of a Service.
type Options struct {
	Pool        *pgxpool.Pool
	Models      *Models
	CallTimeout time.Duration
	Counter     Counter
	Logger      *slog.Logger
	Now         func() time.Time
}

// Service judges the queued alerts with the built-in model.
type Service struct{ o Options }

// New builds a Service.
func New(o Options) *Service {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.CallTimeout <= 0 {
		o.CallTimeout = 50 * time.Second
	}
	return &Service{o: o}
}

func (s *Service) now() time.Time { return s.o.Now().UTC().Truncate(time.Microsecond) }

// JudgeDue claims the due requests and judges them at the same time. It returns when all are done.
func (s *Service) JudgeDue(ctx context.Context) error {
	now := s.now()
	claimed, err := sqlcgen.New(s.o.Pool).ClaimJudgmentRequests(ctx, sqlcgen.ClaimJudgmentRequestsParams{
		Now: now, LeaseUntil: now.Add(lease), MaxRows: claimBatch,
	})
	if err != nil {
		return fmt.Errorf("claim the judgment requests: %w", err)
	}
	errs := make([]error, len(claimed))
	var wg sync.WaitGroup
	for i, c := range claimed {
		wg.Go(func() { errs[i] = s.judge(ctx, c) })
	}
	wg.Wait()
	return errors.Join(errs...)
}

// read collects what the model gets about an alert, and the alerts behind the numbers of the others.
func (s *Service) read(ctx context.Context, c sqlcgen.ClaimJudgmentRequestsRow) (string, []uuid.UUID, []uuid.UUID, error) {
	q := sqlcgen.New(s.o.Pool)
	a, err := q.GetAlertToJudge(ctx, sqlcgen.GetAlertToJudgeParams{OrganizationID: c.OrganizationID, AlertID: c.AlertID, EpisodeID: c.EpisodeID})
	if err != nil {
		return "", nil, nil, fmt.Errorf("read the alert: %w", err)
	}
	in := input{
		Alert: inputAlert{
			Title: a.Title, Description: a.Description, Severity: a.Severity, Labels: map[string]string{},
			Source: inputSource{Kind: a.SourceKind, Name: a.SourceName}, StartedAt: a.StartedAt.UTC(),
		},
		History: []inputEpisode{}, Others: []inputOther{},
	}
	if err := json.Unmarshal(a.Labels, &in.Alert.Labels); err != nil {
		return "", nil, nil, fmt.Errorf("read the labels: %w", err)
	}
	episodes, err := q.ListEpisodes(ctx, sqlcgen.ListEpisodesParams{OrganizationID: c.OrganizationID, AlertID: c.AlertID, MaxRows: historyLength + 1})
	if err != nil {
		return "", nil, nil, fmt.Errorf("read the history: %w", err)
	}
	for _, e := range episodes {
		if e.ID != c.EpisodeID && len(in.History) < historyLength {
			in.History = append(in.History, inputEpisode{StartedAt: e.StartedAt.UTC(), EndedAt: e.EndedAt, Ending: e.Ending})
		}
	}
	others, err := q.ListOtherOpenAlerts(ctx, sqlcgen.ListOtherOpenAlertsParams{OrganizationID: c.OrganizationID, AlertID: c.AlertID, MaxRows: maxOthers})
	if err != nil {
		return "", nil, nil, fmt.Errorf("read the other alerts: %w", err)
	}
	ids := make([]uuid.UUID, len(others))
	seenEpisodes := make([]uuid.UUID, len(others))
	for i, o := range others {
		ids[i] = o.ID
		seenEpisodes[i] = o.EpisodeID
		in.Others = append(in.Others, inputOther{Number: i + 1, Title: o.Title, Severity: o.Severity, Source: o.SourceName, StartedAt: o.StartedAt.UTC()})
	}
	raw, err := json.Marshal(in)
	if err != nil {
		return "", nil, nil, fmt.Errorf("encode the alert: %w", err)
	}
	return string(raw), ids, seenEpisodes, nil
}

// judge calls the model for one request, outside of a transaction, and applies the result.
func (s *Service) judge(ctx context.Context, c sqlcgen.ClaimJudgmentRequestsRow) error {
	if c.ActivationID == nil || !s.now().Before(c.HoldUntil) {
		return s.apply(ctx, c, "", nil)
	}
	call, cancel := context.WithTimeout(ctx, min(s.o.CallTimeout, c.HoldUntil.Sub(s.now())-time.Second))
	defer cancel()
	selected, err := s.o.Models.SortingSelection(call, c.OrganizationID)
	if err != nil {
		Warn(ctx, s.o.Logger, c.OrganizationID, "select model for judgment", err)
		return s.apply(ctx, c, "", nil)
	}
	if selected.Activation != *c.ActivationID {
		return s.apply(ctx, c, "", nil)
	}
	user, ids, seenEpisodes, err := s.read(call, c)
	if err != nil {
		Warn(ctx, s.o.Logger, c.OrganizationID, "read alert for judgment", err)
		return s.apply(ctx, c, "", nil)
	}
	// One paid attempt. Unknown usage stays reserved, even after a timeout.
	resp, callErr := selected.Service.Complete(call, c.OrganizationID.String(), ai.Request{
		Messages:  []ai.Message{{Role: "system", Content: promptFor(selected.Language)}, {Role: "user", Content: user}},
		MaxTokens: maxTokens, Schema: &ai.Schema{Name: "judgment", Fields: map[string]string{"relevant": "boolean", "needs_person": "boolean", "auto_resolvable": "boolean", "fixable": "boolean", "fix_reason": "string", "flapping": "boolean", "reason": "string", "related": "string"}},
	})
	var verdict *Verdict
	result := ResultOK
	switch {
	case errors.Is(callErr, ai.ErrOperatorLimit), errors.Is(callErr, ai.ErrInstallationLimit), errors.Is(callErr, ai.ErrOwnLimit):
		result = ResultBudgetExceeded
	case errors.Is(callErr, ai.ErrAnswer):
		result = ResultInvalid
	case callErr != nil:
		result = ResultFailed
	default:
		if v, err := parse(resp.Answer, ids); err != nil {
			result = ResultInvalid
		} else {
			v.contextIDs = seenEpisodes
			verdict = &v
		}
	}
	if callErr != nil && result != ResultBudgetExceeded {
		Warn(ctx, s.o.Logger, c.OrganizationID, "request judgment", callErr)
	}
	s.o.Counter.Judgment(ctx, result)
	input, output := tokens(resp.Usage.Input), tokens(resp.Usage.Output)
	s.o.Counter.Tokens(ctx, input, output)
	s.o.Logger.InfoContext(ctx, "judgment completed", "organization_id", c.OrganizationID, "alert_id", c.AlertID, "input_tokens", input, "output_tokens", output, "result", result)
	if verdict == nil {
		return s.apply(ctx, c, "", nil)
	}
	return s.o.Models.WithLock(ctx, c.OrganizationID, func(l LockedModel) error {
		current, err := forSorting(l.selection(ctx, c.OrganizationID))
		if err != nil {
			Warn(ctx, s.o.Logger, c.OrganizationID, "recheck judgment activation", err)
		}
		if err != nil || current.Activation != *c.ActivationID || !s.now().Before(c.HoldUntil) {
			verdict = nil
		}
		return s.apply(ctx, c, selected.Choice.Model.Name, verdict)
	})
}

func tokens(n *int) int64 {
	if n == nil {
		return 0
	}
	return int64(*n)
}

// apply stores the result under the lock of the alert. It counts only while the request still has
// the judged revision. Without a verdict the message is sent.
func (s *Service) apply(ctx context.Context, c sqlcgen.ClaimJudgmentRequestsRow, model string, v *Verdict) error {
	return db.InTx(ctx, s.o.Pool, func(q *sqlcgen.Queries) error {
		row, err := q.LockAlert(ctx, sqlcgen.LockAlertParams{OrganizationID: c.OrganizationID, ID: c.AlertID})
		if err != nil {
			return fmt.Errorf("lock the alert: %w", err)
		}
		request, err := q.LockJudgmentRequest(ctx, sqlcgen.LockJudgmentRequestParams{OrganizationID: c.OrganizationID, AlertID: c.AlertID})
		if db.IsNoRows(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find the request: %w", err)
		}
		if !sameActivation(request.ActivationID, c.ActivationID) || request.Revision != c.Revision || request.EpisodeID != c.EpisodeID {
			return nil
		}
		now := s.now()
		if v != nil {
			err := store(ctx, q, sqlcgen.UpsertJudgmentParams{
				OrganizationID: c.OrganizationID, AlertID: c.AlertID, EpisodeID: c.EpisodeID, Model: model, Revision: c.Revision,
				Relevant: v.Relevant, NeedsPerson: v.NeedsPerson, AutoResolvable: v.AutoResolvable, Flapping: v.Flapping,
				TaskContext: v.contextIDs, TaskActivation: c.ActivationID, Fixable: v.Fixable, FixReason: v.FixReason, Reason: v.Reason, JudgedAt: now,
			}, v.Related)
			if err != nil {
				return err
			}
		}
		switch {
		case v == nil || v.NeedsPerson:
			err = release(ctx, q, row, c.EpisodeID, now)
		case now.Before(request.HoldUntil):
			err = hold(ctx, q, c, now, request.HoldUntil)
		}
		if err != nil {
			return err
		}
		if err := q.DeleteJudgmentRequest(ctx, sqlcgen.DeleteJudgmentRequestParams{OrganizationID: c.OrganizationID, ID: request.ID}); err != nil {
			return fmt.Errorf("delete the request: %w", err)
		}
		return events.Publish(ctx, q, c.OrganizationID, events.Alerts)
	})
}

// hold keeps back the messages of an episode that still wait, unless an external model said that
// it needs a person.
func hold(ctx context.Context, q *sqlcgen.Queries, c sqlcgen.ClaimJudgmentRequestsRow, now, until time.Time) error {
	raised, err := q.ExternalNeedsPerson(ctx, sqlcgen.ExternalNeedsPersonParams{OrganizationID: c.OrganizationID, EpisodeID: c.EpisodeID})
	if err != nil {
		return fmt.Errorf("read the external judgments: %w", err)
	}
	if raised {
		return nil
	}
	channels, err := q.HoldOpenedMessages(ctx, sqlcgen.HoldOpenedMessagesParams{
		OrganizationID: c.OrganizationID, EpisodeID: c.EpisodeID, Now: now, WaitingUntil: until,
	})
	if err != nil {
		return fmt.Errorf("hold the messages: %w", err)
	}
	// A "resolved" message that already waits behind a held one is held with it.
	err = q.HoldResolvedMessages(ctx, sqlcgen.HoldResolvedMessagesParams{OrganizationID: c.OrganizationID, EpisodeID: c.EpisodeID, ChannelIds: channels})
	if err != nil {
		return fmt.Errorf("hold the messages of the end: %w", err)
	}
	return nil
}
