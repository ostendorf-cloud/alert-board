// SPDX-License-Identifier: Elastic-2.0

package hello

import (
	"context"
	"errors"
	"net/http"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

// Handlers implements the operations of the contract that belong to this domain.
type Handlers struct{}

// GetHello implements gen.StrictServerInterface. An invalid name is a 400 Problem, not an error.
func (Handlers) GetHello(_ context.Context, request gen.GetHelloRequestObject) (gen.GetHelloResponseObject, error) {
	message, err := Greet(request.Params.Name)
	if errors.Is(err, ErrNameLength) {
		detail := err.Error()
		return gen.GetHello400ApplicationProblemPlusJSONResponse{
			Title:  "The name is not valid",
			Status: http.StatusBadRequest,
			Detail: &detail,
		}, nil
	}
	if err != nil {
		return nil, err
	}
	return gen.GetHello200JSONResponse{Message: message}, nil
}
