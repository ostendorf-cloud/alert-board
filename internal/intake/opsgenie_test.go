// SPDX-License-Identifier: Elastic-2.0

package intake_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/intake"
)

func TestOpsgenieFields(t *testing.T) {
	t.Parallel()
	alias, title, description := strings.Repeat("界", 512), strings.Repeat("ä", 130), strings.Repeat("☁", 15000)
	encode := func(v any) []byte {
		t.Helper()
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	for priority, severity := range map[string]string{"P1": "critical", "P2": "critical", "P3": "warning", "P4": "info", "P5": "info"} {
		t.Run(priority, func(t *testing.T) {
			body := encode(map[string]any{"priority": priority, "alias": alias, "description": description, "message": title, "source": strings.Repeat("a", 100), "tags": []string{strings.Repeat("b", 50)}, "details": map[string]string{"k": strings.Repeat("界", 7999)}})
			d, err := intake.ParseOpsgenie(body, time.Time{})
			if err != nil || len(d.Reports) != 1 {
				t.Fatal("valid event refused")
			}
			r := d.Reports[0]
			if r.Severity != severity || r.Key != alias || r.Title != title || r.Description != description || r.GoesStale || len(r.Labels["opsgenie.details"]) < 8000 {
				t.Fatal("wrong mapping or clipped values")
			}
		})
	}
	for field, values := range map[string][]any{
		"priority": {"", "P0", "p1", nil, 3}, "alias": {" ", alias + "a", nil, "a\x00"}, "message": {"", title + "a"}, "description": {description + "a", false}, "tags": {make([]string, 21), []string{strings.Repeat("b", 51)}, []any{nil}}, "source": {strings.Repeat("b", 101)}, "details": {map[string]int{"x": 1}, map[string]string{"x": strings.Repeat("a", 8000)}},
	} {
		for _, value := range values {
			t.Run(field, func(t *testing.T) {
				fields := map[string]any{"alias": "a", "message": "m"}
				fields[field] = value
				if _, err := intake.ParseOpsgenie(encode(fields), time.Time{}); !errors.Is(err, intake.ErrPayload) {
					t.Fatal("expected invalid payload")
				}
			})
		}
	}
}
