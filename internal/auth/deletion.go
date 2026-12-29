// SPDX-License-Identifier: Elastic-2.0

package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"

	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/account"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// confirmDeletion takes the last request of a deletion. Next to the proof of the library it needs the
// ID of every organization that is deleted with the account.
func (s *Service) confirmDeletion(shared http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.ownOrigin(r) {
			Refuse(w, http.StatusForbidden, "forbidden")
			return
		}
		user, err := s.Authenticate(r)
		if errors.Is(err, ErrUnauthenticated) {
			err = accounts.ErrUnauthorized
		} else if err == nil && !user.ValidCSRF(r) {
			err = accounts.ErrForbidden
		}
		if err != nil {
			s.refuse(w, r, "read the session", err)
			return
		}
		var body map[string]json.RawMessage
		var organizations []uuid.UUID
		if !decode(w, r, maxDeletionInput, &body) || body["organization_ids"] == nil ||
			json.Unmarshal(body["organization_ids"], &organizations) != nil || organizations == nil {
			Refuse(w, http.StatusBadRequest, "invalid")
			return
		}
		delete(body, "organization_ids")
		proof, err := json.Marshal(body)
		if err != nil {
			s.refuse(w, r, "read the proof", err)
			return
		}
		forward := r.Clone(account.WithConfirmation(r.Context(), organizations))
		forward.Body, forward.ContentLength = io.NopCloser(bytes.NewReader(proof)), int64(len(proof))
		s.deletionHandler(shared).ServeHTTP(w, forward)
	}
}

type deletionResponse struct {
	http.ResponseWriter
	accepted bool
}

func (w *deletionResponse) WriteHeader(status int) {
	w.accepted = status == http.StatusAccepted
	w.ResponseWriter.WriteHeader(status)
}

// A pending link can also return 202. An extra cleanup pass then finds no accepted deletion.
func (s *Service) deletionHandler(shared http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		response := &deletionResponse{ResponseWriter: w}
		shared.ServeHTTP(response, r)
		if !response.accepted {
			return
		}
		select {
		case s.wake <- struct{}{}:
		default:
		}
	}
}

// Run removes what expired and finishes accepted deletions, at the start, after each deletion and
// at every interval, until the context ends.
func (s *Service) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for ctx.Err() == nil {
		if err := s.Clean(ctx); err != nil && ctx.Err() == nil {
			s.o.Logger.ErrorContext(ctx, "cleaning up the accounts failed", "error", err)
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		case <-s.wake:
		}
	}
}

// Clean makes one pass. One part that fails does not stop the others.
func (s *Service) Clean(ctx context.Context) error {
	now := s.o.Now()
	expired := db.InTx(ctx, s.o.Pool, func(q *sqlcgen.Queries) error {
		for _, step := range []func(context.Context, time.Time) error{
			q.PruneAuthorizations, q.PruneThrottles, q.PruneAttempts, q.PruneReturns, q.PruneCeremonies,
			q.PruneDeletionChallenges, q.PruneEnrollments, q.DeleteExpiredSessions,
		} {
			if err := step(ctx, now); err != nil {
				return fmt.Errorf("remove expired sessions: %w", err)
			}
		}
		return nil
	})
	return errors.Join(expired, s.deletions.ForgetAbandoned(ctx), s.accounts.RunPendingDeletions(ctx))
}
