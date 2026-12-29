// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"errors"
	"net/http"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
	"github.com/ostendorf-cloud/alert-board/internal/setup"
	"github.com/ostendorf-cloud/alert-board/internal/token"
)

const (
	suffixRule     = " followed by 43 to 128 characters of A-Z, a-z, 0-9, - and _, at least 16 of them different."
	badSourceToken = "token needs to be " + token.PrefixSource + suffixRule
	badPingToken   = "token needs to be " + token.PrefixPing + suffixRule
)

// tokenValue is the token that the caller supplied, or a new one without it. It is false when the
// supplied one does not have the form.
func tokenValue(prefix string, supplied *string) (secret.String, bool) {
	if supplied == nil {
		return secret.String(token.New(prefix)), true
	}
	return secret.String(*supplied), token.Valid(prefix, *supplied)
}

// byToken reports whether an API token calls, and not a signed-in person.
func byToken(ctx context.Context) bool { return tokenFrom(ctx).ID != uuid.Nil }

// conflict is the answer to a create or a replacement that meets an existing entry. It is false for
// every other error.
func conflict(err error) (gen.Problem, bool) {
	var taken *setup.NameTakenError
	switch {
	case errors.As(err, &taken):
		p := problem(http.StatusConflict, gen.Conflict, "The name is taken", "Read the entry with existing_id. Import it when it is the same one, or choose another name.")
		p.ExistingId = &taken.ID
		return p, true
	case errors.Is(err, setup.ErrSecretUsed):
		return problem(http.StatusConflict, gen.Conflict, "The token cannot be used", "Send a newly generated token, or none to let the server generate one."), true
	default:
		return gen.Problem{}, false
	}
}

// setupChanged logs a change of a source, a Heartbeat or a channel and who made it. It runs after
// the change is stored. The logger adds the request ID.
func setupChanged(ctx context.Context, operation string, organizationID uuid.UUID, resource string, id uuid.UUID) {
	fields := []any{"operation", operation, "organization_id", organizationID, "resource_type", resource, "resource_id", id}
	if t := tokenFrom(ctx); byToken(ctx) {
		fields = append(fields, "actor_type", "token", "actor_id", t.ID, "token_name", t.Name)
	} else {
		fields = append(fields, "actor_type", "user", "actor_id", userFrom(ctx).ID)
	}
	loggerFrom(ctx).InfoContext(ctx, "setup changed", fields...)
}
