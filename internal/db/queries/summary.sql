-- SPDX-License-Identifier: Elastic-2.0

-- name: ListPeriodEpisodes :many
-- The episodes that opened or ended in the period, newest first.
WITH period AS (
    SELECT o.id FROM alert_episodes o
    WHERE o.organization_id = @organization_id AND o.created_at >= sqlc.arg(since)::timestamptz AND o.created_at < sqlc.arg(until)::timestamptz
    UNION
    SELECT c.id FROM alert_episodes c
    WHERE c.organization_id = @organization_id AND c.end_received_at >= sqlc.arg(since)::timestamptz AND c.end_received_at < sqlc.arg(until)::timestamptz
)
SELECT e.id AS episode_id, a.id AS alert_id, coalesce(e.title, a.title)::text AS title, coalesce(e.severity, a.severity)::text AS severity, coalesce(s.kind, 'heartbeat')::text AS source_kind,
    coalesce(s.name, h.name)::text AS source_name, coalesce(a.source_id, a.heartbeat_id)::uuid AS source_id,
    e.started_at, e.ended_at, e.ending,
    EXISTS (SELECT 1 FROM notifications n WHERE n.organization_id = e.organization_id AND n.episode_id = e.id AND n.state = 'sent') AS sent
FROM period p
JOIN alert_episodes e ON e.id = p.id
JOIN alerts a ON a.id = e.alert_id AND a.organization_id = e.organization_id
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
WHERE e.id < @before
ORDER BY e.id DESC LIMIT @max_rows;

-- name: ReleaseCarried :exec
-- A summary that is tried again chooses anew what it lists.
UPDATE notifications SET summary_message_id = NULL
WHERE organization_id = @organization_id AND summary_message_id = @summary_message_id::uuid;

-- name: CarryHeld :exec
-- Assigns to a summary what it lists for the first time in its channel: every held message of an
-- alert from before its end that no other summary lists, however old, and the waiting ones of its
-- period, which it lists too. A summary that failed lists nothing.
UPDATE notifications c SET summary_message_id = @summary_message_id::uuid
WHERE c.organization_id = @organization_id AND c.id IN (
    SELECT n.id FROM notifications n
    JOIN alert_episodes e ON e.organization_id = n.organization_id AND e.id = n.episode_id
    JOIN alerts a ON a.organization_id = e.organization_id AND a.id = e.alert_id
    LEFT JOIN sources s ON s.organization_id = a.organization_id AND s.id = a.source_id
    LEFT JOIN summary_messages m ON m.organization_id = n.organization_id AND m.id = n.summary_message_id
    WHERE n.organization_id = @organization_id AND n.channel_id = @channel_id AND n.kind = 'opened'
        AND ((n.state = 'held' AND NOT n.silenced) OR (n.state = 'pending' AND e.created_at >= sqlc.arg(since)::timestamptz))
        AND e.created_at < sqlc.arg(until)::timestamptz
        AND a.silenced_until IS NULL AND coalesce(s.notify, true)
        AND (m.id IS NULL OR m.state IN ('failed', 'skipped'))
);

-- name: ListUnsentEpisodes :many
-- What a daily summary lists: the episodes of its period and those it carries for which no message
-- went out, the most severe first. It leaves out sources with messages off and silenced alerts,
-- unless the summary already carries the episode.
WITH period AS (
    SELECT o.id FROM alert_episodes o
    WHERE o.organization_id = @organization_id AND o.created_at >= sqlc.arg(since)::timestamptz AND o.created_at < sqlc.arg(until)::timestamptz
    UNION
    SELECT c.id FROM alert_episodes c
    WHERE c.organization_id = @organization_id AND c.end_received_at >= sqlc.arg(since)::timestamptz AND c.end_received_at < sqlc.arg(until)::timestamptz
    UNION
    SELECT n.episode_id FROM notifications n
    WHERE n.organization_id = @organization_id AND n.summary_message_id = @summary_message_id::uuid
)
SELECT e.id AS episode_id, a.id AS alert_id, coalesce((SELECT j.reason FROM judgments j
    WHERE j.organization_id = e.organization_id AND j.episode_id = e.id
    ORDER BY j.judged_at DESC, j.id DESC LIMIT 1), '')::text AS reason,
    coalesce(e.title, a.title)::text AS title, coalesce(e.severity, a.severity)::text AS severity, coalesce(s.name, h.name)::text AS source_name, e.started_at, e.ended_at, e.ending
FROM period p
JOIN alert_episodes e ON e.id = p.id
JOIN alerts a ON a.id = e.alert_id AND a.organization_id = e.organization_id
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
WHERE NOT EXISTS (SELECT 1 FROM notifications n WHERE n.organization_id = e.organization_id AND n.episode_id = e.id AND n.state = 'sent')
    AND coalesce(s.notify, true)
    AND (a.silenced_until IS NULL OR EXISTS (SELECT 1 FROM notifications n
        WHERE n.organization_id = e.organization_id AND n.episode_id = e.id AND n.summary_message_id = @summary_message_id::uuid))
ORDER BY array_position(ARRAY['critical', 'warning', 'unknown', 'info'], coalesce(e.severity, a.severity)), e.id DESC
LIMIT @max_rows;

