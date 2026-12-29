// SPDX-License-Identifier: Elastic-2.0

package auth

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	accounts "github.com/ostendorf-cloud/accounts-go"
	"golang.org/x/oauth2"

	"github.com/ostendorf-cloud/alert-board/internal/account"
	"github.com/ostendorf-cloud/alert-board/internal/address"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// The provider part of the account routes. The library has one of its own, but it accepts an
// address that the provider did not verify and no provider on plain HTTP, which a local start needs.

const (
	// Landing is the page of the web app that the provider sends the browser back to.
	Landing = "/account/return"
	// attemptTTL is how long a started sign-in may take, as in the library.
	attemptTTL = 5 * time.Minute
	// maxInput and maxDeletionInput bound the body of a request. The second one can name organizations.
	maxInput         = 8 << 10
	maxDeletionInput = 64 << 10
	maxIdentities    = 64
	// clockSkew is how far the clock of the provider may be ahead.
	clockSkew = time.Minute

	kindLogin      = "login"
	kindLink       = "link"
	kindDeletion   = "deletion"
	kindCredential = "credential"
)

var errClaims = errors.New("the ID token is not acceptable")

// routes puts the provider and the confirmed deletion in front of the routes of the library.
func (s *Service) routes(shared http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", shared)
	mux.HandleFunc("GET "+CallbackPath, s.callback)
	mux.HandleFunc("GET /v1/sign-in-methods", s.offered)
	mux.HandleFunc("GET /v1/accounts/current/sign-in-methods", s.methods)
	mux.HandleFunc("POST /v1/sessions/oidc/start", s.post(s.start(kindLogin)))
	mux.HandleFunc("POST /v1/accounts/current/oidc/start", s.post(s.start(kindLink)))
	mux.HandleFunc("POST /v1/accounts/current/oidc/unlink", s.post(s.unlink))
	mux.HandleFunc("POST /v1/accounts/current/deletion/oidc/start", s.post(s.start(kindDeletion)))
	mux.HandleFunc("POST /v1/accounts/current/credential-changes/oidc/start", s.post(s.start(kindCredential)))
	mux.HandleFunc("POST /v1/oidc/results", s.post(s.redeem))
	mux.HandleFunc("POST /v1/accounts/current/deletion", s.confirmDeletion(shared))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), clientKey{}, ClientKey(r, s.o.TrustedProxyHeader))))
	})
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	if status >= http.StatusBadRequest {
		w.Header().Set("Content-Type", "application/problem+json")
	}
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// Refuse answers with an error in the form of the library, which the account pages of the web app read.
func Refuse(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]any{"status": status, "code": code, "detail": http.StatusText(status)})
}

// cause names an error without its text, which can hold an address or an answer of the provider.
func cause(err error) string {
	var pg *pgconn.PgError
	var exchange *oauth2.RetrieveError
	var network net.Error
	switch {
	case err == nil:
		return "none"
	case errors.As(err, &pg):
		return "SQLSTATE " + pg.Code
	case errors.As(err, &exchange) && exchange.Response != nil:
		return "HTTP " + strconv.Itoa(exchange.Response.StatusCode)
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection refused"
	case errors.As(err, &network) && network.Timeout():
		return "timeout"
	}
	for _, known := range []error{
		errClaims, accounts.ErrUnauthorized, accounts.ErrForbidden, accounts.ErrConflict, accounts.ErrInvalid,
		accounts.ErrFreshAuthenticationRequired, accounts.ErrLimited, account.ErrUnconfirmed,
	} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return fmt.Sprintf("%T", err)
}

func (s *Service) warn(w http.ResponseWriter, r *http.Request, reason string, err error) {
	s.o.Logger.WarnContext(r.Context(), "an account request was refused",
		"request_id", w.Header().Get("X-Request-ID"), "reason", reason, "cause", cause(err))
}

