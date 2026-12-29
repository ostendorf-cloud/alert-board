// SPDX-License-Identifier: Elastic-2.0

package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	accounts "github.com/ostendorf-cloud/accounts-go"

	"github.com/ostendorf-cloud/alert-board/internal/token"
)

// The two ways a personal key is used.
const (
	ChannelREST = "rest"
	ChannelMCP  = "mcp"
)

// IsPersonal reports whether a bearer looks like the key of a person.
func IsPersonal(value string) bool { return strings.HasPrefix(value, token.PrefixPersonal) }

// Personal returns the person of a personal key. It reads only, and only while the key is valid and
// the person is on the list of allowed addresses.
func (s *Service) Personal(ctx context.Context, value, channel string) (uuid.UUID, error) {
	principal, err := s.accounts.VerifyAPIKey(ctx, value, channel, ScopeRead)
	if errors.Is(err, accounts.ErrUnauthorized) || errors.Is(err, accounts.ErrForbidden) {
		return uuid.Nil, ErrUnauthenticated
	}
	if err != nil {
		return uuid.Nil, fmt.Errorf("check the personal key: %w", err)
	}
	return principal.Account.ID, nil
}
