// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/judge"
)

type modelEditorKey struct{}

func (a *api) GetModelSettings(ctx context.Context, r gen.GetModelSettingsRequestObject) (gen.GetModelSettingsResponseObject, error) {
	v, err := a.Models.Selection(ctx, r.OrganizationId)
	if err != nil {
		return gen.GetModelSettings503ApplicationProblemPlusJSONResponse(modelUnavailable(ctx, r.OrganizationId, "read model settings", err)), nil
	}
	edit, _ := ctx.Value(modelEditorKey{}).(bool)
	out := gen.GetModelSettings200JSONResponse{JudgmentLanguage: gen.JudgmentLanguage(v.Language), Edit: edit, AllowOwn: a.Models.Config.AllowOwn, SharedEligible: v.SharedEligible, OwnSaved: v.OwnSaved, Enabled: v.Activation != uuid.Nil, Source: "none"}
	out.HasKey = v.OwnSaved
	if v.SharedEligible {
		out.SharedName = optional(a.Models.Config.Operator.Model.Name)
		out.SharedRecipient = optional(a.Models.Policy.ProviderName)
		out.SharedCountry = optional(a.Models.Policy.ProviderCountry)
	}
	if v.Choice.Source != "" {
		out.Source = gen.ModelSettingsSource(v.Choice.Source)
		out.Name = optional(v.Choice.Model.Name)
		out.Protocol = optional(string(v.Choice.Model.Provider))
		out.Recipient = optional(v.Recipient)
		out.Country = optional(v.Country)
		out.Selection = optional(v.ID)
		out.BudgetLimited = a.Models.Admission.OperatorLimit != nil || a.Models.Admission.InstallationLimit != nil
		if v.Choice.Source == ai.Own {

			out.BudgetLimited = a.Models.Admission.OwnLimit != nil
			if edit {
				out.Endpoint = optional(v.Choice.Model.Endpoint)
			}
		}
	}
	return out, nil
}

func modelUnavailable(ctx context.Context, org uuid.UUID, operation string, err error) gen.ProblemApplicationProblemPlusJSONResponse {
	judge.Warn(ctx, loggerFrom(ctx), org, operation, err)
	return gen.ProblemApplicationProblemPlusJSONResponse(problem(503, gen.Unavailable, "Model settings unavailable", "Try again later."))
}

func selectionChanged() gen.ProblemApplicationProblemPlusJSONResponse {
	return gen.ProblemApplicationProblemPlusJSONResponse(problem(409, gen.Conflict, "Selection changed", "Review the current recipient."))
}

var countryCode = regexp.MustCompile("^[A-Z]{2}$")

func credentials(d gen.OwnModelInput) (ai.Credentials, bool) {
	var c ai.Credentials
	u, err := url.Parse(d.Endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil ||
		strings.ContainsAny(d.Endpoint, "?#\\") || len(d.Endpoint) > 2048 ||
		len(d.Name) > 256 || strings.TrimSpace(d.Name) == "" || !d.Protocol.Valid() ||
		!countryCode.MatchString(d.Country) || d.Retain != (d.Key == nil) {
		return c, false
	}
	c.Model = ai.Model{Provider: ai.Provider(d.Protocol), Endpoint: d.Endpoint, Name: d.Name}
	if d.Key != nil {
		if len(*d.Key) > 8192 || strings.TrimSpace(*d.Key) == "" {
			return c, false
		}
		c.Key = ai.NewSecret(*d.Key)
	}
	return c, true
}

const badModel = "Check the provider, endpoint, model, country and key choice."

func (a *api) SaveOwnModel(ctx context.Context, r gen.SaveOwnModelRequestObject) (gen.SaveOwnModelResponseObject, error) {
	if !a.Models.Config.AllowOwn {
		return gen.SaveOwnModel403ApplicationProblemPlusJSONResponse(ownForbidden()), nil
	}
	c, ok := credentials(*r.Body)
	if !ok {
		return gen.SaveOwnModel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badModel)}, nil
	}
	err := a.Models.SaveOwn(ctx, r.OrganizationId, c, r.Body.Country)
	if errors.Is(err, ai.ErrInvalid) {
		return gen.SaveOwnModel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badModel)}, nil
	}
	if err != nil {
		return gen.SaveOwnModel503ApplicationProblemPlusJSONResponse(modelUnavailable(ctx, r.OrganizationId, "save organization model", err)), nil
	}
	return gen.SaveOwnModel204Response{}, nil
}

func ownForbidden() gen.ProblemApplicationProblemPlusJSONResponse {
	return gen.ProblemApplicationProblemPlusJSONResponse(problem(403, gen.Forbidden, "Own models disabled", "The operator does not allow own models."))
}

