// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/ostendorf-cloud/alert-board/internal/secret"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/ticket"
)

const (
	maxTitle = 256
	maxText  = 60000

	badRepository       = "repository needs to be owner/name."
	badTicket           = "title needs 1 to 256 characters, body at most 60000."
	badTicketState      = "For Windkraft choose new or backlog and use at most 200 title characters. Omit state for GitHub."
	badWindkraftProject = "Choose a Windkraft project and send its project_id."
)

func caller(ctx context.Context) ticket.Caller {
	u := userFrom(ctx)
	return ticket.Caller{User: u.ID, Session: u.SessionID}
}

func rateLimited() gen.Problem {
	return problem(http.StatusTooManyRequests, gen.RateLimited, "Too many requests", "")
}

func ticketOfAlert(t ticket.Ticket) gen.Ticket {
	return gen.Ticket{
		Automatic: &t.Automatic, Shared: &t.Shared, Refused: &t.Refused, Uncertain: new(t.Number == nil && !t.Refused),
		Id: t.ID, EpisodeId: t.EpisodeID, TargetId: t.TargetID, Kind: gen.TargetKind(t.Kind), Repository: t.Repository, ProjectName: t.ProjectName,
		Number: t.Number, Url: t.URL, CreatedAt: t.RequestedAt.UTC(),
	}
}

// ListTargets implements gen.StrictServerInterface.
func (a *api) ListTargets(ctx context.Context, req gen.ListTargetsRequestObject) (gen.ListTargetsResponseObject, error) {
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return gen.ListTargets400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badPage)}, nil
	}
	rows, next, err := a.Tickets.Targets(ctx, req.OrganizationId, p)
	if err != nil {
		return nil, err
	}
	out := gen.ListTargets200JSONResponse{Items: make([]gen.Target, len(rows)), NextCursor: optional(next), GithubInstallUrl: optional(a.Tickets.InstallURL())}
	for i, r := range rows {
		out.Items[i] = targetOf(r)
	}
	return out, nil
}

// AddGitHubTarget implements gen.StrictServerInterface.
func (a *api) AddGitHubTarget(ctx context.Context, req gen.AddGitHubTargetRequestObject) (gen.AddGitHubTargetResponseObject, error) {
	if !a.Tickets.Configured() {
		return gen.AddGitHubTarget404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if ok, _ := a.limits.addTarget.Allow(req.OrganizationId.String()); !ok {
		return gen.AddGitHubTarget429ApplicationProblemPlusJSONResponse(rateLimited()), nil
	}
	language := ""
	if req.Body.Locale != nil {
		language = string(*req.Body.Locale)
	}
	address, err := a.Tickets.Start(ctx, req.OrganizationId, caller(ctx), strings.TrimSpace(req.Body.Repository), locale(language))
	if errors.Is(err, ticket.ErrRepository) {
		return gen.AddGitHubTarget400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badRepository)}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.AddGitHubTarget200JSONResponse{AuthorizeUrl: address}, nil
}

// DeleteTarget implements gen.StrictServerInterface.
func (a *api) DeleteTarget(ctx context.Context, req gen.DeleteTargetRequestObject) (gen.DeleteTargetResponseObject, error) {
	err := a.Tickets.DeleteTarget(ctx, req.OrganizationId, req.TargetId)
	if errors.Is(err, ticket.ErrNotFound) {
		return gen.DeleteTarget404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.DeleteTarget204Response{}, nil
}

// CreateTicket implements gen.StrictServerInterface.
func (a *api) CreateTicket(ctx context.Context, req gen.CreateTicketRequestObject) (gen.CreateTicketResponseObject, error) {
	title, text := strings.TrimSpace(req.Body.Title), req.Body.Body
	if n := utf8.RuneCountInString(title); n < 1 || n > maxTitle || utf8.RuneCountInString(text) > maxText || strings.ContainsRune(title+text, 0) {
		return gen.CreateTicket400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badTicket)}, nil
	}
	if ok, _ := a.limits.createTicket.Allow(req.OrganizationId.String()); !ok {
		return gen.CreateTicket429ApplicationProblemPlusJSONResponse(rateLimited()), nil
	}
	t, err := a.Tickets.Create(ctx, req.OrganizationId, req.AlertId, ticket.Draft{TargetID: req.Body.TargetId, Title: title, Body: text, State: (*string)(req.Body.State)})
	var failed *ticket.FailedError
	switch {
	case errors.Is(err, ticket.ErrInvalid):
		return gen.CreateTicket400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badTicketState)}, nil
	case errors.Is(err, ticket.ErrNotFound):
		return gen.CreateTicket404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	case errors.Is(err, ticket.ErrExists):
		return gen.CreateTicket409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, gen.Conflict, "The ticket exists or is being created", "")), nil
	case errors.As(err, &failed):
		// The code and the text are fixed.
		p := problem(http.StatusBadGateway, gen.TargetFailed, "The ticket was not confirmed", failed.Reason)
		p.Reason = new(gen.ProblemReason(failed.Code))
		return gen.CreateTicket502ApplicationProblemPlusJSONResponse(p), nil
	case err != nil:
		return nil, err
	}
	return gen.CreateTicket201JSONResponse(ticketOfAlert(t)), nil
}