// refuse answers a failed change. Only an unexpected error is an error of the server.
func (s *Service) refuse(w http.ResponseWriter, r *http.Request, reason string, err error) {
	status, code := http.StatusInternalServerError, "internal"
	switch {
	case errors.Is(err, accounts.ErrFreshAuthenticationRequired):
		status, code = http.StatusForbidden, "fresh_authentication_required"
	case errors.Is(err, accounts.ErrUnauthorized):
		status, code = http.StatusUnauthorized, "unauthorized"
	case errors.Is(err, accounts.ErrConflict), errors.Is(err, account.ErrUnconfirmed):
		status, code = http.StatusConflict, "conflict"
	case errors.Is(err, accounts.ErrForbidden):
		status, code = http.StatusForbidden, "forbidden"
	case errors.Is(err, accounts.ErrInvalid):
		status, code = http.StatusBadRequest, "invalid"
	case errors.Is(err, accounts.ErrLimited):
		status, code = http.StatusTooManyRequests, "limited"
	default:
		s.o.Logger.ErrorContext(r.Context(), "an account request failed",
			"request_id", w.Header().Get("X-Request-ID"), "reason", reason, "cause", cause(err))
	}
	Refuse(w, status, code)
}

type input struct {
	Operation accounts.CredentialOperation `json:"operation"`
	Subject   string                       `json:"subject"`
	Password  string                       `json:"current_password"`
	Challenge string                       `json:"challenge"`
	Code      string                       `json:"totp_code"`
	Recovery  string                       `json:"recovery_code"`
	Provider  string                       `json:"provider"`
	Redirect  bool                         `json:"redirect"`
	Attempt   uuid.UUID                    `json:"attempt_id"`
}

func (in input) proof() accounts.CredentialProof {
	return accounts.CredentialProof{
		Password: in.Password, Challenge: in.Challenge, Factor: accounts.Proof{TOTPCode: in.Code, RecoveryCode: in.Recovery},
	}
}

func (s *Service) ownOrigin(r *http.Request) bool {
	origins := r.Header.Values("Origin")
	return len(origins) == 1 && origins[0] == s.o.AppURL
}

func decode(w http.ResponseWriter, r *http.Request, limit int64, into any) bool {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	return r.URL.RawQuery == "" && d.Decode(into) == nil && errors.Is(d.Decode(new(any)), io.EOF)
}

func (s *Service) post(next func(http.ResponseWriter, *http.Request, input)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.ownOrigin(r) {
			Refuse(w, http.StatusForbidden, "forbidden")
			return
		}
		if ok, _ := s.providerCalls.Allow(clientFrom(r.Context())); !ok {
			Refuse(w, http.StatusTooManyRequests, "limited")
			return
		}
		var in input
		if !decode(w, r, maxInput, &in) {
			Refuse(w, http.StatusBadRequest, "invalid")
			return
		}
		next(w, r, in)
	}
}

func digest(value string) [32]byte { return sha256.Sum256([]byte(value)) }

// cookieDigest is the hash of a cookie of this server, or zero without one.
func (s *Service) cookieDigest(r *http.Request, kind string) [32]byte {
	cookies := r.CookiesNamed(s.cookieName(kind))
	if len(cookies) != 1 || len(cookies[0].Value) != sessionLength {
		return [32]byte{}
	}
	return digest(cookies[0].Value)
}

// csrf returns the value that the header and the cookie agree on.
func (s *Service) csrf(r *http.Request) string {
	header, cookies := r.Header.Values(CSRFHeader), r.CookiesNamed(s.cookieName("csrf"))
	if len(header) != 1 || len(cookies) != 1 || header[0] != cookies[0].Value {
		return ""
	}
	return header[0]
}

func (s *Service) label() map[string]string {
	return map[string]string{"id": ProviderID, "display_name": s.o.ProviderName, "kind": cmp.Or(s.o.ProviderKind, "oidc")}
}

