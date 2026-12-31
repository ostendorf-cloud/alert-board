// SPDX-License-Identifier: Elastic-2.0

// Package alert holds the rules of alerts: one alert per source and source key, an episode for
// every time the problem lasted, and the messages that a change queues.
package alert

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/ostendorf-cloud/alert-board/internal/db"
	"github.com/ostendorf-cloud/alert-board/internal/db/sqlcgen"
	"github.com/ostendorf-cloud/alert-board/internal/events"
)

// The states of an alert.
const (
	StateOpen     = "open"
	StateResolved = "resolved"
	StateStale    = "stale"
)

// The ways an episode ends.
const (
	EndingResolved = "resolved"
	EndingManual   = "manual"
	EndingStale    = "stale"
	EndingRemoved  = "removed"
)

// The severities.
const (
	SeverityCritical = "critical"
	SeverityWarning  = "warning"
	SeverityInfo     = "info"
	SeverityUnknown  = "unknown"
)

const (
	opened   = "opened"
	resolved = "resolved"
)

// JudgmentWait is how long the message about an opened alert waits for the model. It is queued as
// due after that time, so it goes out by itself when the model, the worker or the pod fails.
const JudgmentWait = 60 * time.Second

// lateWindow is how long after the source ended a problem a report of a start that is not new
// counts as a late delivery. Afterwards it says that the problem is back: Alertmanager ends an
// alert when Prometheus stops sending it and reports it again with the start it had before, within
// seconds. The window is short on purpose: a report that it drops counts only with the next repeat,
// hours later, while a late copy that it lets through only opens the alert once too often.
const lateWindow = 10 * time.Second

// upWindow is how long after an Up arrived a Down that is not later than it counts as an old
// message. Uptime Kuma sends a message once, so an old Down is one that was held up or sent again
// on its way. The window ends because a clock that was set back gives a new Down an old time too.
const upWindow = 5 * time.Minute

// Report is what a source or the checker of the Heartbeats says about one problem.
type Report struct {
	// Exactly one of SourceID and HeartbeatID is set.
	SourceID    *uuid.UUID
	HeartbeatID *uuid.UUID
	// Key names the problem within its source.
	Key string

	Title       string
	Description string
	Severity    string
	Labels      map[string]string
	Link        string
	// GoesStale says that the source repeats the report while the problem lasts.
	GoesStale bool

	// Firing says whether the problem exists. Otherwise it is over.
	Firing bool
	// Started is when the problem began, by the clock of the source.
	Started time.Time
	// Ended is when it was over, for a report that is not firing.
	Ended time.Time
	// Ordered says that Started and Ended come from one clock of the source and name when the state
	// changed.
	Ordered bool
	// ArrivalOrder identifies events without a sender clock. The source lock orders them.
	ArrivalOrder bool
	// Notify queues a message for every channel when the alert opens or resolves.
	Notify bool
	// Judge asks the model about the alert when it opens or its content changes while it is open.
	Judge bool
}

// Recorder applies reports inside the transaction of the caller.
type Recorder struct {
	Q              *sqlcgen.Queries
	OrganizationID uuid.UUID
	Now            time.Time
	// Changed counts what happened, by opened, resolved, stale and removed.
	Changed map[string]int
}

// NewRecorder builds a recorder for one transaction.
func NewRecorder(q *sqlcgen.Queries, organizationID uuid.UUID, now time.Time) *Recorder {
	return &Recorder{Q: q, OrganizationID: organizationID, Now: now.UTC().Truncate(time.Microsecond), Changed: map[string]int{}}
}

func newID() uuid.UUID { return uuid.Must(uuid.NewV7()) }

func (r *Recorder) lock(ctx context.Context, report Report) (sqlcgen.Alert, error) {
	if report.SourceID != nil {
		return r.Q.LockSourceAlert(ctx, sqlcgen.LockSourceAlertParams{
			OrganizationID: r.OrganizationID, SourceID: report.SourceID, SourceKey: report.Key,
		})
	}
	return r.Q.LockHeartbeatAlert(ctx, sqlcgen.LockHeartbeatAlertParams{
		OrganizationID: r.OrganizationID, HeartbeatID: report.HeartbeatID, SourceKey: report.Key,
	})
}

