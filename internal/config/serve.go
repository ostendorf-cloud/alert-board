// SPDX-License-Identifier: Elastic-2.0

package config

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/github"
	"github.com/ostendorf-cloud/alert-board/internal/seal"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
)

// The defaults of the settings of the service.
const (
	DefaultSessionTTL = 7 * 24 * time.Hour
	DefaultDBWait     = time.Minute

	// DefaultDailyTokenBudget is the most tokens of the model per organization and UTC day.
	DefaultDailyTokenBudget = 1_000_000
	// DefaultSummaryTime is the time of the day in UTC at which the daily summary is sent.
	DefaultSummaryTime = 8 * time.Hour
)

// Database holds what the migration and the server need to reach PostgreSQL.
type Database struct {
	RuntimeRole string // Read only by migrate.
	URL         secret.String
	// Wait is how long the start waits for the database.
	Wait time.Duration
}

// Service holds the settings that only the server needs.
type Service struct {
	SMTP     SMTP
	Database Database
	// PublicURL is the address of the API, without a path or a final slash.
	PublicURL string
	// AppURL is the address of the web app. It is the allowed origin, and it serves the accounts.
	AppURL string
	// AllowedHosts are the values of the Host header that are answered.
	AllowedHosts []string
	// OIDCName is the name of the provider on the sign-in button.
	OIDCName         string
	OIDCKind         string
	OIDCIssuer       string
	OIDCClientID     string
	OIDCClientSecret secret.String
	AllowedEmails    []string
	EncryptionKey    []byte
	// TOTPKey seals the secrets of the authenticator apps.
	TOTPKey []byte
	// RelyingParty is the domain that passkeys belong to. Empty means the host of AppURL.
	RelyingParty string
	SessionTTL   time.Duration
	// TrustedProxyHeader names the header with the address of the client, set by a proxy.
	TrustedProxyHeader string
	// AI configures the optional shared model.
	AI          operatorSettings
	ModelPolicy ModelPolicy
	// OwnDailyTokenBudget includes paid tests of unsaved models.
	OwnDailyTokenBudget int64
	// GitHub is the GitHub App that creates issues. The zero value means that there is none.
	GitHub github.Settings
	// SummaryTime is the time of the day in UTC at which the daily summary is sent.
	SummaryTime time.Duration
	// MonitorURL is the address outside that is called while the background jobs work. Empty means none.
	MonitorURL secret.String
}

type reader struct {
	getenv Getenv
	errs   []error
}

func (r *reader) value(name string) string {
	v, _ := r.getenv(Prefix + name)
	return v
}

func (r *reader) fail(name, format string, args ...any) {
	r.errs = append(r.errs, fmt.Errorf("%s%s: "+format, append([]any{Prefix, name}, args...)...))
}

func (r *reader) required(name string) string {
	v := r.value(name)
	if v == "" {
		r.fail(name, "is required")
	}
	return v
}

// secret reads a required secret from the variable or from the file that <name>_FILE names.
func (r *reader) secret(name string) secret.String {
	value := r.optionalSecret(name)
	if value == "" {
		r.fail(name, "is required")
	}
	return value
}

// key reads a required key of 32 bytes in base64.
func (r *reader) key(name string) []byte {
	value := r.secret(name)
	if value == "" {
		return nil
	}
	parsed, err := seal.ParseKey(value.Reveal())
	if err != nil {
		r.fail(name, "%v", err)
	}
	return parsed
}

// optionalSecret reads a secret that may be missing.
func (r *reader) optionalSecret(name string) secret.String {
	value, file := r.value(name), r.value(name+"_FILE")
	switch {
	case value != "" && file != "":
		r.fail(name, "set it or %s%s_FILE, not both", Prefix, name)
	case file != "":
		content, err := os.ReadFile(file) //nolint:gosec // The operator names the file.
		if err != nil {
			r.fail(name+"_FILE", "%v", err)
			break
		}
		value = strings.TrimRight(string(content), "\r\n")
	}
	return secret.String(value)
}

const (
	providerClaude           = "claude"
	providerOpenAICompatible = "openai_compatible"
)

type operatorSettings struct {
	Provider, Model, BaseURL string
	Key                      secret.String
	DailyTokenBudget         int64
}

func (r *reader) model() operatorSettings {
	s := operatorSettings{Provider: r.value("AI_PROVIDER"), Model: r.value("AI_MODEL"), BaseURL: r.value("AI_BASE_URL")}
	switch s.Provider {
	case "":
		return operatorSettings{}
	case providerClaude:
		s.Model = cmp.Or(s.Model, "claude-haiku-5-5")
		s.BaseURL = cmp.Or(s.BaseURL, "https://api.anthropic.com")
		s.Key = r.secret("AI_API_KEY")
	case providerOpenAICompatible:
		if s.Model == "" {
			r.fail("AI_MODEL", "is required for %s", s.Provider)
		}
		if s.BaseURL == "" {
			r.fail("AI_BASE_URL", "is required for %s", s.Provider)
		}
		s.Key = r.optionalSecret("AI_API_KEY")
	default:
		r.fail("AI_PROVIDER", "want %s, %s or nothing, got %q", providerClaude, providerOpenAICompatible, s.Provider)
		return operatorSettings{}
	}
	// The address can hold a password, so no error repeats it.
	if u, err := url.Parse(s.BaseURL); s.BaseURL != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "") {
		r.fail("AI_BASE_URL", "want an address such as https://llm.example.com/v1")
	}
	s.DailyTokenBudget = r.tokenBudget("AI_DAILY_TOKEN_BUDGET")
	return s
}

