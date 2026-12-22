// SPDX-License-Identifier: Elastic-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/token"
)

// touchInterval is the shortest time between two updates of the last use of a token.
const touchInterval = time.Minute

// ErrTokenNotFound says that the organization has no such token.
var ErrTokenNotFound = errors.New("no such token")

// APIToken is a token that reads an organization.
type APIToken = sqlcgen.InsertAPITokenRow

// CreateToken makes an API token. Its value is not stored.
func (s *Service) CreateToken(ctx context.Context, organizationID uuid.UUID, name string) (APIToken, string, error) {
	value := token.New(token.PrefixAPI)
	row, err := sqlcgen.New(s.o.Pool).InsertAPIToken(ctx, sqlcgen.InsertAPITokenParams{
		ID: uuid.Must(uuid.NewV7()), OrganizationID: organizationID, Name: name, TokenHash: token.Hash(value),
	})
	if err != nil {
		return APIToken{}, "", fmt.Errorf("insert the token: %w", err)
	}
	return row, value, nil
}

// ListTokens returns one page of the tokens of an organization.
func (s *Service) ListTokens(ctx context.Context, organizationID uuid.UUID, p page.Request) ([]APIToken, string, error) {
	rows, err := sqlcgen.New(s.o.Pool).ListAPITokens(ctx, sqlcgen.ListAPITokensParams{OrganizationID: organizationID, After: p.Cursor, MaxRows: p.Rows()})
	if err != nil {
		return nil, "", fmt.Errorf("list the tokens: %w", err)
	}
	out := make([]APIToken, len(rows))
	for i, r := range rows {
		out[i] = APIToken(r)
	}
	out, next := page.Cut(p, out, func(t APIToken) uuid.UUID { return t.ID })
	return out, next, nil
}

// RevokeToken ends a token.
func (s *Service) RevokeToken(ctx context.Context, organizationID, id uuid.UUID) error {
	now := s.o.Now()
	n, err := sqlcgen.New(s.o.Pool).RevokeAPIToken(ctx, sqlcgen.RevokeAPITokenParams{OrganizationID: organizationID, ID: id, Now: &now})
	if err != nil {
		return fmt.Errorf("revoke the token: %w", err)
	}
	if n == 0 {
		return ErrTokenNotFound
	}
	return nil
}

// TokenOrganization returns the organization an API token may read.
func (s *Service) TokenOrganization(ctx context.Context, value string) (uuid.UUID, error) {
	q := sqlcgen.New(s.o.Pool)
	row, err := q.FindAPIToken(ctx, token.Hash(value))
	if db.IsNoRows(err) {
		return uuid.Nil, ErrUnauthenticated
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("find the token: %w", err)
	}
	now := s.o.Now()
	if row.LastUsedAt == nil || now.Sub(*row.LastUsedAt) >= touchInterval {
		err := q.TouchAPIToken(ctx, sqlcgen.TouchAPITokenParams{OrganizationID: row.OrganizationID, ID: row.ID, Now: &now})
		if err != nil {
			return uuid.Nil, fmt.Errorf("store the use of the token: %w", err)
		}
	}
	return row.OrganizationID, nil
}
