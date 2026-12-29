// SPDX-License-Identifier: Elastic-2.0

// Package token makes the random secrets that machines and browsers present, and their hashes.
// Only the hash of a secret is stored.
package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"strings"
)

// The prefixes say what a token is for, so that a leaked one can be recognized.
const (
	PrefixAPI = "abr_"
	// PrefixPersonal starts the read-only key of a person.
	PrefixPersonal = "abk_"
	PrefixSource   = "abs_"
	PrefixPing     = "abp_"
)

// New returns prefix followed by 32 random bytes as unpadded base64url.
func New(prefix string) string {
	b := make([]byte, 32)
	// crypto/rand.Read never returns an error on a supported system.
	_, _ = rand.Read(b)
	return prefix + base64.RawURLEncoding.EncodeToString(b)
}

const (
	minSupplied  = 43
	maxSupplied  = 128
	minDifferent = 16
)

// Valid reports whether a caller may supply value as a token with the prefix. The form cannot prove
// that the value is random. It only refuses one that is short or repeats few characters.
func Valid(prefix, value string) bool {
	suffix, ok := strings.CutPrefix(value, prefix)
	if !ok || len(suffix) < minSupplied || len(suffix) > maxSupplied {
		return false
	}
	different := map[rune]struct{}{}
	for _, c := range suffix {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '-', c == '_':
			different[c] = struct{}{}
		default:
			return false
		}
	}
	return len(different) >= minDifferent
}

// Hash is the SHA-256 of a token. A token holds 256 bits of randomness, so a fast hash is enough.
func Hash(t string) []byte {
	sum := sha256.Sum256([]byte(t))
	return sum[:]
}
