// SPDX-License-Identifier: Elastic-2.0

package notify

import (
	"fmt"
	"html"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/product"
)

// facts is what one message says.
type facts struct {
	Kind     string
	AlertID  uuid.UUID
	Reason   string
	Title    string
	Severity string
	Source   string
	Started  time.Time
	Ended    *time.Time
}

type words struct {
	opened, resolved, test, source, since, until, open string
	severity                                           map[string]string
	layout                                             string
}

var languages = map[string]words{
	"en-US": {
		opened: "New alert", resolved: "Resolved", test: "Test message from " + product.DisplayName, source: "Source",
		since: "Since", until: "Resolved at", open: "Open in " + product.DisplayName, layout: "Jan 2, 2006, 15:04 UTC",
		severity: map[string]string{"critical": "critical", "warning": "warning", "info": "info", "unknown": "unknown severity"},
	},
	"de-DE": {
		opened: "Neuer Alert", resolved: "Behoben", test: "Testnachricht von " + product.DisplayName, source: "Quelle",
		since: "Seit", until: "Behoben am", open: "In " + product.DisplayName + " öffnen", layout: "02.01.2006, 15:04 UTC",
		severity: map[string]string{"critical": "kritisch", "warning": "Warnung", "info": "Info", "unknown": "Schweregrad unbekannt"},
	},
}

func wordsFor(language string) words {
	if w, ok := languages[language]; ok {
		return w
	}
	return languages["en-US"]
}

// text writes the HTML of a message. Every value of a source is escaped. The title is at most 500
// characters, so the message stays far below the limit of Telegram.
func text(f facts, language, appURL string) string {
	w := wordsFor(language)
	var b strings.Builder
	head := w.opened
	if f.Kind == "resolved" {
		head = w.resolved
	}
	fmt.Fprintf(&b, "<b>%s: %s</b>\n%s\n", html.EscapeString(head), html.EscapeString(w.severity[f.Severity]), html.EscapeString(f.Title))
	fmt.Fprintf(&b, "%s: %s\n", w.source, html.EscapeString(f.Source))
	fmt.Fprintf(&b, "%s: %s\n", w.since, f.Started.UTC().Format(w.layout))
	if f.Kind == "resolved" && f.Ended != nil {
		fmt.Fprintf(&b, "%s: %s\n", w.until, f.Ended.UTC().Format(w.layout))
	}
	link := fmt.Sprintf("<a href=\"%s\">%s</a>", html.EscapeString(appURL+"/"+localeOf(language)+"/alerts/"+f.AlertID.String()), html.EscapeString(w.open))
	return b.String() + reasonLine(f.Reason, maxMessage-length(b.String())-length(link)) + link
}

func localeOf(language string) string {
	if _, ok := languages[language]; ok {
		return language
	}
	return "en-US"
}

// Reserve the facts and link before fitting whole escaped characters.
func reasonLine(reason string, room int) string {
	var b strings.Builder
	room -= 2
	for _, r := range strings.Join(strings.Fields(reason), " ") {
		part := html.EscapeString(string(r))
		room -= length(part)
		if room < 0 {
			if b.Len() > 0 {
				b.WriteString("…")
			}
			break
		}
		b.WriteString(part)
	}
	if b.Len() == 0 {
		return ""
	}
	return b.String() + "\n"
}
