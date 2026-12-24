// SPDX-License-Identifier: Elastic-2.0

package github_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"github.com/google/go-cmp/cmp"

	"github.com/ostendorf-cloud/alert-board/internal/github"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// recorded is one request that reached the fake GitHub.
type recorded struct {
	method, path, bearer, body string
}

type fake struct {
	mu       sync.Mutex
	requests []recorded
	answer   func(w http.ResponseWriter, r *http.Request)
}

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.requests = append(f.requests, recorded{r.Method, r.URL.Path, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "), string(body)})
	f.mu.Unlock()
	f.answer(w, r)
}

func start(t *testing.T, answer func(http.ResponseWriter, *http.Request)) (*github.Client, *fake, *rsa.PrivateKey, time.Time) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	f := &fake{answer: answer}
	server := httptest.NewServer(f)
	t.Cleanup(server.Close)
	now := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	c := github.New(github.Options{
		Settings: github.Settings{Slug: "board", ClientID: "Iv1.example", ClientSecret: "client-s3cret", Key: key},
		WebURL:   server.URL, APIURL: server.URL, Now: func() time.Time { return now },
	})
	return c, f, key, now
}

func repository(w http.ResponseWriter, r *http.Request) {
	switch {
	case strings.HasSuffix(r.URL.Path, "/access_tokens"):
		_, _ = io.WriteString(w, `{"token":"ghs_installation"}`)
	case r.URL.Path == "/installation/repositories":
		_, _ = io.WriteString(w, `{"repositories":[{"id":7,"full_name":"example/shop"}]}`)
	case strings.HasSuffix(r.URL.Path, "/installation"):
		_, _ = io.WriteString(w, `{"id":3}`)
	case strings.HasSuffix(r.URL.Path, "/permission"):
		_, _ = io.WriteString(w, `{"permission":"write"}`)
	default:
		w.WriteHeader(http.StatusNotFound)
	}
}

func TestAccessProvesTheAppAndLimitsTheToken(t *testing.T) {
	t.Parallel()
	c, f, key, now := start(t, repository)
	got, err := c.Access(t.Context(), "example/shop", "ada")
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(github.Repository{ID: 7, InstallationID: 3, Name: "example/shop"}, got); diff != "" {
		t.Errorf("repository:\n%s", diff)
	}

	parsed, err := jwt.ParseSigned(f.requests[0].bearer, []jose.SignatureAlgorithm{jose.RS256})
	if err != nil {
		t.Fatal(err)
	}
	var claims jwt.Claims
	if err := parsed.Claims(&key.PublicKey, &claims); err != nil {
		t.Fatalf("the signature: %v", err)
	}
	if claims.Issuer != "Iv1.example" || !claims.IssuedAt.Time().Equal(now.Add(-time.Minute)) || !claims.Expiry.Time().Equal(now.Add(9*time.Minute)) {
		t.Errorf("claims = %+v", claims)
	}

	var limits map[string]any
	if err := json.Unmarshal([]byte(f.requests[1].body), &limits); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"repositories": []any{"shop"}, "permissions": map[string]any{"issues": "write", "metadata": "read"}}
	if diff := cmp.Diff(want, limits); diff != "" {
		t.Errorf("the token request:\n%s", diff)
	}

	if _, token, err := c.Open(t.Context(), 3, 7); err != nil || token.Reveal() != "ghs_installation" {
		t.Fatalf("Open: %v", err)
	}
	if _, _, err := c.Open(t.Context(), 3, 8); !errors.Is(err, github.ErrNotAvailable) {
		t.Errorf("another repository ID: %v", err)
	}
}

func TestNoRedirectAndNoSecretInAnError(t *testing.T) {
	t.Parallel()
	var elsewhere sync.Once
	followed := false
	c, f, _, _ := start(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/elsewhere" {
			elsewhere.Do(func() { followed = true })
			return
		}
		if strings.HasSuffix(r.URL.Path, "/issues") {
			w.Header().Set("Location", "/elsewhere")
			w.WriteHeader(http.StatusTemporaryRedirect)
		} else {
			w.WriteHeader(http.StatusInternalServerError)
		}
		// An answer that repeats what it got must not reach an error.
		_, _ = io.WriteString(w, r.Header.Get("Authorization")+" client-s3cret a-code") //nolint:gosec // A test of what is done with it.
	})

	_, issueErr := c.CreateIssue(t.Context(), secret.String("ghs_installation"), "example/shop", "a title", "a text")
	if !errors.Is(issueErr, github.ErrUnclear) || followed {
		t.Errorf("redirect: followed %v, %v", followed, issueErr)
	}
	_, accessErr := c.Access(t.Context(), "example/shop", "ada")
	_, loginErr := c.Login(t.Context(), "a-code", "verifier", "https://api.example.com/v1/github/callback")
	for _, err := range []error{issueErr, accessErr, loginErr} {
		if err == nil {
			t.Error("no error")
			continue
		}
		for _, leak := range []string{"ghs_installation", "client-s3cret", "a-code", "a title", f.requests[1].bearer} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("the error holds %q: %v", leak, err)
			}
		}
	}
}
