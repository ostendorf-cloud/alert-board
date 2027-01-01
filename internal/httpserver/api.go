// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/heartbeat"
	"github.com/ostendorf-cloud/alert-board/internal/intake"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
	"github.com/ostendorf-cloud/alert-board/internal/notify"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
	"github.com/ostendorf-cloud/alert-board/internal/source"
	"github.com/ostendorf-cloud/alert-board/internal/token"
)

// maxEpisodes is how much of the history one alert returns.
const maxEpisodes = 100

// api answers the operations of the contract. Who may call them is checked in access.go.
type api struct{ *server }

var _ gen.StrictServerInterface = (*api)(nil)

func pathUUID(r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	return id, err == nil
}

// invalid is the answer to a request that breaks a rule of the contract.
func invalid(detail string) gen.ProblemApplicationProblemPlusJSONResponse {
	return gen.ProblemApplicationProblemPlusJSONResponse(problem(http.StatusBadRequest, gen.InvalidRequest, "The request is not valid", detail))
}

func notFoundProblem() gen.Problem {
	return problem(http.StatusNotFound, gen.NotFound, "Not found", "")
}

func ptr[T any](v T) *T { return &v }

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// name checks a name that a person types.
func name(value string) (string, bool) {
	value = strings.TrimSpace(value)
	n := utf8.RuneCountInString(value)
	return value, n >= 1 && n <= 80 && !strings.ContainsRune(value, 0) && utf8.ValidString(value)
}

const (
	badName            = "The name needs 1 to 80 characters."
	badPage            = "The limit needs to be 1 to 200, and the cursor the one of the page before."
	badStale           = "stale_after_hours needs to be 1 to 720."
	badDefaultSeverity = "default_severity must be critical, warning or info and applies only to Opsgenie sources."
)

func within(v, lo, hi int) bool { return v >= lo && v <= hi }

// GetMe implements gen.StrictServerInterface.
func (a *api) GetMe(ctx context.Context, _ gen.GetMeRequestObject) (gen.GetMeResponseObject, error) {
	user := userFrom(ctx)
	orgs, _, err := a.organizations(ctx, user.ID, page.Request{Limit: page.MaxLimit})
	if err != nil {
		return nil, err
	}
	return gen.GetMe200JSONResponse{Id: user.ID, Email: optional(user.Email), Name: optional(user.Name), Organizations: orgs}, nil
}

func (a *api) organizations(ctx context.Context, userID uuid.UUID, p page.Request) ([]gen.Organization, string, error) {
	rows, err := sqlcgen.New(a.Pool).ListOrganizationsOfUser(ctx, sqlcgen.ListOrganizationsOfUserParams{UserID: userID, After: p.Cursor, MaxRows: p.Rows()})
	if err != nil {
		return nil, "", fmt.Errorf("list the organizations: %w", err)
	}
	rows, next := page.Cut(p, rows, func(r sqlcgen.ListOrganizationsOfUserRow) uuid.UUID { return r.ID })
	out := make([]gen.Organization, len(rows))
	for i, r := range rows {
		out[i] = gen.Organization{Id: r.ID, Name: r.Name, Role: gen.OrganizationRole(r.Role)}
	}
	return out, next, nil
}

// ListOrganizations implements gen.StrictServerInterface.
func (a *api) ListOrganizations(ctx context.Context, req gen.ListOrganizationsRequestObject) (gen.ListOrganizationsResponseObject, error) {
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return gen.ListOrganizations400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badPage)}, nil
	}
	orgs, next, err := a.organizations(ctx, userFrom(ctx).ID, p)
	if err != nil {
		return nil, err
	}
	return gen.ListOrganizations200JSONResponse{Items: orgs, NextCursor: optional(next)}, nil
}

// utc returns a stored time in UTC, or nil.
func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	return ptr(t.UTC())
}

func alertOf(r sqlcgen.ListAlertsRow) (gen.Alert, error) {
	labels := map[string]string{}
	if err := json.Unmarshal(r.Alert.Labels, &labels); err != nil {
		return gen.Alert{}, fmt.Errorf("read the labels: %w", err)
	}
	sourceID := r.Alert.SourceID
	if sourceID == nil {
		sourceID = r.Alert.HeartbeatID
	}
	return gen.Alert{
		Id:     r.Alert.ID,
		Source: gen.AlertSource{Id: *sourceID, Kind: gen.AlertSourceKind(r.SourceKind), Name: r.SourceName},
		Title:  r.Alert.Title, Description: r.Alert.Description,
		Severity: gen.Severity(r.Alert.Severity), State: gen.AlertState(r.Alert.State),
		Labels: labels, Link: optional(r.Alert.Link), StartedAt: r.StartedAt.UTC(), EndedAt: r.EndedAt,
		LastSeenAt: r.Alert.LastSeenAt.UTC(), Revision: r.Alert.Revision, Judgments: []gen.Judgment{},
		AcknowledgedAt: utc(r.AcknowledgedAt), SilencedUntil: utc(r.Alert.SilencedUntil),
	}, nil
}