// Apply stores one report. A late report that is older than what is stored changes nothing.
func (r *Recorder) Apply(ctx context.Context, report Report) error {
	// The database keeps microseconds: a finer time would look newer than its stored copy.
	report.Started = report.Started.UTC().Truncate(time.Microsecond)
	report.Ended = report.Ended.UTC().Truncate(time.Microsecond)
	if report.Labels == nil {
		report.Labels = map[string]string{}
	}
	labels, err := json.Marshal(report.Labels)
	if err != nil {
		return fmt.Errorf("encode the labels: %w", err)
	}
	row, err := r.lock(ctx, report)
	if report.ArrivalOrder && !report.Firing {
		if db.IsNoRows(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("find the alert: %w", err)
		}
		if row.State != StateOpen {
			return nil
		}
		row.LastSeenAt = r.Now
		return r.End(ctx, row, EndingResolved, report.Notify)
	}
	if db.IsNoRows(err) {
		inserted, err := r.create(ctx, report, labels)
		if err != nil || inserted {
			return err
		}
		// Another transaction created it a moment ago.
		row, err = r.lock(ctx, report)
		if err != nil {
			return fmt.Errorf("find the alert: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("find the alert: %w", err)
	}
	episode, err := lastEpisode(ctx, r.Q, row)
	if err != nil {
		return fmt.Errorf("find the last episode: %w", err)
	}
	if report.Firing {
		return r.firing(ctx, report, labels, row, episode)
	}
	return r.over(ctx, report, labels, row, episode)
}

// lastEpisode returns the open episode of an open alert and the latest one of another.
func lastEpisode(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Alert) (sqlcgen.AlertEpisode, error) {
	if row.State == StateOpen {
		return q.OpenEpisode(ctx, sqlcgen.OpenEpisodeParams{OrganizationID: row.OrganizationID, AlertID: row.ID})
	}
	return q.LatestEpisode(ctx, sqlcgen.LatestEpisodeParams{OrganizationID: row.OrganizationID, AlertID: row.ID})
}

// rememberUp stores the time of an Up, so that a Down that it overtook opens nothing.
func (r *Recorder) rememberUp(ctx context.Context, report Report, alertID uuid.UUID) error {
	if !report.Ordered {
		return nil
	}
	err := r.Q.SetLastUp(ctx, sqlcgen.SetLastUpParams{
		OrganizationID: r.OrganizationID, ID: alertID, LastUpAt: report.Ended, ReceivedAt: r.Now, ExpiredBefore: r.Now.Add(-upWindow),
	})
	if err != nil {
		return fmt.Errorf("store the last up: %w", err)
	}
	return nil
}

func (r *Recorder) create(ctx context.Context, report Report, labels []byte) (bool, error) {
	id := newID()
	state := StateOpen
	if !report.Firing {
		state = StateResolved
	}
	n, err := r.Q.InsertAlert(ctx, sqlcgen.InsertAlertParams{
		ID: id, OrganizationID: r.OrganizationID, SourceID: report.SourceID, HeartbeatID: report.HeartbeatID,
		SourceKey: report.Key, Title: report.Title, Description: report.Description, Severity: report.Severity,
		State: state, Labels: labels, Link: report.Link, GoesStale: report.GoesStale, LastSeenAt: r.Now,
	})
	if err != nil {
		return false, fmt.Errorf("insert the alert: %w", err)
	}
	if n == 0 {
		return false, nil
	}
	if report.Firing {
		return true, r.openEpisode(ctx, report, sqlcgen.Alert{ID: id, OrganizationID: r.OrganizationID, Revision: 1}, report.Started)
	}
	// The end arrived before the start, or the start was never delivered: it goes into the history.
	if err := r.rememberUp(ctx, report, id); err != nil {
		return false, err
	}
	return true, r.completedEpisode(ctx, report, id, report.Started)
}

// completedEpisode stores a problem of which only the end arrived. No message goes out for it.
func (r *Recorder) completedEpisode(ctx context.Context, report Report, alertID uuid.UUID, startedAt time.Time) error {
	ending := EndingResolved
	ended := later(report.Ended, startedAt)
	err := r.Q.InsertEpisode(ctx, sqlcgen.InsertEpisodeParams{
		ID: newID(), OrganizationID: r.OrganizationID, AlertID: alertID, StartedAt: startedAt, ReportedStart: report.Started,
		EndedAt: &ended, Ending: &ending, EndReceivedAt: &r.Now, CreatedAt: r.Now, Title: &report.Title, Severity: &report.Severity,
	})
	if err != nil {
		return fmt.Errorf("insert the episode: %w", err)
	}
	return r.publish(ctx, report.HeartbeatID)
}

func (r *Recorder) openEpisode(ctx context.Context, report Report, row sqlcgen.Alert, startedAt time.Time) error {
	id := newID()
	err := r.Q.InsertEpisode(ctx, sqlcgen.InsertEpisodeParams{
		ID: id, OrganizationID: r.OrganizationID, AlertID: row.ID, StartedAt: startedAt, ReportedStart: report.Started,
		CreatedAt: r.Now,
	})
	if err != nil {
		return fmt.Errorf("insert the episode: %w", err)
	}
	r.Changed[opened]++
	due := r.Now
	if report.Judge {
		if due, err = r.request(ctx, row.ID, id, row.Revision); err != nil {
			return err
		}
	}
	if report.Notify {
		if err := r.enqueue(ctx, id, opened, due); err != nil {
			return err
		}
		if err := HoldIfSilenced(ctx, r.Q, row); err != nil {
			return err
		}
	}
	return r.publish(ctx, report.HeartbeatID)
}

// reopens says whether a firing report starts a new episode of an ended alert.
func (r *Recorder) reopens(report Report, row sqlcgen.Alert, episode sqlcgen.AlertEpisode) bool {
	// The source lock orders events without a sender clock. The Heartbeat checker also decides under a row lock.
	if report.ArrivalOrder || report.HeartbeatID != nil {
		return true
	}
	switch *episode.Ending {
	case EndingResolved:
		return startsNew(report, episode) || r.Now.Sub(*episode.EndReceivedAt) >= lateWindow
	case EndingManual:
		return startsNew(report, episode) || report.Ordered && r.downAfterManualEnd(report, row, episode)
	default:
		// Stale and removed do not say that the problem was over, whatever start is reported.
		return true
	}
}

// downAfterManualEnd says whether a Down that does not start later than an episode ended by hand
// is about a new problem all the same. The stored start may be of a clock that was set back since,
// so it must not block for good. A Down that is later than an Up of this episode counts at once,
// another one only a while after the end. A Down with the stored start is a copy.
func (r *Recorder) downAfterManualEnd(report Report, row sqlcgen.Alert, episode sqlcgen.AlertEpisode) bool {
	if report.Started.Equal(episode.ReportedStart) {
		return false
	}
	afterUp := row.LastUpAt != nil && row.LastUpReceivedAt.After(episode.CreatedAt) && report.Started.After(*row.LastUpAt)
	return afterUp || r.Now.Sub(*episode.EndReceivedAt) >= upWindow
}

// startsNew says whether a report is about a later problem than the one of an ended episode.
func startsNew(report Report, episode sqlcgen.AlertEpisode) bool {
	return report.Started.After(episode.ReportedStart) &&
		(*episode.Ending == EndingManual || !report.Started.Before(*episode.EndedAt))
}

func (r *Recorder) firing(ctx context.Context, report Report, labels []byte, row sqlcgen.Alert, episode sqlcgen.AlertEpisode) error {
	// A Down that is not later than the last Up is an old message for a while. Afterwards its time
	// says nothing: it opens the alert, because the clock of the source may have been set back.
	notAfterUp := report.Ordered && row.LastUpAt != nil && !report.Started.After(*row.LastUpAt)
	if notAfterUp && r.Now.Sub(*row.LastUpReceivedAt) < upWindow {
		return nil
	}
	reopen := row.State != StateOpen && (notAfterUp || r.reopens(report, row, episode))
	// A report of an earlier start than the stored one is older than what is stored. While the alert
	// is open it still says that the problem lasts: replicas of a sender differ in their starts, and
	// Alertmanager may repeat only the earlier one. It keeps the alert from going stale and changes
	// nothing else.
	if !reopen && !report.ArrivalOrder && report.HeartbeatID == nil && report.Started.Before(episode.ReportedStart) {
		if row.State != StateOpen {
			return nil
		}
		row.LastSeenAt = r.Now
		if err := r.save(ctx, row); err != nil {
			return err
		}
		return r.publish(ctx, nil)
	}
	changed := row.Title != report.Title || row.Description != report.Description || row.Severity != report.Severity ||
		row.Link != report.Link || !sameLabels(row.Labels, report.Labels)
	// A repeat of an episode that is over only moves "last seen".
	if row.State == StateOpen || reopen {
		row.Title, row.Description, row.Severity, row.Link, row.Labels = report.Title, report.Description, report.Severity, report.Link, labels
		row.GoesStale = report.GoesStale
		if changed || reopen {
			row.Revision++
		}
		// Kept so that the late end of an earlier firing does not close this one.
		if row.State == StateOpen && report.Started.After(episode.ReportedStart) {
			err := r.Q.SetReportedStart(ctx, sqlcgen.SetReportedStartParams{OrganizationID: r.OrganizationID, ID: episode.ID, ReportedStart: report.Started})
			if err != nil {
				return fmt.Errorf("store the start: %w", err)
			}
		}
		row.State = StateOpen
	}
	row.LastSeenAt = r.Now
	if err := r.save(ctx, row); err != nil {
		return err
	}
	if reopen {
		// Episodes do not overlap: a start before the end of the last one is replaced by now.
		startedAt := report.Started
		if startedAt.Before(*episode.EndedAt) {
			startedAt = later(r.Now, *episode.EndedAt)
		}
		return r.openEpisode(ctx, report, row, startedAt)
	}
	if changed && row.State == StateOpen && report.Judge {
		if err := r.judgeAgain(ctx, report, row, episode.ID); err != nil {
			return err
		}
	}
	return r.publish(ctx, row.HeartbeatID)
}

// request asks for a judgment and returns until when a message may wait for it.
func (r *Recorder) request(ctx context.Context, alertID, episodeID uuid.UUID, revision int64) (time.Time, error) {
	until, err := r.Q.UpsertJudgmentRequest(ctx, sqlcgen.UpsertJudgmentRequestParams{
		ID: newID(), OrganizationID: r.OrganizationID, AlertID: alertID, EpisodeID: episodeID, Revision: revision,
		HoldUntil: r.Now.Add(JudgmentWait), Now: r.Now,
	})
	if err != nil {
		return time.Time{}, fmt.Errorf("ask for a judgment: %w", err)
	}
	return until, nil
}

// dropRequest removes the open request for a judgment of an alert whose content is now the one of
// another episode. The held message of the asked episode goes out when its wait ends.
func (r *Recorder) dropRequest(ctx context.Context, alertID uuid.UUID) error {
	request, err := r.Q.LockJudgmentRequest(ctx, sqlcgen.LockJudgmentRequestParams{OrganizationID: r.OrganizationID, AlertID: alertID})
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the request for a judgment: %w", err)
	}
	err = r.Q.DeleteJudgmentRequest(ctx, sqlcgen.DeleteJudgmentRequestParams{OrganizationID: r.OrganizationID, ID: request.ID})
	if err != nil {
		return fmt.Errorf("drop the request for a judgment: %w", err)
	}
	return nil
}

// judgeAgain asks about the new content of an open alert. A held message waits again, unless the
// source sends no messages anymore.
func (r *Recorder) judgeAgain(ctx context.Context, report Report, row sqlcgen.Alert, episodeID uuid.UUID) error {
	until, err := r.request(ctx, row.ID, episodeID, row.Revision)
	if err != nil || !report.Notify {
		return err
	}
	err = r.Q.WaitAgain(ctx, sqlcgen.WaitAgainParams{OrganizationID: r.OrganizationID, EpisodeID: episodeID, HoldUntil: until})
	if err != nil {
		return fmt.Errorf("let the held messages wait again: %w", err)
	}
	return HoldIfSilenced(ctx, r.Q, row)
}

func (r *Recorder) over(ctx context.Context, report Report, labels []byte, row sqlcgen.Alert, episode sqlcgen.AlertEpisode) error {
	// An Up counts for a later Down, also when it changes nothing else.
	if err := r.rememberUp(ctx, report, row.ID); err != nil {
		return err
	}
	// The end of a later problem whose start did not arrive. An Up of Uptime Kuma names no start, so
	// its start is its end. A ping always ends the alert that is open.
	if row.State != StateOpen && report.HeartbeatID == nil && report.Ended.After(report.Started) && startsNew(report, episode) {
		row.Title, row.Description, row.Severity, row.Link, row.Labels = report.Title, report.Description, report.Severity, report.Link, labels
		row.GoesStale, row.State, row.LastSeenAt = report.GoesStale, StateResolved, r.Now
		row.Revision++
		if err := r.save(ctx, row); err != nil {
			return err
		}
		if err := r.dropRequest(ctx, row.ID); err != nil {
			return err
		}
		return r.completedEpisode(ctx, report, row.ID, later(report.Started, *episode.EndedAt))
	}
	if row.State != StateOpen && row.State != StateStale {
		return nil
	}
	// A ping ends the alert of its Heartbeat, whatever the clock of the pod says.
	if report.HeartbeatID == nil {
		late, err := r.lateEnd(ctx, report, row, episode)
		if err != nil || late {
			return err
		}
	}
	row.LastSeenAt = r.Now
	// Of a stale alert nobody was told that it was over, so nobody is now.
	return r.end(ctx, row, episode, EndingResolved, report.Ended, report.Notify && row.State == StateOpen)
}

// lateEnd says whether an end belongs to an earlier firing than the one of the last episode.
func (r *Recorder) lateEnd(ctx context.Context, report Report, row sqlcgen.Alert, episode sqlcgen.AlertEpisode) (bool, error) {
	if report.Ended.Before(episode.ReportedStart) {
		return true, nil
	}
	// The times of an ordered source are compared above. The end of the episode before may be of a
	// clock that was set back since.
	if report.Ordered {
		return false, nil
	}
	// An alert that came back with its old start: a second copy of the earlier end is not after it.
	episodes, err := r.Q.ListEpisodes(ctx, sqlcgen.ListEpisodesParams{OrganizationID: r.OrganizationID, AlertID: row.ID, MaxRows: 2})
	if err != nil {
		return false, fmt.Errorf("find the episode before: %w", err)
	}
	if len(episodes) < 2 {
		return false, nil
	}
	before := episodes[1]
	return *before.Ending == EndingResolved && !report.Ended.After(*before.EndedAt), nil
}

// end closes the episode and sets the state of the alert. notify applies to a resolved alert.
func (r *Recorder) end(ctx context.Context, row sqlcgen.Alert, episode sqlcgen.AlertEpisode, ending string, at time.Time, notify bool) error {
	row.State = StateResolved
	if ending == EndingStale || ending == EndingRemoved {
		row.State = StateStale
	}
	row.Revision++
	if err := r.save(ctx, row); err != nil {
		return err
	}
	at = later(at, episode.StartedAt)
	err := r.Q.EndEpisode(ctx, sqlcgen.EndEpisodeParams{
		OrganizationID: r.OrganizationID, ID: episode.ID, EndedAt: &at, Ending: &ending, EndReceivedAt: &r.Now,
		Title: &row.Title, Severity: &row.Severity,
	})
	if err != nil {
		return fmt.Errorf("end the episode: %w", err)
	}
	r.Changed[ending]++
	if notify && row.State == StateResolved {
		if err := r.enqueue(ctx, episode.ID, resolved, r.Now); err != nil {
			return err
		}
		if err := HoldIfSilenced(ctx, r.Q, row); err != nil {
			return err
		}
	}
	return r.publish(ctx, row.HeartbeatID)
}

// End ends an open alert that the caller has locked, without a report of a source.
func (r *Recorder) End(ctx context.Context, row sqlcgen.Alert, ending string, notify bool) error {
	episode, err := lastEpisode(ctx, r.Q, row)
	if err != nil {
		return fmt.Errorf("find the last episode: %w", err)
	}
	return r.end(ctx, row, episode, ending, r.Now, notify)
}

func (r *Recorder) save(ctx context.Context, row sqlcgen.Alert) error {
	err := r.Q.SaveAlert(ctx, sqlcgen.SaveAlertParams{
		OrganizationID: r.OrganizationID, ID: row.ID, Title: row.Title, Description: row.Description,
		Severity: row.Severity, State: row.State, Labels: row.Labels, Link: row.Link, GoesStale: row.GoesStale,
		LastSeenAt: row.LastSeenAt, Revision: row.Revision,
	})
	if err != nil {
		return fmt.Errorf("save the alert: %w", err)
	}
	return nil
}

// channelBatch is how many channels one query of enqueue reads.
const channelBatch = 500

// enqueue queues a message for every channel. A channel whose "opened" message is held or skipped
// gets no "resolved" message either.
func (r *Recorder) enqueue(ctx context.Context, episodeID uuid.UUID, kind string, due time.Time) error {
	var after uuid.UUID
	for {
		channels, err := r.Q.ListChannelsToTell(ctx, sqlcgen.ListChannelsToTellParams{
			OrganizationID: r.OrganizationID, EpisodeID: episodeID, After: after, MaxRows: channelBatch,
		})
		if err != nil {
			return fmt.Errorf("list the channels: %w", err)
		}
		for _, channelID := range channels {
			err := r.Q.EnqueueNotification(ctx, sqlcgen.EnqueueNotificationParams{
				ID: newID(), OrganizationID: r.OrganizationID, ChannelID: channelID, EpisodeID: episodeID, Kind: kind, NextTryAt: due,
			})
			if err != nil {
				return fmt.Errorf("queue a message: %w", err)
			}
		}
		if len(channels) < channelBatch {
			return nil
		}
		after = channels[len(channels)-1]
	}
}

func (r *Recorder) publish(ctx context.Context, heartbeatID *uuid.UUID) error {
	if err := events.Publish(ctx, r.Q, r.OrganizationID, events.Alerts); err != nil {
		return err
	}
	if heartbeatID != nil {
		return events.Publish(ctx, r.Q, r.OrganizationID, events.Heartbeats)
	}
	return nil
}

func later(a, b time.Time) time.Time {
	if a.Before(b) {
		return b
	}
	return a
}

func sameLabels(stored []byte, labels map[string]string) bool {
	var old map[string]string
	return json.Unmarshal(stored, &old) == nil && maps.Equal(old, labels)
}

// ErrNotFound says that the organization has no such alert.
var ErrNotFound = errors.New("no such alert")

// ErrNotOpen says that an action needs an open alert.
var ErrNotOpen = errors.New("the alert is not open")

// Resolve ends an open alert by hand.
func Resolve(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID, now time.Time) error {
	return db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		row, err := q.LockAlert(ctx, sqlcgen.LockAlertParams{OrganizationID: organizationID, ID: id})
		if db.IsNoRows(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find the alert: %w", err)
		}
		if row.State != StateOpen {
			return ErrNotOpen
		}
		notify := true
		if row.SourceID != nil {
			source, err := q.GetSource(ctx, sqlcgen.GetSourceParams{OrganizationID: organizationID, ID: *row.SourceID})
			if err != nil {
				return fmt.Errorf("find the source: %w", err)
			}
			notify = source.Notify
		}
		return NewRecorder(q, organizationID, now).End(ctx, row, EndingManual, notify)
	})
}

