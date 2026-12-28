// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
	"github.com/ostendorf-cloud/alert-board/internal/events"
	"github.com/ostendorf-cloud/alert-board/internal/heartbeat"
	"github.com/ostendorf-cloud/alert-board/internal/intake"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
	"github.com/ostendorf-cloud/alert-board/internal/source"
	"github.com/ostendorf-cloud/alert-board/internal/ticket"
)

// The paths that the answers of the API name.
const (
	intakeAlertmanagerPath = "/v1/intake/alertmanager"
	intakeUptimeKumaPath   = "/v1/intake/uptime-kuma"
	pingPath               = "/v1/pings/"
)

// mountByHand registers the routes the generator leaves out: redirects and cookies, a stream, and
// the bodies and tokens of machines.
func (s *server) mountByHand(mux *guardedMux) {
	mux.HandleFunc("GET /v1/auth/login", s.startSignIn)
	mux.HandleFunc("GET /v1/auth/callback", s.finishSignIn)
	mux.HandleFunc("POST /v1/auth/logout", s.signOut)
	mux.HandleFunc("GET "+ticket.CallbackPath, s.finishGitHubTarget)
	mux.HandleFunc("GET /v1/organizations/{organization_id}/events", s.streamEvents)
	mux.HandleFunc("POST "+intakeAlertmanagerPath, s.receive(intake.KindAlertmanager, intake.ParseAlertmanager))
	mux.HandleFunc("POST "+intakeUptimeKumaPath, s.receive(intake.KindUptimeKuma, intake.ParseUptimeKuma))
	mux.HandleFunc("GET /v1/pings/{token}", s.ping)
	mux.HandleFunc("POST /v1/pings/{token}", s.ping)
}

func locale(value string) string {
	if value == "de-DE" {
		return value
	}
	return "en-US"
}

func (s *server) startSignIn(w http.ResponseWriter, r *http.Request) {
	if ok, retry := s.limits.signIn.Allow(s.clientKey(r)); !ok {
		writeRateLimited(w, retry)
		return
	}
	language := locale(r.URL.Query().Get("locale"))
	target, cookie, err := s.Auth.Start(r.Context(), language)
	if err != nil {
		loggerFrom(r.Context()).ErrorContext(r.Context(), "starting the sign-in failed", "error", err)
		s.toSignInPage(w, r, language, "unavailable")
		return
	}
	http.SetCookie(w, cookie)
	http.Redirect(w, r, target, http.StatusFound) //nolint:gosec // The address of the configured provider.
}

// toSignInPage sends the browser back to the web app with the code of what went wrong.
func (s *server) toSignInPage(w http.ResponseWriter, r *http.Request, language, code string) {
	http.Redirect(w, r, s.AppURL+"/"+language+"/sign-in?"+url.Values{"error": {code}}.Encode(), http.StatusFound) //nolint:gosec // The configured web app; language is one of two.
}

func (s *server) finishSignIn(w http.ResponseWriter, r *http.Request) {
	if ok, retry := s.limits.signIn.Allow(s.clientKey(r)); !ok {
		writeRateLimited(w, retry)
		return
	}
	state := r.URL.Query().Get("state")
	name := s.Auth.LoginCookieName(state)
	var verifier string
	if c, err := r.Cookie(name); err == nil {
		verifier = c.Value
	}
	http.SetCookie(w, s.Auth.Cookie(name, "", 0))
	result, err := s.Auth.Finish(r.Context(), state, r.URL.Query().Get("code"), verifier)
	switch {
	case errors.Is(err, auth.ErrNotAllowed):
		loggerFrom(r.Context()).WarnContext(r.Context(), "a sign-in was refused: the address is not verified or not allowed")
		s.toSignInPage(w, r, result.Locale, "not_allowed")
	case errors.Is(err, auth.ErrSignIn):
		loggerFrom(r.Context()).WarnContext(r.Context(), "a sign-in failed", "error", err)
		s.toSignInPage(w, r, result.Locale, "failed")
	case err != nil:
		loggerFrom(r.Context()).ErrorContext(r.Context(), "a sign-in failed", "error", err)
		s.toSignInPage(w, r, result.Locale, "unavailable")
	default:
		http.SetCookie(w, result.Session)
		http.Redirect(w, r, s.AppURL+"/"+result.Locale, http.StatusFound)
	}
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) {
	if err := s.Auth.SignOut(r.Context(), userFrom(r.Context()).SessionID); err != nil {
		writeInternal(w, r, "signing out failed", err)
		return
	}
	http.SetCookie(w, s.Auth.Cookie(s.Auth.SessionCookieName(), "", 0))
	w.WriteHeader(http.StatusNoContent)
}

type parser func([]byte, time.Time) (intake.Delivery, error)