// alerts returns the alerts with the judgments of their latest episode, which one query reads.
func (a *api) alerts(ctx context.Context, params sqlcgen.ListAlertsParams) ([]gen.Alert, error) {
	q := sqlcgen.New(a.Pool)
	rows, err := q.ListAlerts(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("list the alerts: %w", err)
	}
	episodes := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		episodes[i] = r.EpisodeID
	}
	judgments, err := judge.ForEpisodes(ctx, q, params.OrganizationID, episodes)
	if err != nil {
		return nil, err
	}
	current, err := q.CurrentJudgments(ctx, sqlcgen.CurrentJudgmentsParams{OrganizationID: params.OrganizationID, EpisodeIds: episodes})
	if err != nil {
		return nil, fmt.Errorf("read grouping judgments: %w", err)
	}
	groups := groupingFacts(current)
	out := make([]gen.Alert, len(rows))
	for i, r := range rows {
		if out[i], err = alertOf(r); err != nil {
			return nil, err
		}
		out[i].Grouping = groups[groupKey{r.EpisodeID, r.Alert.Revision}]
		out[i].Judgments = judgmentsOf(judgments[r.EpisodeID])
	}
	return out, nil
}

// ListAlerts implements gen.StrictServerInterface.
func (a *api) ListAlerts(ctx context.Context, req gen.ListAlertsRequestObject) (gen.ListAlertsResponseObject, error) {
	bad := func(detail string) (gen.ListAlertsResponseObject, error) {
		return gen.ListAlerts400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return bad(badPage)
	}
	// The list goes from the newest to the oldest, so the first page starts above every ID.
	before := p.Cursor
	if before == uuid.Nil {
		before = uuid.Max
	}
	params := sqlcgen.ListAlertsParams{OrganizationID: req.OrganizationId, Before: before, SourceID: req.Params.SourceId, MaxRows: p.Rows()}
	if req.Params.State != nil {
		if !req.Params.State.Valid() {
			return bad("state is open, resolved or stale.")
		}
		params.State = ptr(string(*req.Params.State))
	}
	if req.Params.Severity != nil {
		if !req.Params.Severity.Valid() {
			return bad("severity is critical, warning, info or unknown.")
		}
		params.Severity = ptr(string(*req.Params.Severity))
	}
	items, err := a.alerts(ctx, params)
	if err != nil {
		return nil, err
	}
	items, next := page.Cut(p, items, func(x gen.Alert) uuid.UUID { return x.Id })
	return gen.ListAlerts200JSONResponse{Items: items, NextCursor: optional(next)}, nil
}

// detail reads one alert with its history. found is false when the organization has no such alert.
func (a *api) detail(ctx context.Context, organizationID, id uuid.UUID) (gen.AlertDetail, bool, error) {
	items, err := a.alerts(ctx, sqlcgen.ListAlertsParams{OrganizationID: organizationID, Before: uuid.Max, ID: &id, MaxRows: 1})
	if err != nil || len(items) == 0 {
		return gen.AlertDetail{}, false, err
	}
	episodes, err := sqlcgen.New(a.Pool).ListEpisodes(ctx, sqlcgen.ListEpisodesParams{OrganizationID: organizationID, AlertID: id, MaxRows: maxEpisodes})
	if err != nil {
		return gen.AlertDetail{}, false, fmt.Errorf("list the episodes: %w", err)
	}
	x := items[0]
	d := gen.AlertDetail{
		Id: x.Id, Source: x.Source, Title: x.Title, Description: x.Description, Severity: x.Severity, State: x.State,
		Labels: x.Labels, Link: x.Link, StartedAt: x.StartedAt, EndedAt: x.EndedAt, LastSeenAt: x.LastSeenAt,
		Revision: x.Revision, Judgments: x.Judgments, Episodes: make([]gen.Episode, len(episodes)),
		AcknowledgedAt: x.AcknowledgedAt, SilencedUntil: x.SilencedUntil,
	}
	tickets, err := a.Tickets.ForAlert(ctx, organizationID, id)
	if err != nil {
		return gen.AlertDetail{}, false, err
	}
	d.Tickets = make([]gen.Ticket, len(tickets))
	for i, t := range tickets {
		d.Tickets[i] = ticketOfAlert(t)
	}
	for i, e := range episodes {
		d.Episodes[i] = gen.Episode{Id: e.ID, StartedAt: e.StartedAt.UTC(), EndedAt: e.EndedAt}
		if e.Ending != nil {
			d.Episodes[i].Ending = ptr(gen.Ending(*e.Ending))
		}
	}
	return d, true, nil
}

