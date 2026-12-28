// SPDX-License-Identifier: Elastic-2.0

package config_test

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	ai "github.com/ostendorf-cloud/ai-go"
)

func TestModelPolicy(t *testing.T) {
	t.Parallel()
	env := complete()
	s, err := load(env)
	if err != nil {
		t.Fatal(err)
	}
	if s.ModelPolicy.AllowOwn || !s.ModelPolicy.AllowsOwner("a@example.com") || s.ModelPolicy.AllowsOwner("") {
		t.Fatal("unexpected default access")
	}
	env["API_AI_ALLOWED_EMAILS"] = ""
	env["API_AI_ALLOW_OWN"] = "true"
	s, err = load(env)
	if err != nil {
		t.Fatal(err)
	}
	if s.ModelPolicy.AllowOwn || s.ModelPolicy.AllowsOwner("a@example.com") {
		t.Fatal("missing sealing key or empty list granted access")
	}
	delete(env, "API_AI_ALLOW_OWN")
	env["API_AI_ALLOWED_EMAILS"] = " A@example.com, b@example.com "
	env["API_AI_PROVIDER_NAME"] = " Example "
	env["API_AI_PROVIDER_COUNTRY"] = " DE "
	path := filepath.Join(t.TempDir(), "key")
	encoded := base64.StdEncoding.EncodeToString([]byte(strings.Repeat("x", 32)))
	if err := os.WriteFile(path, []byte(encoded+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env["API_AI_SEALING_KEY_FILE"] = path
	s, err = load(env)
	if err != nil {
		t.Fatal(err)
	}
	p := s.ModelPolicy
	if !p.AllowOwn || !p.AllowsOwner("a@example.com") || p.AllowsOwner("other@example.com") || p.ProviderName != "Example" || p.ProviderCountry != "DE" {
		t.Fatal("unexpected configured access")
	}
	if _, err := ai.New(ai.Config{AllowOwn: true}, ai.Postgres{}, p.SealingKey); err != nil {
		t.Fatal(err)
	}
	env["API_AI_ALLOW_OWN"] = "false"
	s, err = load(env)
	if err != nil || s.ModelPolicy.AllowOwn {
		t.Fatalf("explicit denial: %v", err)
	}
	delete(env, "API_AI_SEALING_KEY_FILE")
	env["API_AI_SEALING_KEY"] = "invalid-example"
	if _, err := load(env); err == nil || !strings.Contains(err.Error(), "API_AI_SEALING_KEY") || strings.Contains(err.Error(), "invalid-example") {
		t.Fatal("expected safe key error")
	}
}
