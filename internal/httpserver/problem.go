// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
)

// ProblemContentType is the media type of every error answer.
const ProblemContentType = "application/problem+json"

// WriteProblem is the one place that writes an error answer. The text is fixed: the cause of an
// error goes to the log and never into the answer.
func WriteProblem(w http.ResponseWriter, status int, title, detail string) {
	p := gen.Problem{Title: title, Status: status}
	if detail != "" {
		p.Detail = &detail
	}
	body, err := json.Marshal(p)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", ProblemContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

// requestError answers a request the generated code could not read, for example a name given
// twice. The text of the decoder can quote request values, so it is logged by type only.
func requestError(w http.ResponseWriter, r *http.Request, err error) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		WriteProblem(w, http.StatusRequestEntityTooLarge, "The request is too large", "")
		return
	}
	loggerFrom(r.Context()).WarnContext(r.Context(), "request could not be read", "error_type", errorType(err))
	WriteProblem(w, http.StatusBadRequest, "The request is not valid", "The request could not be read.")
}

// responseError answers when an operation returns an error. The cause is logged, not sent.
func responseError(w http.ResponseWriter, r *http.Request, err error) {
	loggerFrom(r.Context()).ErrorContext(r.Context(), "operation failed", "error", err)
	WriteProblem(w, http.StatusInternalServerError, "Internal error", "")
}

func errorType(err error) string {
	var invalid *gen.InvalidParamFormatError
	var required *gen.RequiredParamError
	var many *gen.TooManyValuesForParamError
	var unmarshal *gen.UnmarshalingParamError
	switch {
	case errors.As(err, &invalid):
		return "invalid_param:" + invalid.ParamName
	case errors.As(err, &required):
		return "required_param:" + required.ParamName
	case errors.As(err, &many):
		return "too_many_values:" + many.ParamName
	case errors.As(err, &unmarshal):
		return "unmarshal_param:" + unmarshal.ParamName
	default:
		return "unknown"
	}
}

// statusProbe records what a handler would answer, without answering.
type statusProbe struct {
	header http.Header
	status int
}

func (p *statusProbe) Header() http.Header         { return p.header }
func (p *statusProbe) Write(b []byte) (int, error) { return len(b), nil }
func (p *statusProbe) WriteHeader(status int)      { p.status = status }

// notMatched answers a request that no route matches: 405 with Allow when the path exists for
// other methods, 404 otherwise. Both are Problems.
func notMatched(mux *http.ServeMux, w http.ResponseWriter, r *http.Request) {
	h, _ := mux.Handler(r)
	probe := &statusProbe{header: http.Header{}}
	h.ServeHTTP(probe, r)
	if probe.status == http.StatusMethodNotAllowed {
		for _, allow := range probe.header.Values("Allow") {
			w.Header().Add("Allow", allow)
		}
		WriteProblem(w, http.StatusMethodNotAllowed, "Method not allowed", "")
		return
	}
	WriteProblem(w, http.StatusNotFound, "Not found", "")
}
