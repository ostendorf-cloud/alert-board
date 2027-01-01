// SPDX-License-Identifier: Elastic-2.0

package notify

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"

	"github.com/ostendorf-cloud/alert-board/internal/summary"
)

func TestText(t *testing.T) {
	t.Parallel()
	ended := time.Date(2026, 3, 4, 6, 0, 0, 0, time.UTC)
	f := facts{
		Kind: "resolved", AlertID: uuid.MustParse("00000000-0000-7000-8000-000000000001"), Title: "<script> & co",
		Severity: "warning", Source: "Cluster", Started: ended.Add(-time.Hour), Ended: &ended,
	}
	want := "<b>Behoben: Warnung</b>\n&lt;script&gt; &amp; co\nQuelle: Cluster\nSeit: 04.03.2026, 05:00 UTC\n" +
		"Behoben am: 04.03.2026, 06:00 UTC\n<a href=\"https://app.example.com/de-DE/alerts/00000000-0000-7000-8000-000000000001\">In Alert Board öffnen</a>"
	if diff := cmp.Diff(want, text(f, "de-DE", "https://app.example.com")); diff != "" {
		t.Errorf("message (-want +got):\n%s", diff)
	}
	f.Kind = "opened"
	if got := text(f, "xx", "https://app.example.com"); !strings.HasPrefix(got, "<b>New alert: warning</b>") || !strings.Contains(got, "/en-US/alerts/") {
		t.Errorf("message = %q", got)
	}
}

func TestValidBotToken(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]bool{
		"123456:AAbb_-99": true, "": false, "abc": false, "1:a/../getMe": false, "1:a?x=1": false, "1:a\n": false,
	} {
		if got := ValidBotToken(value); got != want {
			t.Errorf("ValidBotToken(%q) = %v", value, got)
		}
	}
}

func TestDisplayName(t *testing.T) {
	t.Parallel()
	for locale, want := range map[string]string{"en-US": "Test message from Alert Board", "de-DE": "Testnachricht von Alert Board"} {
		w := wordsFor(locale)
		if w.test != want || !strings.Contains(w.open, "Alert Board") {
			t.Errorf("%s: %q, %q", locale, w.test, w.open)
		}
	}
}

func TestStoredReason(t *testing.T) {
	t.Parallel()
	reason := "Speicher < 5% & sinkt. " + strings.Repeat("💾", 3000)
	for _, message := range []string{
		text(facts{Title: "Disk", Reason: reason}, "en-US", "https://example.com"),
		summaryText(summary.Counts{NotSent: 1}, []summary.Episode{{Title: "Disk", Reason: reason}}, "en-US", "https://example.com"),
	} {
		if length(message) > maxMessage || !strings.Contains(message, "Speicher &lt; 5% &amp; sinkt.") || !strings.Contains(message, "…") || !strings.HasSuffix(message, "</a>") {
			t.Errorf("invalid reason or link in %d units", length(message))
		}
	}
}
