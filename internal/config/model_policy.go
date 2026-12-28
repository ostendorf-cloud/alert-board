// SPDX-License-Identifier: Elastic-2.0

package config

import (
	"strconv"
	"strings"

	ai "github.com/ostendorf-cloud/ai-go"

	"github.com/ostendorf-cloud/alert-board/internal/seal"
)

// ModelPolicy holds the installation's access rules separately from sign-in.
type ModelPolicy struct {
	AllowOwn        bool
	SealingKey      ai.Secret
	ProviderName    string
	ProviderCountry string
	emails          map[string]bool
}

// AllowsOwner checks the verified email of the single organization owner.
// Processing location and consent are separate checks.
func (p ModelPolicy) AllowsOwner(email string) bool {
	email = strings.ToLower(strings.TrimSpace(email))
	return email != "" && (p.emails == nil || p.emails[email])
}

// AllowsShared requires a named recipient and an explicit processing
// declaration even for a private endpoint or the default Claude model.
func (p ModelPolicy) AllowsShared(email string) bool {
	return p.ProviderName != "" && (p.ProviderCountry == "DE" || p.ProviderCountry == "local") && p.AllowsOwner(email)
}

func (r *reader) modelPolicy() ModelPolicy {
	p := ModelPolicy{ProviderName: strings.TrimSpace(r.value("AI_PROVIDER_NAME")), ProviderCountry: strings.TrimSpace(r.value("AI_PROVIDER_COUNTRY"))}
	if list, ok := r.getenv(Prefix + "AI_ALLOWED_EMAILS"); ok {
		p.emails = make(map[string]bool)
		for entry := range strings.SplitSeq(list, ",") {
			p.emails[strings.ToLower(strings.TrimSpace(entry))] = true
		}
	}
	if raw := r.optionalSecret("AI_SEALING_KEY"); raw != "" {
		key, err := seal.ParseKey(raw.Reveal())
		if err != nil {
			r.fail("AI_SEALING_KEY", "%v", err)
		} else {
			p.SealingKey = ai.NewSecret(string(key))
			p.AllowOwn = true
		}
	}
	if value := r.value("AI_ALLOW_OWN"); value != "" {
		allow, err := strconv.ParseBool(value)
		if err != nil {
			r.fail("AI_ALLOW_OWN", "want true or false")
		}
		p.AllowOwn = p.AllowOwn && allow
	}
	return p
}
