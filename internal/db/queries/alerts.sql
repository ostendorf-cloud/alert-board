-- SPDX-License-Identifier: Elastic-2.0

-- name: InsertAlert :execrows
INSERT INTO alerts (id, organization_id, source_id, heartbeat_id, source_key, title, description, severity,
    state, labels, link, goes_stale, last_seen_at)
VALUES (@id, @organization_id, @source_id, @heartbeat_id, @source_key, @title, @description, @severity,
    @state, @labels, @link, @goes_stale, @last_seen_at)
ON CONFLICT DO NOTHING;

-- Alert rows are locked FOR NO KEY UPDATE, here and below: the key of an alert never changes, and
-- a stronger lock would deadlock with a judgment that names the alert as related to another.
-- name: LockSourceAlert :one
SELECT id, organization_id, source_id, heartbeat_id, source_key, title, description, severity, state, labels, link, goes_stale, last_seen_at, revision, created_at, updated_at, silenced_until, last_up_at, last_up_received_at FROM alerts
WHERE organization_id = @organization_id AND source_id = @source_id AND source_key = @source_key
FOR NO KEY UPDATE;

-- name: LockHeartbeatAlert :one
SELECT id, organization_id, source_id, heartbeat_id, source_key, title, description, severity, state, labels, link, goes_stale, last_seen_at, revision, created_at, updated_at, silenced_until, last_up_at, last_up_received_at FROM alerts
WHERE organization_id = @organization_id AND heartbeat_id = @heartbeat_id AND source_key = @source_key
FOR NO KEY UPDATE;

-- name: LockAlert :one
SELECT id, organization_id, source_id, heartbeat_id, source_key, title, description, severity, state, labels, link, goes_stale, last_seen_at, revision, created_at, updated_at, silenced_until, last_up_at, last_up_received_at FROM alerts WHERE organization_id = @organization_id AND id = @id FOR NO KEY UPDATE;

-- name: SaveAlert :exec
UPDATE alerts SET title = @title, description = @description, severity = @severity, state = @state,
    labels = @labels, link = @link, goes_stale = @goes_stale, last_seen_at = @last_seen_at,
    revision = @revision, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: SetLastUp :exec
-- The newest Up stays. One that arrived before expired_before protects nothing anymore, so the next
-- Up takes its place, also with an earlier time: the clock of the source may have been set back.
UPDATE alerts SET
    last_up_at = CASE WHEN last_up_at <= sqlc.arg(last_up_at)::timestamptz OR coalesce(last_up_received_at <= sqlc.arg(expired_before)::timestamptz, true)
        THEN sqlc.arg(last_up_at)::timestamptz ELSE last_up_at END,
    last_up_received_at = CASE WHEN last_up_at <= sqlc.arg(last_up_at)::timestamptz OR coalesce(last_up_received_at <= sqlc.arg(expired_before)::timestamptz, true)
        THEN sqlc.arg(received_at)::timestamptz ELSE last_up_received_at END,
    updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: LockStaleAlerts :many
SELECT sqlc.embed(a) FROM alerts a
JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
WHERE a.state = 'open' AND a.goes_stale AND a.last_seen_at < sqlc.arg(now)::timestamptz - make_interval(hours => s.stale_after_hours)
ORDER BY a.id LIMIT @max_rows
FOR NO KEY UPDATE OF a SKIP LOCKED;

-- name: LockOpenAlertsOfSource :many
SELECT id, organization_id, source_id, heartbeat_id, source_key, title, description, severity, state, labels, link, goes_stale, last_seen_at, revision, created_at, updated_at, silenced_until, last_up_at, last_up_received_at FROM alerts
WHERE organization_id = @organization_id AND source_id = @source_id AND state = 'open'
ORDER BY id FOR NO KEY UPDATE;

