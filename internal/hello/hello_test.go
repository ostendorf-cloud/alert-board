// SPDX-License-Identifier: Elastic-2.0

package hello_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/ostendorf-cloud/alert-board/internal/hello"
)

func ptr(s string) *string { return &s }

func TestGreet(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   *string
		want    string
		wantErr error
	}{
		{"no name greets the world", nil, "Hello, world!", nil},
		{"a name", ptr("Ada"), "Hello, Ada!", nil},
		{"one character", ptr("A"), "Hello, A!", nil},
		{"the longest name", ptr(strings.Repeat("a", 64)), "Hello, " + strings.Repeat("a", 64) + "!", nil},
		{"characters count, not bytes", ptr(strings.Repeat("ä", 64)), "Hello, " + strings.Repeat("ä", 64) + "!", nil},
		{"an empty name", ptr(""), "", hello.ErrNameLength},
		{"a name that is too long", ptr(strings.Repeat("a", 65)), "", hello.ErrNameLength},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := hello.Greet(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Greet() error = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("Greet() = %q, want %q", got, tt.want)
			}
		})
	}
}
