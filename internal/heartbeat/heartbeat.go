// SPDX-License-Identifier: Elastic-2.0

// Package heartbeat holds the dead man's switches: a service pings an address, and an alert opens
// when the pings stop.
package heartbeat

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/alert"
	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/events"
	"github.com/ostendorf-cloud/alert-board/internal/page"
	"github.com/ostendorf-cloud/alert-board/internal/secret"
	"github.com/ostendorf-cloud/alert-board/internal/setup"
	"github.com/ostendorf-cloud/alert-board/internal/token"
)

// The states of a Heartbeat.
const (
	Waiting = "waiting"
	Up      = "up"
	Down    = "down"
	Paused  = "paused"
)

const (
	// CheckInterval is how often the deadlines are checked.
	CheckInterval = 15 * time.Second
	// gap is how long without a check counts as downtime of alert-board itself.
	gap = 2 * time.Minute
	// lockKey names the advisory lock that lets one pod check at a time.
	lockKey = 0x616c657274 // "alert"
	// alertKey is the source key of the one alert of a Heartbeat.
	alertKey = "missed"
	// lockWait is the longest a check waits for a locked row. Then it fails, and the next one tries again.
	lockWait = "2s"
	// batch is how many missed Heartbeats one check handles.
	batch = 500
)

// ErrNotFound says that there is no such Heartbeat.
var ErrNotFound = errors.New("no such Heartbeat")

// Heartbeat is one dead man's switch.
type Heartbeat = sqlcgen.Heartbeat

// Service manages the Heartbeats.
type Service struct {
	pool *pgxpool.Pool
	now  func() time.Time
}

// New builds the service. now is the clock, time.Now when nil.
func New(pool *pgxpool.Pool, now func() time.Time) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{pool: pool, now: func() time.Time { return now().UTC().Truncate(time.Microsecond) }}
}

func deadline(h Heartbeat, from time.Time) *time.Time {
	t := from.Add(time.Duration(h.IntervalSeconds+h.GraceSeconds) * time.Second)
	return &t
}

func save(ctx context.Context, q *sqlcgen.Queries, h Heartbeat) (Heartbeat, error) {
	row, err := q.SaveHeartbeat(ctx, sqlcgen.SaveHeartbeatParams{
		OrganizationID: h.OrganizationID, ID: h.ID, Name: h.Name, IntervalSeconds: h.IntervalSeconds,
		GraceSeconds: h.GraceSeconds, State: h.State, LastPingAt: h.LastPingAt, DeadlineAt: h.DeadlineAt,
	})
	if err != nil {
		return Heartbeat{}, fmt.Errorf("save the Heartbeat: %w", err)
	}
	return row, nil
}

// Input is a new Heartbeat.
type Input struct {
	Name            string
	IntervalSeconds int32
	GraceSeconds    int32
	// Token is the secret of the ping address. It is stored as a hash only.
	Token secret.String
	// FreeName refuses a name that a live Heartbeat has.
	FreeName bool
}

// Create adds a Heartbeat.
func (s *Service) Create(ctx context.Context, organizationID uuid.UUID, in Input) (Heartbeat, error) {
	var row Heartbeat
	err := db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		if in.FreeName {
			if err := setup.RequireFreeName(ctx, q, organizationID, func() (uuid.UUID, error) {
				return q.FindHeartbeatByName(ctx, sqlcgen.FindHeartbeatByNameParams{OrganizationID: organizationID, Name: in.Name})
			}); err != nil {
				return err
			}
		}
		var err error
		row, err = q.InsertHeartbeat(ctx, sqlcgen.InsertHeartbeatParams{
			ID: uuid.Must(uuid.NewV7()), OrganizationID: organizationID, Name: in.Name,
			IntervalSeconds: in.IntervalSeconds, GraceSeconds: in.GraceSeconds, TokenHash: token.Hash(in.Token.Reveal()),
		})
		if err != nil {
			return fmt.Errorf("insert the Heartbeat: %w", setup.SecretError(err))
		}
		return events.Publish(ctx, q, organizationID, events.Heartbeats)
	})
	return row, err
}

// Get returns one Heartbeat.
func (s *Service) Get(ctx context.Context, organizationID, id uuid.UUID) (Heartbeat, error) {
	h, err := sqlcgen.New(s.pool).GetHeartbeat(ctx, sqlcgen.GetHeartbeatParams{OrganizationID: organizationID, ID: id})
	if db.IsNoRows(err) {
		return Heartbeat{}, ErrNotFound
	}
	if err != nil {
		return Heartbeat{}, fmt.Errorf("find the Heartbeat: %w", err)
	}
	return h, nil
}

