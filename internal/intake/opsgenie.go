// SPDX-License-Identifier: Elastic-2.0

package intake

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
)

type genieText string

// JSON null must not become an empty string, including inside tags and details.
func (v *genieText) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || data[0] != '"' || json.Unmarshal(data, (*string)(v)) != nil || strings.ContainsRune(string(*v), 0) {
		return ErrPayload
	}
	return nil
}

// encoding/json silently replaces unpaired surrogates with U+FFFD. Check the
// escapes in syntactically valid JSON before decoding an alias can lose its identity.
func pairedSurrogates(data []byte) bool {
	for {
		i := bytes.IndexByte(data, '\\')
		if i < 0 {
			return true
		}
		data = data[i+1:]
		if data[0] != 'u' {
			data = data[1:]
			continue
		}
		unit, _ := strconv.ParseUint(string(data[1:5]), 16, 16)
		data = data[5:]
		if !utf16.IsSurrogate(rune(unit)) {
			continue
		}
		if unit >= 0xdc00 || len(data) < 6 || data[0] != '\\' || data[1] != 'u' {
			return false
		}
		low, _ := strconv.ParseUint(string(data[2:6]), 16, 16)
		if low < 0xdc00 || low > 0xdfff {
			return false
		}
		data = data[6:]
	}
}

func validAlias(alias string) bool {
	return utf8.ValidString(alias) && !strings.ContainsRune(alias, 0) && strings.TrimSpace(alias) != "" && utf8.RuneCountInString(alias) <= 512
}

// DeleteOpsgenie resolves only an exact alias. The recorder reads its facts under the source lock.
func DeleteOpsgenie(alias string, identifiers []string, body []byte) (Delivery, error) {
	if len(body) != 0 || len(identifiers) != 1 || identifiers[0] != "alias" || !validAlias(alias) {
		return Delivery{}, ErrPayload
	}
	return Delivery{Reports: []alert.Report{{Key: alias}}}, nil
}

// ParseOpsgenie keeps the full identity and description supplied by the sender.
func ParseOpsgenie(body []byte, now time.Time) (Delivery, error) {
	var fields map[string]json.RawMessage
	if !utf8.Valid(body) || json.Unmarshal(body, &fields) != nil || !pairedSurrogates(body) {
		return Delivery{}, ErrPayload
	}
	var alias, message, description, source, priority genieText
	var tags []genieText
	var details map[string]genieText
	for name, target := range map[string]any{"alias": &alias, "message": &message, "description": &description, "source": &source, "priority": &priority, "tags": &tags, "details": &details} {
		if raw, ok := fields[name]; ok && (string(raw) == "null" || json.Unmarshal(raw, target) != nil) {
			return Delivery{}, ErrPayload
		}
	}
	if !validAlias(string(alias)) || strings.TrimSpace(string(message)) == "" || len([]rune(message)) > 130 || len([]rune(description)) > 15000 || len([]rune(source)) > 100 {
		return Delivery{}, ErrPayload
	}
	r := alert.Report{Firing: true, Started: now, Key: string(alias), Title: string(message), Description: string(description), Labels: map[string]string{}}
	if _, ok := fields["priority"]; ok {
		switch priority {
		case "P1", "P2":
			r.Severity = alert.SeverityCritical
		case "P3":
			r.Severity = alert.SeverityWarning
		case "P4", "P5":
			r.Severity = alert.SeverityInfo
		default:
			return Delivery{}, ErrPayload
		}
	}
	if _, ok := fields["source"]; ok {
		r.Labels["opsgenie.source"] = string(source)
	}
	if tags != nil {
		if len(tags) > 20 {
			return Delivery{}, ErrPayload
		}
		for _, tag := range tags {
			if len([]rune(tag)) > 50 {
				return Delivery{}, ErrPayload
			}
		}
		data, err := json.Marshal(tags)
		if err != nil {
			return Delivery{}, ErrPayload
		}
		r.Labels["opsgenie.tags"] = string(data)
	}
	if details != nil {
		size := 0
		for key, value := range details {
			size += utf8.RuneCountInString(key) + len([]rune(value))
		}
		if size > 8000 {
			return Delivery{}, ErrPayload
		}
		data, err := json.Marshal(details)
		if err != nil {
			return Delivery{}, ErrPayload
		}
		r.Labels["opsgenie.details"] = string(data)
	}
	return Delivery{Reports: []alert.Report{r}}, nil
}