// binding ties a started sign-in to this configuration of the provider.
func (s *Service) binding() [32]byte {
	return digest(strings.Join([]string{s.o.Issuer, s.o.ClientID, s.o.AppURL + CallbackPath, Landing}, "\x00"))
}

func (s *Service) start(kind string) func(http.ResponseWriter, *http.Request, input) {
	return func(w http.ResponseWriter, r *http.Request, in input) {
		if in.Provider != ProviderID || !in.Redirect || in.Attempt != uuid.Nil {
			Refuse(w, http.StatusBadRequest, "invalid")
			return
		}
		ctx, now := r.Context(), s.o.Now().UTC()
		state, nonce, browser, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
		result := accounts.OIDCReturn{
			ID: uuid.Must(uuid.NewV7()), Path: Landing, Phase: "pending", SessionHash: s.cookieDigest(r, "account"),
			Attempt: accounts.OIDCAttempt{
				State: digest(state), Nonce: digest(nonce), Browser: digest(browser), Config: s.binding(), Kind: kind,
				Provider: ProviderID, Issuer: s.o.Issuer, ClientID: s.o.ClientID, RedirectURI: s.o.AppURL + CallbackPath,
				Method: "S256", Verifier: &verifier, CreatedAt: now, ExpiresAt: now.Add(attemptTTL),
			},
		}
		options := []oauth2.AuthCodeOption{oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)}
		var who authorized
		var operation accounts.CredentialOperation
		if kind != kindLogin {
			var proof accounts.CredentialProof
			switch kind {
			case kindLink:
				operation, proof = accounts.LinkOIDC, in.proof()
			case kindCredential:
				operation, result.Operation = in.Operation, in.Operation
			}
			var err error
			if who, err = s.prove(ctx, s.sessionToken(r), s.csrf(r), proof); err != nil {
				s.refuse(w, r, "check the proof", err)
				return
			}
			result.Attempt.AccountID = who.credential.ID
			// The person signs in again, so that a session that was left open is not enough.
			options = append(options, oauth2.SetAuthURLParam("prompt", "login"), oauth2.SetAuthURLParam("max_age", "0"))
		}
		if kind == kindCredential && !known(operation) {
			Refuse(w, http.StatusBadRequest, "invalid")
			return
		}
		provider, err := s.discover(ctx)
		if err != nil {
			s.warn(w, r, "read the configuration of the provider", err)
			Refuse(w, http.StatusBadGateway, "oidc_failed")
			return
		}
		if err := s.store.SaveReturn(ctx, result, who.credential, clock(s.o.Now), operation, who.authorization); err != nil {
			s.refuse(w, r, "store the sign-in", err)
			return
		}
		s.setCookie(w, "oidc", browser, attemptTTL)
		reply(w, http.StatusOK, map[string]any{"authorization_url": s.oauth(provider).AuthCodeURL(state, options...), "attempt_id": result.ID})
	}
}

func known(operation accounts.CredentialOperation) bool {
	switch operation {
	case accounts.RegisterPasskey, accounts.RemovePasskey, accounts.LinkOIDC, accounts.UnlinkOIDC, accounts.SetupTOTP,
		accounts.DisableTOTP, accounts.RegenerateCodes, accounts.ChangePassword, accounts.CreateAPIKey:
		return true
	}
	return false
}

