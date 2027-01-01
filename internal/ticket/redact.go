// SPDX-License-Identifier: Elastic-2.0

package ticket

import (
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

const redacted = "[redacted]"

// credentials match secret values. Each group is a value to remove. A nested group is the part that
// can also appear without its prefix.
var credentials = []*regexp.Regexp{
	// User information in a URL of any scheme. A password can hold a slash or an at sign.
	regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://([^\s:/?#@]*:(\S+))@`),
	// A data source name without a scheme, for example app:value@tcp(db:3306).
	regexp.MustCompile(`(?i)(?:^|[\s"'=(])[\w.-]+:([^\s/:@]+)@(?:(?:tcp|udp|unix)\(|[a-z0-9.-]+:[0-9]{2,5}\b)`),
	regexp.MustCompile(`(?i)(/v1/pings/([^\s/?#"'<>]+)\S*)`),
	regexp.MustCompile(`(?i)hooks\.slack\.com/(?:services|workflows|triggers)/(\S+)`),
	regexp.MustCompile(`(?i)/api/webhooks/(\S+)`),
	regexp.MustCompile(`(?i)[?&](?:key|code|sig|k)=([^\s&#]+)`),
	// A name that holds one of these words, as in DB_PASSWORD, clientSecret or X-Api-Key.
	regexp.MustCompile(`(?i)(?:passw(?:or)?d|passphrase|pwd|secret|token|api[ _-]?key|access[_-]?key|private[_-]?key|signature|credential)[\w.-]*` + assigned),
	// Shorter words count only on their own: compass and author are harmless.
	regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(?:pass|auth|authorization|cookie|sig)` + assigned),
	regexp.MustCompile(`(?i)(?:password|passwd|passphrase|pwd|secret|token|api[ _-]?key)\s+(?:is\s+)?["']?([^\s"']*[0-9][^\s"']{3,}|[^\s"']{5,}[0-9][^\s"']*)`),
	regexp.MustCompile(`(?i)\bbearer\s+([^\s"']+)`),
	regexp.MustCompile(`(?i)authorization["'\\]*\s*[:=]\s*["'\\]*(?:basic|digest|token)\s+([^\s"']+)`),
	regexp.MustCompile(`(-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$))`),
	// Formats that vendors document.
	regexp.MustCompile(`\b((?:AKIA|ASIA|ABIA|ACCA)[A-Z0-9]{16})\b`),
	regexp.MustCompile(`\b(AIza[\w-]{30,}|ya29\.[\w.-]+|eyJ[\w-]{8,}\.[\w-]+(?:\.[\w-]*)?|SG\.[\w-]{16,}\.[\w-]+)`),
	regexp.MustCompile(`(?i)(?:^|[^a-z0-9])((?:wkp|ab[rksp]|gh[pousr]|github_pat|dop_v1|[rs]k_(?:live|test))_([\w-]+))`),
	regexp.MustCompile(`\b((?:npm|hf)_[A-Za-z0-9]{20,})`),
	regexp.MustCompile(`(?i)\b((?:sk|xox[a-z]|xapp|glpat)-([\w-]{8,}))`),
	regexp.MustCompile(`([0-9]{6,}:([\w-]{20,}))`),
}

// assigned is a value after a name, also inside JSON and escaped JSON.
const assigned = `["'\\]*\s*[:=]\s*(?:\\?"([^"]+)|\\?'([^']+)|([^\s"']+))`

var (
	sensitiveName = regexp.MustCompile(`(?i)passw(?:or)?d|passphrase|pwd|secret|token|api[ _-]?key|access[_-]?key|private[_-]?key|signature|credential|^(?:pass|auth|authorization|cookie|sig)$`)
	// A user name alone in a URL can be a token, but it is too often a plain word to look for it elsewhere.
	userInfo  = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://([^\s/?#@]+)@`)
	longWord  = regexp.MustCompile(`[A-Za-z0-9_+/=-]{20,}`)
	wordPiece = regexp.MustCompile(`[A-Z]?[a-z]+|[A-Z]+|[0-9]+`)
	urlQuery  = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://[^\s?#]*\?)\S+`)
)

// harmless are words that follow "token" or "auth" in plain text.
var harmless = []string{"", "basic", "bearer", "digest", "token", "tokens", "auth", "authentication", "authorization", "null", "true", "false", redacted}

// random tells a generated value from a name: a name consists of words, so its characters change
// their kind less often. Names of pods and metrics join short parts, but in one case only.
func random(word string) bool {
	if !strings.ContainsAny(word, "0123456789") {
		return false
	}
	if strings.ContainsAny(word, "_-/") && (word == strings.ToLower(word) || word == strings.ToUpper(word)) {
		return false
	}
	pieces := wordPiece.FindAllString(word, -1)
	// A long value leaves less doubt, so it may hold longer parts.
	limit := 6
	if len(word) >= 32 {
		limit = 7
	}
	return len(pieces) > 1 && 2*len(word) < limit*len(pieces)
}

// plain puts a text on one line and drops invisible characters, so that they cannot split a secret.
func plain(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Cf, r) {
			return -1
		}
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, value)
	return strings.Join(strings.Fields(value), " ")
}