// GetAlert implements gen.StrictServerInterface.
func (a *api) GetAlert(ctx context.Context, req gen.GetAlertRequestObject) (gen.GetAlertResponseObject, error) {
	d, found, err := a.detail(ctx, req.OrganizationId, req.AlertId)
	if err != nil {
		return nil, err
	}
	if !found {
		return gen.GetAlert404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	return gen.GetAlert200JSONResponse(d), nil
}

// ResolveAlert implements gen.StrictServerInterface.
func (a *api) ResolveAlert(ctx context.Context, req gen.ResolveAlertRequestObject) (gen.ResolveAlertResponseObject, error) {
	err := alert.Resolve(ctx, a.Pool, req.OrganizationId, req.AlertId, a.Now())
	switch {
	case errors.Is(err, alert.ErrNotFound):
		return gen.ResolveAlert404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	case errors.Is(err, alert.ErrNotOpen):
		return gen.ResolveAlert409ApplicationProblemPlusJSONResponse(problem(http.StatusConflict, gen.Conflict, "The alert is not open", "")), nil
	case err != nil:
		return nil, err
	}
	a.Metrics.Changes(ctx, map[string]int{alert.EndingManual: 1})
	d, _, err := a.detail(ctx, req.OrganizationId, req.AlertId)
	if err != nil {
		return nil, err
	}
	return gen.ResolveAlert200JSONResponse(d), nil
}

// maxSilence is how far ahead a silence may end, so that a forgotten one ends.
const maxSilence = 30 * 24 * time.Hour

func notOpenProblem() gen.Problem {
	return problem(http.StatusConflict, gen.Conflict, "The alert is not open", "")
}

// AcknowledgeAlert implements gen.StrictServerInterface.
func (a *api) AcknowledgeAlert(ctx context.Context, req gen.AcknowledgeAlertRequestObject) (gen.AcknowledgeAlertResponseObject, error) {
	err := alert.Acknowledge(ctx, a.Pool, req.OrganizationId, req.AlertId, a.Now())
	switch {
	case errors.Is(err, alert.ErrNotFound):
		return gen.AcknowledgeAlert404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	case errors.Is(err, alert.ErrNotOpen):
		return gen.AcknowledgeAlert409ApplicationProblemPlusJSONResponse(notOpenProblem()), nil
	case err != nil:
		return nil, err
	}
	d, _, err := a.detail(ctx, req.OrganizationId, req.AlertId)
	if err != nil {
		return nil, err
	}
	return gen.AcknowledgeAlert200JSONResponse(d), nil
}

// RemoveAcknowledgment implements gen.StrictServerInterface.
func (a *api) RemoveAcknowledgment(ctx context.Context, req gen.RemoveAcknowledgmentRequestObject) (gen.RemoveAcknowledgmentResponseObject, error) {
	err := alert.RemoveAcknowledgment(ctx, a.Pool, req.OrganizationId, req.AlertId)
	switch {
	case errors.Is(err, alert.ErrNotFound):
		return gen.RemoveAcknowledgment404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	case errors.Is(err, alert.ErrNotOpen):
		return gen.RemoveAcknowledgment409ApplicationProblemPlusJSONResponse(notOpenProblem()), nil
	case err != nil:
		return nil, err
	}
	return gen.RemoveAcknowledgment204Response{}, nil
}

// SilenceAlert implements gen.StrictServerInterface.
func (a *api) SilenceAlert(ctx context.Context, req gen.SilenceAlertRequestObject) (gen.SilenceAlertResponseObject, error) {
	now, until := a.Now(), req.Body.Until
	if !until.After(now) || until.Sub(now) > maxSilence {
		return gen.SilenceAlert400ApplicationProblemPlusJSONResponse{
			ProblemApplicationProblemPlusJSONResponse: invalid("until needs to be in the future and at most 30 days ahead."),
		}, nil
	}
	err := alert.Silence(ctx, a.Pool, req.OrganizationId, req.AlertId, until)
	if errors.Is(err, alert.ErrNotFound) {
		return gen.SilenceAlert404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	d, _, err := a.detail(ctx, req.OrganizationId, req.AlertId)
	if err != nil {
		return nil, err
	}
	return gen.SilenceAlert200JSONResponse(d), nil
}

// EndSilence implements gen.StrictServerInterface.
func (a *api) EndSilence(ctx context.Context, req gen.EndSilenceRequestObject) (gen.EndSilenceResponseObject, error) {
	err := alert.EndSilence(ctx, a.Pool, req.OrganizationId, req.AlertId, a.Now())
	if errors.Is(err, alert.ErrNotFound) {
		return gen.EndSilence404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.EndSilence204Response{}, nil
}

func (a *api) sourceOf(s source.Source) gen.Source {
	var severity *gen.DefaultSeverity
	path := intakeAlertmanagerPath
	if s.Kind == intake.KindOpsgenie {
		path = intakeOpsgeniePath
		severity = ptr(gen.DefaultSeverity(s.DefaultSeverity))
	}
	if s.Kind == intake.KindUptimeKuma {
		path = intakeUptimeKumaPath
	}
	return gen.Source{
		Id: s.ID, Kind: gen.SourceKind(s.Kind), Name: s.Name, Notify: s.Notify, StaleAfterHours: int(s.StaleAfterHours),
		DefaultSeverity: severity, IntakeUrl: a.PublicURL + path, LastDeliveryAt: s.LastDeliveryAt, CreatedAt: s.CreatedAt.UTC(),
		SecretSet: true, SecretRenewedAt: utc(s.SecretRenewedAt),
	}
}

// ListSources implements gen.StrictServerInterface.
func (a *api) ListSources(ctx context.Context, req gen.ListSourcesRequestObject) (gen.ListSourcesResponseObject, error) {
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return gen.ListSources400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badPage)}, nil
	}
	rows, next, err := source.List(ctx, a.Pool, req.OrganizationId, p)
	if err != nil {
		return nil, err
	}
	out := gen.ListSources200JSONResponse{Items: make([]gen.Source, len(rows)), NextCursor: optional(next)}
	for i, r := range rows {
		out.Items[i] = a.sourceOf(r)
	}
	return out, nil
}