// HoldIfSilenced holds back what waits to be sent about a silenced alert. Every change that lets a
// message wait calls it in its transaction, under the lock of the alert. An alert is silenced while
// the time of its silence is stored, also after that time: only the end of the silence clears it.
// So no "resolved" message goes out before the "new alert" message that the silence held back.
func HoldIfSilenced(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Alert) error {
	if row.SilencedUntil == nil {
		return nil
	}
	err := q.HoldNotifications(ctx, sqlcgen.HoldNotificationsParams{OrganizationID: row.OrganizationID, AlertID: row.ID})
	if err != nil {
		return fmt.Errorf("hold the messages of a silenced alert: %w", err)
	}
	return nil
}

// change runs do in a transaction that has locked the alert, and tells the listeners.
func change(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID, do func(*sqlcgen.Queries, sqlcgen.Alert) error) error {
	return db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		row, err := q.LockAlert(ctx, sqlcgen.LockAlertParams{OrganizationID: organizationID, ID: id})
		if db.IsNoRows(err) {
			return ErrNotFound
		}
		if err != nil {
			return fmt.Errorf("find the alert: %w", err)
		}
		if err := do(q, row); err != nil {
			return err
		}
		return events.Publish(ctx, q, organizationID, events.Alerts)
	})
}

// current returns the episode of an open alert.
func current(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Alert) (uuid.UUID, error) {
	if row.State != StateOpen {
		return uuid.Nil, ErrNotOpen
	}
	episode, err := lastEpisode(ctx, q, row)
	if err != nil {
		return uuid.Nil, fmt.Errorf("find the last episode: %w", err)
	}
	return episode.ID, nil
}

