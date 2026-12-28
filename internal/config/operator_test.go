// SPDX-License-Identifier: Elastic-2.0

package config_test

import (
	"context"
	"errors"
	"maps"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	ai "github.com/ostendorf-cloud/ai-go"
)

func TestOperatorModel(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name  string
		env   map[string]string
		want  ai.Model
		limit *int64
	}{
		{name: "off"},
		{
			name:  "Claude defaults",
			env:   map[string]string{"API_AI_PROVIDER": "claude", "API_AI_API_KEY": "example"},
			want:  ai.Model{Provider: ai.Claude, Name: "claude-haiku-5-5", Endpoint: "https://api.anthropic.com/v1"},
			limit: new(int64(1_000_000)),
		},
		{
			name: "keyless private model without limit",
			env:  map[string]string{"API_AI_PROVIDER": "openai_compatible", "API_AI_MODEL": "local", "API_AI_BASE_URL": "http://localhost:8080/v1/", "API_AI_DAILY_TOKEN_BUDGET": "0"},
			want: ai.Model{Provider: ai.OpenAI, Name: "local", Endpoint: "http://localhost:8080/v1"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := complete()
			maps.Copy(env, tc.env)
			s, err := load(env)
			if err != nil {
				t.Fatal(err)
			}
			c := s.OperatorModel()
			if _, err := ai.New(c, nil, ai.Secret{}); err != nil {
				t.Fatal(err)
			}
			if c.AllowLocalOwn {
				t.Error("private own destinations allowed")
			}
			if diff := cmp.Diff(tc.limit, s.OperatorLimit()); diff != "" {
				t.Errorf("limit (-want +got)\n%s", diff)
			}
			if tc.want.Provider == "" {
				if c.Operator != nil {
					t.Error("unexpected operator")
				}
				return
			}
			if c.Operator == nil {
				t.Fatal("missing operator")
			}
			if diff := cmp.Diff(tc.want, c.Operator.Model); diff != "" {
				t.Errorf("model (-want +got)\n%s", diff)
			}
		})
	}
}

func TestOwnBudget(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, own, shared string
		want              *int64
		invalid           bool
	}{
		{"own only", "", "", new(int64(1_000_000)), false},
		{"unlimited shared", "", "0", new(int64(1_000_000)), false},
		{"unlimited own", "0", "123", nil, false},
		{"distinct limits", "42", "123", new(int64(42)), false},
		{"negative", "-1", "", nil, true},
		{"invalid", "many", "", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			env := complete()
			const setting = "API_AI_OWN_DAILY_TOKEN_BUDGET"
			env[setting] = tc.own
			if tc.shared != "" {
				env["API_AI_PROVIDER"] = "claude"
				env["API_AI_API_KEY"] = "example"
				env["API_AI_DAILY_TOKEN_BUDGET"] = tc.shared
			}
			s, err := load(env)
			if tc.invalid {
				if err == nil || !strings.Contains(err.Error(), setting) {
					t.Fatalf("expected own budget error, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			a := s.ModelAdmission(nil)
			if diff := cmp.Diff(tc.want, a.OwnLimit); diff != "" {
				t.Errorf("own limit (-want +got)\n%s", diff)
			}
			if tc.shared == "123" && (a.OperatorLimit == nil || *a.OperatorLimit != 123) {
				t.Error("shared limit changed")
			}
		})
	}
}

type exhaustedBudget struct{}

func (exhaustedBudget) Reserve(_ context.Context, subject string, source ai.Source, estimate int64, limits ai.Limits) (string, error) {
	if subject != "example" || source != ai.Own || limits.Installation != nil || limits.Subject == nil || *limits.Subject != 42 || estimate <= 42 {
		return "", ai.ErrAccounting
	}
	return "", ai.ErrOwnLimit
}

func (exhaustedBudget) Settle(context.Context, string, string, ai.Usage) error {
	return ai.ErrAccounting
}

func TestDraftBudgetDenial(t *testing.T) {
	t.Parallel()
	env := complete()
	env["API_AI_OWN_DAILY_TOKEN_BUDGET"] = "42"
	s, err := load(env)
	if err != nil {
		t.Fatal(err)
	}
	service, err := ai.NewWithAdmission(ai.Config{AllowOwn: true}, ai.Postgres{}, ai.NewSecret(strings.Repeat("x", 32)), s.ModelAdmission(exhaustedBudget{}))
	if err != nil {
		t.Fatal(err)
	}
	draft := ai.Credentials{Model: ai.Model{Provider: ai.OpenAI, Endpoint: "https://example.invalid/v1", Name: "example"}, Key: ai.NewSecret("example")}
	_, err = service.CheckOwnCapability(t.Context(), "example", draft, ai.CapabilityJSONSchema, 0)
	if !errors.Is(err, ai.ErrOwnLimit) {
		t.Fatalf("expected own limit denial, got %v", err)
	}
}
