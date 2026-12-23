// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"errors"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// publicRoutes need no session. The intake and the pings check a token of their own. Every route
// that is not listed here needs a session.
var publicRoutes = []string{
	"GET /healthz",
	"GET /readyz",
	"GET /v1/auth/login",
	"GET /v1/auth/callback",
	"GET /v1/pings/{token}",
	"POST /v1/pings/{token}",
	"POST /v1/intake/alertmanager",
	"POST /v1/intake/uptime-kuma",
}

// tokenRoutes are what an API token may call.
var tokenRoutes = []string{
	"GET /v1/organizations/{organization_id}/alerts",
	"GET /v1/organizations/{organization_id}/alerts/{alert_id}",
	"GET /v1/organizations/{organization_id}/heartbeats",
}

// guardedMux registers every route behind the check of who calls.
type guardedMux struct {
	mux    *http.ServeMux
	server *server
}

func (g *guardedMux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	g.mux.HandleFunc(pattern, g.server.guard(pattern, h))
}

func (g *guardedMux) ServeHTTP(w http.ResponseWriter, r *http.Request) { g.mux.ServeHTTP(w, r) }

type userKey struct{}

func userFrom(ctx context.Context) auth.User {
	u, _ := ctx.Value(userKey{}).(auth.User)
	return u
}

func writing(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}

func bearer(r *http.Request) (string, bool) {
	scheme, value, ok := strings.Cut(r.Header.Get("Authorization"), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || value == "" {
		return "", false
	}
	return value, true
}

func (s *server) clientKey(r *http.Request) string { return auth.ClientKey(r, s.TrustedProxyHeader) }

// guard lets a request reach its route when the caller may call it.
func (s *server) guard(pattern string, next http.HandlerFunc) http.HandlerFunc {
	if slices.Contains(publicRoutes, pattern) {
		return next
	}
	byToken := slices.Contains(tokenRoutes, pattern)
	return func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && origin != s.AppURL {
			writeForbidden(w, "This origin is not allowed.")
			return
		}
		var organizationID uuid.UUID
		if raw := r.PathValue("organization_id"); raw != "" {
			id, err := uuid.Parse(raw)
			if err != nil {
				writeNotFound(w)
				return
			}
			organizationID = id
		}
		if value, ok := bearer(r); ok {
			s.withToken(w, r, value, byToken, organizationID, next)
			return
		}
		cookie, err := r.Cookie(s.Auth.SessionCookieName())
		if err != nil {
			writeUnauthenticated(w)
			return
		}
		user, err := s.Auth.Authenticate(r.Context(), cookie.Value)
		if errors.Is(err, auth.ErrUnauthenticated) {
			writeUnauthenticated(w)
			return
		}
		if err != nil {
			writeInternal(w, r, "checking the session failed", err)
			return
		}
		// A browser names the origin of every writing request, so one without it is not the app.
		if writing(r.Method) && origin == "" {
			writeForbidden(w, "The Origin header is missing.")
			return
		}
		if organizationID != uuid.Nil {
			_, err := sqlcgen.New(s.Pool).GetMembershipRole(r.Context(), sqlcgen.GetMembershipRoleParams{OrganizationID: organizationID, UserID: user.ID})
			// Whether the organization of another person exists is not said.
			if db.IsNoRows(err) {
				writeNotFound(w)
				return
			}
			if err != nil {
				writeInternal(w, r, "checking the membership failed", err)
				return
			}
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	}
}

func (s *server) withToken(w http.ResponseWriter, r *http.Request, value string, allowed bool, organizationID uuid.UUID, next http.HandlerFunc) {
	of, err := s.Auth.TokenOrganization(r.Context(), value)
	if errors.Is(err, auth.ErrUnauthenticated) {
		s.refuseToken(w, r)
		return
	}
	if err != nil {
		writeInternal(w, r, "checking the token failed", err)
		return
	}
	if !allowed {
		writeForbidden(w, "An API token only reads alerts and Heartbeats.")
		return
	}
	if of != organizationID {
		writeNotFound(w)
		return
	}
	next(w, r)
}

// refuseToken answers a wrong token. Only wrong tokens count and only they are limited: behind a
// proxy all clients may share one address, and a stranger must not stop those with a valid token.
func (s *server) refuseToken(w http.ResponseWriter, r *http.Request) {
	if ok, retry := s.limits.badToken.Allow(s.clientKey(r)); !ok {
		writeRateLimited(w, retry)
		return
	}
	writeUnauthenticated(w)
}

func writeRateLimited(w http.ResponseWriter, retry time.Duration) {
	w.Header().Set("Retry-After", strconv.Itoa(int(retry/time.Second)+1))
	WriteProblem(w, http.StatusTooManyRequests, gen.RateLimited, "Too many requests", "")
}

// limits are the rate limits of the process.
type limits struct {
	signIn, unknownPing, badToken, test *auth.Limiter
}

func newLimits(now func() time.Time) limits {
	return limits{
		signIn:      auth.NewLimiter(20, time.Minute, now),
		unknownPing: auth.NewLimiter(600, time.Minute, now),
		badToken:    auth.NewLimiter(30, time.Minute, now),
		test:        auth.NewLimiter(10, time.Minute, now),
	}
}

func securityHeadersMiddleware() Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
			h.Set("Strict-Transport-Security", "max-age=31536000")
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "same-origin")
			h.Set("Cache-Control", "no-store")
			next.ServeHTTP(w, r)
		})
	}
}

// hostMiddleware answers only the configured hosts, which stops DNS rebinding. The probes are
// called by address. No list means no check.
func hostMiddleware(allowed []string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			probe := r.URL.Path == "/healthz" || r.URL.Path == "/readyz"
			if len(allowed) > 0 && !probe && !hostAllowed(allowed, r.Host) {
				WriteProblem(w, http.StatusMisdirectedRequest, gen.InvalidRequest, "This host is not served", "")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// hostAllowed compares a Host header with the list. An entry without a port allows every port.
func hostAllowed(allowed []string, host string) bool {
	name, _, err := net.SplitHostPort(host)
	if err != nil {
		name = strings.Trim(host, "[]")
	}
	return slices.ContainsFunc(allowed, func(a string) bool {
		return strings.EqualFold(a, host) || strings.EqualFold(a, name)
	})
}

// corsMiddleware lets the web app, which has an origin of its own, call the API with the session.
func corsMiddleware(origin string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if origin == "" || r.Header.Get("Origin") != origin {
				next.ServeHTTP(w, r)
				return
			}
			h := w.Header()
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Access-Control-Allow-Credentials", "true")
			if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
				h.Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE")
				h.Set("Access-Control-Allow-Headers", "Content-Type")
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
