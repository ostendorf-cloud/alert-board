// SPDX-License-Identifier: Elastic-2.0

package config_test

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/config"
)

func complete() map[string]string {
	return map[string]string{ //nolint:gosec // Made up values.
		"API_DATABASE_URL": "postgres://u:hunter2@db/x", "API_PUBLIC_URL": "https://api.example.com/",
		"API_APP_URL": "https://app.example.com", "API_OIDC_ISSUER": "https://id.example.com/realms/x",
		"API_OIDC_CLIENT_ID": "alert-board", "API_OIDC_CLIENT_SECRET": "s3cret",
		"API_ALLOWED_EMAILS": " a@example.com, b@example.com ", "API_SECRETS_ENCRYPTION_KEY": base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"API_TOTP_KEY": base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{1}, 32)),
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
	if got.PublicURL != "https://api.example.com" || got.OIDCName != "id.example.com" || got.RelyingParty != "" {
		t.Errorf("public URL = %q, provider %q, relying party %q", got.PublicURL, got.OIDCName, got.RelyingParty)
	}
	if diff := cmp.Diff([]string{"a@example.com", "b@example.com"}, got.AllowedEmails); diff != "" {
		t.Errorf("emails:\n%s", diff)
	}
	if diff := cmp.Diff([]string{"api.example.com", "app.example.com"}, got.AllowedHosts); diff != "" {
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
		"API_TOTP_KEY":               {"API_TOTP_KEY": ""},
		"needs a key of its own":     {"API_TOTP_KEY": complete()["API_SECRETS_ENCRYPTION_KEY"]},
		"API_WEBAUTHN_RP_ID":         {"API_WEBAUTHN_RP_ID": "ample.com"},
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
	if got, err := load(local); err != nil || got.AppURL != "http://127.0.0.1:3000" {
		t.Errorf("loopback: %v", err)
	}
}

func TestLoadServiceModel(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "key")
	if err := os.WriteFile(file, []byte("from-a-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	type model struct {
		Provider, Model, BaseURL, Key string
		Budget                        int64
		SummaryTime                   time.Duration
	}
	for name, tc := range map[string]struct {
		env  map[string]string
		want model
	}{
		"off": {nil, model{SummaryTime: 8 * time.Hour}},
		// Without a provider the other settings are not read.
		"off with leftovers": {map[string]string{"API_AI_BASE_URL": "x", "API_AI_DAILY_TOKEN_BUDGET": "x"}, model{SummaryTime: 8 * time.Hour}},
		"claude": {
			map[string]string{"API_AI_PROVIDER": "claude", "API_AI_API_KEY": "sk-1"},
			model{"claude", "claude-haiku-5-5", "https://api.anthropic.com", "sk-1", 1_000_000, 8 * time.Hour},
		},
		"every setting": {
			map[string]string{
				"API_AI_PROVIDER": "claude", "API_AI_MODEL": "claude-sonnet-5-6", "API_AI_BASE_URL": "https://proxy.example.com/claude",
				"API_AI_API_KEY_FILE": file, "API_AI_DAILY_TOKEN_BUDGET": "0", "API_SUMMARY_TIME": "23:05",
			},
			model{"claude", "claude-sonnet-5-6", "https://proxy.example.com/claude", "from-a-file", 0, 23*time.Hour + 5*time.Minute},
		},
		"a local server without a key": {
			map[string]string{"API_AI_PROVIDER": "openai_compatible", "API_AI_MODEL": "local", "API_AI_BASE_URL": "http://10.0.0.5:11434/v1"},
			model{"openai_compatible", "local", "http://10.0.0.5:11434/v1", "", 1_000_000, 8 * time.Hour},
		},
	} {
		env := complete()
		maps.Copy(env, tc.env)
		got, err := load(env)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		have := model{got.AI.Provider, got.AI.Model, got.AI.BaseURL, got.AI.Key.Reveal(), got.AI.DailyTokenBudget, got.SummaryTime}
		if diff := cmp.Diff(tc.want, have); diff != "" {
			t.Errorf("%s:\n%s", name, diff)
		}
		if tc.want.Key != "" && strings.Contains(fmt.Sprintf("%v %+v", got, got.AI), tc.want.Key) {
			t.Errorf("%s: the key is printed", name)
		}
	}
}

func TestLoadServiceRefusesModelSettings(t *testing.T) {
	t.Parallel()
	claude := map[string]string{"API_AI_PROVIDER": "claude", "API_AI_API_KEY": "sk-1"}
	open := map[string]string{"API_AI_PROVIDER": "openai_compatible", "API_AI_MODEL": "m", "API_AI_BASE_URL": "https://llm.example.com/v1"}
	for _, tc := range []struct {
		base   map[string]string
		change map[string]string
		names  string
	}{
		{claude, map[string]string{"API_AI_PROVIDER": "openai"}, "API_AI_PROVIDER"},
		{claude, map[string]string{"API_AI_API_KEY": ""}, "API_AI_API_KEY"},
		{claude, map[string]string{"API_AI_API_KEY_FILE": "/does/not/matter"}, "API_AI_API_KEY"},
		{claude, map[string]string{"API_AI_BASE_URL": "ftp://llm.example.com"}, "API_AI_BASE_URL"},
		{claude, map[string]string{"API_AI_BASE_URL": "https://user:hunter2@llm.example.com"}, "API_AI_BASE_URL"}, //nolint:gosec // Made up.
		{claude, map[string]string{"API_AI_DAILY_TOKEN_BUDGET": "-1"}, "API_AI_DAILY_TOKEN_BUDGET"},
		{claude, map[string]string{"API_AI_DAILY_TOKEN_BUDGET": "many"}, "API_AI_DAILY_TOKEN_BUDGET"},
		{claude, map[string]string{"API_SUMMARY_TIME": "8:00"}, "API_SUMMARY_TIME"},
		{claude, map[string]string{"API_SUMMARY_TIME": "24:00"}, "API_SUMMARY_TIME"},
		{open, map[string]string{"API_AI_MODEL": ""}, "API_AI_MODEL"},
		{open, map[string]string{"API_AI_BASE_URL": ""}, "API_AI_BASE_URL"},
	} {
		env := complete()
		maps.Copy(env, tc.base)
		maps.Copy(env, tc.change)
		_, err := load(env)
		if err == nil || !strings.Contains(err.Error(), tc.names) || strings.Contains(err.Error(), "hunter2") {
			t.Errorf("%v: error = %v, want one that names %s", tc.change, err, tc.names)
		}
	}
}