// CreateSource implements gen.StrictServerInterface.
func (a *api) CreateSource(ctx context.Context, req gen.CreateSourceRequestObject) (gen.CreateSourceResponseObject, error) {
	bad := func(detail string) (gen.CreateSourceResponseObject, error) {
		return gen.CreateSource400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	b := req.Body
	n, ok := name(b.Name)
	if !ok {
		return bad(badName)
	}
	if !b.Kind.Valid() {
		return bad("kind is alertmanager, uptime_kuma or opsgenie.")
	}
	if v := b.DefaultSeverity; v != nil && (!v.Valid() || string(b.Kind) != intake.KindOpsgenie) {
		return bad(badDefaultSeverity)
	}
	stale, notifies := 24, false
	if b.StaleAfterHours != nil {
		stale = *b.StaleAfterHours
	}
	if b.Notify != nil {
		notifies = *b.Notify
	}
	if !within(stale, 1, 720) {
		return bad(badStale)
	}
	value, ok := tokenValue(token.PrefixSource, b.Token)
	if !ok {
		return bad(badSourceToken)
	}
	row, err := source.Create(ctx, a.Pool, req.OrganizationId, source.Input{
		Kind: string(b.Kind), Name: n, Notify: notifies, StaleAfterHours: int32(stale), //nolint:gosec // At most 720.
		DefaultSeverity: (*string)(b.DefaultSeverity), Token: value, FreeName: byToken(ctx),
	})
	if p, ok := conflict(err); ok {
		return gen.CreateSource409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "create", req.OrganizationId, "source", row.ID)
	return gen.CreateSource201JSONResponse{Source: a.sourceOf(row), Token: value.Reveal()}, nil
}

// GetSource implements gen.StrictServerInterface.
func (a *api) GetSource(ctx context.Context, req gen.GetSourceRequestObject) (gen.GetSourceResponseObject, error) {
	row, err := source.Get(ctx, a.Pool, req.OrganizationId, req.SourceId)
	if errors.Is(err, source.ErrNotFound) {
		return gen.GetSource404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetSource200JSONResponse(a.sourceOf(row)), nil
}

// UpdateSource implements gen.StrictServerInterface.
func (a *api) UpdateSource(ctx context.Context, req gen.UpdateSourceRequestObject) (gen.UpdateSourceResponseObject, error) {
	bad := func(detail string) (gen.UpdateSourceResponseObject, error) {
		return gen.UpdateSource400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	change := source.Change{Notify: req.Body.Notify}
	if v := req.Body.DefaultSeverity; v != nil {
		current, err := source.Get(ctx, a.Pool, req.OrganizationId, req.SourceId)
		if errors.Is(err, source.ErrNotFound) {
			return gen.UpdateSource404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
		}
		if err != nil {
			return nil, err
		}
		if !v.Valid() || current.Kind != intake.KindOpsgenie {
			return bad(badDefaultSeverity)
		}
		change.DefaultSeverity = (*string)(v)
	}
	if req.Body.Name != nil {
		n, ok := name(*req.Body.Name)
		if !ok {
			return bad(badName)
		}
		change.Name = &n
	}
	if v := req.Body.StaleAfterHours; v != nil {
		if !within(*v, 1, 720) {
			return bad(badStale)
		}
		change.StaleAfterHours = ptr(int32(*v)) //nolint:gosec // At most 720.
	}
	row, err := source.Update(ctx, a.Pool, req.OrganizationId, req.SourceId, change)
	if errors.Is(err, source.ErrNotFound) {
		return gen.UpdateSource404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "update", req.OrganizationId, "source", row.ID)
	return gen.UpdateSource200JSONResponse(a.sourceOf(row)), nil
}

// ReplaceSourceToken implements gen.StrictServerInterface.
func (a *api) ReplaceSourceToken(ctx context.Context, req gen.ReplaceSourceTokenRequestObject) (gen.ReplaceSourceTokenResponseObject, error) {
	var supplied *string
	if req.Body != nil {
		supplied = req.Body.Token
	}
	value, ok := tokenValue(token.PrefixSource, supplied)
	if !ok {
		return gen.ReplaceSourceToken400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badSourceToken)}, nil
	}
	row, err := source.ReplaceToken(ctx, a.Pool, req.OrganizationId, req.SourceId, value, a.Now())
	if p, ok := conflict(err); ok {
		return gen.ReplaceSourceToken409ApplicationProblemPlusJSONResponse(p), nil
	}
	if errors.Is(err, source.ErrNotFound) {
		return gen.ReplaceSourceToken404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "replace_secret", req.OrganizationId, "source", row.ID)
	return gen.ReplaceSourceToken200JSONResponse{Source: a.sourceOf(row), Token: value.Reveal()}, nil
}

// DeleteSource implements gen.StrictServerInterface.
func (a *api) DeleteSource(ctx context.Context, req gen.DeleteSourceRequestObject) (gen.DeleteSourceResponseObject, error) {
	removed, err := source.Delete(ctx, a.Pool, req.OrganizationId, req.SourceId, a.Now())
	if errors.Is(err, source.ErrNotFound) {
		return gen.DeleteSource404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	a.Metrics.Changes(ctx, map[string]int{alert.EndingRemoved: removed})
	setupChanged(ctx, "delete", req.OrganizationId, "source", req.SourceId)
	return gen.DeleteSource204Response{}, nil
}

func heartbeatOf(h heartbeat.Heartbeat) gen.Heartbeat {
	return gen.Heartbeat{
		Id: h.ID, Name: h.Name, IntervalSeconds: int(h.IntervalSeconds), GraceSeconds: int(h.GraceSeconds),
		State: gen.HeartbeatState(h.State), LastPingAt: h.LastPingAt, DeadlineAt: h.DeadlineAt, CreatedAt: h.CreatedAt.UTC(),
		SecretSet: true, SecretRenewedAt: utc(h.SecretRenewedAt),
	}
}

const badTimes = "interval_seconds needs to be 30 to 2678400, grace_seconds 0 to 604800."

// ListHeartbeats implements gen.StrictServerInterface.
func (a *api) ListHeartbeats(ctx context.Context, req gen.ListHeartbeatsRequestObject) (gen.ListHeartbeatsResponseObject, error) {
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return gen.ListHeartbeats400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badPage)}, nil
	}
	rows, next, err := a.Heartbeats.List(ctx, req.OrganizationId, p)
	if err != nil {
		return nil, err
	}
	out := gen.ListHeartbeats200JSONResponse{Items: make([]gen.Heartbeat, len(rows)), NextCursor: optional(next)}
	for i, r := range rows {
		out.Items[i] = heartbeatOf(r)
	}
	return out, nil
}

