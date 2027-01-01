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

func TestTaskDataCredentials(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ title, secret, kept string }{
		"database URL":     {"cannot reach postgres://app:hunter2@db:5432/shop", "hunter2", `cannot reach postgres\:\/\/`},
		"slash in URL":     {"cannot reach amqp://app:hun/ter2@mq:5672", "ter2", "cannot reach"},
		"token as user":    {"clone https://hunter2value@git.example/shop failed", "hunter2value", "clone https"},
		"data source name": {"dial app:hunter2@tcp(db:3306)/shop", "hunter2", "dial app"},
		"pwd":              {"login failed pwd=hunter2", "hunter2", "login failed pwd"},
		"pass":             {"login failed pass: hunter2 for app", "hunter2", "for app"},
		"prefixed name":    {"bad DB_PASSWORD=hunter2", "hunter2", "bad DB"},
		"quoted phrase":    {`password="correct horse" refused`, "horse", "refused"},
		"escaped JSON":     {`body {\"clientSecret\":\"hunter2\"} refused`, "hunter2", "refused"},
		"no separator":     {"the password hunter2 was refused", "hunter2", "was refused"},
		"basic":            {"header Authorization: Basic aHVudGVyMg== refused", "aHVudGVyMg", "refused"},
		"AWS key":          {"denied for AKIA" + "IOSFODNN7EXAMPLE", "IOSFODNN7EXAMPLE", "denied for"},
		"AWS secret":       {"denied wJalrXUtnFEMI/K7M" + "DENG/bPxRfiCYEXAMPLEKEY now", "K7MDENG", "denied"},
		"GitHub":           {"denied for ghp_" + "hunter2", "hunter2", "denied for"},
		"Slack":            {"denied for xoxb-" + "123456-hunter2", "hunter2", "denied for"},
		"Slack address":    {"post https://hooks.slack.com/" + "services/T0/B0/hunter2 failed", "hunter2", "failed"},
		"Google":           {"denied for AIza" + "SyA1234567890abcdefghijklmnopqrstuv", "SyA123", "denied for"},
		"Telegram":         {"bot 123456789:" + "AAhunter2AAhunter2AAhunter2 failed", "hunter2", "failed"},
		"JWT":              {"denied eyJhbGciOiJIUzI1NiJ9." + "eyJzdWIiOiIxIn0.c2lnbmF0dXJl now", "eyJ", "now"},
		"private key":      {"key -----BEGIN " + "PRIVATE KEY----- MIIhunter2", "hunter2", "key"},
		"generated value":  {"value q7Zk2Lx9Vb4Nc8Rt1Wm6 refused", "q7Zk2", "refused"},
		"signed address":   {"GET https://files.example/a?X-Amz-Date=20270101&key=hunter2 failed", "hunter2", "failed"},
		"hidden character": {"login failed pass\u200bword=hunter2", "hunter2", "login failed"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := candidate{AlertID: uuid.New(), Title: tc.title, Name: "Cluster", FixReason: new("Rotate it")}
			body := dispatch{members: []candidate{m}}.draft("").Body
			if strings.Contains(body, tc.secret) || !strings.Contains(body, `\[redacted\]`) {
				t.Errorf("disclosed a credential: %s", body)
			}
			if !strings.Contains(body, tc.kept) || !strings.Contains(body, "> Cluster\n") || !strings.Contains(body, "Rotate it") {
				t.Errorf("lost harmless text: %s", body)
			}
		})
	}
}

func TestTaskDataEcho(t *testing.T) {
	t.Parallel()
	first := candidate{AlertID: uuid.New(), Title: "Login with Hunter2 failed", Name: "Cluster", Labels: []byte(`{"db_password":"hunter2","pin":"1"}`), FixReason: new("Replace hunter2")}
	second := candidate{AlertID: uuid.New(), Title: "Also hunter2", Name: "pod hunter2", Description: "Mail secret=abc.", FixReason: new("Use abc, not abcdef")}
	body := dispatch{members: []candidate{first, second}}.draft("").Body
	if strings.Contains(strings.ToLower(body), "hunter2") || strings.Contains(body, "abc\\,") {
		t.Errorf("repeated a secret: %s", body)
	}
	for _, kept := range []string{"Login with", "failed", "Replace", "Also", "> pod", "abcdef"} {
		if !strings.Contains(body, kept) {
			t.Errorf("lost %q: %s", kept, body)
		}
	}
}

func TestTaskDataKeepsNames(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"KubePersistentVolumeFillingUp", "KubernetesJobFailedV2Exporter", "KubeHpaV2MaxReplicas", "alert-board-7d9f8b6c5d-x2x4z", "http_5xx_p99_5m_rate_1h_avg",
		"disk-pressure on node-12", "task-runner-abcdefgh", "compass=north", "author: example", "Bearer token missing", "Token refresh failed",
		"registry.example/shop:1.25", "nginx:1.25@sha256:45b23dee08af", "0192f0a0-0000-7000-8000-000000000910", "https://runbooks.example/KubePodCrashLooping",
	} {
		if got := redact(name, nil); got != name {
			t.Errorf("redact(%q) = %q", name, got)
		}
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
