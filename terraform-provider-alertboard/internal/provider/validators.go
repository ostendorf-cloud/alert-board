// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

const (
	maxName   = 80
	maxChatID = 64
)

func nameRules() []validator.String {
	return []validator.String{stringvalidator.UTF8LengthBetween(1, maxName), trimmed{}}
}

func chatIDRules() []validator.String {
	return []validator.String{stringvalidator.LengthBetween(1, maxChatID), trimmed{}}
}

// trimmed refuses white space at both ends. The API removes it, so the state would differ from the
// configuration.
type trimmed struct{}

// Description implements validator.Describer.
func (trimmed) Description(context.Context) string {
	return "value must not start or end with white space"
}

// MarkdownDescription implements validator.Describer.
func (t trimmed) MarkdownDescription(ctx context.Context) string { return t.Description(ctx) }

// ValidateString implements validator.String.
func (t trimmed) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if value := req.ConfigValue.ValueString(); value != strings.TrimSpace(value) {
		resp.Diagnostics.AddAttributeError(req.Path, "White space at the start or the end", "The "+t.Description(ctx)+".")
	}
}