-- name: LockOpenAlertsOfHeartbeat :many
SELECT id, organization_id, source_id, heartbeat_id, source_key, title, description, severity, state, labels, link, goes_stale, last_seen_at, revision, created_at, updated_at, silenced_until, last_up_at, last_up_received_at FROM alerts
WHERE organization_id = @organization_id AND heartbeat_id = @heartbeat_id AND state = 'open'
ORDER BY id FOR NO KEY UPDATE;

-- name: InsertEpisode :exec
-- created_at is the clock of the server, like end_received_at: the summary compares both.
INSERT INTO alert_episodes (id, organization_id, alert_id, started_at, reported_start, ended_at, ending, end_received_at, created_at, title, severity)
VALUES (@id, @organization_id, @alert_id, @started_at, @reported_start, @ended_at, @ending, @end_received_at, @created_at, @title, @severity);

-- name: LatestEpisode :one
SELECT id, organization_id, alert_id, started_at, reported_start, ended_at, ending, end_received_at, created_at, updated_at, acknowledged_at, sequence, title, severity FROM alert_episodes
WHERE organization_id = @organization_id AND alert_id = @alert_id
ORDER BY sequence DESC LIMIT 1;

-- name: OpenEpisode :one
SELECT id, organization_id, alert_id, started_at, reported_start, ended_at, ending, end_received_at, created_at, updated_at, acknowledged_at, sequence, title, severity FROM alert_episodes
WHERE organization_id = @organization_id AND alert_id = @alert_id AND ended_at IS NULL;

-- name: EndEpisode :exec
UPDATE alert_episodes SET ended_at = @ended_at, ending = @ending, end_received_at = @end_received_at, title = @title,
    severity = @severity, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: SetReportedStart :exec
UPDATE alert_episodes SET reported_start = @reported_start, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: ListEpisodes :many
SELECT id, organization_id, alert_id, started_at, reported_start, ended_at, ending, end_received_at, created_at, updated_at, acknowledged_at, sequence, title, severity FROM alert_episodes
WHERE organization_id = @organization_id AND alert_id = @alert_id
ORDER BY sequence DESC LIMIT @max_rows;

-- name: AcknowledgeEpisode :exec
-- A second acknowledgment keeps the time of the first.
UPDATE alert_episodes SET acknowledged_at = coalesce(acknowledged_at, sqlc.arg(now)::timestamptz), updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: RemoveAcknowledgment :exec
UPDATE alert_episodes SET acknowledged_at = NULL, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: SetSilence :exec
UPDATE alerts SET silenced_until = @silenced_until, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: LockEndedSilences :many
SELECT sqlc.embed(a) FROM alerts a
WHERE a.silenced_until <= sqlc.arg(now)::timestamptz
ORDER BY a.silenced_until, a.id LIMIT @max_rows
FOR NO KEY UPDATE SKIP LOCKED;

-- name: ListAlerts :many
SELECT sqlc.embed(a), coalesce(s.kind, 'heartbeat')::text AS source_kind, coalesce(s.name, h.name)::text AS source_name,
    e.id AS episode_id, e.started_at, e.ended_at, e.acknowledged_at
FROM alerts a
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
JOIN LATERAL (
    SELECT id, started_at, ended_at, acknowledged_at FROM alert_episodes
    WHERE organization_id = a.organization_id AND alert_id = a.id
    ORDER BY sequence DESC LIMIT 1
) e ON true
WHERE a.organization_id = @organization_id
    AND a.id < @before
    AND (sqlc.narg(state)::text IS NULL OR a.state = sqlc.narg(state))
    AND (sqlc.narg(severity)::text IS NULL OR a.severity = sqlc.narg(severity))
    AND (sqlc.narg(source_id)::uuid IS NULL OR a.source_id = sqlc.narg(source_id) OR a.heartbeat_id = sqlc.narg(source_id))
    AND (sqlc.narg(id)::uuid IS NULL OR a.id = sqlc.narg(id))
ORDER BY a.id DESC LIMIT @max_rows;

-- name: Notify :exec
SELECT pg_notify(@channel::text, @payload::text);
