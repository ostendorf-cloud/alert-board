// SPDX-License-Identifier: Elastic-2.0

// Package intake reads what the sources deliver and stores it. A batch is stored in one
// transaction. Only named fields are stored, never the body as it arrived.
package intake

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
)

// The kinds of sources.
const (
	KindAlertmanager = "alertmanager"
	KindOpsgenie     = "opsgenie"
	KindUptimeKuma   = "uptime_kuma"
)

// The longest values that are stored, in characters and entries.
const (
	maxKey         = 200
	maxTitle       = 500
	maxDescription = 4000
	maxLabels      = 64
	maxLabelName   = 100
	maxLabelValue  = 500
	maxLink        = 2000
)

// ErrPayload says that a body is not a delivery of the source. Its text names no value of the body.
var ErrPayload = errors.New("the body is not a delivery of this kind of source")

// ErrUnknownSource says that no source has the token.
var ErrUnknownSource = errors.New("no source has this token")

// Source is the source a delivery belongs to.
type Source struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	Kind           string
	TokenHash      []byte
}

// Delivery is a parsed body.
type Delivery struct {
	Reports []alert.Report
	// Truncated is how many alerts Alertmanager left out of the batch.
	Truncated int
}

// Result is what a stored batch changed.
type Result struct {
	// Changed counts episodes by opened, resolved and so on.
	Changed map[string]int
}

// Store writes the reports of one delivery of a source. A zero activation means immediate delivery.
func Store(ctx context.Context, pool *pgxpool.Pool, source Source, delivery Delivery, now time.Time, activation uuid.UUID) (Result, error) {
	var result Result
	err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		settings, err := q.LockSourceForDelivery(ctx, sqlcgen.LockSourceForDeliveryParams{
			OrganizationID: source.OrganizationID, ID: source.ID, TokenHash: source.TokenHash, Now: &now,
		})
		if db.IsNoRows(err) {
			return ErrUnknownSource
		}
		if err != nil {
			return fmt.Errorf("lock the source: %w", err)
		}
		// Wait for the source before locking consent. The activation copied by
		// the queue query must still be the one selected at intake.
		judge := false
		if activation != uuid.Nil {
			current, err := q.LockActivation(ctx, source.OrganizationID)
			if err != nil && !db.IsNoRows(err) {
				return fmt.Errorf("check activation: %w", err)
			}
			judge = current != nil && *current == activation
		}
		recorder := alert.NewRecorder(q, source.OrganizationID, now)
		for _, report := range delivery.Reports {
			report.SourceID, report.Notify, report.Judge = &source.ID, settings.Notify, judge
			if source.Kind == KindOpsgenie {
				report.ArrivalOrder = true
				if report.Firing && report.Severity == "" {
					report.Severity = settings.DefaultSeverity
				}
			}
			if err := recorder.Apply(ctx, report); err != nil {
				return err
			}
		}
		result.Changed = recorder.Changed
		return nil
	})
	return result, err
}

// earliest is the oldest time that a source can name.
var earliest = time.Date(2000, time.January, 1, 0, 0, 0, 0, time.UTC)

// sensible returns at, or now when at is missing or cannot be right: before 2000 or more than a day
// ahead. Go cannot write a year outside 0 to 9999 as JSON, so one stored time of that kind would
// break every list that holds it.
func sensible(at, now time.Time) time.Time {
	if at.Before(earliest) || at.After(now.Add(24*time.Hour)) {
		return now
	}
	return at.UTC()
}

// text makes a value storable: valid UTF-8 without the zero byte, cut to limit characters.
func text(value string, limit int) string {
	value = strings.ReplaceAll(strings.ToValidUTF8(value, "�"), "\x00", "")
	if utf8.RuneCountInString(value) <= limit {
		return value
	}
	return string([]rune(value)[:limit-1]) + "…"
}

// link keeps an address of a web page and drops everything else, also the user and password of an
// address.
func link(value string) string {
	u, err := url.Parse(value)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || len(value) > maxLink {
		return ""
	}
	u.User = nil
	return u.String()
}

func labels(in map[string]string) map[string]string {
	out := map[string]string{}
	for _, name := range sortedKeys(in) {
		if len(out) == maxLabels {
			break
		}
		if n := text(name, maxLabelName); n != "" {
			out[n] = text(in[name], maxLabelValue)
		}
	}
	return out
}