// finishGitHubTarget is where GitHub sends the browser back. The guard has checked the session.
func (s *server) finishGitHubTarget(w http.ResponseWriter, r *http.Request) {
	if !s.Tickets.Configured() {
		writeNotFound(w)
		return
	}
	query := r.URL.Query()
	done, err := s.Tickets.Finish(r.Context(), caller(r.Context()),
		ticket.Return{State: query.Get("state"), Code: query.Get("code"), Refused: query.Get("error") != ""},
		func(organizationID uuid.UUID) bool {
			ok, _ := s.limits.finishTarget.Allow(organizationID.String())
			return ok
		})
	if err != nil {
		loggerFrom(r.Context()).WarnContext(r.Context(), "adding a repository failed", "error", err)
	}
	result := url.Values{"error": {done.Result}}
	if done.Result == ticket.Added {
		result = url.Values{"added": {"1"}}
	}
	http.Redirect(w, r, s.AppURL+"/"+locale(done.Locale)+"/integrations?"+result.Encode(), http.StatusFound) //nolint:gosec // The configured web app; locale is one of two.
}

func targetOf(r ticket.Target) gen.Target {
	return gen.Target{Id: r.ID, Kind: gen.TargetKind(r.Kind), Repository: r.Repository, ProjectId: r.ProjectID, ProjectName: r.ProjectName, ServerUrl: r.ServerURL, CreatedAt: r.CreatedAt.UTC()}
}

const badWindkraftInput = "Use an HTTPS API address and a personal Windkraft token."

func targetProblem(f *ticket.FailedError) gen.Problem {
	p := problem(http.StatusBadGateway, gen.TargetFailed, "Cannot connect the project", f.Reason)
	p.Reason = new(gen.ProblemReason(f.Code))
	return p
}

// ListWindkraftProjects implements gen.StrictServerInterface.
func (a *api) ListWindkraftProjects(ctx context.Context, req gen.ListWindkraftProjectsRequestObject) (gen.ListWindkraftProjectsResponseObject, error) {
	if ok, _ := a.limits.createTicket.Allow(req.OrganizationId.String()); !ok {
		return gen.ListWindkraftProjects429ApplicationProblemPlusJSONResponse(rateLimited()), nil
	}
	_, projects, err := a.Tickets.Projects(ctx, req.Body.ServerUrl, windkraftToken(req.Body.Token))
	if errors.Is(err, ticket.ErrInvalid) {
		return gen.ListWindkraftProjects400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badWindkraftInput)}, nil
	}
	if f, ok := errors.AsType[*ticket.FailedError](err); ok {
		return gen.ListWindkraftProjects502ApplicationProblemPlusJSONResponse(targetProblem(f)), nil
	}
	if err != nil {
		return nil, err
	}
	items := make([]gen.WindkraftProject, len(projects))
	for i, p := range projects {
		items[i] = gen.WindkraftProject{Id: p.ID, Name: p.Name}
	}
	return gen.ListWindkraftProjects200JSONResponse{Items: items}, nil
}

// AddWindkraftTarget implements gen.StrictServerInterface.
func (a *api) AddWindkraftTarget(ctx context.Context, req gen.AddWindkraftTargetRequestObject) (gen.AddWindkraftTargetResponseObject, error) {
	if req.Body.ProjectId == uuid.Nil {
		return gen.AddWindkraftTarget400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badWindkraftProject)}, nil
	}
	if ok, _ := a.limits.createTicket.Allow(req.OrganizationId.String()); !ok {
		return gen.AddWindkraftTarget429ApplicationProblemPlusJSONResponse(rateLimited()), nil
	}
	target, err := a.Tickets.AddProject(ctx, req.OrganizationId, req.Body.ServerUrl, windkraftToken(req.Body.Token), req.Body.ProjectId)
	if errors.Is(err, ticket.ErrInvalid) {
		return gen.AddWindkraftTarget400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badWindkraftInput)}, nil
	}
	if f, ok := errors.AsType[*ticket.FailedError](err); ok {
		return gen.AddWindkraftTarget502ApplicationProblemPlusJSONResponse(targetProblem(f)), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.AddWindkraftTarget201JSONResponse(targetOf(target)), nil
}

func windkraftToken(token *string) secret.String {
	if token == nil {
		return ""
	}
	return secret.String(*token)
}