// CreateHeartbeat implements gen.StrictServerInterface.
func (a *api) CreateHeartbeat(ctx context.Context, req gen.CreateHeartbeatRequestObject) (gen.CreateHeartbeatResponseObject, error) {
	bad := func(detail string) (gen.CreateHeartbeatResponseObject, error) {
		return gen.CreateHeartbeat400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	b := req.Body
	n, ok := name(b.Name)
	if !ok {
		return bad(badName)
	}
	if !within(b.IntervalSeconds, 30, 2678400) || !within(b.GraceSeconds, 0, 604800) {
		return bad(badTimes)
	}
	value, ok := tokenValue(token.PrefixPing, b.Token)
	if !ok {
		return bad(badPingToken)
	}
	h, err := a.Heartbeats.Create(ctx, req.OrganizationId, heartbeat.Input{
		Name: n, IntervalSeconds: int32(b.IntervalSeconds), GraceSeconds: int32(b.GraceSeconds), //nolint:gosec // Checked above.
		Token: value, FreeName: byToken(ctx),
	})
	if p, ok := conflict(err); ok {
		return gen.CreateHeartbeat409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "create", req.OrganizationId, "heartbeat", h.ID)
	return gen.CreateHeartbeat201JSONResponse{Heartbeat: heartbeatOf(h), PingUrl: a.PublicURL + pingPath + value.Reveal()}, nil
}

// GetHeartbeat implements gen.StrictServerInterface.
func (a *api) GetHeartbeat(ctx context.Context, req gen.GetHeartbeatRequestObject) (gen.GetHeartbeatResponseObject, error) {
	h, err := a.Heartbeats.Get(ctx, req.OrganizationId, req.HeartbeatId)
	if errors.Is(err, heartbeat.ErrNotFound) {
		return gen.GetHeartbeat404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetHeartbeat200JSONResponse(heartbeatOf(h)), nil
}

// UpdateHeartbeat implements gen.StrictServerInterface.
func (a *api) UpdateHeartbeat(ctx context.Context, req gen.UpdateHeartbeatRequestObject) (gen.UpdateHeartbeatResponseObject, error) {
	bad := func(detail string) (gen.UpdateHeartbeatResponseObject, error) {
		return gen.UpdateHeartbeat400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	b := req.Body
	change := heartbeat.Change{Paused: b.Paused}
	if b.Name != nil {
		n, ok := name(*b.Name)
		if !ok {
			return bad(badName)
		}
		change.Name = &n
	}
	if v := b.IntervalSeconds; v != nil {
		if !within(*v, 30, 2678400) {
			return bad(badTimes)
		}
		change.IntervalSeconds = ptr(int32(*v)) //nolint:gosec // Checked above.
	}
	if v := b.GraceSeconds; v != nil {
		if !within(*v, 0, 604800) {
			return bad(badTimes)
		}
		change.GraceSeconds = ptr(int32(*v)) //nolint:gosec // Checked above.
	}
	h, removed, err := a.Heartbeats.Update(ctx, req.OrganizationId, req.HeartbeatId, change)
	if errors.Is(err, heartbeat.ErrNotFound) {
		return gen.UpdateHeartbeat404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	a.Metrics.Changes(ctx, map[string]int{alert.EndingRemoved: removed})
	setupChanged(ctx, "update", req.OrganizationId, "heartbeat", h.ID)
	return gen.UpdateHeartbeat200JSONResponse(heartbeatOf(h)), nil
}

// ReplaceHeartbeatToken implements gen.StrictServerInterface.
func (a *api) ReplaceHeartbeatToken(ctx context.Context, req gen.ReplaceHeartbeatTokenRequestObject) (gen.ReplaceHeartbeatTokenResponseObject, error) {
	var supplied *string
	if req.Body != nil {
		supplied = req.Body.Token
	}
	value, ok := tokenValue(token.PrefixPing, supplied)
	if !ok {
		return gen.ReplaceHeartbeatToken400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badPingToken)}, nil
	}
	h, err := a.Heartbeats.ReplaceToken(ctx, req.OrganizationId, req.HeartbeatId, value)
	if p, ok := conflict(err); ok {
		return gen.ReplaceHeartbeatToken409ApplicationProblemPlusJSONResponse(p), nil
	}
	if errors.Is(err, heartbeat.ErrNotFound) {
		return gen.ReplaceHeartbeatToken404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "replace_secret", req.OrganizationId, "heartbeat", h.ID)
	return gen.ReplaceHeartbeatToken200JSONResponse{Heartbeat: heartbeatOf(h), PingUrl: a.PublicURL + pingPath + value.Reveal()}, nil
}

// DeleteHeartbeat implements gen.StrictServerInterface.
func (a *api) DeleteHeartbeat(ctx context.Context, req gen.DeleteHeartbeatRequestObject) (gen.DeleteHeartbeatResponseObject, error) {
	removed, err := a.Heartbeats.Delete(ctx, req.OrganizationId, req.HeartbeatId)
	if errors.Is(err, heartbeat.ErrNotFound) {
		return gen.DeleteHeartbeat404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	a.Metrics.Changes(ctx, map[string]int{alert.EndingRemoved: removed})
	setupChanged(ctx, "delete", req.OrganizationId, "heartbeat", req.HeartbeatId)
	return gen.DeleteHeartbeat204Response{}, nil
}

func channelOf(c notify.Channel) gen.Channel {
	return gen.Channel{
		Id: c.ID, Kind: gen.Telegram, Name: c.Name, ChatId: c.ChatID, Language: gen.Language(c.Language),
		LastError: optional(c.LastError), LastErrorAt: c.LastErrorAt, CreatedAt: c.CreatedAt.UTC(),
		SecretSet: c.SecretSet, SecretRenewedAt: utc(c.SecretRenewedAt),
	}
}

const (
	badChat     = "chat_id needs 1 to 64 characters without spaces."
	badLanguage = "language is en-US or de-DE."
	badBotToken = "bot_token does not have the form of a Telegram bot token." //nolint:gosec // A message, not a token.
)

func chatID(value string) (string, bool) {
	value = strings.TrimSpace(value)
	return value, len(value) >= 1 && len(value) <= 64 && !strings.ContainsAny(value, " \t\r\n\x00") && utf8.ValidString(value)
}

// ListChannels implements gen.StrictServerInterface.
func (a *api) ListChannels(ctx context.Context, req gen.ListChannelsRequestObject) (gen.ListChannelsResponseObject, error) {
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return gen.ListChannels400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badPage)}, nil
	}
	rows, next, err := a.Notify.List(ctx, req.OrganizationId, p)
	if err != nil {
		return nil, err
	}
	out := gen.ListChannels200JSONResponse{Items: make([]gen.Channel, len(rows)), NextCursor: optional(next)}
	for i, r := range rows {
		out.Items[i] = channelOf(r)
	}
	return out, nil
}

