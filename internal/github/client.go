// SPDX-License-Identifier: Elastic-2.0

// Package github talks to github.com as one GitHub App: it signs a person in once, checks what they
// may do with a repository and creates issues. It keeps no token. No error holds a token, the key
// or text of an answer.
package github

import (
	"bytes"
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
	"golang.org/x/oauth2"

	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// The addresses of GitHub. They are constants, so no input decides which host is called.
const (
	webURL = "https://github.com"
	apiURL = "https://api.github.com"
)

const (
	// requestTimeout bounds one call.
	requestTimeout = 10 * time.Second
	// maxAnswer is the most the client reads of one answer.
	maxAnswer = 1 << 20
)

// Settings are the credentials of the GitHub App. The zero value means that there is none.
type Settings struct {
	// Slug is the name of the App in its address.
	Slug         string
	ClientID     string
	ClientSecret secret.String
	Key          *rsa.PrivateKey
}

// ParseKey reads an RSA private key in PEM form, PKCS #1 or #8. The error never quotes the key.
func ParseKey(value secret.String) (*rsa.PrivateKey, error) {
	invalid := errors.New("want an RSA private key in PEM form")
	block, _ := pem.Decode([]byte(value.Reveal()))
	if block == nil {
		return nil, invalid
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, invalid
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, invalid
	}
	return key, nil
}

var (
	// ErrNotAvailable says that the App is not installed on the repository or that the person has
	// no write access. The two are not told apart.
	ErrNotAvailable = errors.New("the repository is not available")
	// ErrUnclear says that GitHub did not answer clearly, so the issue may exist.
	ErrUnclear = errors.New("GitHub did not answer clearly")
)

// StatusError is an answer with an unexpected status. It holds no text of the answer.
type StatusError struct {
	what   string
	Status int
	// Limited says that GitHub limits the requests.
	Limited bool
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("GitHub answered %d to %s", e.Status, e.what)
}

// Repository is a repository that the App may write issues in.
type Repository struct {
	ID             int64
	InstallationID int64
	// Name is the current owner/name.
	Name string
}

// Issue is a created issue.
type Issue struct {
	Number int64
	URL    string
}

// Options are the inputs of a Client.
type Options struct {
	Settings Settings
	// WebURL and APIURL replace the addresses of GitHub. Only tests set them.
	WebURL string
	APIURL string
	// Transport and Now are for tests.
	Transport http.RoundTripper
	Now       func() time.Time
}

// Client talks to GitHub as one App. It is safe for concurrent use.
type Client struct {
	app  Settings
	web  string
	api  string
	http *http.Client
	now  func() time.Time
}

// New returns a Client.
func New(o Options) *Client {
	if o.WebURL == "" {
		o.WebURL = webURL
	}
	if o.APIURL == "" {
		o.APIURL = apiURL
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	return &Client{
		app: o.Settings, web: o.WebURL, api: o.APIURL, now: o.Now,
		http: &http.Client{
			Transport: o.Transport,
			Timeout:   requestTimeout,
			// A redirect would carry a token to another address.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}
}

// InstallURL is the page on which a person installs the App on their repositories.
func (c *Client) InstallURL() string {
	return c.web + "/apps/" + url.PathEscape(c.app.Slug) + "/installations/new"
}

func (c *Client) oauth(redirectURL string) *oauth2.Config {
	return &oauth2.Config{
		ClientID: c.app.ClientID, ClientSecret: c.app.ClientSecret.Reveal(), RedirectURL: redirectURL,
		Endpoint: oauth2.Endpoint{
			AuthURL: c.web + "/login/oauth/authorize", TokenURL: c.web + "/login/oauth/access_token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
	}
}

// AuthorizeURL is the page on which a person confirms who they are.
func (c *Client) AuthorizeURL(state, verifier, redirectURL string) string {
	return c.oauth(redirectURL).AuthCodeURL(state, oauth2.S256ChallengeOption(verifier))
}

// Login returns the account of the person who came back with code. The token of the person is used
// for this one call and then dropped.
func (c *Client) Login(ctx context.Context, code, verifier, redirectURL string) (string, error) {
	token, err := c.oauth(redirectURL).Exchange(context.WithValue(ctx, oauth2.HTTPClient, c.http), code, oauth2.VerifierOption(verifier))
	if err != nil {
		// The error of the exchange can hold the answer of GitHub.
		return "", errors.New("GitHub refused the code")
	}
	var user struct {
		Login string `json:"login"`
	}
	if err := c.call(ctx, http.MethodGet, "/user", token.AccessToken, nil, &user, "the account"); err != nil {
		return "", err
	}
	if user.Login == "" {
		return "", errors.New("GitHub named no account")
	}
	return user.Login, nil
}

// appToken proves to be the App, for at most nine minutes.
func (c *Client) appToken() (string, error) {
	signer, err := jose.NewSigner(jose.SigningKey{Algorithm: jose.RS256, Key: c.app.Key}, (&jose.SignerOptions{}).WithType("JWT"))
	if err != nil {
		return "", errors.New("cannot sign the token of the GitHub App")
	}
	now := c.now()
	signed, err := jwt.Signed(signer).Claims(jwt.Claims{
		Issuer: c.app.ClientID,
		// GitHub refuses a time in its future, so the clock may be a minute ahead.
		IssuedAt: jwt.NewNumericDate(now.Add(-time.Minute)),
		Expiry:   jwt.NewNumericDate(now.Add(9 * time.Minute)),
	}).Serialize()
	if err != nil {
		return "", errors.New("cannot sign the token of the GitHub App")
	}
	return signed, nil
}

// installationToken returns a token of an installation that may only write issues of the
// repositories that limit names.
func (c *Client) installationToken(ctx context.Context, installationID int64, limit map[string]any) (string, error) {
	app, err := c.appToken()
	if err != nil {
		return "", err
	}
	limit["permissions"] = map[string]string{"issues": "write", "metadata": "read"}
	var out struct {
		Token string `json:"token"`
	}
	path := "/app/installations/" + strconv.FormatInt(installationID, 10) + "/access_tokens"
	if err := c.call(ctx, http.MethodPost, path, app, limit, &out, "the request for a token"); err != nil {
		return "", err
	}
	if out.Token == "" {
		return "", errors.New("GitHub gave no token")
	}
	return out.Token, nil
}

func repoPath(name string) string {
	owner, repo, _ := strings.Cut(name, "/")
	return "/repos/" + url.PathEscape(owner) + "/" + url.PathEscape(repo)
}

// reached lists the repositories of a limited token and returns the one that match picks.
func (c *Client) reached(ctx context.Context, token string, installationID int64, match func(id int64, name string) bool) (Repository, error) {
	var out struct {
		Repositories []struct {
			ID       int64  `json:"id"`
			FullName string `json:"full_name"`
		} `json:"repositories"`
	}
	if err := c.call(ctx, http.MethodGet, "/installation/repositories", token, nil, &out, "the repositories of the installation"); err != nil {
		return Repository{}, err
	}
	for _, r := range out.Repositories {
		if match(r.ID, r.FullName) {
			return Repository{ID: r.ID, InstallationID: installationID, Name: r.FullName}, nil
		}
	}
	return Repository{}, ErrNotAvailable
}

// refused turns an answer that says no into ErrNotAvailable.
func refused(err error) error {
	var status *StatusError
	if errors.As(err, &status) && !status.Limited {
		switch status.Status {
		case http.StatusMovedPermanently, http.StatusForbidden, http.StatusNotFound, http.StatusUnprocessableEntity:
			return ErrNotAvailable
		}
	}
	return err
}

// Access returns the repository name when the App is installed on it and login may write to it.
func (c *Client) Access(ctx context.Context, name, login string) (Repository, error) {
	app, err := c.appToken()
	if err != nil {
		return Repository{}, err
	}
	var installation struct {
		ID int64 `json:"id"`
	}
	if err := c.call(ctx, http.MethodGet, repoPath(name)+"/installation", app, nil, &installation, "the installation of the App"); err != nil {
		return Repository{}, refused(err)
	}
	_, short, _ := strings.Cut(name, "/")
	token, err := c.installationToken(ctx, installation.ID, map[string]any{"repositories": []string{short}})
	if err != nil {
		return Repository{}, refused(err)
	}
	var out struct {
		Permission string `json:"permission"`
	}
	path := repoPath(name) + "/collaborators/" + url.PathEscape(login) + "/permission"
	if err := c.call(ctx, http.MethodGet, path, token, nil, &out, "the permission of the account"); err != nil {
		return Repository{}, refused(err)
	}
	if out.Permission != "admin" && out.Permission != "write" {
		return Repository{}, ErrNotAvailable
	}
	repo, err := c.reached(ctx, token, installation.ID, func(_ int64, full string) bool { return strings.EqualFold(full, name) })
	return repo, refused(err)
}

// Open returns a token for the repository with this ID and its current name. A repository that took
// over an old name has another ID, so it is not reached.
func (c *Client) Open(ctx context.Context, installationID, repositoryID int64) (Repository, secret.String, error) {
	token, err := c.installationToken(ctx, installationID, map[string]any{"repository_ids": []int64{repositoryID}})
	if err != nil {
		return Repository{}, "", refused(err)
	}
	repo, err := c.reached(ctx, token, installationID, func(id int64, _ string) bool { return id == repositoryID })
	if err != nil {
		return Repository{}, "", refused(err)
	}
	return repo, secret.String(token), nil
}

// CreateIssue creates one issue and never repeats the call. A *StatusError of the class 4xx means
// that no issue exists, ErrUnclear that it may exist.
func (c *Client) CreateIssue(ctx context.Context, token secret.String, repository, title, body string) (Issue, error) {
	var out struct {
		Number  int64  `json:"number"`
		HTMLURL string `json:"html_url"`
	}
	err := c.call(ctx, http.MethodPost, repoPath(repository)+"/issues", token.Reveal(),
		map[string]string{"title": title, "body": body}, &out, "the new issue")
	var status *StatusError
	if errors.As(err, &status) && status.Status >= 400 && status.Status < 500 {
		return Issue{}, err
	}
	if err != nil {
		return Issue{}, fmt.Errorf("%w: %w", ErrUnclear, err)
	}
	if u, err := url.Parse(out.HTMLURL); err != nil || u.Scheme != "https" || u.Host == "" || out.Number <= 0 {
		return Issue{}, fmt.Errorf("%w: the answer names no issue", ErrUnclear)
	}
	return Issue{Number: out.Number, URL: out.HTMLURL}, nil
}

// call makes one request to the API and reads a JSON answer into into.
func (c *Client) call(ctx context.Context, method, path, bearer string, body, into any, what string) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode %s: %w", what, err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.api+path, reader)
	if err != nil {
		return fmt.Errorf("build the request for %s", what)
	}
	req.Header.Set("Authorization", "Bearer "+bearer)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "alert-board")
	resp, err := c.http.Do(req) //nolint:gosec // The host is a constant; the path holds escaped names.
	if err != nil {
		// The error of the client holds the address, which names the repository.
		return fmt.Errorf("GitHub does not answer %s", what)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return &StatusError{
			what: what, Status: resp.StatusCode,
			Limited: resp.StatusCode == http.StatusTooManyRequests ||
				(resp.StatusCode == http.StatusForbidden && (resp.Header.Get("Retry-After") != "" || resp.Header.Get("X-RateLimit-Remaining") == "0")),
		}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer+1))
	if err != nil {
		return fmt.Errorf("read %s", what)
	}
	if len(raw) > maxAnswer {
		return fmt.Errorf("the answer to %s is too large", what)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("GitHub sent no JSON for %s", what)
	}
	return nil
}
