// SPDX-License-Identifier: Elastic-2.0

package config_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func block(kind string, der []byte) string {
	return string(pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}))
}

func pkcs8(t *testing.T, key any) string {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return block("PRIVATE KEY", der)
}

func TestLoadServiceGitHubApp(t *testing.T) {
	t.Parallel()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	pkcs1 := block("RSA PRIVATE KEY", x509.MarshalPKCS1PrivateKey(key))
	file := filepath.Join(t.TempDir(), "key.pem")
	if err := os.WriteFile(file, []byte(pkcs1), 0o600); err != nil {
		t.Fatal(err)
	}
	app := map[string]string{
		"API_GITHUB_APP_SLUG": "alert-board-example", "API_GITHUB_APP_CLIENT_ID": "Iv1.example",
		"API_GITHUB_APP_CLIENT_SECRET": "s3cret", "API_GITHUB_APP_PRIVATE_KEY": pkcs1,
	}

	got, err := load(complete())
	if err != nil || got.GitHub.ClientID != "" {
		t.Fatalf("without the settings: %v", err)
	}
	for name, value := range map[string]map[string]string{
		"PKCS #1":     {},
		"PKCS #8":     {"API_GITHUB_APP_PRIVATE_KEY": pkcs8(t, key)},
		"from a file": {"API_GITHUB_APP_PRIVATE_KEY": "", "API_GITHUB_APP_PRIVATE_KEY_FILE": file},
	} {
		env := complete()
		maps.Copy(env, app)
		maps.Copy(env, value)
		got, err := load(env)
		if err != nil || !key.Equal(got.GitHub.Key) || got.GitHub.ClientSecret.Reveal() != "s3cret" || got.GitHub.Slug != "alert-board-example" {
			t.Errorf("%s: %v", name, err)
		}
	}

	_, edwards, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	// The body of the PEM block of every bad key, which no error may hold.
	const marker = "c2VjcmV0LWtleS1tYXRlcmlhbA"
	bad := map[string]map[string]string{
		"not PEM":    {"API_GITHUB_APP_PRIVATE_KEY": marker},
		"not a key":  {"API_GITHUB_APP_PRIVATE_KEY": "-----BEGIN PRIVATE KEY-----\n" + marker + "\n-----END PRIVATE KEY-----\n"},
		"not RSA":    {"API_GITHUB_APP_PRIVATE_KEY": pkcs8(t, edwards)},
		"a bad slug": {"API_GITHUB_APP_SLUG": "../x"},
	}
	for name := range app {
		bad["without "+name] = map[string]string{name: ""}
	}
	for name, change := range bad {
		env := complete()
		maps.Copy(env, app)
		maps.Copy(env, change)
		_, err := load(env)
		if err == nil || !strings.Contains(err.Error(), "API_GITHUB_APP_") || strings.Contains(err.Error(), marker) ||
			strings.Contains(err.Error(), "s3cret") || strings.Contains(err.Error(), "PRIVATE KEY-----") {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}
