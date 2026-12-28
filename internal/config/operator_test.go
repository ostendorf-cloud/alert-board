// SPDX-License-Identifier: Elastic-2.0

package config_test

import (
	"maps"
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
