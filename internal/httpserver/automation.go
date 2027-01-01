// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/ticket"
)

func (a *api) GetWindkraftAutomation(ctx context.Context, r gen.GetWindkraftAutomationRequestObject) (gen.GetWindkraftAutomationResponseObject, error) {
	org := r.OrganizationId
	var out gen.GetWindkraftAutomation200JSONResponse
	err := db.InTx(ctx, a.Pool, func(q *sqlcgen.Queries) error {
		cfg, err := q.LockAutomation(ctx, org)
		if err != nil {
			return err
		}
		routes, err := q.ListRoutes(ctx, org)
		if err != nil {
			return err
		}
		excluded, err := q.ListExcludedSources(ctx, org)
		if err != nil {
			return err
		}
		if excluded == nil {
			excluded = []uuid.UUID{}
		}
		count, err := a.Tickets.Reservations(ctx, q, org)
		if err != nil {
			return err
		}
		full := count >= int64(cfg.TaskLimit)
		severity := gen.WindkraftAutomationMinimumSeverity(cfg.TaskSeverity)
		out = gen.GetWindkraftAutomation200JSONResponse{
			Enabled: cfg.TaskEnabled, State: gen.WindkraftAutomationState(cfg.TaskState), MinimumSeverity: &severity,
			DailyLimit: cfg.TaskLimit, LimitReached: &full, TasksToday: &count, DefaultTargetId: cfg.DefaultTargetID,
			Overrides: []gen.WindkraftRoute{}, ExcludedSourceIds: &excluded,
		}
		for _, route := range routes {
			out.Overrides = append(out.Overrides, gen.WindkraftRoute{SourceId: route.ID, TargetId: *route.OverrideTargetID, Blocked: &route.RouteBlocked})
		}
		return nil
	})
	return out, err
}

func (a *api) PutWindkraftAutomation(ctx context.Context, r gen.PutWindkraftAutomationRequestObject) (gen.PutWindkraftAutomationResponseObject, error) {
	org, b := r.OrganizationId, r.Body
	err := db.InTx(ctx, a.Pool, func(q *sqlcgen.Queries) error {
		if b == nil || b.Overrides == nil || b.DailyLimit < 1 || (b.State != "new" && b.State != "backlog") || (b.Enabled && b.DefaultTargetId == nil) || (b.MinimumSeverity != nil && !b.MinimumSeverity.Valid()) {
			return ticket.ErrInvalid
		}
		cfg, err := q.LockAutomation(ctx, org)
		if err != nil {
			return err
		}
		severity := cfg.TaskSeverity
		if b.MinimumSeverity != nil {
			severity = string(*b.MinimumSeverity)
		}
		check := func(id uuid.UUID) error {
			t, err := q.GetTarget(ctx, sqlcgen.GetTargetParams{OrganizationID: org, ID: id})
			if db.IsNoRows(err) || err == nil && t.Kind != ticket.KindWindkraft {
				return ticket.ErrInvalid
			}
			return err
		}
		if b.DefaultTargetId != nil {
			if err := check(*b.DefaultTargetId); err != nil {
				return err
			}
		}
		routes, err := q.ListRoutes(ctx, org)
		if err != nil {
			return err
		}
		blocked := map[uuid.UUID]uuid.UUID{}
		for _, route := range routes {
			if route.RouteBlocked {
				blocked[route.ID] = *route.OverrideTargetID
			}
		}
		stored, err := q.ListExcludedSources(ctx, org)
		if err != nil {
			return err
		}
		if err := q.ResetRoutes(ctx, org); err != nil {
			return err
		}
		seen := map[uuid.UUID]bool{}
		for _, route := range b.Overrides {
			if seen[route.SourceId] {
				return ticket.ErrInvalid
			}
			seen[route.SourceId] = true
			// Switching off must work while the project of a source is gone.
			keep := route.Blocked != nil && *route.Blocked
			if keep {
				if target, ok := blocked[route.SourceId]; b.Enabled || !ok || target != route.TargetId {
					return ticket.ErrInvalid
				}
			} else if err := check(route.TargetId); err != nil {
				return err
			}
			n, err := q.AssignRoute(ctx, sqlcgen.AssignRouteParams{OrganizationID: org, ID: route.SourceId, OverrideTargetID: &route.TargetId, RouteBlocked: keep})
			if err != nil {
				return err
			}
			if n != 1 {
				return ticket.ErrInvalid
			}
		}
		if err := exclude(ctx, q, org, b.ExcludedSourceIds, stored, seen); err != nil {
			return err
		}
		if !b.Enabled {
			if err := q.CancelAutomation(ctx, org); err != nil {
				return err
			}
		}
		return q.SetAutomation(ctx, sqlcgen.SetAutomationParams{ID: org, TaskEnabled: b.Enabled, TaskState: string(b.State), TaskLimit: b.DailyLimit, TaskSeverity: severity, DefaultTargetID: b.DefaultTargetId})
	})
	if errors.Is(err, ticket.ErrInvalid) {
		return gen.PutWindkraftAutomation400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid("Choose active Windkraft projects, one route per source, a known severity and a positive daily limit. A source with a project cannot also be excluded.")}, nil
	}
	return gen.PutWindkraftAutomation204Response{}, err
}

// exclude saves the sources that create no tasks. Without a list, the stored one stays. A project that
// the same request names for a source wins, because an older web app does not know the list.
func exclude(ctx context.Context, q *sqlcgen.Queries, org uuid.UUID, list *[]uuid.UUID, stored []uuid.UUID, routed map[uuid.UUID]bool) error {
	if list == nil {
		kept := slices.DeleteFunc(stored, func(id uuid.UUID) bool { return routed[id] })
		_, err := q.ExcludeSources(ctx, sqlcgen.ExcludeSourcesParams{OrganizationID: org, Ids: kept})
		return err
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range *list {
		if seen[id] || routed[id] {
			return ticket.ErrInvalid
		}
		seen[id] = true
	}
	n, err := q.ExcludeSources(ctx, sqlcgen.ExcludeSourcesParams{OrganizationID: org, Ids: *list})
	if err == nil && n != int64(len(*list)) {
		return ticket.ErrInvalid
	}
	return err
}
