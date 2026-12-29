// SPDX-License-Identifier: Elastic-2.0

// Package auth runs the shared accounts of the library accounts-go for the board: the sign-in with
// OpenID Connect, the web session, the personal keys and the API tokens. No error of this package
// holds the client secret, a code or a token.
package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	accounts "github.com/ostendorf-cloud/accounts-go"
	"golang.org/x/oauth2"

	"github.com/ostendorf-cloud/alert-board/internal/account"
	"github.com/ostendorf-cloud/alert-board/internal/address"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/product"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
	"github.com/ostendorf-cloud/alert-board/internal/token"
)

const (
	// httpTimeout bounds every call to the provider.
	httpTimeout = 10 * time.Second
	// ProviderID names the one OpenID provider in the addresses of the API.
	ProviderID = "sso"
	// CallbackPath is the path of the redirect address at the provider, on the address of the web app.
	CallbackPath = "/v1/oidc/" + ProviderID + "/callback"
	// CSRFHeader carries the value of the CSRF cookie on every writing request of the web app.
	CSRFHeader = "X-CSRF-Token"

	// totpKeyVersion names the one key that seals the secrets of authenticator apps.
	totpKeyVersion = "initial"
	// maxKeys is the most personal keys of one person that are not revoked.
	maxKeys = 20
	// sessionLength is the length of a session token.
	sessionLength = 43
)

// ErrUnauthenticated says that there is no valid session, key or token.
var ErrUnauthenticated = errors.New("not signed in")

// Options are the inputs of a Service.
type Options struct {
	Mail         *accounts.MailConfig
	Pool         *pgxpool.Pool
	Logger       *slog.Logger
	Issuer       string
	ClientID     string
	ClientSecret secret.String
	// ProviderName is the text on the sign-in button.
	ProviderName string
	ProviderKind string
	// AllowedEmails are the verified addresses that may use the service.
	AllowedEmails []string
	// AppURL is the origin of the web app, which also serves the accounts. Plain HTTP is for a
	// loopback address only.
	AppURL string
	// RelyingParty is the domain that passkeys belong to. The default is the host of AppURL.
	RelyingParty string
	// TOTPKey seals the secrets of authenticator apps. It has 32 bytes.
	TOTPKey    []byte
	SessionTTL time.Duration
	// TrustedProxyHeader names the header with the address of the client.
	TrustedProxyHeader string
	Now                func() time.Time
	Client             *http.Client
}

// Service holds the sign-in, the sessions, the keys and the tokens.
type Service struct {
	http.Handler
	o         Options
	allowed   []string
	secure    bool
	accounts  *accounts.Service
	store     store
	deletions *account.Deletions
	wake      chan struct{}

	attempts, providerCalls *Limiter

	mu       sync.Mutex
	provider *oidc.Provider
}

type clock func() time.Time

func (c clock) Now() time.Time { return c() }

// New builds a Service. It does not call the provider: the first sign-in does.
func New(o Options) (*Service, error) {
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Logger == nil {
		o.Logger = slog.Default()
	}
	if o.Client == nil {
		o.Client = &http.Client{Timeout: httpTimeout}
	}
	// A redirect of the token endpoint would carry the client secret to another host.
	client := *o.Client
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	o.Client = &client
	app, err := url.Parse(o.AppURL)
	if err != nil {
		return nil, errors.New("the address of the web app is not valid")
	}
	s := &Service{
		o: o, secure: app.Scheme == "https", wake: make(chan struct{}, 1),
		attempts: NewLimiter(20, time.Minute, o.Now), providerCalls: NewLimiter(60, time.Minute, o.Now),
	}
	for _, e := range o.AllowedEmails {
		s.allowed = append(s.allowed, address.Key(e))
	}
	backend, err := db.Accounts.NewPostgres(o.Pool)
	if err != nil {
		return nil, fmt.Errorf("open the account storage: %w", err)
	}
	full, ok := backend.(backendStore)
	if !ok {
		return nil, errors.New("the account storage is incomplete")
	}
	s.store = store{backendStore: full, factors: s.firstFactors}
	s.deletions = account.NewDeletions(o.Pool, o.Logger, o.Mail != nil)
	if s.accounts, err = s.service(app.Hostname()); err != nil {
		return nil, fmt.Errorf("configure the accounts: %w", err)
	}
	shared, err := s.accounts.Handler(o.AppURL, s.SessionCookieName(), s.cookieName("csrf"))
	if err != nil {
		return nil, fmt.Errorf("build the account routes: %w", err)
	}
	s.Handler = s.routes(shared)
	return s, nil
}

