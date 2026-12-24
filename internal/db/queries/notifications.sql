-- SPDX-License-Identifier: Elastic-2.0

-- name: InsertChannel :one
INSERT INTO channels (id, organization_id, kind, name, chat_id, language, bot_token, key_id)
VALUES (@id, @organization_id, 'telegram', @name, @chat_id, @language, @bot_token, @key_id)
RETURNING id, organization_id, kind, name, chat_id, language, bot_token, key_id, deleted_at, created_at, updated_at;

-- name: ListChannels :many
-- The last failure is the newer one of the messages of alerts and the daily summaries.
SELECT sqlc.embed(c), coalesce(f.last_error, '')::text AS last_error, coalesce(f.updated_at, c.created_at)::timestamptz AS last_error_at
FROM channels c
LEFT JOIN LATERAL (
    (SELECT n.last_error, n.updated_at FROM notifications n
     WHERE n.organization_id = c.organization_id AND n.channel_id = c.id AND n.state = 'failed'
     ORDER BY n.updated_at DESC LIMIT 1)
    UNION ALL
    (SELECT m.last_error, m.updated_at FROM summary_messages m
     WHERE m.organization_id = c.organization_id AND m.channel_id = c.id AND m.state = 'failed'
     ORDER BY m.updated_at DESC LIMIT 1)
    ORDER BY updated_at DESC LIMIT 1
) f ON true
WHERE c.organization_id = @organization_id AND c.deleted_at IS NULL AND c.id > @after
ORDER BY c.id LIMIT @max_rows;

-- name: GetChannel :one
SELECT id, organization_id, kind, name, chat_id, language, bot_token, key_id, deleted_at, created_at, updated_at FROM channels WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: UpdateChannel :one
UPDATE channels SET name = coalesce(sqlc.narg(name), name), chat_id = coalesce(sqlc.narg(chat_id), chat_id),
    language = coalesce(sqlc.narg(language), language), bot_token = coalesce(sqlc.narg(bot_token), bot_token),
    key_id = coalesce(sqlc.narg(key_id), key_id), updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL
RETURNING id, organization_id, kind, name, chat_id, language, bot_token, key_id, deleted_at, created_at, updated_at;

-- name: DeleteChannel :execrows
UPDATE channels SET deleted_at = @now, bot_token = ''::bytea, key_id = '', updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: EnqueueNotification :exec
-- One message per channel, episode and kind of change.
INSERT INTO notifications (id, organization_id, channel_id, episode_id, kind, next_try_at)
VALUES (@id, @organization_id, @channel_id, @episode_id, @kind, @next_try_at)
ON CONFLICT (channel_id, episode_id, kind) DO NOTHING;

-- name: ListChannelIDs :many
SELECT id FROM channels WHERE organization_id = @organization_id AND deleted_at IS NULL ORDER BY id LIMIT 100;

-- name: ClaimNotifications :many
-- A claimed message is hidden until the lease ends, so another pod does not send it too.
-- The messages of one alert go to a channel in the order of their changes: a message waits while
-- an earlier one of the same alert is pending. The creation time is the clock of the database. Two
-- changes of one transaction share it, then the episode and "opened" before "resolved" decide.
UPDATE notifications SET next_try_at = @lease_until, updated_at = now()
WHERE id IN (
    SELECT n.id FROM notifications n
    WHERE n.state = 'pending' AND n.next_try_at <= @now
        AND NOT EXISTS (
            SELECT 1 FROM alert_episodes mine
            JOIN alert_episodes theirs ON theirs.organization_id = mine.organization_id AND theirs.alert_id = mine.alert_id
            JOIN notifications o ON o.organization_id = theirs.organization_id AND o.episode_id = theirs.id
            WHERE mine.organization_id = n.organization_id AND mine.id = n.episode_id
                AND o.channel_id = n.channel_id AND o.state = 'pending'
                AND (o.created_at, o.episode_id, o.kind) < (n.created_at, n.episode_id, n.kind)
        )
    ORDER BY n.next_try_at LIMIT @max_rows
    FOR UPDATE SKIP LOCKED
)
RETURNING id, organization_id, channel_id, episode_id, kind, tries, created_at;

-- name: GetMessageFacts :one
SELECT a.id AS alert_id, a.title, a.severity, coalesce(s.name, h.name)::text AS source_name, e.started_at, e.ended_at
FROM alert_episodes e
JOIN alerts a ON a.id = e.alert_id AND a.organization_id = e.organization_id
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
WHERE e.organization_id = @organization_id AND e.id = @episode_id;

-- name: MarkNotification :exec
UPDATE notifications SET state = @state, tries = @tries, next_try_at = @next_try_at, last_error = @last_error, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;
