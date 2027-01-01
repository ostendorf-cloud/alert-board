// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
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
	intakeOpsgeniePath     = "/v1/intake/opsgenie"
	opsgeniePost           = "POST " + intakeOpsgeniePath + "/v2/alerts"
	opsgenieDelete         = "DELETE " + intakeOpsgeniePath + "/v2/alerts/{alias}"
	pingPath               = "/v1/pings/"
)

// guardedMux registers every route behind the check of who calls.
type guardedMux struct {
	mux    *http.ServeMux
	server *server
}

func (g *guardedMux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	switch pattern {
	case "POST /v1/organizations/{organization_id}/sources", "PATCH /v1/organizations/{organization_id}/sources/{source_id}":
		h = checkNonNullField(h, "default_severity", badDefaultSeverity)
	case "POST /v1/organizations/{organization_id}/alerts/{alert_id}/tickets":
		h = checkNonNullField(h, "state", badTicketState)
	}
	g.mux.HandleFunc(pattern, g.server.guard(pattern, h))
}

// The generated pointer treats explicit null as omission. Only omission is valid.
func checkNonNullField(next http.HandlerFunc, name, detail string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			requestError(w, r, err)
			return
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(body, &fields); err != nil {
			requestError(w, r, err)
			return
		}
		for key, value := range fields {
			if strings.EqualFold(key, name) && bytes.Equal(value, []byte("null")) {
				WriteProblem(w, http.StatusBadRequest, gen.InvalidRequest, "The request is not valid", detail)
				return
			}
		}
		r.Body = io.NopCloser(bytes.NewReader(body))
		next(w, r)
	}
}

func (g *guardedMux) ServeHTTP(w http.ResponseWriter, r *http.Request) { g.mux.ServeHTTP(w, r) }

// mountByHand registers the routes the generator leaves out: a redirect, a stream, and
// the bodies and tokens of machines.
func (s *server) mountByHand(mux *guardedMux) {
	mux.HandleFunc("GET "+ticket.CallbackPath, s.finishGitHubTarget)
	mux.HandleFunc("GET /v1/organizations/{organization_id}/events", s.streamEvents)
	mux.HandleFunc("POST "+intakeAlertmanagerPath, s.receive(intake.KindAlertmanager, intake.ParseAlertmanager))
	mux.HandleFunc("POST "+intakeUptimeKumaPath, s.receive(intake.KindUptimeKuma, intake.ParseUptimeKuma))
	mux.HandleFunc(opsgeniePost, s.receive(intake.KindOpsgenie, intake.ParseOpsgenie))
	mux.HandleFunc(opsgenieDelete, func(w http.ResponseWriter, r *http.Request) {
		s.receive(intake.KindOpsgenie, func(body []byte, _ time.Time) (intake.Delivery, error) {
			return intake.DeleteOpsgenie(r.PathValue("alias"), r.URL.Query()["identifierType"], body)
		})(w, r)
	})
	mux.HandleFunc("GET /v1/pings/{token}", s.ping)
	mux.HandleFunc("POST /v1/pings/{token}", s.ping)
}

func locale(value string) string {
	if value == "de-DE" {
		return value
	}
	return "en-US"
}

type parser func([]byte, time.Time) (intake.Delivery, error)

// receive takes the deliveries of one kind of source.
func (s *server) receive(kind string, parse parser) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme := "Bearer"
		if kind == intake.KindOpsgenie {
			scheme = "GenieKey"
		}
		value, ok := authorization(r, scheme)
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
			writeInternal(w, r, "checking the source failed", errors.New("source lookup failed"))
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
			s.Metrics.Delivery(r.Context(), kind, "refused")
			s.refuseToken(w, r)
			return
		}
		if err != nil {
			s.Metrics.Delivery(r.Context(), kind, "failed")
			writeInternal(w, r, "storing a delivery failed", errors.New("delivery transaction failed"))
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
			// The session or the membership may have ended, or the address left the list, since the start.
			user, aerr := s.Auth.Authenticate(r)
			if aerr != nil {
				return
			}
			if _, member, merr := s.role(ctx, id, user.ID); merr != nil || !member {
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