// secretSpans returns the start and end of each secret value in a plain text.
func secretSpans(text string) [][2]int {
	var spans [][2]int
	add := func(from, to int) {
		if from >= 0 && !slices.Contains(harmless, strings.ToLower(text[from:to])) {
			spans = append(spans, [2]int{from, to})
		}
	}
	for _, re := range credentials {
		for _, m := range re.FindAllStringSubmatchIndex(text, -1) {
			for i := 2; i < len(m); i += 2 {
				add(m[i], m[i+1])
			}
		}
	}
	for _, m := range longWord.FindAllStringIndex(text, -1) {
		if random(text[m[0]:m[1]]) {
			add(m[0], m[1])
		}
	}
	return spans
}

// secretsOf collects the secret values of an alert. Any other field can repeat one without its label.
func secretsOf(m candidate) []string {
	var found []string
	add := func(value string) {
		short, _, _ := strings.Cut(strings.NewReplacer(";", ",", "&", ",", "}", ",").Replace(value), ",")
		decoded, err := url.PathUnescape(value)
		if err != nil {
			decoded = value
		}
		for _, v := range []string{value, strings.Trim(value, `.,;:!)]}&\`), short, decoded} {
			if !slices.Contains(harmless, strings.ToLower(v)) && !slices.Contains(found, v) {
				found = append(found, v)
			}
		}
	}
	scan := func(text string) {
		text = plain(text)
		for _, s := range secretSpans(text) {
			add(text[s[0]:s[1]])
		}
	}
	for _, text := range []string{m.Title, m.Name, m.Description, m.Link} {
		scan(text)
	}
	var labels map[string]string
	if json.Unmarshal(m.Labels, &labels) != nil {
		scan(string(m.Labels))
	}
	for name, value := range labels {
		if sensitiveName.MatchString(name) {
			add(plain(value))
		}
		scan(value)
	}
	return found
}

// redact removes secret values from a text and keeps the rest. known holds the values of other fields.
func redact(text string, known []string) string {
	text = plain(text)
	spans := secretSpans(text)
	for _, m := range userInfo.FindAllStringSubmatchIndex(text, -1) {
		spans = append(spans, [2]int{m[2], m[3]})
	}
	for _, value := range known {
		pattern := `(?i)` + regexp.QuoteMeta(value)
		if len(value) < 6 {
			// A short value can be part of an ordinary word.
			pattern = `(?i)(?:^|[^\pL\pN])(` + regexp.QuoteMeta(value) + `)(?:$|[^\pL\pN])`
		}
		for _, m := range regexp.MustCompile(pattern).FindAllStringSubmatchIndex(text, -1) {
			spans = append(spans, [2]int{m[len(m)-2], m[len(m)-1]})
		}
	}
	slices.SortFunc(spans, func(a, b [2]int) int { return a[0] - b[0] })
	var out strings.Builder
	end := 0
	for _, s := range spans {
		if s[0] >= end {
			out.WriteString(text[end:s[0]] + redacted)
		}
		end = max(end, s[1])
	}
	out.WriteString(text[end:])
	return urlQuery.ReplaceAllString(out.String(), "${1}"+redacted)
}
