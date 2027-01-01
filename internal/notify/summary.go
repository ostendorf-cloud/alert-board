// SPDX-License-Identifier: Elastic-2.0

package notify

import (
	"fmt"
	"html"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/ostendorf-cloud/alert-board/internal/product"
	"github.com/ostendorf-cloud/alert-board/internal/summary"
)

const (
	// maxMessage is the longest text Telegram takes.
	maxMessage = 4096
	// maxSummaryTitle cuts the title of an alert in a summary, in characters.
	maxSummaryTitle = 100
)

type summaryWords struct {
	head, opened, resolved, manual, stale, removed, openNow, notSent    string
	byHand, noLonger, sourceRemoved, stillOpen, afterSource, more, open string
	lessThanMinute, minute, hour, day                                   string
}

var summaryLanguages = map[string]summaryWords{
	"en-US": {
		head: "Daily summary of " + product.DisplayName, opened: "Opened", resolved: "Resolved by the source", manual: "Resolved by hand",
		stale: "No longer reported", removed: "Source removed", openNow: "Open now", notSent: "Without a message",
		byHand: "resolved by hand", noLonger: "no longer reported", sourceRemoved: "source removed", stillOpen: "still open",
		afterSource: "resolved by the source after %s", more: "and %d more", open: "Open the board",
		lessThanMinute: "less than 1 min", minute: "%d min", hour: "%d h", day: "%d d",
	},
	"de-DE": {
		head: "Tägliche Übersicht von " + product.DisplayName, opened: "Neu", resolved: "Von der Quelle behoben", manual: "Von Hand behoben",
		stale: "Nicht mehr gemeldet", removed: "Quelle entfernt", openNow: "Jetzt offen", notSent: "Ohne Nachricht",
		byHand: "von Hand behoben", noLonger: "wird nicht mehr gemeldet", sourceRemoved: "Quelle entfernt", stillOpen: "noch offen",
		afterSource: "von der Quelle nach %s behoben", more: "und %d weitere", open: "Board öffnen",
		lessThanMinute: "weniger als 1 Min.", minute: "%d Min.", hour: "%d Std.", day: "%d T.",
	},
}

// duration says how long something lasted, with its two largest units.
func (w summaryWords) duration(d time.Duration) string {
	minutes := int(d / time.Minute)
	switch {
	case minutes < 1:
		return w.lessThanMinute
	case minutes < 60:
		return fmt.Sprintf(w.minute, minutes)
	case minutes < 24*60:
		out := fmt.Sprintf(w.hour, minutes/60)
		if m := minutes % 60; m > 0 {
			out += " " + fmt.Sprintf(w.minute, m)
		}
		return out
	}
	out := fmt.Sprintf(w.day, minutes/(24*60))
	if h := minutes / 60 % 24; h > 0 {
		out += " " + fmt.Sprintf(w.hour, h)
	}
	return out
}

func (w summaryWords) ending(e summary.Episode) string {
	switch e.Ending {
	case "resolved":
		var lasted time.Duration
		if e.EndedAt != nil {
			lasted = e.EndedAt.Sub(e.StartedAt)
		}
		return fmt.Sprintf(w.afterSource, w.duration(lasted))
	case "manual":
		return w.byHand
	case "stale":
		return w.noLonger
	case "removed":
		return w.sourceRemoved
	}
	return w.stillOpen
}

// oneLine keeps a value of a source from starting a line of its own, and cuts it.
func oneLine(value string, limit int) string {
	value = strings.Join(strings.Fields(value), " ")
	if r := []rune(value); len(r) > limit {
		return string(r[:limit-1]) + "…"
	}
	return value
}

func length(s string) int { return len(utf16.Encode([]rune(s))) }

// summaryText writes the HTML of a daily summary. Every value of a source is escaped. Alerts that
// would make the text longer than Telegram takes are only counted.
func summaryText(c summary.Counts, episodes []summary.Episode, language, appURL string) string {
	w, ok := summaryLanguages[language]
	if !ok {
		w = summaryLanguages["en-US"]
	}
	severity := wordsFor(language).severity
	var head strings.Builder
	fmt.Fprintf(&head, "<b>%s</b>\n", html.EscapeString(w.head))
	for _, n := range []struct {
		label string
		value int64
	}{
		{w.opened, c.Opened},
		{w.resolved, c.Resolved},
		{w.manual, c.Manual},
		{w.stale, c.Stale},
		{w.removed, c.Removed},
		{w.openNow, c.OpenNow},
		{w.notSent, c.NotSent},
	} {
		fmt.Fprintf(&head, "%s: %d\n", html.EscapeString(n.label), n.value)
	}
	link := fmt.Sprintf("<a href=\"%s\">%s</a>", html.EscapeString(appURL+"/"+localeOf(language)), html.EscapeString(w.open))
	// Room for the line of the rest and the link, whatever the number is.
	room := maxMessage - length(head.String()) - length(link) - length(fmt.Sprintf(w.more, c.NotSent)) - 3
	var list strings.Builder
	shown := 0
	for _, e := range episodes {
		line := fmt.Sprintf("\n<b>%s</b> %s\n%s, %s\n", html.EscapeString(severity[e.Severity]),
			html.EscapeString(oneLine(e.Title, maxSummaryTitle)), html.EscapeString(oneLine(e.SourceName, maxSummaryTitle)),
			html.EscapeString(w.ending(e)))
		if e.TaskReference != "" {
			line += e.TaskReference + "\n"
		}
		if length(line) > room {
			break
		}
		room -= length(line)
		list.WriteString(line)
		reason := reasonLine(e.Reason, room)
		room -= length(reason)
		list.WriteString(reason)
		shown++
	}
	out := head.String() + list.String()
	if rest := c.NotSent - int64(shown); rest > 0 {
		out += "\n" + html.EscapeString(fmt.Sprintf(w.more, rest)) + "\n"
	}
	return out + "\n" + link
}
