// SPDX-License-Identifier: Elastic-2.0

package address_test

import (
	"strings"
	"testing"

	"github.com/ostendorf-cloud/alert-board/internal/address"
)

func TestValid(t *testing.T) {
	t.Parallel()
	for email, want := range map[string]bool{
		"ada@example.com": true, "Ada@Example.com": true, "ada@intranet": true, "": false, " ": false, "ada": false,
		" ada@example.com": false, "Ada <ada@example.com>": false, "ada@example.com\x00": false,
		"\u212aim@example.com": false, strings.Repeat("a", 250) + "@example.com": false,
	} {
		if got := address.Valid(email); got != want {
			t.Errorf("Valid(%q) = %t, want %t", email, got, want)
		}
	}
	if got := address.Key(" Ada@Example.com "); got != "ada@example.com" {
		t.Errorf("Key = %q", got)
	}
}