// callback is where the provider sends the browser. It checks the answer and stores the outcome. The
// page of the web app fetches it, so nothing about it is in the address.
func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	defer http.Redirect(w, r, s.o.AppURL+Landing, http.StatusSeeOther)
	ctx, q := r.Context(), r.URL.Query()
	if ok, _ := s.providerCalls.Allow(clientFrom(ctx)); !ok {
		s.warn(w, r, "too many sign-ins", nil)
		return
	}
	if len(q["state"]) != 1 {
		s.warn(w, r, "no state", nil)
		return
	}
	result, err := s.store.ClaimReturn(ctx, ProviderID, digest(q.Get("state")), s.cookieDigest(r, "oidc"), s.o.Now())
	if err != nil {
		s.warn(w, r, "no such sign-in in this browser", err)
		return
	}
	a := result.Attempt
	result.Phase = "refused"
	switch {
	case q.Has("error"):
		s.warn(w, r, "the provider refused", nil)
	case len(q["code"]) != 1 || q.Get("code") == "" || a.Config != s.binding() || a.Method != "S256" || a.Verifier == nil,
		q.Has("iss") && (len(q["iss"]) != 1 || q.Get("iss") != s.o.Issuer):
		s.warn(w, r, "the answer does not belong to the sign-in", nil)
	default:
		claims, err := s.exchange(ctx, a, q.Get("code"))
		if err != nil {
			s.warn(w, r, "check the answer of the provider", err)
			result.Phase = "failed"
			break
		}
		if !claims.verified || !address.Valid(claims.Email) || !s.Allowed(claims.Email) {
			s.warn(w, r, "the address is not verified or not allowed", nil)
			break
		}
		result.Phase, result.Email = "ready", claims.Email
		result.Identity = accounts.Identity{Issuer: claims.issuer, Subject: claims.subject}
		if name, err := accounts.ValidateDisplayName(claims.Name); err == nil && a.Kind == kindLogin {
			// Only the first sign-in uses it, as the name that the person can change later.
			s.setCookie(w, "name", base64.RawURLEncoding.EncodeToString([]byte(name)), attemptTTL)
		}
	}
	if err := s.store.FinishReturn(ctx, result, s.o.Now()); err != nil {
		s.warn(w, r, "store the outcome", err)
	}
}

type idClaims struct {
	Email string
	// Some providers send the flag as text.
	EmailVerified any
	Name          string
	Party         *string
	AuthTime      int64

	verified        bool
	issuer, subject string
}

// UnmarshalJSON takes only claims with the exact name. A struct with tags would also accept
// Email_Verified, which is another claim.
func (c *idClaims) UnmarshalJSON(raw []byte) error {
	var claims map[string]json.RawMessage
	if err := json.Unmarshal(raw, &claims); err != nil {
		return err
	}
	for name, field := range map[string]any{
		"email": &c.Email, "email_verified": &c.EmailVerified, "name": &c.Name, "azp": &c.Party, "auth_time": &c.AuthTime,
	} {
		if value, ok := claims[name]; ok {
			if err := json.Unmarshal(value, field); err != nil {
				return fmt.Errorf("read the claim %s: %w", name, err)
			}
		}
	}
	return nil
}

// exchange trades the code for the ID token and checks it: signature, issuer, audience, expiry, nonce
// and, for a change, that the person signed in just now.
func (s *Service) exchange(ctx context.Context, a accounts.OIDCAttempt, code string) (idClaims, error) {
	provider, err := s.discover(ctx)
	if err != nil {
		return idClaims{}, err
	}
	clientCtx := oidc.ClientContext(ctx, s.o.Client)
	tokens, err := s.oauth(provider).Exchange(clientCtx, code, oauth2.VerifierOption(*a.Verifier))
	if err != nil {
		return idClaims{}, err
	}
	raw, _ := tokens.Extra("id_token").(string)
	id, err := provider.Verifier(&oidc.Config{ClientID: s.o.ClientID, Now: s.o.Now}).Verify(clientCtx, raw)
	if err != nil {
		return idClaims{}, fmt.Errorf("%w: it cannot be verified", errClaims)
	}
	var c idClaims
	if err := id.Claims(&c); err != nil {
		return idClaims{}, fmt.Errorf("%w: it cannot be read", errClaims)
	}
	now := s.o.Now()
	switch {
	case id.Nonce == "" || digest(id.Nonce) != a.Nonce:
		return idClaims{}, fmt.Errorf("%w: the nonce does not match", errClaims)
	// The subject is half of the key of an account. Without it, two people would share one.
	case strings.TrimSpace(id.Subject) == "":
		return idClaims{}, fmt.Errorf("%w: it has no subject", errClaims)
	case c.Party != nil && *c.Party != s.o.ClientID, len(id.Audience) > 1 && c.Party == nil:
		return idClaims{}, fmt.Errorf("%w: it is for another client", errClaims)
	case a.Kind != kindLogin && (c.AuthTime < a.CreatedAt.Unix() || c.AuthTime > now.Add(clockSkew).Unix()):
		return idClaims{}, fmt.Errorf("%w: the person did not sign in again", errClaims)
	}
	c.verified = c.EmailVerified == true || c.EmailVerified == "true"
	c.issuer, c.subject = id.Issuer, id.Subject
	return c, nil
}