// List returns one page of the Heartbeats.
func (s *Service) List(ctx context.Context, organizationID uuid.UUID, p page.Request) ([]Heartbeat, string, error) {
	rows, err := sqlcgen.New(s.pool).ListHeartbeats(ctx, sqlcgen.ListHeartbeatsParams{OrganizationID: organizationID, After: p.Cursor, MaxRows: p.Rows()})
	if err != nil {
		return nil, "", fmt.Errorf("list the Heartbeats: %w", err)
	}
	rows, next := page.Cut(p, rows, func(h Heartbeat) uuid.UUID { return h.ID })
	return rows, next, nil
}

// Change holds the fields of an update. A nil field stays.
type Change struct {
	Name            *string
	IntervalSeconds *int32
	GraceSeconds    *int32
	Paused          *bool
}

func lock(ctx context.Context, q *sqlcgen.Queries, organizationID, id uuid.UUID) (Heartbeat, error) {
	h, err := q.LockHeartbeat(ctx, sqlcgen.LockHeartbeatParams{OrganizationID: organizationID, ID: id})
	if db.IsNoRows(err) {
		return Heartbeat{}, ErrNotFound
	}
	if err != nil {
		return Heartbeat{}, fmt.Errorf("find the Heartbeat: %w", err)
	}
	return h, nil
}

// endAlerts ends the open alerts of a Heartbeat and counts them.
func endAlerts(ctx context.Context, q *sqlcgen.Queries, h Heartbeat, now time.Time) (int, error) {
	rows, err := q.LockOpenAlertsOfHeartbeat(ctx, sqlcgen.LockOpenAlertsOfHeartbeatParams{OrganizationID: h.OrganizationID, HeartbeatID: &h.ID})
	if err != nil {
		return 0, fmt.Errorf("find the open alerts: %w", err)
	}
	recorder := alert.NewRecorder(q, h.OrganizationID, now)
	for _, row := range rows {
		if err := recorder.End(ctx, row, alert.EndingRemoved, false); err != nil {
			return 0, err
		}
	}
	return len(rows), nil
}

// Update changes, pauses or continues a Heartbeat. The number is the alerts that a pause ended.
func (s *Service) Update(ctx context.Context, organizationID, id uuid.UUID, c Change) (Heartbeat, int, error) {
	var row Heartbeat
	removed := 0
	err := db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		h, err := lock(ctx, q, organizationID, id)
		if err != nil {
			return err
		}
		if c.Name != nil {
			h.Name = *c.Name
		}
		retimed := false
		if c.IntervalSeconds != nil && *c.IntervalSeconds != h.IntervalSeconds {
			h.IntervalSeconds, retimed = *c.IntervalSeconds, true
		}
		if c.GraceSeconds != nil && *c.GraceSeconds != h.GraceSeconds {
			h.GraceSeconds, retimed = *c.GraceSeconds, true
		}
		switch {
		case c.Paused != nil && *c.Paused && h.State != Paused:
			h.State, h.DeadlineAt = Paused, nil
			if removed, err = endAlerts(ctx, q, h, s.now()); err != nil {
				return err
			}
		case c.Paused != nil && !*c.Paused && h.State == Paused:
			h.State = Waiting
		case retimed && h.State == Up:
			// The new times count from now, so that a change raises no alert at once.
			h.DeadlineAt = deadline(h, s.now())
		}
		row, err = save(ctx, q, h)
		if err != nil {
			return err
		}
		return events.Publish(ctx, q, organizationID, events.Heartbeats)
	})
	return row, removed, err
}

// ReplaceToken stores the secret of a new ping address and ends the old one.
func (s *Service) ReplaceToken(ctx context.Context, organizationID, id uuid.UUID, value secret.String) (Heartbeat, error) {
	now := s.now()
	row, err := sqlcgen.New(s.pool).ReplaceHeartbeatToken(ctx, sqlcgen.ReplaceHeartbeatTokenParams{
		OrganizationID: organizationID, ID: id, TokenHash: token.Hash(value.Reveal()), Now: &now,
	})
	if db.IsNoRows(err) {
		// No row changed: there is no such Heartbeat, or it has this secret already.
		if _, err := s.Get(ctx, organizationID, id); err != nil {
			return Heartbeat{}, err
		}
		return Heartbeat{}, setup.ErrSecretUsed
	}
	if err != nil {
		return Heartbeat{}, fmt.Errorf("replace the token: %w", setup.SecretError(err))
	}
	return row, nil
}

