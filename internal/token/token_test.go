// SPDX-License-Identifier: Elastic-2.0

package token_test

import (
	"strings"
	"testing"

	"github.com/ostendorf-cloud/alert-board/internal/token"
)

func TestValid(t *testing.T) {
	t.Parallel()
	const varied = "0123456789abcdef" // 16 different characters
	of := func(n int) string { return strings.Repeat(varied, n/16+1)[:n] }
	tests := []struct {
		name, prefix, value string
		want                bool
	}{
		{"a generated source token", token.PrefixSource, token.New(token.PrefixSource), true},
		{"a generated ping token", token.PrefixPing, token.New(token.PrefixPing), true},
		{"the shortest", token.PrefixSource, "abs_" + of(43), true},
		{"the longest", token.PrefixSource, "abs_" + of(128), true},
		{"- and _", token.PrefixSource, "abs_-_" + of(43), true},
		{"one too short", token.PrefixSource, "abs_" + of(42), false},
		{"one too long", token.PrefixSource, "abs_" + of(129), false},
		{"15 different characters", token.PrefixSource, "abs_" + strings.ReplaceAll(of(43), "f", "0"), false},
		{"one repeated character", token.PrefixSource, "abs_" + strings.Repeat("a", 43), false},
		{"the other prefix", token.PrefixSource, "abp_" + of(43), false},
		{"no prefix", token.PrefixSource, of(47), false},
		{"the prefix only", token.PrefixSource, "abs_", false},
		{"empty", token.PrefixSource, "", false},
		{"padding", token.PrefixSource, "abs_" + of(43) + "=", false},
		{"a slash", token.PrefixPing, "abp_" + of(43) + "/", false},
		{"a line break", token.PrefixSource, "abs_" + of(43) + "\n", false},
		{"another letter", token.PrefixSource, "abs_" + of(43) + "ä", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := token.Valid(tt.prefix, tt.value); got != tt.want {
				t.Errorf("Valid = %t, want %t", got, tt.want)
			}
		})
	}
}
