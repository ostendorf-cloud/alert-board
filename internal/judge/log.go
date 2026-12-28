// SPDX-License-Identifier: Elastic-2.0

package judge

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	ai "github.com/ostendorf-cloud/ai-go"
)

// Warn logs only known causes. Wrappers and database errors can contain
// connection details, credentials or input from an alert.
func Warn(ctx context.Context, logger *slog.Logger, org uuid.UUID, operation string, err error) {
	logger.WarnContext(ctx, operation, "organization_id", org, "error", safeCause(err))
}

func safeCause(err error) string {
	for _, cause := range []error{
		context.Canceled, context.DeadlineExceeded, ai.ErrStorage, ai.ErrKey, ai.ErrInvalid,
		ai.ErrAccounting, ai.ErrSettlementConflict, ai.ErrTransport, ai.ErrProvider,
		ai.ErrRefused, ai.ErrTruncated, ai.ErrAnswer, ai.ErrOperatorDenied, ai.ErrForbidden,
		ai.ErrOperatorLimit, ai.ErrInstallationLimit, ai.ErrOwnLimit, ai.ErrNoModel,
	} {
		if errors.Is(err, cause) {
			return cause.Error()
		}
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return fmt.Sprintf("%T", err)
}
