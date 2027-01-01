// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/summary"
)

// The period of a summary when none is asked for, and the longest one.
const (
	defaultPeriod = 24 * time.Hour
	maxPeriod     = 31 * 24 * time.Hour
)

func judgmentOf(j judge.Judgment) gen.Judgment {
	related := j.Related
	if related == nil {
		related = []uuid.UUID{}
	}
	return gen.Judgment{
		Judge: gen.Judge{Kind: gen.JudgeKind(j.Kind), Name: j.Name}, Revision: j.Revision, Relevant: j.Relevant,
		NeedsPerson: j.NeedsPerson, AutoResolvable: j.AutoResolvable, Flapping: j.Flapping, Fixable: j.Fixable, FixReason: j.FixReason, Reason: j.Reason,
		RelatedAlertIds: related, JudgedAt: j.JudgedAt.UTC(),
	}
}

func judgmentsOf(in []judge.Judgment) []gen.Judgment {
	out := make([]gen.Judgment, len(in))
	for i, j := range in {
		out[i] = judgmentOf(j)
	}
	return out
}

// CreateJudgment implements gen.StrictServerInterface. Only a token of the scope judge reaches it.
func (a *api) CreateJudgment(ctx context.Context, req gen.CreateJudgmentRequestObject) (gen.CreateJudgmentResponseObject, error) {
	bad := func(detail string) (gen.CreateJudgmentResponseObject, error) {
		return gen.CreateJudgment400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	b := req.Body
	if b.Revision == nil || b.Relevant == nil || b.NeedsPerson == nil || b.AutoResolvable == nil || b.Flapping == nil {
		return bad("revision, relevant, needs_person, auto_resolvable, flapping and reason are required.")
	}
	v := judge.Verdict{
		Relevant: *b.Relevant, NeedsPerson: *b.NeedsPerson, AutoResolvable: *b.AutoResolvable, Flapping: *b.Flapping,
		Reason: b.Reason,
	}
	if b.RelatedAlertIds != nil {
		v.Related = *b.RelatedAlertIds
	}
	token := tokenFrom(ctx)
	j, err := judge.Write(ctx, a.Pool, req.OrganizationId, req.AlertId, judge.Token{ID: token.ID, Name: token.Name}, *b.Revision, v, a.Now())
	switch {
	case errors.Is(err, alert.ErrNotFound):
		return gen.CreateJudgment404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	case errors.Is(err, judge.ErrRevision):
		return gen.CreateJudgment409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, gen.Conflict, "The alert has another revision", "Read the alert again.")), nil
	case errors.Is(err, judge.ErrVerdict):
		return bad(err.Error())
	case err != nil:
		return nil, err
	}
	return gen.CreateJudgment200JSONResponse(judgmentOf(j)), nil
}

// GetSummary implements gen.StrictServerInterface.
func (a *api) GetSummary(ctx context.Context, req gen.GetSummaryRequestObject) (gen.GetSummaryResponseObject, error) {
	bad := func(detail string) (gen.GetSummaryResponseObject, error) {
		return gen.GetSummary400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return bad(badPage)
	}
	until := a.Now().UTC()
	if req.Params.Until != nil {
		until = req.Params.Until.UTC()
	}
	since := until.Add(-defaultPeriod)
	if req.Params.Since != nil {
		since = req.Params.Since.UTC()
	}
	if !since.Before(until) || until.Sub(since) > maxPeriod {
		return bad("since needs to be before until, and the period at most 31 days.")
	}
	s, err := summary.Read(ctx, a.Pool, req.OrganizationId, since, until, p)
	if err != nil {
		return nil, err
	}
	out := gen.GetSummary200JSONResponse{
		Since: since, Until: until, NextCursor: optional(s.NextCursor), Items: make([]gen.SummaryItem, len(s.Episodes)),
		Counts: gen.SummaryCounts{
			Opened: s.Counts.Opened, Resolved: s.Counts.Resolved, Manual: s.Counts.Manual, Stale: s.Counts.Stale,
			Removed: s.Counts.Removed, NotSent: s.Counts.NotSent, OpenNow: s.Counts.OpenNow,
		},
	}
	for i, e := range s.Episodes {
		item := gen.SummaryItem{
			AlertId: e.AlertID, Title: e.Title, Severity: gen.Severity(e.Severity),
			Source:    gen.AlertSource{Id: e.SourceID, Kind: gen.AlertSourceKind(e.SourceKind), Name: e.SourceName},
			StartedAt: e.StartedAt.UTC(), EndedAt: e.EndedAt, Sent: e.Sent, Judgments: judgmentsOf(e.Judgments),
		}
		if e.Ending != "" {
			item.Ending = ptr(gen.Ending(e.Ending))
		}
		out.Items[i] = item
	}
	return out, nil
}
