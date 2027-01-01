// SPDX-License-Identifier: Elastic-2.0

package ticket

import (
	"encoding/base64"
	"encoding/json"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const redacted = "[redacted]"

const (
	proseName      = `passw(?:or)?d|passphrase|pwd|secret|token|api[ _-]?key|passwort|kennwort|(?:zugangs|api)[ _-]?schl(?:ü|ue)ssel`
	credentialName = proseName + `|access[_-]?key|private[_-]?key|signature|credential`
)

// credentials match secret values. Each group is a value to remove. A nested group is the part that
// can also appear without its prefix.
var credentials = []*regexp.Regexp{
	// User information in a URL of any scheme. A password can hold a slash or an at sign.
	regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://([^\s:/?#@]*:(\S+))@`),
	// A data source name without a scheme, for example app:value@tcp(db:3306).
	regexp.MustCompile(`(?i)(?:^|[\s"'=(])[\w.-]+:([^\s/:@]+)@(?:(?:tcp|udp|unix)\(|[a-z0-9.-]+:[0-9]{2,5}\b)`),
	regexp.MustCompile(`(?i)(/v1/pings/([^\s/?#"'<>]+)\S*)`),
	regexp.MustCompile(`(?i)hooks\.slack[\w.-]*(?::[0-9]+)?/(?:services|workflows|triggers)/(\S+)`),
	regexp.MustCompile(`(?i)/api/webhooks/(\S+)`),
	regexp.MustCompile(`(?i)[?&](?:key|code|sig|k)=([^\s&#]+)`),
	// A name that holds one of these words, as in DB_PASSWORD, clientSecret or X-Api-Key.
	regexp.MustCompile(`(?i)(?:` + credentialName + `)[\w.-]*` + assigned),
	// Shorter words count only on their own: compass and author are harmless.
	regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(?:` + shortName + `|auth|authorization|cookie|sig)` + assigned),
	regexp.MustCompile(`(?i)(?:` + proseName + `)\s+(?:(?:is|ist)\s+)?["']?([^\s"']*[0-9][^\s"']{3,}|[^\s"']{5,}[0-9][^\s"']*)`),
	regexp.MustCompile(`(?i)\bbearer\s+([^\s"']+)`),
	regexp.MustCompile(`(?i)authorization["'\\]*\s*[:=]\s*["'\\]*(?:basic|digest|token)\s+([^\s"']+)`),
	// Options of command line tools: curl -u user:value, mysql -pvalue, sshpass -p value.
	regexp.MustCompile(`(?i)(?:^|\s)(?:-[a-z]{0,5}u\s+|-u|--(?:proxy-)?user[\s=]+)(?:\\?"[^\s":]*:([^"]+)|\\?'[^\s':]*:([^']+)|[^\s"':]*:([^\s"']+))`),
	regexp.MustCompile(`\b(?i:mysql|mariadb)[\w-]*\s(?:.*?\s)?-p` + argument),
	regexp.MustCompile(`\b(?i:sshpass)\s+-p\s*` + argument),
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

// argument is the value of a command line option.
const argument = `(?:\\?"([^"]+)|\\?'([^']+)|([^\s"']+))`

// shortName is a short name of a password. Other words end in "pass" too, so its prefixes are listed.
const shortName = `(?:pg|db|my|mysql|redis|mongo|smtp|mail|ssh|ldap|user|root|admin)?pass`

var (
	sensitiveName = regexp.MustCompile(`(?i)` + credentialName + `|(?:^|[^a-z0-9])` + shortName + `$|^(?:auth|authorization|cookie|sig)$`)
	// A user name alone in a URL can be a token, but it is too often a plain word to look for it elsewhere.
	userInfo  = regexp.MustCompile(`(?i)[a-z][a-z0-9+.-]*://([^\s/?#@]+)@`)
	basic     = regexp.MustCompile(`(?i)\bbasic\s+([a-z0-9+/_-]{4,}=*)`)
	longWord  = regexp.MustCompile(`[A-Za-z0-9_+/=-]{` + strconv.Itoa(minRandom) + `,}`)
	wordPiece = regexp.MustCompile(`[A-Z]?[a-z]+|[A-Z]+|[0-9]+`)
	urlQuery  = regexp.MustCompile(`(?i)([a-z][a-z0-9+.-]*://[^\s?#]*\?)\S+`)
)

// minRandom is the shortest word that is judged by its characters alone. longWord uses it too.
const minRandom = 20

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

// encodedLogin tells the user:password of basic authentication from a word that follows "basic".
func encodedLogin(word string) bool {
	word = strings.NewReplacer("-", "+", "_", "/").Replace(strings.TrimRight(word, "="))
	if len(word)%4 == 1 {
		// The text was cut. One character alone encodes nothing.
		word = word[:len(word)-1]
	}
	decoded, err := base64.RawStdEncoding.DecodeString(word)
	user, _, found := strings.Cut(string(decoded), ":")
	return err == nil && found && utf8.ValidString(user) && !strings.ContainsFunc(user, unicode.IsControl)
}

// randomParts returns the start and end of each generated value in a long word. The word can be a
// path, and a token in it can follow a prefix such as "hook-".
func randomParts(word string) [][2]int {
	if random(word) {
		return [][2]int{{0, len(word)}}
	}
	var parts [][2]int
	for _, separators := range []string{"/", "/_-"} {
		start := 0
		for i := 0; i <= len(word); i++ {
			if i < len(word) && !strings.ContainsRune(separators, rune(word[i])) {
				continue
			}
			if i-start >= minRandom && random(word[start:i]) {
				parts = append(parts, [2]int{start, i})
			}
			start = i + 1
		}
	}
	return parts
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
		for _, part := range randomParts(text[m[0]:m[1]]) {
			add(m[0]+part[0], m[0]+part[1])
		}
	}
	for _, m := range basic.FindAllStringSubmatchIndex(text, -1) {
		if encodedLogin(text[m[2]:m[3]]) {
			add(m[2], m[3])
		}
	}
	return spans
}

// knownSecrets are the distinct secret values of a group of alerts, folded for the search.
type knownSecrets map[string]bool

func (k knownSecrets) add(value string) {
	short, _, _ := strings.Cut(strings.NewReplacer(";", ",", "&", ",", "}", ",").Replace(value), ",")
	decoded, err := url.PathUnescape(value)
	if err != nil {
		decoded = value
	}
	for _, v := range []string{value, strings.Trim(value, `.,;:!)]}&\`), short, decoded} {
		if !slices.Contains(harmless, strings.ToLower(v)) {
			folded, _ := fold(v)
			k[folded] = true
		}
	}
}

// collect adds the secret values of an alert. Any other field can repeat one without its label.
func (k knownSecrets) collect(m candidate) {
	scan := func(text string) {
		text = plain(text)
		for _, s := range secretSpans(text) {
			k.add(text[s[0]:s[1]])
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
			k.add(plain(value))
		}
		scan(value)
	}
}

// fold makes texts that differ only in case equal. at holds the position in the text of each byte
// of the result and the length of the text, because a folded character can have another length.
func fold(text string) (folded string, at []int) {
	var b strings.Builder
	for i, r := range text {
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			if next < r {
				r = next
				break
			}
		}
		n, _ := b.WriteRune(r)
		for range n {
			at = append(at, i)
		}
	}
	return b.String(), append(at, len(text))
}

// spans returns the start and end of each known value in a text.
func (k knownSecrets) spans(text string) [][2]int {
	folded, at := fold(text)
	inWord := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }
	var spans [][2]int
	for value := range k {
		first := len(spans)
		for from := 0; ; from++ {
			i := strings.Index(folded[from:], value)
			if i < 0 {
				break
			}
			from += i
			to := from + len(value)
			if len(value) < 6 {
				// A short value can be part of an ordinary word.
				before, _ := utf8.DecodeLastRuneInString(folded[:from])
				after, _ := utf8.DecodeRuneInString(folded[to:])
				if inWord(before) || inWord(after) {
					continue
				}
			}
			// A repeating value overlaps itself. One span then covers the whole run.
			if last := len(spans) - 1; last >= first && at[from] <= spans[last][1] {
				spans[last][1] = at[to]
			} else {
				spans = append(spans, [2]int{at[from], at[to]})
			}
		}
	}
	return spans
}

// redact removes secret values from a text and keeps the rest. known holds the values of other fields.
func redact(text string, known knownSecrets) string {
	text = plain(text)
	spans := secretSpans(text)
	for _, m := range userInfo.FindAllStringSubmatchIndex(text, -1) {
		spans = append(spans, [2]int{m[2], m[3]})
	}
	spans = append(spans, known.spans(text)...)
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