// Acknowledge marks the current episode of an open alert as seen by a person.
func Acknowledge(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID, now time.Time) error {
	return change(ctx, pool, organizationID, id, func(q *sqlcgen.Queries, row sqlcgen.Alert) error {
		episodeID, err := current(ctx, q, row)
		if err != nil {
			return err
		}
		err = q.AcknowledgeEpisode(ctx, sqlcgen.AcknowledgeEpisodeParams{
			OrganizationID: organizationID, ID: episodeID, Now: now.UTC().Truncate(time.Microsecond),
		})
		if err != nil {
			return fmt.Errorf("acknowledge the episode: %w", err)
		}
		return nil
	})
}

// RemoveAcknowledgment takes the mark from the current episode of an open alert.
func RemoveAcknowledgment(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID) error {
	return change(ctx, pool, organizationID, id, func(q *sqlcgen.Queries, row sqlcgen.Alert) error {
		episodeID, err := current(ctx, q, row)
		if err != nil {
			return err
		}
		err = q.RemoveAcknowledgment(ctx, sqlcgen.RemoveAcknowledgmentParams{OrganizationID: organizationID, ID: episodeID})
		if err != nil {
			return fmt.Errorf("remove the acknowledgment: %w", err)
		}
		return nil
	})
}

// Silence holds back every message about an alert until a time. A second call replaces the time.
func Silence(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID, until time.Time) error {
	until = until.UTC().Truncate(time.Microsecond)
	return change(ctx, pool, organizationID, id, func(q *sqlcgen.Queries, row sqlcgen.Alert) error {
		err := q.SetSilence(ctx, sqlcgen.SetSilenceParams{OrganizationID: organizationID, ID: id, SilencedUntil: &until})
		if err != nil {
			return fmt.Errorf("silence the alert: %w", err)
		}
		row.SilencedUntil = &until
		return HoldIfSilenced(ctx, q, row)
	})
}