func (s *Service) service(host string) (*accounts.Service, error) {
	svc, err := accounts.NewWithTOTP(s.config(s.store), s.totp())
	if err != nil {
		return nil, err
	}
	// Browsers offer passkeys only over HTTPS and only to a domain.
	if s.passkeys() {
		svc, err = svc.WithPasskeys(accounts.PasskeyConfig{
			RPID: relyingParty(s.o.RelyingParty, host), DisplayName: product.DisplayName,
			CookieName: s.cookieName("passkey"), Origins: []string{s.o.AppURL},
		})
		if err != nil {
			return nil, fmt.Errorf("passkeys: %w", err)
		}
	}
	svc, err = svc.WithProfiles(func(_ context.Context, viewer accounts.Account, target uuid.UUID) bool { return viewer.ID == target })
	if err != nil {
		return nil, fmt.Errorf("profiles: %w", err)
	}
	svc, err = svc.WithAPIKeys(accounts.APIKeyConfig{
		Prefix: token.PrefixPersonal, Limit: maxKeys,
		Create: func(_ context.Context, _ accounts.Account, scope string, _ *time.Time) bool {
			return scope == ScopeRead
		},
		Use: func(_ context.Context, _ accounts.Account, k accounts.APIKey, channel, permission string) bool {
			return (channel == ChannelREST || channel == ChannelMCP) && permission == ScopeRead && k.Scope == ScopeRead
		},
	})
	if err != nil {
		return nil, fmt.Errorf("personal keys: %w", err)
	}
	if s.o.Mail != nil {
		svc, err = svc.WithMail(*s.o.Mail)
		if err != nil {
			return nil, fmt.Errorf("account mail: %w", err)
		}
	}
	svc, err = svc.WithDeletion(accounts.DeletionConfig{Check: s.deletions.Check, Cleanup: s.deletions.Cleanup})
	if err != nil {
		return nil, fmt.Errorf("deletion: %w", err)
	}
	// Only the provider proves an address, so only its sign-in creates an account.
	return svc.WithSignInPolicy(accounts.SignInPolicy{DisableSignup: true})
}

func (s *Service) config(st accounts.Store) accounts.Config {
	return accounts.Config{
		Store: st, Clock: clock(s.o.Now), Lifetime: s.o.SessionTTL,
		Admit: func(_ context.Context, a accounts.Account) bool { return s.Allowed(a.Email) },
		Allow: func(ctx context.Context, _ string) bool {
			ok, _ := s.attempts.Allow(clientFrom(ctx))
			return ok
		},
	}
}

func (s *Service) totp() accounts.TOTPConfig {
	return accounts.TOTPConfig{Issuer: product.DisplayName, CurrentVersion: totpKeyVersion, Key: func(version string) []byte {
		if version != totpKeyVersion {
			return nil
		}
		return s.o.TOTPKey
	}}
}

func (s *Service) passkeys() bool {
	u, err := url.Parse(s.o.AppURL)
	return err == nil && u.Scheme == "https" && isDomain(u.Hostname())
}

func (s *Service) firstFactors() accounts.FirstFactors {
	return accounts.FirstFactors{Password: true, Passkey: s.passkeys(), Issuers: func(time.Time) []string { return []string{s.o.Issuer} }}
}

func relyingParty(configured, host string) string {
	if configured != "" {
		return configured
	}
	return host
}

// Allowed reports whether an address is on the list.
func (s *Service) Allowed(email string) bool {
	return email != "" && slices.Contains(s.allowed, address.Key(email))
}

type clientKey struct{}

func clientFrom(ctx context.Context) string {
	key, _ := ctx.Value(clientKey{}).(string)
	return key
}

func (s *Service) discover(ctx context.Context) (*oidc.Provider, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.provider != nil {
		return s.provider, nil
	}
	// The provider outlives the request, and it keeps the context for its keys.
	p, err := oidc.NewProvider(oidc.ClientContext(context.WithoutCancel(ctx), s.o.Client), s.o.Issuer)
	if err != nil {
		return nil, fmt.Errorf("read the configuration of the OpenID provider: %w", err)
	}
	s.provider = p
	return p, nil
}

