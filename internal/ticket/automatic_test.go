// SPDX-License-Identifier: Elastic-2.0

package ticket

import (
	"encoding/json"
	"fmt"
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

const hexValue = "9f86d081884c7d659a2feaa0c55ad015"

func TestTaskDataCredentials(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct{ reason, labels string }{
		"Passwort":         {"Das Passwort hunter2 in values.yaml ist falsch.", ""},
		"Kennwort":         {"Kennwort: hunter2 ist abgelaufen.", ""},
		"DB_PASSWORT":      {"DB_PASSWORT=hunter2 ist falsch.", ""},
		"Zugangsschlüssel": {"Zugangsschlüssel: hunter2 ist abgelaufen.", ""},
		"API-Schlüssel":    {"Der API-Schlüssel ist hunter2.", ""},
		"German label":     {"Ersetze hunter2.", `{"kennwort":"hunter2"}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			m := candidate{AlertID: uuid.New(), Title: "Anmeldung fehlgeschlagen", Name: "Cluster", FixReason: &tc.reason, Labels: []byte(tc.labels)}
			if tc.labels != "" {
				m.Title += " mit hunter2"
			}
			body := dispatch{members: []candidate{m}}.draft("").Body
			if strings.Contains(body, "hunter2") || !strings.Contains(body, `\[redacted\]`) {
				t.Error("expected a redacted credential")
			}
		})
	}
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
		"Slack with port":  {"post https://hooks.slack.com:443/" + "services/T0/B0/hunter2 failed", "hunter2", "failed"},
		"GovSlack address": {"post https://hooks.slack-gov.com/" + "services/T0/B0/hunter2 failed", "hunter2", "failed"},
		"Google":           {"denied for AIza" + "SyA1234567890abcdefghijklmnopqrstuv", "SyA123", "denied for"},
		"Telegram":         {"bot 123456789:" + "AAhunter2AAhunter2AAhunter2 failed", "hunter2", "failed"},
		"JWT":              {"denied eyJhbGciOiJIUzI1NiJ9." + "eyJzdWIiOiIxIn0.c2lnbmF0dXJl now", "eyJ", "now"},
		"private key":      {"key -----BEGIN " + "PRIVATE KEY----- MIIhunter2", "hunter2", "key"},
		"generated value":  {"value q7Zk2Lx9Vb4Nc8Rt1Wm6 refused", "q7Zk2", "refused"},
		"signed address":   {"GET https://files.example/a?X-Amz-Date=20270101&key=hunter2 failed", "hunter2", "failed"},
		"token in a path":  {"GET /hooks/" + hexValue + " failed", hexValue, "failed"},
		"token in a URL":   {"https://h.example/reset/" + hexValue + "/confirm is down", hexValue, `/confirm is down`},
		"token and prefix": {"GET /hooks/build-" + hexValue + " failed", hexValue, "failed"},
		"mixed path token": {"GET /notifications/deliveries/q7Zk2Lx9Vb_4Nc8Rt1Wm6 failed", "q7Zk2", "failed"},
		"curl":             {"curl -u app:hunter2 https://h.example failed", "hunter2", "failed"},
		"curl flags":       {"curl -sSu 'app:hunter2 horse' https://h.example failed", "horse", "failed"},
		"curl long flag":   {"curl --user=app:hunter2 https://h.example failed", "hunter2", "failed"},
		"basic alone":      {"sent Basic YXBwOnNlY3JldA== and got 401", "YXBwOnNlY3JldA", "and got 401"},
		"basic unpadded":   {"sent basic YXBwOnBhc3Nlcw and got 401", "YXBwOnBhc3Nlcw", "and got 401"},
		"PGPASS":           {"run PGPASS=hunter2 psql failed", "hunter2", "psql failed"},
		"mysql":            {"mysql -u app -phunter2 shop failed", "hunter2", "shop failed"},
		"mysqldump":        {"mysqldump -h db -p'hunter2 horse' shop failed", "horse", "shop failed"},
		"sshpass":          {"sshpass -p hunter2 ssh db failed", "hunter2", "ssh db failed"},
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

// fullGroup has alerts with as many labels as the intake allows, and each alert repeats a secret of
// the last one.
func fullGroup(t *testing.T, alerts, labels int) dispatch {
	t.Helper()
	d := dispatch{}
	for i := range alerts {
		values := map[string]string{}
		for n := range labels {
			values[fmt.Sprintf("secret_%d", n)] = fmt.Sprintf("Value-%d-%d-%s", i, n, strings.Repeat("x", 40))
		}
		data, err := json.Marshal(values)
		if err != nil {
			t.Fatal(err)
		}
		echo := fmt.Sprintf("value-%d-0-%s", alerts-1, strings.Repeat("X", 40))
		d.members = append(d.members, candidate{AlertID: uuid.New(), Title: "Disk " + echo, Name: "Cluster", Labels: data, FixReason: new("Replace " + echo)})
	}
	return d
}

func TestTaskDataLargeGroup(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		alerts, labels int
		described      bool
	}{
		"within the limits": {30, 64, true},
		"too many secrets":  {40, 64, false},
		"too many alerts":   {160, 0, false},
		"both":              {160, 64, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			d := fullGroup(t, tc.alerts, tc.labels)
			body := d.draft("https://board.example").Body
			if strings.Contains(strings.ToLower(body), "xxx") {
				t.Error("disclosed a secret of another alert")
			}
			for _, text := range []string{"> Disk", "> Cluster", "> Replace"} {
				if strings.Contains(body, text) != tc.described {
					t.Errorf("%q in the body is %t, want %t", text, !tc.described, tc.described)
				}
			}
			if strings.Contains(body, "left out") == tc.described {
				t.Error("wrong note about the left out text")
			}
			for _, m := range d.members {
				if !strings.Contains(body, "/en-US/alerts/"+m.AlertID.String()) {
					t.Fatal("lost the link to an alert")
				}
			}
		})
	}
}

func TestTaskDataFoldsCase(t *testing.T) {
	t.Parallel()
	// The Kelvin sign is longer than the letter it equals.
	m := candidate{AlertID: uuid.New(), Title: "É \u212aey-value-É stays away", Labels: []byte(`{"secret":"key-value-é"}`)}
	if body := (dispatch{members: []candidate{m}}).draft("").Body; !strings.Contains(body, `> É \[redacted\] stays away`) {
		t.Errorf("wrong part redacted: %s", body)
	}
}

func TestTaskDataKeepsNames(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"Passwort falsch", "Der Port 8080 ist falsch",
		"KubePersistentVolumeFillingUp", "KubernetesJobFailedV2Exporter", "KubeHpaV2MaxReplicas", "alert-board-7d9f8b6c5d-x2x4z", "http_5xx_p99_5m_rate_1h_avg",
		"disk-pressure on node-12", "task-runner-abcdefgh", "compass=north", "author: example", "Bearer token missing", "Token refresh failed",
		"registry.example/shop:1.25", "nginx:1.25@sha256:45b23dee08af", "0192f0a0-0000-7000-8000-000000000910", "https://runbooks.example/KubePodCrashLooping",
		"https://runbooks.example/runbooks/kubernetes/kube-hpa-v2-max-replicas", "GET /tasks/0192f0a0-0000-7000-8000-000000000910 failed",
		"shop/alert-board-7d9f8b6c5d-x2x4z", "Basic connectivity check failed", "basic authentication missing", "sudo -u postgres psql", "mysql -p shop failed",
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