func (a *api) RemoveOwnModel(ctx context.Context, r gen.RemoveOwnModelRequestObject) (gen.RemoveOwnModelResponseObject, error) {
	if err := a.Models.RemoveOwn(ctx, r.OrganizationId); err != nil {
		return gen.RemoveOwnModel503ApplicationProblemPlusJSONResponse(modelUnavailable(ctx, r.OrganizationId, "remove organization model", err)), nil
	}
	return gen.RemoveOwnModel204Response{}, nil
}

func (a *api) ActivateModel(ctx context.Context, r gen.ActivateModelRequestObject) (gen.ActivateModelResponseObject, error) {
	id := ""
	if r.Body.Selection != nil {
		id = *r.Body.Selection
	}
	if r.Body.Enabled != (r.Body.Selection != nil) || r.Body.Enabled && len(id) != 64 {
		return gen.ActivateModel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid("Include the displayed selection only when enabling.")}, nil
	}
	err := a.Models.Activate(ctx, r.OrganizationId, id)
	if errors.Is(err, judge.ErrSelection) {
		return gen.ActivateModel409ApplicationProblemPlusJSONResponse(selectionChanged()), nil
	}
	if err != nil {
		return gen.ActivateModel503ApplicationProblemPlusJSONResponse(modelUnavailable(ctx, r.OrganizationId, "change model activation", err)), nil
	}
	return gen.ActivateModel204Response{}, nil
}

func (a *api) TestModel(ctx context.Context, r gen.TestModelRequestObject) (gen.TestModelResponseObject, error) {
	if ok, _ := a.limits.testModel.Allow(r.OrganizationId.String()); !ok {
		return gen.TestModel429ApplicationProblemPlusJSONResponse(problem(http.StatusTooManyRequests, gen.RateLimited, "Too many requests", "")), nil
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	draft, id := r.Body.Draft, r.Body.Selection
	if (draft == nil) == (id == nil) || id != nil && len(*id) != 64 {
		return gen.TestModel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid("Choose a draft or the displayed selection.")}, nil
	}
	v, err := a.Models.Selection(ctx, r.OrganizationId)
	if err != nil {
		return gen.TestModel503ApplicationProblemPlusJSONResponse(modelUnavailable(ctx, r.OrganizationId, "select model for test", err)), nil
	}
	var d ai.Diagnostic
	if draft != nil {
		if !a.Models.Config.AllowOwn {
			return gen.TestModel403ApplicationProblemPlusJSONResponse(ownForbidden()), nil
		}
		c, ok := credentials(*draft)
		if !ok {
			return gen.TestModel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badModel)}, nil
		}
		d, err = v.Service.CheckOwnCapability(ctx, r.OrganizationId.String(), c, ai.CapabilityJSONSchema, 0)
	} else {
		if *id != v.ID {
			return gen.TestModel409ApplicationProblemPlusJSONResponse(selectionChanged()), nil
		}
		d, err = v.Service.CheckCapability(ctx, r.OrganizationId.String(), ai.CapabilityJSONSchema, 0)
	}
	if errors.Is(err, ai.ErrInvalid) {
		return gen.TestModel400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid(badModel)}, nil
	}
	result := diagnostic(d, err)
	if err != nil && result != "budget_denied" {
		judge.Warn(ctx, loggerFrom(ctx), r.OrganizationId, "test model", err)
	}
	return gen.TestModel200JSONResponse{Result: result}, nil
}

func diagnostic(d ai.Diagnostic, err error) gen.ModelDiagnosticResult {
	switch {
	case errors.Is(err, ai.ErrTruncated):
		return "truncated"
	case errors.Is(err, ai.ErrOperatorLimit), errors.Is(err, ai.ErrInstallationLimit), errors.Is(err, ai.ErrOwnLimit):
		return "budget_denied"
	case err == nil && d.Status == ai.Supported:
		return "supported"
	case d.Reason != "":
		return gen.ModelDiagnosticResult(d.Reason)
	default:
		return "unclear"
	}
}

// SetJudgmentLanguage implements gen.StrictServerInterface.
func (a *api) SetJudgmentLanguage(ctx context.Context, r gen.SetJudgmentLanguageRequestObject) (gen.SetJudgmentLanguageResponseObject, error) {
	if r.Body == nil || !r.Body.JudgmentLanguage.Valid() {
		return gen.SetJudgmentLanguage400ApplicationProblemPlusJSONResponse{ProblemApplicationProblemPlusJSONResponse: invalid("Choose en-US or de-DE.")}, nil
	}
	if err := a.Models.SetLanguage(ctx, r.OrganizationId, string(r.Body.JudgmentLanguage)); err != nil {
		return gen.SetJudgmentLanguage503ApplicationProblemPlusJSONResponse(modelUnavailable(ctx, r.OrganizationId, "change judgment language", err)), nil
	}
	return gen.SetJudgmentLanguage204Response{}, nil
}
