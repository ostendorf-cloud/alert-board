// SPDX-License-Identifier: Elastic-2.0

package intake

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"time"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
)

// The status of a heartbeat of Uptime Kuma. Pending (2) and maintenance (3) change nothing.
const (
	kumaDown = 0
	kumaUp   = 1
)

// kumaTime is the layout of the field time, which is in UTC.
const kumaTime = "2006-01-02 15:04:05.999999999"

// kumaPayload is the body of the webhook notification with the content type JSON. The test message
// and the notice about an expiring certificate carry only msg.
type kumaPayload struct {
	Msg       *string `json:"msg"`
	Heartbeat *struct {
		Status *int   `json:"status"`
		Msg    string `json:"msg"`
		Time   string `json:"time"`
	} `json:"heartbeat"`
	Monitor *struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		URL      string `json:"url"`
		Hostname string `json:"hostname"`
		Type     string `json:"type"`
	} `json:"monitor"`
}

// ParseUptimeKuma reads a delivery of Uptime Kuma. now stands for a time that is missing or out of range.
func ParseUptimeKuma(body []byte, now time.Time) (Delivery, error) {
	var p kumaPayload
	if err := json.Unmarshal(body, &p); err != nil || p.Msg == nil {
		return Delivery{}, ErrPayload
	}
	if p.Heartbeat == nil || p.Monitor == nil {
		if *p.Msg == "" {
			return Delivery{}, ErrPayload
		}
		sum := sha256.Sum256([]byte(*p.Msg))
		return Delivery{Reports: []alert.Report{{
			Key: "message:" + hex.EncodeToString(sum[:16]), Title: text(*p.Msg, maxTitle),
			Severity: alert.SeverityInfo, GoesStale: true, Firing: true, Started: now,
		}}}, nil
	}
	if p.Heartbeat.Status == nil || p.Monitor.ID <= 0 {
		return Delivery{}, ErrPayload
	}
	status := *p.Heartbeat.Status
	if status != kumaDown && status != kumaUp {
		return Delivery{}, nil
	}
	at, err := time.ParseInLocation(kumaTime, p.Heartbeat.Time, time.UTC)
	// Only a time of Uptime Kuma orders its messages, not the one that stands for it.
	valid := err == nil && sensible(at, now).Equal(at)
	if !valid {
		at = now
	}
	title := p.Monitor.Name
	if title == "" {
		title = *p.Msg
	}
	values := map[string]string{}
	for name, value := range map[string]string{"type": p.Monitor.Type, "hostname": p.Monitor.Hostname} {
		if value != "" {
			values[name] = value
		}
	}
	report := alert.Report{
		Key: strconv.FormatInt(p.Monitor.ID, 10), Title: text(title, maxTitle),
		Description: text(p.Heartbeat.Msg, maxDescription), Severity: alert.SeverityCritical,
		Labels: labels(values), Link: link(p.Monitor.URL),
		// Uptime Kuma reports a failure once, so silence says nothing.
		GoesStale: false, Firing: status == kumaDown, Started: at, Ordered: valid,
	}
	if !report.Firing {
		report.Ended = at
	}
	return Delivery{Reports: []alert.Report{report}}, nil
}