func (r *reader) tokenBudget(name string) int64 {
	v := r.value(name)
	if v == "" {
		return DefaultDailyTokenBudget
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		r.fail(name, "want a number of tokens, 0 for no limit, got %q", v)
	}
	return n
}

// gitHubApp reads the settings of the GitHub App: all four or none. No error quotes the key.
func (r *reader) gitHubApp() github.Settings {
	s := github.Settings{
		Slug:         r.value("GITHUB_APP_SLUG"),
		ClientID:     r.value("GITHUB_APP_CLIENT_ID"),
		ClientSecret: r.optionalSecret("GITHUB_APP_CLIENT_SECRET"),
	}
	key := r.optionalSecret("GITHUB_APP_PRIVATE_KEY")
	if s.Slug == "" && s.ClientID == "" && s.ClientSecret == "" && key == "" {
		return github.Settings{}
	}
	for _, setting := range []struct {
		name string
		set  bool
	}{
		{"GITHUB_APP_SLUG", s.Slug != ""},
		{"GITHUB_APP_CLIENT_ID", s.ClientID != ""},
		{"GITHUB_APP_CLIENT_SECRET", s.ClientSecret != ""},
		{"GITHUB_APP_PRIVATE_KEY", key != ""},
	} {
		if !setting.set {
			r.fail(setting.name, "is required with the other settings of the GitHub App")
		}
	}
	if s.Slug != "" && !appSlug.MatchString(s.Slug) {
		r.fail("GITHUB_APP_SLUG", "want the name of the App as in its address, got %q", s.Slug)
	}
	if key != "" {
		parsed, err := github.ParseKey(key)
		if err != nil {
			r.fail("GITHUB_APP_PRIVATE_KEY", "%v", err)
		}
		s.Key = parsed
	}
	return s
}

var appSlug = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// timeOfDay reads a time of the day as HH:MM.
func (r *reader) timeOfDay(name string, fallback time.Duration) time.Duration {
	v := r.value(name)
	if v == "" {
		return fallback
	}
	t, err := time.Parse("15:04", v)
	if err != nil || len(v) != len("15:04") {
		r.fail(name, "want a time such as 08:00, got %q", v)
		return fallback
	}
	return time.Duration(t.Hour())*time.Hour + time.Duration(t.Minute())*time.Minute
}

func (r *reader) duration(name string, fallback, minimum, maximum time.Duration) time.Duration {
	v := r.value(name)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < minimum || d > maximum {
		r.fail(name, "want a duration from %s to %s, got %q", minimum, maximum, v)
		return fallback
	}
	return d
}

// monitor reads the address of the monitor outside. It holds a secret, so no error repeats it.
func (r *reader) monitor() secret.String {
	address := r.optionalSecret("MONITOR_URL")
	if u, err := url.Parse(address.Reveal()); address != "" && (err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "") {
		r.fail("MONITOR_URL", "want an address that starts with https:// or http://")
	}
	return address
}

func (r *reader) database() Database {
	return Database{URL: r.secret("DATABASE_URL"), Wait: r.duration("DB_WAIT", DefaultDBWait, 0, time.Hour)}
}

// LoadDatabase reads the settings of the database, which is all that `migrate` needs.
func LoadDatabase(getenv Getenv) (Database, error) {
	r := &reader{getenv: getenv}
	d := r.database()
	d.RuntimeRole = r.required("DATABASE_RUNTIME_ROLE")
	return d, errors.Join(r.errs...)
}

func loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	addr, err := netip.ParseAddr(host)
	return err == nil && addr.IsLoopback()
}

// web reads an address of a web server: scheme and host, nothing else.
func (r *reader) web(name string) *url.URL {
	v := r.required(name)
	if v == "" {
		return &url.URL{}
	}
	u, err := url.Parse(strings.TrimSuffix(v, "/"))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != "" || u.RawQuery != "" || u.User != nil || u.Fragment != "" {
		r.fail(name, "want an address such as https://api.example.com")
		return &url.URL{}
	}
	return u
}

