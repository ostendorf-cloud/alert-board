// SPDX-License-Identifier: Elastic-2.0

// Package address says which email addresses an account can have and when two are the same.
package address

import (
	"net/mail"
	"strings"
	"unicode"
)

const maxLength = 254

// Key is the form in which addresses are compared. The library accounts-go makes the same one.
func Key(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// Valid reports whether an account can have this address.
func Valid(email string) bool {
	for _, r := range email {
		// Such a letter would become an ASCII one in the key and so the address of somebody else.
		if r > unicode.MaxASCII && unicode.ToLower(r) <= unicode.MaxASCII {
			return false
		}
	}
	parsed, err := mail.ParseAddress(email)
	return len(email) <= maxLength && !strings.ContainsRune(email, 0) && err == nil && parsed.Address == email
}
