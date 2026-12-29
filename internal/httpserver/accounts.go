// SPDX-License-Identifier: Elastic-2.0

package httpserver

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/ostendorf-cloud/alert-board/internal/api/gen"
	"github.com/ostendorf-cloud/alert-board/internal/auth"
)

// openAccountRoutes include sign-in and mail links, so they need no session.
var openAccountRoutes = []string{
	"POST /v1/account-deletions/preview",
	"POST /v1/account-deletions/confirm",
	"POST /v1/email-confirmations/confirm",
	"GET /v1/sign-in-methods",
	"POST /v1/accounts",
	"POST /v1/sessions",
	"POST /v1/sessions/complete",
	"POST /v1/sessions/oidc/start",
	"POST /v1/sessions/passkeys/begin",
	"POST /v1/sessions/passkeys/finish",
	"POST /v1/oidc/results",
}

// accountRoutes need the session of the person whose account it is. No key and no token opens them.
var accountRoutes = []string{
	"GET /v1/sessions/current",
	"DELETE /v1/sessions/current",
	"GET /v1/accounts/current/profile",
	"PUT /v1/accounts/current/profile",
	"PUT /v1/accounts/current/profile/picture",
	"DELETE /v1/accounts/current/profile/picture",
	"GET /v1/accounts/{account_id}/pictures/{picture_version}",
	"GET /v1/accounts/current/sign-in-methods",
	"POST /v1/accounts/current/password",
	"POST /v1/accounts/current/credential-changes/passkeys/begin",
	"POST /v1/accounts/current/credential-changes/passkeys/finish",
	"POST /v1/accounts/current/credential-changes/oidc/start",
	"POST /v1/accounts/current/totp-enrollments",
	"POST /v1/accounts/current/totp-enrollments/confirm",
	"POST /v1/accounts/current/totp/disable",
	"POST /v1/accounts/current/totp/recovery-codes",
	"GET /v1/accounts/current/passkeys",
	"DELETE /v1/accounts/current/passkeys/{credentialId}",
	"POST /v1/accounts/current/passkeys/registration/begin",
	"POST /v1/accounts/current/passkeys/registration/finish",
	"POST /v1/accounts/current/oidc/start",
	"POST /v1/accounts/current/oidc/unlink",
	"GET /v1/accounts/current/api-keys",
	"POST /v1/accounts/current/api-keys",
	"DELETE /v1/accounts/current/api-keys/{id}",
	"GET /v1/accounts/current/deletion",
	"DELETE /v1/accounts/current/deletion",
	"POST /v1/accounts/current/email-confirmation",
	"POST /v1/accounts/current/deletion",
	"POST /v1/accounts/current/deletion/passkeys/begin",
	"POST /v1/accounts/current/deletion/passkeys/finish",
	"POST /v1/accounts/current/deletion/oidc/start",
}

// mountAccounts registers the shared accounts, each route by its own pattern, so that logs and
// metrics name it and no ID, and an unknown path below it gets the answer of every other one. The
// library checks the origin and the CSRF value of every write again.
func (s *server) mountAccounts(mux *http.ServeMux) {
	// The provider sends the browser here, from another origin.
	mux.Handle("GET /v1/oidc/{provider}/callback", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("provider") != auth.ProviderID {
			writeNotFound(w)
			return
		}
		s.Auth.ServeHTTP(w, r)
	}))
	for _, pattern := range slices.Concat(openAccountRoutes, accountRoutes) {
		open := slices.Contains(openAccountRoutes, pattern)
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			origin := r.Header.Get("Origin")
			if (origin != "" && origin != s.AppURL) || (writing(r.Method) && origin == "") {
				auth.Refuse(w, http.StatusForbidden, "forbidden")
				return
			}
			if _, ok := bearer(r); ok {
				auth.Refuse(w, http.StatusForbidden, "forbidden")
				return
			}
			s.Auth.ClearObsoleteCookies(w, r)
			if !open {
				user, err := s.Auth.Authenticate(r)
				if errors.Is(err, auth.ErrUnauthenticated) {
					auth.Refuse(w, http.StatusUnauthorized, "unauthorized")
					return
				}
				if err != nil {
					writeInternal(w, r, "checking the session failed", err)
					return
				}
				if writing(r.Method) && !user.ValidCSRF(r) {
					auth.Refuse(w, http.StatusForbidden, "forbidden")
					return
				}
			}
			s.Auth.ServeHTTP(w, r)
		})
	}
}

// GetDeletionImpact implements gen.StrictServerInterface.
func (a *api) GetDeletionImpact(ctx context.Context, _ gen.GetDeletionImpactRequestObject) (gen.GetDeletionImpactResponseObject, error) {
	all, required, err := a.Auth.Impact(ctx, userFrom(ctx).ID)
	if err != nil {
		return nil, err
	}
	out := gen.GetDeletionImpact200JSONResponse{AddressConfirmationRequired: required, Organizations: make([]gen.AffectedOrganization, len(all))}
	for i, o := range all {
		out.Organizations[i] = gen.AffectedOrganization{Id: o.ID, Name: o.Name, Deleted: o.OtherMembers == 0, Blocking: o.Blocking(), OtherMembers: o.OtherMembers}
	}
	return out, nil
}

// pictureType is what accounts-go makes of every uploaded picture.
const pictureType = "image/jpeg"

// ExportMe implements gen.StrictServerInterface.
func (a *api) ExportMe(ctx context.Context, _ gen.ExportMeRequestObject) (gen.ExportMeResponseObject, error) {
	e, err := a.Auth.Export(ctx, userFrom(ctx).ID)
	if err != nil {
		return nil, err
	}
	out := gen.AccountExport{
		Id: e.Account.ID, Email: e.Account.Email, CreatedAt: e.Account.CreatedAt.UTC(), DisplayName: e.Profile.DisplayName,
		Identities:   make([]gen.ExportedIdentity, len(e.Identities)),
		PersonalKeys: make([]gen.ExportedKey, len(e.Keys)),
		Memberships:  make([]gen.ExportedMembership, len(e.Memberships)),
	}
	if len(e.Profile.JPEG) > 0 {
		out.Picture = &gen.ExportedPicture{MediaType: pictureType, Data: e.Profile.JPEG}
	}
	for i, v := range e.Identities {
		out.Identities[i] = gen.ExportedIdentity{Issuer: v.Issuer, Subject: v.Subject, Email: v.Email, LinkedAt: v.CreatedAt.UTC()}
	}
	for i, k := range e.Keys {
		out.PersonalKeys[i] = gen.ExportedKey{
			Id: k.ID, Name: k.Name, Scope: k.Scope, CreatedAt: k.CreatedAt.UTC(),
			LastUsedAt: utc(k.LastUsedAt), ExpiresAt: utc(k.ExpiresAt), RevokedAt: utc(k.RevokedAt),
		}
	}
	for i, m := range e.Memberships {
		out.Memberships[i] = gen.ExportedMembership{OrganizationId: m.ID, OrganizationName: m.Name, Role: gen.OrganizationRole(m.Role), Since: m.CreatedAt.UTC()}
	}
	return gen.ExportMe200JSONResponse(out), nil
}