// redeem gives the page of the web app the outcome of its sign-in, once.
func (s *Service) redeem(w http.ResponseWriter, r *http.Request, in input) {
	w.Header().Set("Referrer-Policy", "no-referrer")
	if in.Attempt.Version() != 7 || in.Provider != "" || in.Redirect {
		Refuse(w, http.StatusBadRequest, "invalid")
		return
	}
	ctx := r.Context()
	stale := func(err error) bool {
		return errors.Is(err, accounts.ErrUnauthorized) || errors.Is(err, accounts.ErrForbidden)
	}
	result, err := s.store.FindReturn(ctx, in.Attempt, s.cookieDigest(r, "oidc"), s.o.Now())
	if err != nil && !stale(err) {
		s.refuse(w, r, "find the sign-in", err)
		return
	}
	if err != nil || result.Path != Landing || result.Attempt.Config != s.binding() || result.SessionHash != s.cookieDigest(r, "account") {
		Refuse(w, http.StatusGone, "oidc_stale")
		return
	}
	var who authorized
	if result.Attempt.Kind != kindLogin {
		who, err = s.prove(ctx, s.sessionToken(r), s.csrf(r), accounts.CredentialProof{})
		if err != nil && !stale(err) {
			s.refuse(w, r, "read the session", err)
			return
		}
		if err != nil || who.credential.ID != result.Attempt.AccountID {
			Refuse(w, http.StatusGone, "oidc_stale")
			return
		}
	}
	if err := s.store.TakeReturn(ctx, result, s.o.Now()); err != nil {
		if !stale(err) {
			s.refuse(w, r, "take the sign-in", err)
			return
		}
		Refuse(w, http.StatusGone, "oidc_stale")
		return
	}
	name := s.offeredName(r)
	s.setCookie(w, "oidc", "", 0)
	if len(r.CookiesNamed(s.cookieName("name"))) > 0 {
		s.setCookie(w, "name", "", 0)
	}
	switch {
	case result.Phase == "failed":
		Refuse(w, http.StatusBadGateway, "oidc_failed")
	case result.Phase != "ready" || result.Identity.Issuer != s.o.Issuer || !s.Allowed(result.Email):
		Refuse(w, http.StatusForbidden, "oidc_refused")
	case result.Attempt.Kind != kindLogin:
		s.finishChange(w, r, result, who.credential)
	default:
		err := s.login(ctx, w, result, name)
		if stale(err) || errors.Is(err, accounts.ErrConflict) {
			s.warn(w, r, "sign in", err)
			Refuse(w, http.StatusForbidden, "oidc_refused")
		} else if err != nil {
			s.refuse(w, r, "sign in", err)
		}
	}
}

func (s *Service) offeredName(r *http.Request) string {
	c, err := r.Cookie(s.cookieName("name"))
	if err != nil {
		return ""
	}
	raw, err := base64.RawURLEncoding.DecodeString(c.Value)
	if err != nil {
		return ""
	}
	name, _ := accounts.ValidateDisplayName(string(raw))
	return name
}