// CreateChannel implements gen.StrictServerInterface.
func (a *api) CreateChannel(ctx context.Context, req gen.CreateChannelRequestObject) (gen.CreateChannelResponseObject, error) {
	bad := func(detail string) (gen.CreateChannelResponseObject, error) {
		return gen.CreateChannel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	b := req.Body
	n, ok := name(b.Name)
	if !ok {
		return bad(badName)
	}
	chat, ok := chatID(b.ChatId)
	if !ok {
		return bad(badChat)
	}
	if !b.Language.Valid() {
		return bad(badLanguage)
	}
	// The generated type of a field that is never read is a pointer, also for a required one.
	if b.BotToken == nil || !notify.ValidBotToken(*b.BotToken) {
		return bad(badBotToken)
	}
	c, err := a.Notify.Create(ctx, req.OrganizationId, notify.Input{
		Name: n, ChatID: chat, Language: string(b.Language), Token: secret.String(*b.BotToken), FreeName: byToken(ctx),
	})
	if p, ok := conflict(err); ok {
		return gen.CreateChannel409ApplicationProblemPlusJSONResponse(p), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "create", req.OrganizationId, "channel", c.ID)
	return gen.CreateChannel201JSONResponse(channelOf(c)), nil
}

// GetChannel implements gen.StrictServerInterface.
func (a *api) GetChannel(ctx context.Context, req gen.GetChannelRequestObject) (gen.GetChannelResponseObject, error) {
	c, err := a.Notify.Get(ctx, req.OrganizationId, req.ChannelId)
	if errors.Is(err, notify.ErrNotFound) {
		return gen.GetChannel404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetChannel200JSONResponse(channelOf(c)), nil
}

// UpdateChannel implements gen.StrictServerInterface.
func (a *api) UpdateChannel(ctx context.Context, req gen.UpdateChannelRequestObject) (gen.UpdateChannelResponseObject, error) {
	bad := func(detail string) (gen.UpdateChannelResponseObject, error) {
		return gen.UpdateChannel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(detail)}, nil
	}
	b := req.Body
	var change notify.Change
	if b.Name != nil {
		n, ok := name(*b.Name)
		if !ok {
			return bad(badName)
		}
		change.Name = &n
	}
	if b.ChatId != nil {
		chat, ok := chatID(*b.ChatId)
		if !ok {
			return bad(badChat)
		}
		change.ChatID = &chat
	}
	if b.Language != nil {
		if !b.Language.Valid() {
			return bad(badLanguage)
		}
		change.Language = ptr(string(*b.Language))
	}
	if b.BotToken != nil {
		if !notify.ValidBotToken(*b.BotToken) {
			return bad(badBotToken)
		}
		change.Token = ptr(secret.String(*b.BotToken))
	}
	c, err := a.Notify.Update(ctx, req.OrganizationId, req.ChannelId, change)
	if errors.Is(err, notify.ErrNotFound) {
		return gen.UpdateChannel404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "update", req.OrganizationId, "channel", c.ID)
	return gen.UpdateChannel200JSONResponse(channelOf(c)), nil
}

// DeleteChannel implements gen.StrictServerInterface.
func (a *api) DeleteChannel(ctx context.Context, req gen.DeleteChannelRequestObject) (gen.DeleteChannelResponseObject, error) {
	err := a.Notify.Delete(ctx, req.OrganizationId, req.ChannelId)
	if errors.Is(err, notify.ErrNotFound) {
		return gen.DeleteChannel404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	setupChanged(ctx, "delete", req.OrganizationId, "channel", req.ChannelId)
	return gen.DeleteChannel204Response{}, nil
}

// TestChannel implements gen.StrictServerInterface.
func (a *api) TestChannel(ctx context.Context, req gen.TestChannelRequestObject) (gen.TestChannelResponseObject, error) {
	if ok, _ := a.limits.test.Allow(req.OrganizationId.String()); !ok {
		return gen.TestChannel429ApplicationProblemPlusJSONResponse(problem(http.StatusTooManyRequests, gen.RateLimited, "Too many requests", "")), nil
	}
	err := a.Notify.Test(ctx, req.OrganizationId, req.ChannelId)
	var sendErr *notify.SendError
	switch {
	case errors.Is(err, notify.ErrNotFound):
		return gen.TestChannel404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	case errors.As(err, &sendErr):
		// The text of a SendError holds no token.
		return gen.TestChannel502ApplicationProblemPlusJSONResponse(problem(http.StatusBadGateway, gen.ChannelFailed, "The message was not sent", sendErr.Error())), nil
	case err != nil:
		return nil, err
	}
	return gen.TestChannel204Response{}, nil
}

func tokenOf(t auth.APIToken) gen.Token {
	return gen.Token{Id: t.ID, Name: t.Name, Scope: gen.TokenScope(t.Scope), CreatedAt: t.CreatedAt.UTC(), LastUsedAt: t.LastUsedAt, RevokedAt: t.RevokedAt}
}

// ListTokens implements gen.StrictServerInterface.
func (a *api) ListTokens(ctx context.Context, req gen.ListTokensRequestObject) (gen.ListTokensResponseObject, error) {
	p, err := page.Parse(req.Params.Limit, req.Params.Cursor)
	if err != nil {
		return gen.ListTokens400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badPage)}, nil
	}
	rows, next, err := a.Auth.ListTokens(ctx, req.OrganizationId, p)
	if err != nil {
		return nil, err
	}
	out := gen.ListTokens200JSONResponse{Items: make([]gen.Token, len(rows)), NextCursor: optional(next)}
	for i, r := range rows {
		out.Items[i] = tokenOf(r)
	}
	return out, nil
}

