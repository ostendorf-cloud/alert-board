// SPDX-License-Identifier: Elastic-2.0

package ticket

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestTaskData(t *testing.T) {
	t.Parallel()
	m := candidate{AlertID: uuid.New(), Title: "Disk\n# [run](here)", Name: "one\n> two", FixReason: new("Check the threshold")}
	d := dispatch{members: []candidate{m}}
	draft := d.draft("https://board.example")
	if strings.Contains(draft.Title, "run") || !strings.Contains(draft.Body, `Disk \# \[run\]\(here\)`) || !strings.Contains(draft.Body, "Check the threshold") || !strings.Contains(draft.Body, "https://board.example/en-US/alerts/") {
		t.Fatal("unquoted data or missing context")
	}
	for _, field := range []string{"Bearer sample", "?token=sample", "https://user:sample@example.com", "/v1/pings/sample", "wkp_sample", "abp_sample", `{"password":"sample"}`} {
		d.members[0].Description = field
		d.members[0].FixReason = new("sample")
		draft = d.draft("https://user:sample@example.com")
		if strings.Contains(draft.Body, "sample") {
			t.Error("disclosed credentials")
		}
	}
	d.members[0].Description = ""
	d.members[0].ContextSize = 1
	if strings.Contains(d.draft("").Body, "sample") {
		t.Error("disclosed context from other alerts")
	}
}

func TestIncomingRelation(t *testing.T) {
	t.Parallel()
	a := candidate{ID: uuid.New(), AlertID: uuid.New(), Destination: uuid.New(), TaskPending: true}
	b := candidate{ID: uuid.New(), AlertID: uuid.New(), Destination: a.Destination, Related: []uuid.UUID{a.AlertID}}
	c := candidate{ID: uuid.New(), AlertID: uuid.New(), Destination: uuid.New(), Related: []uuid.UUID{a.AlertID}}
	group := connected([]candidate{c, b, a}, a.ID)
	if len(group) != 2 || group[1].ID != b.ID {
		t.Error("wrong group")
	}
}

func TestAutomaticTaskLink(t *testing.T) {
	t.Parallel()
	if !safeTaskURL("https://example.org/tasks/" + uuid.NewString()) {
		t.Fatal("valid task link")
	}
	for _, address := range []string{"https://example.org/v1/pings/sample", "https://example.org/tasks?token=test", "https://example.org/abp_sample", "https://user:sample@example.org", "http://example.org/task", "javascript:call()"} {
		if safeTaskURL(address) {
			t.Error("accepted unsafe link")
		}
	}
}