// LoadService reads the settings of the server. The error lists every problem and holds no secret.
func LoadService(getenv Getenv) (Service, error) {
	r := &reader{getenv: getenv}
	s := Service{
		SMTP:                r.smtp(),
		Database:            r.database(),
		OIDCClientID:        r.required("OIDC_CLIENT_ID"),
		OIDCClientSecret:    r.secret("OIDC_CLIENT_SECRET"),
		OIDCIssuer:          r.required("OIDC_ISSUER"),
		OIDCName:            strings.TrimSpace(r.value("OIDC_NAME")),
		SessionTTL:          r.duration("SESSION_TTL", DefaultSessionTTL, time.Minute, 90*24*time.Hour),
		TrustedProxyHeader:  r.value("TRUSTED_PROXY_HEADER"),
		AI:                  r.model(),
		ModelPolicy:         r.modelPolicy(),
		OwnDailyTokenBudget: r.tokenBudget("AI_OWN_DAILY_TOKEN_BUDGET"),
		GitHub:              r.gitHubApp(),
		SummaryTime:         r.timeOfDay("SUMMARY_TIME", DefaultSummaryTime),
		MonitorURL:          r.monitor(),
	}
	public, app := r.web("PUBLIC_URL"), r.web("APP_URL")
	s.PublicURL, s.AppURL = public.String(), app.String()
	// Plain HTTP sends the session in the clear, so it is for this machine only.
	local := app.Scheme == "http" && loopback(app.Hostname())
	for name, u := range map[string]*url.URL{"PUBLIC_URL": public, "APP_URL": app} {
		if u.Scheme == "http" && !loopback(u.Hostname()) {
			r.fail(name, "needs https, except on a loopback address")
		}
	}
	if issuer, err := url.Parse(s.OIDCIssuer); s.OIDCIssuer != "" && (err != nil || issuer.Host == "" || (issuer.Scheme != "https" && (issuer.Scheme != "http" || !local))) {
		r.fail("OIDC_ISSUER", "needs https, except while %sAPP_URL is a loopback address", Prefix)
	} else if issuer != nil {
		s.OIDCName = cmp.Or(s.OIDCName, issuer.Hostname())
		s.OIDCKind = providerKind(issuer)
		if icon := r.value("OIDC_ICON"); icon != "" {
			if icon != "keycloak" || s.OIDCKind != "oidc" {
				r.fail("OIDC_ICON", "must be empty or keycloak for an unbranded issuer")
			} else {
				s.OIDCKind = icon
			}
		}
	}
	for e := range strings.SplitSeq(r.value("ALLOWED_EMAILS"), ",") {
		if e = strings.TrimSpace(e); e != "" {
			s.AllowedEmails = append(s.AllowedEmails, e)
		}
	}
	if len(s.AllowedEmails) == 0 {
		r.fail("ALLOWED_EMAILS", "is required: nobody could sign in")
	}
	for _, u := range []*url.URL{public, app} {
		if u.Host != "" && !slices.Contains(s.AllowedHosts, u.Host) {
			s.AllowedHosts = append(s.AllowedHosts, u.Host)
		}
	}
	if s.RelyingParty = r.value("WEBAUTHN_RP_ID"); s.RelyingParty != "" && app.Hostname() != s.RelyingParty && !strings.HasSuffix(app.Hostname(), "."+s.RelyingParty) {
		r.fail("WEBAUTHN_RP_ID", "want the host of %sAPP_URL or a domain above it, got %q", Prefix, s.RelyingParty)
	}
	for h := range strings.SplitSeq(r.value("ALLOWED_HOSTS"), ",") {
		if h = strings.TrimSpace(h); h != "" {
			if strings.ContainsAny(h, "/ ") {
				r.fail("ALLOWED_HOSTS", "want host names with an optional port, got %q", h)
				continue
			}
			if _, _, err := net.SplitHostPort(h); err != nil {
				h = strings.Trim(h, "[]")
			}
			s.AllowedHosts = append(s.AllowedHosts, h)
		}
	}
	s.EncryptionKey, s.TOTPKey = r.key("SECRETS_ENCRYPTION_KEY"), r.key("TOTP_KEY")
	if len(s.TOTPKey) > 0 && bytes.Equal(s.EncryptionKey, s.TOTPKey) {
		r.fail("TOTP_KEY", "needs a key of its own, not the one of %sSECRETS_ENCRYPTION_KEY", Prefix)
	}
	if err := errors.Join(r.errs...); err != nil {
		return Service{}, err
	}
	return s, nil
}

// providerKind only changes the sign-in button. The configured issuer still identifies the provider.
func providerKind(issuer *url.URL) string {
	switch issuer.String() {
	case "https://accounts.google.com":
		return "google"
	case "https://appleid.apple.com":
		return "apple"
	}
	if issuer.Scheme == "https" && issuer.Host == "login.microsoftonline.com" && issuer.User == nil && issuer.RawQuery == "" && issuer.Fragment == "" && issuer.RawPath == "" {
		tenant, version, _ := strings.Cut(strings.TrimPrefix(issuer.Path, "/"), "/")
		if tenant != "" && tenant != "." && tenant != ".." && (version == "" || version == "v2.0") {
			return "microsoft"
		}
	}
	return "oidc"
}
