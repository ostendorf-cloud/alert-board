// SPDX-License-Identifier: Elastic-2.0

package config_test

import (
	"encoding/base64"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/config"
)

func complete() map[string]string {
	return map[string]string{ //nolint:gosec // Made up values.
		"API_DATABASE_URL": "postgres://u:hunter2@db/x", "API_PUBLIC_URL": "https://api.example.com/",
		"API_APP_URL": "https://app.example.com", "API_OIDC_ISSUER": "https://id.example.com/realms/x",
		"API_OIDC_CLIENT_ID": "alert-board", "API_OIDC_CLIENT_SECRET": "s3cret",
		"API_ALLOWED_EMAILS": " a@example.com, b@example.com ", "API_SECRETS_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
	}
}

func load(env map[string]string) (config.Service, error) {
	return config.LoadService(func(k string) (string, bool) { v, ok := env[k]; return v, ok })
}

func TestLoadService(t *testing.T) {
	t.Parallel()
	got, err := load(complete())
	if err != nil {
		t.Fatal(err)
	}
	if got.PublicURL != "https://api.example.com" || got.InsecureCookies {
		t.Errorf("public URL = %q, insecure %v", got.PublicURL, got.InsecureCookies)
	}
	if diff := cmp.Diff([]string{"a@example.com", "b@example.com"}, got.AllowedEmails); diff != "" {
		t.Errorf("emails:\n%s", diff)
	}
	if diff := cmp.Diff([]string{"api.example.com"}, got.AllowedHosts); diff != "" {
		t.Errorf("hosts:\n%s", diff)
	}
	if printed := fmt.Sprintf("%v %+v", got, got.Database); strings.Contains(printed, "hunter2") || strings.Contains(printed, "s3cret") {
		t.Errorf("a secret is printed: %s", printed)
	}
}

func TestLoadServiceReadsSecretFiles(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(file, []byte("from-a-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	env := complete()
	delete(env, "API_OIDC_CLIENT_SECRET")
	env["API_OIDC_CLIENT_SECRET_FILE"] = file
	got, err := load(env)
	if err != nil || got.OIDCClientSecret.Reveal() != "from-a-file" {
		t.Errorf("secret from the file: %v", err)
	}
}

func TestLoadServiceRefuses(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]map[string]string{
		"API_DATABASE_URL":           {"API_DATABASE_URL": ""},
		"API_PUBLIC_URL":             {"API_PUBLIC_URL": "http://api.example.com"},
		"API_APP_URL":                {"API_APP_URL": "https://app.example.com/board"},
		"API_OIDC_ISSUER":            {"API_OIDC_ISSUER": "http://id.example.com"},
		"API_ALLOWED_EMAILS":         {"API_ALLOWED_EMAILS": " , "},
		"API_SECRETS_ENCRYPTION_KEY": {"API_SECRETS_ENCRYPTION_KEY": "c2hvcnQ="}, //nolint:gosec // Made up.
		"API_SESSION_TTL":            {"API_SESSION_TTL": "1s"},
		"API_OIDC_CLIENT_SECRET":     {"API_OIDC_CLIENT_SECRET_FILE": "/does/not/matter"},
	} {
		env := complete()
		maps.Copy(env, change)
		_, err := load(env)
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%v: error = %v, want one that names %s", change, err, name)
		}
	}
	local := complete()
	local["API_PUBLIC_URL"], local["API_APP_URL"] = "http://localhost:8080", "http://127.0.0.1:3000"
	local["API_OIDC_ISSUER"] = "http://oidc-stub:8090"
	if got, err := load(local); err != nil || !got.InsecureCookies {
		t.Errorf("loopback: %v", err)
	}
}