// login signs the person of an identity in, and creates the account at the first time.
func (s *Service) login(ctx context.Context, w http.ResponseWriter, result accounts.OIDCReturn, name string) error {
	session, csrf := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	now := s.o.Now().UTC()
	grant := accounts.Session{
		ID: uuid.Must(uuid.NewV7()), CreatedAt: now, ExpiresAt: now.Add(s.o.SessionTTL), TokenHash: digest(session), CSRFHash: digest(csrf),
	}
	c, err := s.store.Owner(ctx, result.Identity)
	if errors.Is(err, accounts.ErrUnauthorized) {
		c, err = s.create(ctx, result, name, grant)
		if err == nil {
			return s.enter(ctx, w, result, c, name, session, csrf)
		}
		// Another request of the same person may have been first.
		if errors.Is(err, accounts.ErrUnauthorized) || errors.Is(err, accounts.ErrConflict) {
			c, err = s.store.Owner(ctx, result.Identity)
		}
	}
	if err != nil {
		return fmt.Errorf("find the account: %w", err)
	}
	if err := s.followAddress(ctx, c.ID, result.Identity, result.Email); err != nil {
		return err
	}
	if c, err = s.store.Owner(ctx, result.Identity); err != nil {
		return fmt.Errorf("find the account: %w", err)
	}
	if !s.Allowed(c.Email) {
		return accounts.ErrForbidden
	}
	challenge := oauth2.GenerateVerifier()
	hash := digest(challenge)
	pending, err := s.store.LoginReturnIdentity(ctx, c, result.Identity, clock(s.o.Now), &hash, grant, result.Attempt.ExpiresAt)
	if err != nil {
		return fmt.Errorf("start the session: %w", err)
	}
	if pending {
		if err := s.provision(ctx, c.ID, result.Identity, c.Email, name); err != nil {
			return err
		}
		reply(w, http.StatusAccepted, map[string]any{"kind": kindLogin, "challenge": challenge, "expires_at": result.Attempt.ExpiresAt})
		return nil
	}
	return s.enter(ctx, w, result, c, name, session, csrf)
}

func (s *Service) create(ctx context.Context, result accounts.OIDCReturn, name string, grant accounts.Session) (accounts.Credential, error) {
	// A user that the version before made after a rollback keeps the ID and with it the organization.
	id, err := sqlcgen.New(s.o.Pool).UserOfIdentity(ctx, sqlcgen.UserOfIdentityParams{Issuer: result.Identity.Issuer, Subject: result.Identity.Subject})
	if db.IsNoRows(err) {
		id, err = uuid.NewV7()
	}
	if err != nil {
		return accounts.Credential{}, fmt.Errorf("choose the ID of the account: %w", err)
	}
	c := accounts.Credential{Account: accounts.Account{ID: id, Email: result.Email}, EmailKey: address.Key(result.Email)}
	var display *string
	if name != "" {
		display = &name
	}
	if err := s.store.CreateIdentityWithProfile(ctx, c, result.Identity, result.Email, grant, display); err != nil {
		return accounts.Credential{}, conflict(err)
	}
	return c, nil
}

// enter hands out the session, after the person has a place on the board.
func (s *Service) enter(ctx context.Context, w http.ResponseWriter, result accounts.OIDCReturn, c accounts.Credential, name, session, csrf string) error {
	if err := s.provision(ctx, c.ID, result.Identity, c.Email, name); err != nil {
		return err
	}
	s.setCookie(w, "account", session, s.o.SessionTTL)
	s.setCookie(w, "csrf", csrf, s.o.SessionTTL)
	reply(w, http.StatusOK, map[string]any{"id": c.ID, "email": c.Email})
	return nil
}