-- name: CountPeriod :one
-- Without a summary message it counts the whole board, for the API. With one it counts what that
-- daily summary says, as ListUnsentEpisodes lists it.
WITH period AS (
    SELECT o.id FROM alert_episodes o
    WHERE o.organization_id = @organization_id AND o.created_at >= sqlc.arg(since)::timestamptz AND o.created_at < sqlc.arg(until)::timestamptz
    UNION
    SELECT c.id FROM alert_episodes c
    WHERE c.organization_id = @organization_id AND c.end_received_at >= sqlc.arg(since)::timestamptz AND c.end_received_at < sqlc.arg(until)::timestamptz
    UNION
    SELECT n.episode_id FROM notifications n
    WHERE n.organization_id = @organization_id AND n.summary_message_id = sqlc.narg(summary_message_id)::uuid
), counted AS (
    SELECT e.created_at >= sqlc.arg(since)::timestamptz AND e.created_at < sqlc.arg(until)::timestamptz AS opened,
        CASE WHEN e.end_received_at >= sqlc.arg(since)::timestamptz AND e.end_received_at < sqlc.arg(until)::timestamptz
            THEN e.ending ELSE '' END AS ending,
        NOT EXISTS (SELECT 1 FROM notifications n WHERE n.organization_id = e.organization_id AND n.episode_id = e.id AND n.state = 'sent')
            AND (sqlc.narg(summary_message_id)::uuid IS NULL OR a.silenced_until IS NULL OR EXISTS (SELECT 1 FROM notifications n
                WHERE n.organization_id = e.organization_id AND n.episode_id = e.id AND n.summary_message_id = sqlc.narg(summary_message_id)::uuid)) AS not_sent
    FROM period p
    JOIN alert_episodes e ON e.id = p.id
    JOIN alerts a ON a.id = e.alert_id AND a.organization_id = e.organization_id
    LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
    WHERE sqlc.narg(summary_message_id)::uuid IS NULL OR coalesce(s.notify, true)
)
SELECT count(*) FILTER (WHERE opened) AS opened,
    count(*) FILTER (WHERE ending = 'resolved') AS resolved,
    count(*) FILTER (WHERE ending = 'manual') AS manual,
    count(*) FILTER (WHERE ending = 'stale') AS stale,
    count(*) FILTER (WHERE ending = 'removed') AS removed,
    count(*) FILTER (WHERE not_sent) AS not_sent,
    (SELECT count(*) FROM alerts a
        LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
        WHERE a.organization_id = @organization_id AND a.state = 'open'
            AND (sqlc.narg(summary_message_id)::uuid IS NULL OR coalesce(s.notify, true))) AS open_now
FROM counted;

-- name: ListChannelsWithoutSummary :many
-- A channel that was created after the end of the period gets none for it. While sorting is off,
-- only a channel with a held alert that no summary listed, and that CarryHeld would take and
-- ListUnsentEpisodes list, gets one.
SELECT c.id, c.organization_id FROM channels c
WHERE c.deleted_at IS NULL AND c.created_at < sqlc.arg(period_end)::timestamptz
    AND NOT EXISTS (SELECT 1 FROM summary_messages m WHERE m.channel_id = c.id AND m.period_end = sqlc.arg(period_end)::timestamptz)
    AND (c.organization_id = ANY(sqlc.arg(active)::uuid[]) OR EXISTS (
        SELECT 1 FROM notifications n
        JOIN alert_episodes e ON e.organization_id = n.organization_id AND e.id = n.episode_id
        JOIN alerts a ON a.organization_id = e.organization_id AND a.id = e.alert_id
        LEFT JOIN sources s ON s.organization_id = a.organization_id AND s.id = a.source_id
        LEFT JOIN summary_messages m ON m.organization_id = n.organization_id AND m.id = n.summary_message_id
        WHERE n.organization_id = c.organization_id AND n.channel_id = c.id AND n.kind = 'opened' AND n.state = 'held' AND NOT n.silenced
            AND e.created_at < sqlc.arg(period_end)::timestamptz
            AND a.silenced_until IS NULL AND coalesce(s.notify, true)
            AND (m.id IS NULL OR m.state IN ('failed', 'skipped'))
            AND NOT EXISTS (SELECT 1 FROM notifications t
                WHERE t.organization_id = e.organization_id AND t.episode_id = e.id AND t.state = 'sent')))
ORDER BY c.id LIMIT @max_rows;

-- name: InsertSummaryMessage :exec
INSERT INTO summary_messages (id, organization_id, channel_id, period_start, period_end, next_try_at)
VALUES (@id, @organization_id, @channel_id, @period_start, @period_end, @now)
ON CONFLICT (channel_id, period_end) DO NOTHING;

-- name: ClaimSummaryMessages :many
UPDATE summary_messages SET next_try_at = @lease_until, updated_at = now()
WHERE id IN (
    SELECT m.id FROM summary_messages m
    WHERE m.state = 'pending' AND m.next_try_at <= @now
    ORDER BY m.next_try_at LIMIT @max_rows
    FOR UPDATE SKIP LOCKED
)
RETURNING id, organization_id, channel_id, period_start, period_end, tries;

-- name: MarkSummaryMessage :exec
UPDATE summary_messages SET state = @state, tries = @tries, next_try_at = @next_try_at, last_error = @last_error, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;