func (s *Service) oauth(p *oidc.Provider) *oauth2.Config {
	return &oauth2.Config{
		ClientID: s.o.ClientID, ClientSecret: s.o.ClientSecret.Reveal(), Endpoint: p.Endpoint(),
		RedirectURL: s.o.AppURL + CallbackPath, Scopes: []string{oidc.ScopeOpenID, "profile", "email"},
	}
}

func (s *Service) cookieName(kind string) string {
	name := "alert-board_" + kind
	if s.secure {
		return "__Host-" + name
	}
	return name
}

// SessionCookieName is the name of the session cookie.
func (s *Service) SessionCookieName() string { return s.cookieName("account") }

// setCookie sets a cookie that scripts cannot read. A maxAge of zero or less removes it.
func (s *Service) setCookie(w http.ResponseWriter, kind, value string, maxAge time.Duration) {
	c := &http.Cookie{ //nolint:gosec // Secure is off only for plain HTTP on a loopback address, which the configuration checks.
		Name: s.cookieName(kind), Value: value, Path: "/", HttpOnly: kind != "csrf", Secure: s.secure, SameSite: http.SameSiteLaxMode,
	}
	if maxAge <= 0 {
		c.MaxAge = -1
	} else {
		c.MaxAge = int(maxAge / time.Second)
		c.Expires = s.o.Now().Add(maxAge).UTC()
	}
	http.SetCookie(w, c)
}

// ClearObsoleteCookies removes the cookies of the version before the shared accounts.
func (s *Service) ClearObsoleteCookies(w http.ResponseWriter, r *http.Request) {
	for _, c := range r.Cookies() {
		name := strings.TrimPrefix(c.Name, "__Host-")
		if name != "alert-board_session" && !strings.HasPrefix(name, "alert-board_login_") {
			continue
		}
		http.SetCookie(w, &http.Cookie{ //nolint:gosec // It removes the cookie, with the attributes it was set with.
			Name: c.Name, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(c.Name, "__Host-"), SameSite: http.SameSiteLaxMode, MaxAge: -1,
		})
	}
}

// User is a signed-in person.
type User struct {
	ID        uuid.UUID
	Email     string
	Name      string
	SessionID uuid.UUID
	csrfHash  []byte
}

// ValidCSRF reports whether a request carries the CSRF value of the session.
func (u User) ValidCSRF(r *http.Request) bool {
	values := r.Header.Values(CSRFHeader)
	return len(values) == 1 && len(u.csrfHash) > 0 && subtle.ConstantTimeCompare(token.Hash(values[0]), u.csrfHash) == 1
}

// sessionToken reads the session cookie. Two of them cannot come from this server.
func (s *Service) sessionToken(r *http.Request) string {
	cookies := r.CookiesNamed(s.SessionCookieName())
	if len(cookies) != 1 || len(cookies[0].Value) != sessionLength {
		return ""
	}
	return cookies[0].Value
}

// Authenticate finds the person of a request. The list of allowed addresses is checked every time,
// so a person taken off it is out at once.
func (s *Service) Authenticate(r *http.Request) (User, error) {
	value := s.sessionToken(r)
	if value == "" {
		return User{}, ErrUnauthenticated
	}
	ctx, now, q := r.Context(), s.o.Now(), sqlcgen.New(s.o.Pool)
	row, err := q.GetSession(ctx, sqlcgen.GetSessionParams{TokenHash: token.Hash(value), Now: now})
	if db.IsNoRows(err) {
		return User{}, ErrUnauthenticated
	}
	if err != nil {
		return User{}, fmt.Errorf("find the session: %w", err)
	}
	if !s.Allowed(row.Email) {
		if err := q.RevokeSession(ctx, sqlcgen.RevokeSessionParams{ID: row.ID, Now: now}); err != nil {
			return User{}, fmt.Errorf("end the session: %w", err)
		}
		return User{}, ErrUnauthenticated
	}
	return User{ID: row.AccountID, Email: row.Email, Name: row.Name, SessionID: row.ID, csrfHash: row.CsrfHash}, nil
}

// Impact returns what the deletion of an account does to the organizations of the person.
func (s *Service) Impact(ctx context.Context, id uuid.UUID) ([]account.Affected, bool, error) {
	return s.deletions.Impact(ctx, id)
}

// Export returns what is stored about a person.
func (s *Service) Export(ctx context.Context, id uuid.UUID) (account.Export, error) {
	return account.Read(ctx, s.o.Pool, s.accounts, id)
}

// isDomain reports whether a host is a name and no address, which is all that a passkey can belong to.
func isDomain(host string) bool { return host != "" && net.ParseIP(host) == nil }
