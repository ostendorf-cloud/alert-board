// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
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
	"GET /v1/pings/{token}",
	"POST /v1/pings/{token}",
	"POST /v1/intake/alertmanager",
	"POST /v1/intake/uptime-kuma",
	opsgeniePost, opsgenieDelete,
}

// judgmentRoute writes a judgment. Only external models write them, so it takes no session.
const judgmentRoute = "POST /v1/organizations/{organization_id}/alerts/{alert_id}/judgments"

// mcpRoute is the MCP server. Its path names no organization, so it is the one of the token, and only
// a token opens it.
const mcpRoute = "POST /mcp"

// tokenRoutes are what an API token may call, with the scopes that may. A route that is not listed
// refuses every token. A personal key may call those that allow auth.ScopeRead.
var tokenRoutes = map[string][]string{
	"GET /v1/organizations/{organization_id}/alerts":            {auth.ScopeRead},
	"GET /v1/organizations/{organization_id}/alerts/{alert_id}": {auth.ScopeRead},
	"GET /v1/organizations/{organization_id}/summary":           {auth.ScopeRead},
	judgmentRoute: {auth.ScopeJudge},
	mcpRoute:      {auth.ScopeRead},

	"GET /v1/organizations/{organization_id}/sources":                    {auth.ScopeManage},
	"POST /v1/organizations/{organization_id}/sources":                   {auth.ScopeManage},
	"GET /v1/organizations/{organization_id}/sources/{source_id}":        {auth.ScopeManage},
	"PATCH /v1/organizations/{organization_id}/sources/{source_id}":      {auth.ScopeManage},
	"DELETE /v1/organizations/{organization_id}/sources/{source_id}":     {auth.ScopeManage},
	"POST /v1/organizations/{organization_id}/sources/{source_id}/token": {auth.ScopeManage},

	"GET /v1/organizations/{organization_id}/heartbeats":                       {auth.ScopeRead, auth.ScopeManage},
	"POST /v1/organizations/{organization_id}/heartbeats":                      {auth.ScopeManage},
	"GET /v1/organizations/{organization_id}/heartbeats/{heartbeat_id}":        {auth.ScopeRead, auth.ScopeManage},
	"PATCH /v1/organizations/{organization_id}/heartbeats/{heartbeat_id}":      {auth.ScopeManage},
	"DELETE /v1/organizations/{organization_id}/heartbeats/{heartbeat_id}":     {auth.ScopeManage},
	"POST /v1/organizations/{organization_id}/heartbeats/{heartbeat_id}/token": {auth.ScopeManage},

	"GET /v1/organizations/{organization_id}/channels":                 {auth.ScopeManage},
	"POST /v1/organizations/{organization_id}/channels":                {auth.ScopeManage},
	"GET /v1/organizations/{organization_id}/channels/{channel_id}":    {auth.ScopeManage},
	"PATCH /v1/organizations/{organization_id}/channels/{channel_id}":  {auth.ScopeManage},
	"DELETE /v1/organizations/{organization_id}/channels/{channel_id}": {auth.ScopeManage},
}

// guardedMux registers every route behind the check of who calls.
type guardedMux struct {
	mux    *http.ServeMux
	server *server
}

func (g *guardedMux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	switch pattern {
	case "POST /v1/organizations/{organization_id}/sources", "PATCH /v1/organizations/{organization_id}/sources/{source_id}":
		h = checkSourceSeverity(h)
	}
	g.mux.HandleFunc(pattern, g.server.guard(pattern, h))
}

// The generated pointer treats explicit null as omission. Only omission is valid.
func checkSourceSeverity(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			requestError(w, r, err)
			return
		}
		var fields struct {
			Severity json.RawMessage `json:"default_severity"`
		}
		if err := json.Unmarshal(body, &fields); err != nil {
			requestError(w, r, err)
			return
		}
		if string(fields.Severity) == "null" {
			WriteProblem(w, http.StatusBadRequest, gen.InvalidRequest, "The request is not valid", badDefaultSeverity)
			return
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next(w, r)
	}
}

func (g *guardedMux) ServeHTTP(w http.ResponseWriter, r *http.Request) { g.mux.ServeHTTP(w, r) }

type userKey struct{}

type tokenKey struct{}

type personKey struct{}

// personFrom returns the person of a personal key.
func personFrom(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(personKey{}).(uuid.UUID)
	return id, ok
}

func tokenFrom(ctx context.Context) auth.TokenAccess {
	t, _ := ctx.Value(tokenKey{}).(auth.TokenAccess)
	return t
}

func userFrom(ctx context.Context) auth.User {
	u, _ := ctx.Value(userKey{}).(auth.User)
	return u
}

func writing(method string) bool {
	return method != http.MethodGet && method != http.MethodHead && method != http.MethodOptions
}

// bearer returns the token of a request. An empty one is still a bearer: it is wrong, not missing.
// Another scheme can be that of a proxy in front, so it says nothing about the caller.
func bearer(r *http.Request) (string, bool) {
	return authorization(r, "Bearer")
}

func authorization(r *http.Request, expected string) (string, bool) {
	scheme, value, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	return strings.TrimSpace(value), strings.EqualFold(scheme, expected)
}

func (s *server) clientKey(r *http.Request) string { return auth.ClientKey(r, s.TrustedProxyHeader) }