// receive takes the deliveries of one kind of source.
func (s *server) receive(kind string, parse parser) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		value, ok := bearer(r)
		var from intake.Source
		err := intake.ErrUnknownSource
		if ok {
			from, err = source.ByToken(r.Context(), s.Pool, value)
		}
		if errors.Is(err, intake.ErrUnknownSource) || (err == nil && from.Kind != kind) {
			s.Metrics.Delivery(r.Context(), kind, "refused")
			s.refuseToken(w, r)
			return
		}
		if err != nil {
			writeInternal(w, r, "checking the source failed", err)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				s.Metrics.Delivery(r.Context(), kind, "invalid")
				WriteProblem(w, http.StatusRequestEntityTooLarge, gen.TooLarge, "The request is too large", "")
				return
			}
			WriteProblem(w, http.StatusBadRequest, gen.InvalidRequest, "The request is not valid", "The body could not be read.")
			return
		}
		now := s.Now()
		delivery, err := parse(body, now)
		if err != nil {
			s.Metrics.Delivery(r.Context(), kind, "invalid")
			loggerFrom(r.Context()).WarnContext(r.Context(), "a delivery could not be read", "source_id", from.ID, "kind", kind)
			WriteProblem(w, http.StatusBadRequest, gen.InvalidRequest, "The request is not valid", err.Error())
			return
		}
		if delivery.Truncated > 0 {
			loggerFrom(r.Context()).WarnContext(r.Context(), "Alertmanager left alerts out of a delivery",
				"source_id", from.ID, "truncated", delivery.Truncated)
		}
		var activation uuid.UUID
		if s.Models != nil {
			// Sorting is optional. A failed eligibility check leaves delivery immediate.
			if v, e := s.Models.SortingSelection(r.Context(), from.OrganizationID); e == nil {
				activation = v.Activation
			} else {
				judge.Warn(r.Context(), loggerFrom(r.Context()), from.OrganizationID, "select model at intake", e)
			}
		}
		result, err := intake.Store(r.Context(), s.Pool, from, delivery, now, activation)
		if errors.Is(err, intake.ErrUnknownSource) {
			writeUnauthenticated(w)
			return
		}
		if err != nil {
			s.Metrics.Delivery(r.Context(), kind, "failed")
			writeInternal(w, r, "storing a delivery failed", err)
			return
		}
		s.Metrics.Delivery(r.Context(), kind, "stored")
		s.Metrics.Changes(r.Context(), result.Changed)
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *server) ping(w http.ResponseWriter, r *http.Request) {
	changed, err := s.Heartbeats.Ping(r.Context(), r.PathValue("token"))
	if errors.Is(err, heartbeat.ErrNotFound) {
		// As with wrong tokens: only unknown addresses count and only they are limited.
		if ok, retry := s.limits.unknownPing.Allow(s.clientKey(r)); !ok {
			writeRateLimited(w, retry)
			return
		}
		writeNotFound(w)
		return
	}
	if err != nil {
		writeInternal(w, r, "storing a ping failed", err)
		return
	}
	s.Metrics.Changes(r.Context(), changed)
	w.WriteHeader(http.StatusNoContent)
}

const (
	// keepAlive is how often the event stream sends a comment line.
	keepAlive = 20 * time.Second
	// writeDeadline is how long one write to the stream may take.
	writeDeadline = 10 * time.Second
)

// streamEvents sends the topics that changed. The stream ends when the client goes, when the
// shutdown begins or when the person may no longer read.
func (s *server) streamEvents(w http.ResponseWriter, r *http.Request) {
	id, ok := pathUUID(r, "organization_id")
	if !ok {
		writeNotFound(w)
		return
	}
	rc := http.NewResponseController(w)
	// Every write has a deadline: a client that stops reading must not hold the stream for ever.
	write := func(text string) error {
		_ = rc.SetWriteDeadline(time.Now().Add(writeDeadline))
		if _, err := io.WriteString(w, text); err != nil {
			return err
		}
		return rc.Flush()
	}
	ctx := r.Context()
	topics := s.Events.Subscribe(ctx, id)
	h := w.Header()
	h.Set("Content-Type", "text/event-stream")
	h.Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	// The server has a read timeout, which would end the stream.
	_ = rc.SetReadDeadline(time.Time{})
	if err := write(": connected\n\n"); err != nil {
		return
	}
	ticker := time.NewTicker(keepAlive)
	defer ticker.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case <-s.Lifecycle.Done():
			return
		case <-ticker.C:
			// The session may have ended or the address left the list since the stream began.
			if c, cerr := r.Cookie(s.Auth.SessionCookieName()); cerr != nil {
				return
			} else if _, aerr := s.Auth.Authenticate(ctx, c.Value); aerr != nil {
				return
			}
			err = write(": keep-alive\n\n")
		case topic, open := <-topics:
			if !open {
				return
			}
			if topic != events.Alerts && topic != events.Heartbeats {
				continue
			}
			err = write(fmt.Sprintf("event: %s\ndata: {}\n\n", topic))
		}
		if err != nil {
			return
		}
	}
}