func (s *Service) finishChange(w http.ResponseWriter, r *http.Request, result accounts.OIDCReturn, c accounts.Credential) {
	ctx, a, now := r.Context(), result.Attempt, clock(s.o.Now)
	challenge := oauth2.GenerateVerifier()
	answer := map[string]any{"kind": a.Kind, "challenge": challenge, "expires_at": a.ExpiresAt}
	var err error
	switch a.Kind {
	case kindCredential:
		answer["operation"] = result.Operation
		err = s.store.VerifyCredentialIdentity(ctx, c, now, a, result.Identity, digest(challenge))
	case kindDeletion:
		err = s.store.VerifyDeletionIdentity(ctx, c, now, a, result.Identity, digest(challenge))
	case kindLink:
		if err = conflict(s.store.LinkIdentity(ctx, c, a, result.Identity, result.Email, now)); err == nil {
			w.WriteHeader(http.StatusNoContent)
			return
		}
	default:
		err = accounts.ErrInvalid
	}
	if err != nil {
		s.refuse(w, r, "finish the change", err)
		return
	}
	reply(w, http.StatusAccepted, answer)
}

func (s *Service) unlink(w http.ResponseWriter, r *http.Request, in input) {
	if in.Provider != ProviderID || strings.TrimSpace(in.Subject) == "" {
		Refuse(w, http.StatusBadRequest, "invalid")
		return
	}
	who, err := s.prove(r.Context(), s.sessionToken(r), s.csrf(r), in.proof())
	if err == nil {
		err = s.store.UnlinkIdentity(r.Context(), who.credential, who.session, clock(s.o.Now),
			accounts.Identity{Issuer: s.o.Issuer, Subject: in.Subject}, s.firstFactors(), who.authorization)
	}
	if err != nil {
		s.refuse(w, r, "remove the identity", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// offered lists the ways to sign in, with the provider that the library does not know.
func (s *Service) offered(w http.ResponseWriter, r *http.Request) {
	raw, err := json.Marshal(s.accounts.SignInMethods())
	var out map[string]any
	if err == nil {
		err = json.Unmarshal(raw, &out)
	}
	if err != nil {
		s.refuse(w, r, "list the ways to sign in", err)
		return
	}
	out["providers"] = []any{s.label()}
	reply(w, http.StatusOK, out)
}

func (s *Service) methods(w http.ResponseWriter, r *http.Request) {
	ctx, q := r.Context(), r.URL.Query()
	who, err := s.Authenticate(r)
	if errors.Is(err, ErrUnauthenticated) {
		err = accounts.ErrUnauthorized
	}
	if err != nil {
		s.refuse(w, r, "read the session", err)
		return
	}
	limit := 20
	if q.Has("limit") {
		limit, err = strconv.Atoi(q.Get("limit"))
	}
	cursor := q.Get("cursor")
	after, decodeErr := hex.DecodeString(cursor)
	if err != nil || limit < 1 || limit > maxIdentities || decodeErr != nil || cursor != strings.ToLower(cursor) || (len(after) != 0 && len(after) != sha256.Size) {
		Refuse(w, http.StatusBadRequest, "invalid")
		return
	}
	m, err := s.store.SignInSnapshot(ctx, who.ID, s.cookieDigest(r, "account"), clock(s.o.Now), s.firstFactors(), int32(limit), after) //nolint:gosec // It is at most 64.
	if err != nil {
		s.refuse(w, r, "list the ways to sign in", err)
		return
	}
	items := make([]map[string]any, 0, len(m.Links))
	for _, link := range m.Links {
		item := map[string]any{"subject": link.Subject, "linked_at": link.LinkedAt.UTC(), "removable": false}
		if link.Email != nil {
			item["email"] = *link.Email
		}
		if link.Issuer == s.o.Issuer {
			item["provider"], item["removable"] = s.label(), m.Remains(true)
		}
		items = append(items, item)
	}
	reply(w, http.StatusOK, map[string]any{
		"password_set": m.PasswordSet, "totp_enabled": m.TOTPEnabled, "recovery_codes_remaining": m.RecoveryCodesRemaining,
		"identities": map[string]any{"items": items, "next_cursor": hex.EncodeToString(m.Next)},
	})
}