// EndSilence ends the silence of an alert. An alert without one stays as it is.
func EndSilence(ctx context.Context, pool *pgxpool.Pool, organizationID, id uuid.UUID, now time.Time) error {
	return change(ctx, pool, organizationID, id, func(q *sqlcgen.Queries, row sqlcgen.Alert) error {
		return endSilence(ctx, q, row, now)
	})
}

// endSilence ends the silence of a locked alert. The message about the open episode that it held
// back becomes due, unless the source sends no messages anymore. Nothing else that it held back is
// ever sent.
func endSilence(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Alert, now time.Time) error {
	if row.SilencedUntil == nil {
		return nil
	}
	notify, err := Notifies(ctx, q, row)
	if err != nil {
		return err
	}
	if notify {
		now = now.UTC().Truncate(time.Microsecond)
		err := q.ReleaseNotifications(ctx, sqlcgen.ReleaseNotificationsParams{
			OrganizationID: row.OrganizationID, AlertID: row.ID, Now: now, WaitingUntil: now.Add(JudgmentWait),
		})
		if err != nil {
			return fmt.Errorf("release the messages: %w", err)
		}
	}
	err = q.ForgetSilence(ctx, sqlcgen.ForgetSilenceParams{OrganizationID: row.OrganizationID, AlertID: row.ID})
	if err != nil {
		return fmt.Errorf("forget the held messages: %w", err)
	}
	err = q.SetSilence(ctx, sqlcgen.SetSilenceParams{OrganizationID: row.OrganizationID, ID: row.ID})
	if err != nil {
		return fmt.Errorf("end the silence: %w", err)
	}
	return nil
}

