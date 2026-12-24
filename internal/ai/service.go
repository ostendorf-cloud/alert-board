// SPDX-License-Identifier: Elastic-2.0

package ai

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// Settings say which model an organization uses and how much of it.
type Settings struct {
	Provider string
	Model    string
	BaseURL  string
	Key      secret.String
	// DailyTokenBudget is the most tokens of one UTC day. 0 is no limit.
	DailyTokenBudget int64
}

// Options are the inputs of a Service.
type Options struct {
	Pool *pgxpool.Pool
	// Settings returns the settings of an organization. Today every organization has those of the
	// installation. Settings of its own would be read here.
	Settings func(ctx context.Context, organizationID uuid.UUID) (Settings, error)
	// Client sends the requests. The default is NewHTTPClient.
	Client *http.Client
	Now    func() time.Time
	Logger *slog.Logger
}

// Service calls the model of an organization within its budget.
type Service struct{ o Options }

// New builds the service.
func New(o Options) *Service {
	if o.Client == nil {
		o.Client = NewHTTPClient()
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	return &Service{o: o}
}

func provider(client *http.Client, s Settings) (Provider, error) {
	switch s.Provider {
	case ProviderClaude:
		return NewClaude(client, s.BaseURL, s.Key), nil
	case ProviderOpenAICompatible:
		return NewOpenAICompatible(client, s.BaseURL, s.Key), nil
	}
	return nil, fmt.Errorf("the provider %q does not exist", s.Provider)
}

// Complete sends a request through the provider of the organization. The model of the request is
// the one of the settings, which the response names also when the call fails.
func (s *Service) Complete(ctx context.Context, organizationID uuid.UUID, req Request) (Response, error) {
	settings, err := s.o.Settings(ctx, organizationID)
	if err != nil {
		return Response{}, fmt.Errorf("read the settings of the model: %w", err)
	}
	req.Model = settings.Model
	none := Response{Model: settings.Model}
	p, err := provider(s.o.Client, settings)
	if err != nil {
		return none, err
	}
	n := s.o.Now().UTC()
	day := pgtype.Date{Time: time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, time.UTC), Valid: true}
	q := sqlcgen.New(s.o.Pool)
	if settings.DailyTokenBudget > 0 {
		used, err := q.GetAIUsage(ctx, sqlcgen.GetAIUsageParams{OrganizationID: organizationID, Day: day})
		if err != nil {
			return none, fmt.Errorf("read the usage: %w", err)
		}
		// Calls that run at the same moment can pass the budget slightly.
		if used+int64(req.MaxTokens) > settings.DailyTokenBudget {
			return none, ErrBudgetExceeded
		}
	}
	call, cancel := context.WithTimeout(ctx, CallTimeout)
	defer cancel()
	resp, callErr := p.Complete(call, req)
	resp.Model = settings.Model
	if callErr == nil || resp.Usage != (Usage{}) {
		// The answer is paid for. A failure to book it must not lose it.
		err := q.AddAIUsage(context.WithoutCancel(ctx), sqlcgen.AddAIUsageParams{
			OrganizationID: organizationID, Day: day, InputTokens: resp.Usage.Input, OutputTokens: resp.Usage.Output,
		})
		if err != nil {
			s.o.Logger.ErrorContext(ctx, "booking the tokens of a call failed", "organization_id", organizationID, "error", err)
		}
	}
	return resp, callErr
}