// guard lets a request reach its route when the caller may call it.
func (s *server) guard(pattern string, next http.HandlerFunc) http.HandlerFunc {
	if slices.Contains(publicRoutes, pattern) {
		return next
	}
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
		// A request with a token is judged by it alone, never by a cookie beside it.
		if value, ok := bearer(r); ok {
			if auth.IsPersonal(value) {
				s.withPersonalKey(w, r, pattern, value, organizationID, next)
				return
			}
			s.withToken(w, r, pattern, value, organizationID, next)
			return
		}
		if pattern == mcpRoute {
			writeUnauthenticated(w)
			return
		}
		s.Auth.ClearObsoleteCookies(w, r)
		user, err := s.Auth.Authenticate(r)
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
		if writing(r.Method) && !user.ValidCSRF(r) {
			writeForbidden(w, "The "+auth.CSRFHeader+" header does not match the session.")
			return
		}
		settings := strings.Contains(pattern, "/model-settings")
		if settings && organizationID == uuid.Nil {
			writeNotFound(w)
			return
		}
		if organizationID != uuid.Nil {
			role, member, err := s.role(r.Context(), organizationID, user.ID)
			// Whether the organization of another person exists is not said.
			if err == nil && !member {
				writeNotFound(w)
				return
			}
			if err != nil {
				writeInternal(w, r, "checking the membership failed", err)
				return
			}
			if settings {
				w.Header().Set("Cache-Control", "no-store")
				if writing(r.Method) && role != "owner" {
					writeForbidden(w, "Only the organization owner can change or test models.")
					return
				}
				if s.Models == nil {
					WriteProblem(w, http.StatusServiceUnavailable, gen.Unavailable, "Model settings unavailable", "")
					return
				}
				r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
				r = r.WithContext(context.WithValue(r.Context(), modelEditorKey{}, role == "owner"))
			}
		}
		// After the membership, so that another organization is not told apart from a missing one.
		if pattern == judgmentRoute {
			writeForbidden(w, "Only an API token with the scope judge writes a judgment.")
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	}
}

// withToken lets an API token call a route of tokenRoutes. No token may call another route.
func (s *server) withToken(w http.ResponseWriter, r *http.Request, pattern, value string, organizationID uuid.UUID, next http.HandlerFunc) {
	token, err := s.Auth.Token(r.Context(), value)
	if errors.Is(err, auth.ErrUnauthenticated) {
		s.refuseToken(w, r)
		return
	}
	if err != nil {
		writeInternal(w, r, "checking the token failed", err)
		return
	}
	// Whether another organization exists is not said.
	if r.PathValue("organization_id") != "" && token.OrganizationID != organizationID {
		writeNotFound(w)
		return
	}
	if !slices.ContainsFunc(tokenRoutes[pattern], func(needs string) bool { return auth.Allows(token.Scope, needs) }) {
		writeForbidden(w, "An API token of this scope may not do this.")
		return
	}
	if token.Scope == auth.ScopeManage && writing(r.Method) {
		if ok, retry := s.limits.manageWrite.Allow(token.ID.String()); !ok {
			writeRateLimited(w, retry)
			return
		}
	}
	next(w, r.WithContext(context.WithValue(r.Context(), tokenKey{}, token)))
}

// role returns the role of a person in an organization, and whether the person is in it at all.
func (s *server) role(ctx context.Context, organizationID, userID uuid.UUID) (string, bool, error) {
	role, err := sqlcgen.New(s.Pool).GetMembershipRole(ctx, sqlcgen.GetMembershipRoleParams{OrganizationID: organizationID, UserID: userID})
	if db.IsNoRows(err) {
		return "", false, nil
	}
	return role, err == nil, err
}

// withPersonalKey lets the key of a person read what an API token may read, in every organization the
// person belongs to at this moment. The tools of the MCP server name the organization themselves.
func (s *server) withPersonalKey(w http.ResponseWriter, r *http.Request, pattern, value string, organizationID uuid.UUID, next http.HandlerFunc) {
	channel := auth.ChannelREST
	if pattern == mcpRoute {
		channel = auth.ChannelMCP
	}
	id, err := s.Auth.Personal(r.Context(), value, channel)
	if errors.Is(err, auth.ErrUnauthenticated) {
		s.refuseToken(w, r)
		return
	}
	if err != nil {
		writeInternal(w, r, "checking the personal key failed", err)
		return
	}
	if !slices.Contains(tokenRoutes[pattern], auth.ScopeRead) {
		writeForbidden(w, "A personal key only reads alerts, Heartbeats and the summary.")
		return
	}
	if pattern != mcpRoute {
		_, member, err := s.role(r.Context(), organizationID, id)
		if err != nil {
			writeInternal(w, r, "checking the membership failed", err)
			return
		}
		if !member {
			writeNotFound(w)
			return
		}
	}
	next(w, r.WithContext(context.WithValue(r.Context(), personKey{}, id)))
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
	unknownPing, badToken, test, testModel *auth.Limiter
	addTarget, finishTarget, createTicket  *auth.Limiter
	// manageWrite counts per token what the scope manage writes.
	manageWrite *auth.Limiter
}

func newLimits(now func() time.Time) limits {
	return limits{
		unknownPing: auth.NewLimiter(600, time.Minute, now),
		badToken:    auth.NewLimiter(30, time.Minute, now),
		test:        auth.NewLimiter(10, time.Minute, now),
		testModel:   auth.NewLimiter(10, time.Minute, now),

		addTarget:    auth.NewLimiter(10, time.Minute, now),
		finishTarget: auth.NewLimiter(10, time.Minute, now),
		createTicket: auth.NewLimiter(10, time.Minute, now),
		manageWrite:  auth.NewLimiter(120, time.Minute, now),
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
				h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
				h.Set("Access-Control-Allow-Headers", "Content-Type, "+auth.CSRFHeader)
				h.Set("Access-Control-Max-Age", "600")
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
