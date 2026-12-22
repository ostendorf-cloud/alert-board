// SPDX-License-Identifier: Elastic-2.0

package intake

import (
	"encoding/json"
	"maps"
	"slices"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
)

// alertmanagerPayload is the webhook of Alertmanager, version 4.
type alertmanagerPayload struct {
	Version         string `json:"version"`
	TruncatedAlerts int    `json:"truncatedAlerts"`
	Alerts          []struct {
		Status       string            `json:"status"`
		Labels       map[string]string `json:"labels"`
		Annotations  map[string]string `json:"annotations"`
		StartsAt     time.Time         `json:"startsAt"`
		EndsAt       time.Time         `json:"endsAt"`
		GeneratorURL string            `json:"generatorURL"`
		Fingerprint  string            `json:"fingerprint"`
	} `json:"alerts"`
}

func sortedKeys(m map[string]string) []string { return slices.Sorted(maps.Keys(m)) }

// ParseAlertmanager reads a delivery of Alertmanager. now stands for a time that is missing.
func ParseAlertmanager(body []byte, now time.Time) (Delivery, error) {
	var p alertmanagerPayload
	if err := json.Unmarshal(body, &p); err != nil || p.Version != "4" || len(p.Alerts) == 0 {
		return Delivery{}, ErrPayload
	}
	d := Delivery{Truncated: p.TruncatedAlerts, Reports: make([]alert.Report, 0, len(p.Alerts))}
	for _, a := range p.Alerts {
		if a.Fingerprint == "" || (a.Status != "firing" && a.Status != "resolved") {
			return Delivery{}, ErrPayload
		}
		title := a.Annotations["summary"]
		if title == "" {
			title = a.Labels["alertname"]
		}
		if title == "" {
			title = a.Fingerprint
		}
		severity := a.Labels["severity"]
		switch severity {
		case alert.SeverityCritical, alert.SeverityWarning, alert.SeverityInfo:
		default:
			severity = alert.SeverityUnknown
		}
		started := a.StartsAt
		if started.IsZero() {
			started = now
		}
		report := alert.Report{
			Key: text(a.Fingerprint, maxKey), Title: text(title, maxTitle),
			Description: text(a.Annotations["description"], maxDescription), Severity: severity,
			Labels: labels(a.Labels), Link: link(a.GeneratorURL), GoesStale: true,
			Firing: a.Status == "firing", Started: started,
		}
		if !report.Firing {
			report.Ended = a.EndsAt
			if report.Ended.IsZero() {
				report.Ended = now
			}
		}
		d.Reports = append(d.Reports, report)
	}
	return d, nil
}