// Notifies says whether the source of an alert still sends messages. It is the master switch. A
// Heartbeat always does.
func Notifies(ctx context.Context, q *sqlcgen.Queries, row sqlcgen.Alert) (bool, error) {
	if row.SourceID == nil {
		return true, nil
	}
	source, err := q.GetSource(ctx, sqlcgen.GetSourceParams{OrganizationID: row.OrganizationID, ID: *row.SourceID})
	if db.IsNoRows(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("find the source: %w", err)
	}
	return source.Notify, nil
}

// silenceBatch is how many silences one transaction ends.
const silenceBatch = 200

// EndSilences ends the silences whose time has come. It returns how many.
func EndSilences(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	var count int
	err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		rows, err := q.LockEndedSilences(ctx, sqlcgen.LockEndedSilencesParams{Now: now, MaxRows: silenceBatch})
		if err != nil {
			return fmt.Errorf("find the ended silences: %w", err)
		}
		for _, row := range rows {
			if err := endSilence(ctx, q, row.Alert, now); err != nil {
				return err
			}
			if err := events.Publish(ctx, q, row.Alert.OrganizationID, events.Alerts); err != nil {
				return err
			}
		}
		count = len(rows)
		return nil
	})
	return count, err
}

// staleBatch is how many alerts one transaction ends as stale.
const staleBatch = 200

// ExpireStale ends the open alerts that their source no longer repeats. It returns how many.
func ExpireStale(ctx context.Context, pool *pgxpool.Pool, now time.Time) (int, error) {
	var count int
	err := db.InTx(ctx, pool, func(q *sqlcgen.Queries) error {
		rows, err := q.LockStaleAlerts(ctx, sqlcgen.LockStaleAlertsParams{Now: now, MaxRows: staleBatch})
		if err != nil {
			return fmt.Errorf("find stale alerts: %w", err)
		}
		for _, row := range rows {
			if err := NewRecorder(q, row.Alert.OrganizationID, now).End(ctx, row.Alert, EndingStale, false); err != nil {
				return err
			}
		}
		count = len(rows)
		return nil
	})
	return count, err
}
