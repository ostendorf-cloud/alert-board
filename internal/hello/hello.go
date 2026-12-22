// SPDX-License-Identifier: Elastic-2.0

// Package hello is the greeting of the API. It is the example domain: replace it with your own.
package hello

import (
	"errors"
	"unicode/utf8"
)

// MaxNameLength is the longest name in characters, as in api/openapi.yaml.
const MaxNameLength = 64

// ErrNameLength means the name is empty or longer than MaxNameLength.
var ErrNameLength = errors.New("the name must have 1 to 64 characters")

// Greet returns the greeting for name. An empty name greets the world, and name is nil when the
// caller sent none.
func Greet(name *string) (string, error) {
	if name == nil {
		return "Hello, world!", nil
	}
	if n := utf8.RuneCountInString(*name); n < 1 || n > MaxNameLength {
		return "", ErrNameLength
	}
	return "Hello, " + *name + "!", nil
}