func TestLoadServiceMonitor(t *testing.T) {
	t.Parallel()
	const address = "https://uptime.example.com/api/push/hunter2?status=up&msg=OK"
	file := filepath.Join(t.TempDir(), "monitor")
	if err := os.WriteFile(file, []byte(address+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, tc := range map[string]struct {
		env     map[string]string
		want    string
		refused bool
	}{
		"off":            {},
		"value":          {env: map[string]string{"API_MONITOR_URL": address}, want: address},
		"file":           {env: map[string]string{"API_MONITOR_URL_FILE": file}, want: address},
		"both":           {env: map[string]string{"API_MONITOR_URL": address, "API_MONITOR_URL_FILE": file}, refused: true},
		"another scheme": {env: map[string]string{"API_MONITOR_URL": "ftp://uptime.example.com/hunter2"}, refused: true},
		"no host":        {env: map[string]string{"API_MONITOR_URL": "hunter2"}, refused: true},
		"not an address": {env: map[string]string{"API_MONITOR_URL": "https://uptime.example.com/hunter2\x7f"}, refused: true},
	} {
		env := complete()
		maps.Copy(env, tc.env)
		got, err := load(env)
		if tc.refused {
			if err == nil || !strings.Contains(err.Error(), "API_MONITOR_URL") || strings.Contains(err.Error(), "hunter2") {
				t.Errorf("%s: error = %v", name, err)
			}
			continue
		}
		if err != nil || got.MonitorURL.Reveal() != tc.want || strings.Contains(fmt.Sprintf("%v %+v", got, got), "uptime.example.com") {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestProviderPresentation(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ issuer, icon, kind string }{
		{"accounts.google.com", "", "google"}, {"appleid.apple.com", "", "apple"}, {"login.microsoftonline.com/tenant/v2.0", "", "microsoft"}, {"accounts.google.com.invalid", "", "oidc"}, {"accounts.google.com/path", "", "oidc"}, {"login.microsoftonline.com.invalid/t", "", "oidc"}, {"id.example.com/realms/x", "keycloak", "keycloak"}, {"accounts.google.com", "keycloak", ""}, {"id.example.com", "invalid", ""},
	} {
		t.Run(tc.issuer+tc.icon, func(t *testing.T) {
			t.Parallel()
			env := complete()
			env["API_OIDC_NAME"] = " Example "
			env["API_OIDC_ISSUER"] = "https://" + tc.issuer
			env["API_OIDC_ICON"] = tc.icon
			got, err := load(env)
			if tc.kind == "" {
				if err == nil || !strings.Contains(err.Error(), "API_OIDC_ICON") {
					t.Errorf("want an icon error, got %v", err)
				}
				return
			}
			if err != nil || got.OIDCKind != tc.kind || got.OIDCName != "Example" {
				t.Errorf("kind %q, name %q, error %v", got.OIDCKind, got.OIDCName, err)
			}
		})
	}
}

func TestSMTP(t *testing.T) {
	t.Parallel()
	env := complete()
	env["API_SMTP_HOST"] = "relay.example.org"
	env["API_SMTP_FROM"] = "notify@example.org"
	got, err := load(env)
	if err != nil || got.SMTP.Port != "587" || got.SMTP.TLS != "starttls" || got.SMTP.From.Name != "Alert Board" {
		t.Fatalf("incorrect defaults: %v", err)
	}
	for _, tc := range []struct{ name, value string }{
		{"HOST", ""}, {"HOST", "relay:25"}, {"PORT", "0"}, {"PORT", "65536"}, {"PORT", "invalid"}, {"TLS", "none"}, {"USER", "alone"}, {"PASSWORD", "alone"}, {"PASSWORD_FILE", "/missing/private"}, {"FROM", ""}, {"FROM", "A <a@example.org>, B <b@example.org>"}, {"FROM", "A\nB <a@example.org>"}, {"FROM", "=?UTF-8?Q?bad=0Aname?= <a@example.org>"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			values := maps.Clone(env)
			values["API_SMTP_"+tc.name] = tc.value
			_, err := load(values)
			if err == nil || !strings.Contains(err.Error(), "API_SMTP_") || len(tc.value) > 2 && strings.Contains(err.Error(), tc.value) {
				t.Fatal("expected a safe SMTP settings error")
			}
		})
	}
	file := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(file, []byte("sample\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	settings := maps.Clone(env)
	settings["API_SMTP_PASSWORD_FILE"] = file
	settings["API_SMTP_USER"] = "test"
	settings["API_SMTP_TLS"] = "tls"
	settings["API_SMTP_PORT"] = "465"
	settings["API_SMTP_FROM"] = "Büro <notify@example.org>"
	got, err = load(settings)
	if err != nil || got.SMTP.Password != "sample" || got.SMTP.From.Name != "Büro" {
		t.Fatal("file configuration failed")
	}
	settings["API_SMTP_PASSWORD"] = "duplicate"
	if _, err := load(settings); err == nil {
		t.Fatal("accepted two password sources")
	}
}
