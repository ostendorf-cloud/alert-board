// SPDX-License-Identifier: Elastic-2.0

package config

import (
	"strings"

	ai "github.com/ostendorf-cloud/ai-go"

	legacy "github.com/ostendorf-cloud/alert-board/internal/ai"
)

// OperatorModel maps the installation settings to ai-go. Only the operator
// can configure a private HTTP endpoint. Admission and consent apply separately.
func (s Service) OperatorModel() ai.Config {
	model := ai.Model{Name: s.AI.Model, Endpoint: strings.TrimRight(s.AI.BaseURL, "/")}
	switch s.AI.Provider {
	case legacy.ProviderClaude:
		model.Provider = ai.Claude
		// The installation supplies the root URL. ai-go appends /messages.
		model.Endpoint += "/v1"
	case legacy.ProviderOpenAICompatible:
		model.Provider = ai.OpenAI
	default:
		return ai.Config{}
	}
	operator := &ai.Credentials{Model: model}
	if s.AI.Key != "" {
		operator.Key = ai.NewSecret(s.AI.Key.Reveal())
	}
	return ai.Config{Operator: operator, AllowLocalOperator: true}
}

// OperatorLimit returns the UTC daily allowance per organization.
// The installation uses zero for unlimited and ai-go uses nil.
func (s Service) OperatorLimit() *int64 {
	return dailyLimit(s.AI.DailyTokenBudget)
}

// ModelAdmission meters operator and own calls independently per organization.
func (s Service) ModelAdmission(store ai.BudgetStore) ai.Admission {
	return ai.Admission{Store: store, OperatorLimit: s.OperatorLimit(), OwnLimit: dailyLimit(s.OwnDailyTokenBudget)}
}

func dailyLimit(n int64) *int64 {
	if n == 0 {
		return nil
	}
	return &n
}