// Delete ends the ping address and an open alert. The history stays. The number is the ended alerts.
func (s *Service) Delete(ctx context.Context, organizationID, id uuid.UUID) (int, error) {
	now := s.now()
	removed := 0
	err := db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		h, err := lock(ctx, q, organizationID, id)
		if err != nil {
			return err
		}
		if _, err := q.DeleteHeartbeat(ctx, sqlcgen.DeleteHeartbeatParams{OrganizationID: organizationID, ID: id, Now: &now}); err != nil {
			return fmt.Errorf("delete the Heartbeat: %w", err)
		}
		if removed, err = endAlerts(ctx, q, h, now); err != nil {
			return err
		}
		return events.Publish(ctx, q, organizationID, events.Heartbeats)
	})
	return removed, err
}

func report(h Heartbeat, firing bool, at time.Time) alert.Report {
	return alert.Report{
		HeartbeatID: &h.ID, Key: alertKey, Title: h.Name,
		Description: fmt.Sprintf("No ping within %d s plus %d s of grace.", h.IntervalSeconds, h.GraceSeconds),
		Severity:    alert.SeverityCritical, Firing: firing, Started: at, Ended: at, Notify: true,
	}
}

// Ping records that the service of the Heartbeat with this secret is alive. It returns what
// changed in its alert.
func (s *Service) Ping(ctx context.Context, value string) (map[string]int, error) {
	now := s.now()
	var changed map[string]int
	err := db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		h, err := q.LockHeartbeatByToken(ctx, token.Hash(value))
		if db.IsNoRows(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find the Heartbeat: %w", err)
		}
		before := h.State
		h.LastPingAt = &now
		if h.State != Paused {
			h.State, h.DeadlineAt = Up, deadline(h, now)
		}
		if _, err := save(ctx, q, h); err != nil {
			return err
		}
		if before == Down {
			recorder := alert.NewRecorder(q, h.OrganizationID, now)
			if err := recorder.Apply(ctx, report(h, false, now)); err != nil {
				return err
			}
			changed = recorder.Changed
		}
		return events.Publish(ctx, q, h.OrganizationID, events.Heartbeats)
	})
	return changed, err
}

// Check opens an alert for every Heartbeat whose ping is missing. After a time in which nothing
// checked, the pings that were due in it get a new interval first. Only one process checks at a
// time: the others return at once.
func (s *Service) Check(ctx context.Context) (map[string]int, error) {
	now := s.now()
	changed := map[string]int{}
	err := db.InTx(ctx, s.pool, func(q *sqlcgen.Queries) error {
		locked, err := q.TryCheckerLock(ctx, lockKey)
		if err != nil {
			return fmt.Errorf("lock the check: %w", err)
		}
		if !locked {
			return nil
		}
		if err := q.LimitLockWait(ctx, lockWait); err != nil {
			return fmt.Errorf("limit the wait for locks: %w", err)
		}
		last, err := q.GetLastCheck(ctx)
		if err != nil && !db.IsNoRows(err) {
			return fmt.Errorf("read the last check: %w", err)
		}
		if err == nil && now.Sub(last) > gap {
			if _, err := q.PostponeMissedHeartbeats(ctx, sqlcgen.PostponeMissedHeartbeatsParams{Now: now, Since: last}); err != nil {
				return fmt.Errorf("postpone the Heartbeats: %w", err)
			}
		}
		missed, err := q.LockOverdueHeartbeats(ctx, sqlcgen.LockOverdueHeartbeatsParams{Now: &now, MaxRows: batch})
		if err != nil {
			return fmt.Errorf("find missed Heartbeats: %w", err)
		}
		for _, h := range missed {
			h.State = Down
			if _, err := save(ctx, q, h); err != nil {
				return err
			}
			recorder := alert.NewRecorder(q, h.OrganizationID, now)
			if err := recorder.Apply(ctx, report(h, true, now)); err != nil {
				return err
			}
			for k, v := range recorder.Changed {
				changed[k] += v
			}
		}
		if err := q.SetLastCheck(ctx, now); err != nil {
			return fmt.Errorf("store the check: %w", err)
		}
		return nil
	})
	return changed, err
}

// LastCheck returns when a process last checked the Heartbeats, the zero time before the first check.
func (s *Service) LastCheck(ctx context.Context) (time.Time, error) {
	last, err := sqlcgen.New(s.pool).GetLastCheck(ctx)
	if err != nil && !db.IsNoRows(err) {
		return time.Time{}, fmt.Errorf("read the last check: %w", err)
	}
	return last, nil
}