// CreateToken implements gen.StrictServerInterface.
func (a *api) CreateToken(ctx context.Context, req gen.CreateTokenRequestObject) (gen.CreateTokenResponseObject, error) {
	n, ok := name(req.Body.Name)
	if !ok {
		return gen.CreateToken400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badName)}, nil
	}
	scope := auth.ScopeRead
	if req.Body.Scope != nil {
		if !req.Body.Scope.Valid() {
			return gen.CreateToken400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid("scope is read, judge or manage.")}, nil
		}
		scope = string(*req.Body.Scope)
	}
	row, value, err := a.Auth.CreateToken(ctx, req.OrganizationId, n, scope)
	if err != nil {
		return nil, err
	}
	return gen.CreateToken201JSONResponse{Token: tokenOf(row), Value: value}, nil
}

// RevokeToken implements gen.StrictServerInterface.
func (a *api) RevokeToken(ctx context.Context, req gen.RevokeTokenRequestObject) (gen.RevokeTokenResponseObject, error) {
	err := a.Auth.RevokeToken(ctx, req.OrganizationId, req.TokenId)
	if errors.Is(err, auth.ErrTokenNotFound) {
		return gen.RevokeToken404ApplicationProblemPlusJSONResponse(notFoundProblem()), nil
	}
	if err != nil {
		return nil, err
	}
	return gen.RevokeToken204Response{}, nil
}

type groupKey struct {
	episode  uuid.UUID
	revision int64
}

func groupingFacts(rows []sqlcgen.CurrentJudgmentsRow) map[groupKey]*gen.AlertGrouping {
	out := make(map[groupKey]*gen.AlertGrouping)
	for _, r := range rows {
		key := groupKey{r.EpisodeID, r.Revision}
		g := out[key]
		if g == nil {
			out[key] = &gen.AlertGrouping{External: r.External, Relevant: r.Relevant, NeedsPerson: r.NeedsPerson, RelatedAlertIds: append([]uuid.UUID{}, r.RelatedAlertIds...)}
			continue
		}
		if g.NeedsPerson != r.NeedsPerson || g.Relevant != r.Relevant || !slices.Equal(g.RelatedAlertIds, r.RelatedAlertIds) {
			g.Disputed = true
			g.RelatedAlertIds = []uuid.UUID{}
		}
		g.NeedsPerson = g.NeedsPerson || r.NeedsPerson
		g.Relevant = g.Relevant || r.Relevant
		g.External = g.External || r.External
	}
	return out
}
