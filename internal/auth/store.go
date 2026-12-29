// SPDX-License-Identifier: Elastic-2.0

package auth

import (
	"context"

	accounts "github.com/ostendorf-cloud/accounts-go"
)

// backendStore is what the board needs from the storage of accounts-go. Invitations and the
// import of Microsoft accounts are left out, so the library cannot switch them on.
type backendStore interface {
	accounts.TOTPStore
	accounts.PasskeyStore
	accounts.APIKeyStore
	accounts.OIDCReturnStore
	accounts.DeletionStore
	accounts.MailStore
	accounts.ProfileStore
	accounts.ProfileIdentityStore
}

// store tells the library about the provider that this package runs itself. Without it the library
// would count the provider as no way to sign in when somebody removes the last passkey.
type store struct {
	backendStore
	factors func() accounts.FirstFactors
}

func (s store) RemovePasskey(ctx context.Context, c accounts.Credential, h [32]byte, clock accounts.Clock, id []byte, _ accounts.FirstFactors, a accounts.Authorization) error {
	return s.backendStore.RemovePasskey(ctx, c, h, clock, id, s.factors(), a)
}

// authorized is a checked proof of the person who asks for a change.
type authorized struct {
	credential    accounts.Credential
	session       [32]byte
	authorization accounts.Authorization
}

// proofStore catches a proof after the library checked it, instead of removing a second factor.
type proofStore struct {
	store
	got *authorized
}

func (s proofStore) DisableEnrollment(_ context.Context, c accounts.Credential, h [32]byte, _ accounts.Clock, a accounts.Authorization) error {
	*s.got = authorized{credential: c, session: h, authorization: a}
	return nil
}

// prove checks session, CSRF value and proof with the code of the library, which has no call for it.
// The password is verified here. A challenge and a second factor are spent by whoever uses the result.
func (s *Service) prove(ctx context.Context, session, csrf string, proof accounts.CredentialProof) (authorized, error) {
	var got authorized
	svc, err := accounts.NewWithTOTP(s.config(proofStore{store: s.store, got: &got}), s.totp())
	if err != nil {
		return got, err
	}
	err = svc.DisableTOTP(ctx, session, csrf, proof)
	return got, err
}
