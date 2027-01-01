-- SPDX-License-Identifier: Elastic-2.0

-- name: InsertChannel :one
INSERT INTO channels (id, organization_id, kind, name, chat_id, language, bot_token, key_id)
VALUES (@id, @organization_id, 'telegram', @name, @chat_id, @language, @bot_token, @key_id)
RETURNING id, organization_id, kind, name, chat_id, language, bot_token, key_id, deleted_at, created_at, updated_at, secret_renewed_at;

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
    AND (sqlc.narg(id)::uuid IS NULL OR c.id = sqlc.narg(id))
ORDER BY c.id LIMIT @max_rows;

-- name: FindChannelByName :one
-- Several may have the name, because a person may use one twice. The first one answers.
SELECT id FROM channels
WHERE organization_id = @organization_id AND name = @name AND deleted_at IS NULL
ORDER BY id LIMIT 1;

-- name: GetChannel :one
SELECT id, organization_id, kind, name, chat_id, language, bot_token, key_id, deleted_at, created_at, updated_at, secret_renewed_at FROM channels WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: UpdateChannel :one
UPDATE channels SET name = coalesce(sqlc.narg(name), name), chat_id = coalesce(sqlc.narg(chat_id), chat_id),
    language = coalesce(sqlc.narg(language), language), bot_token = coalesce(sqlc.narg(bot_token), bot_token),
    key_id = coalesce(sqlc.narg(key_id), key_id),
    secret_renewed_at = CASE WHEN sqlc.narg(bot_token)::bytea IS NULL THEN secret_renewed_at ELSE sqlc.arg(now)::timestamptz END,
    updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL
RETURNING id, organization_id, kind, name, chat_id, language, bot_token, key_id, deleted_at, created_at, updated_at, secret_renewed_at;

-- name: DeleteChannel :execrows
UPDATE channels SET deleted_at = @now, bot_token = ''::bytea, key_id = '', updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: EnqueueNotification :exec
-- One message per channel, episode and kind of change.
INSERT INTO notifications (id, organization_id, channel_id, episode_id, kind, next_try_at)
VALUES (@id, @organization_id, @channel_id, @episode_id, @kind, @next_try_at)
ON CONFLICT (channel_id, episode_id, kind) DO NOTHING;

-- name: ListChannelsToTell :many
-- The channels that get a message about an episode. One whose "opened" message is held or skipped
-- gets no "resolved" message either.
SELECT c.id FROM channels c
WHERE c.organization_id = @organization_id AND c.deleted_at IS NULL AND c.id > @after
    AND NOT EXISTS (
        SELECT 1 FROM notifications n
        WHERE n.organization_id = c.organization_id AND n.channel_id = c.id AND n.episode_id = @episode_id
            AND n.kind = 'opened' AND n.state IN ('held', 'skipped')
    )
ORDER BY c.id LIMIT @max_rows;

-- name: ClaimNotifications :many
-- A claimed message is hidden until the lease ends, so another pod does not send it too.
-- The messages of one alert go to a channel in the order of their changes: a message waits while
-- an earlier one of the same alert is pending. The sequence says which is earlier, no clock does:
-- every message is queued under the lock of its alert.
UPDATE notifications SET next_try_at = @lease_until, claim = claim + 1, updated_at = now()
WHERE id IN (
    SELECT n.id FROM notifications n
    WHERE n.state = 'pending' AND n.next_try_at <= @now
        AND NOT EXISTS (
            SELECT 1 FROM alert_episodes mine
            JOIN alert_episodes theirs ON theirs.organization_id = mine.organization_id AND theirs.alert_id = mine.alert_id
            JOIN notifications o ON o.organization_id = theirs.organization_id AND o.episode_id = theirs.id
            WHERE mine.organization_id = n.organization_id AND mine.id = n.episode_id
                AND o.channel_id = n.channel_id AND o.state = 'pending'
                AND o.sequence < n.sequence
        )
    ORDER BY n.next_try_at LIMIT @max_rows
    FOR UPDATE SKIP LOCKED
)
RETURNING id, organization_id, channel_id, episode_id, kind, tries, sequence, claim;

-- name: GetMessageFacts :one
-- What a claimed message says. No row when the claim no longer counts, because the message was
-- held, released or claimed again since.
SELECT coalesce((SELECT j.reason FROM judgments j
    WHERE j.organization_id = e.organization_id AND j.episode_id = e.id
    ORDER BY j.judged_at DESC, j.id DESC LIMIT 1), '')::text AS reason,
    a.id AS alert_id, coalesce(e.title, a.title)::text AS title, coalesce(e.severity, a.severity)::text AS severity, coalesce(s.notify, true)::boolean AS notify, coalesce(s.name, h.name)::text AS source_name, e.started_at, e.ended_at
FROM notifications n
JOIN alert_episodes e ON e.id = n.episode_id AND e.organization_id = n.organization_id
JOIN alerts a ON a.id = e.alert_id AND a.organization_id = e.organization_id
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
WHERE n.organization_id = @organization_id AND n.id = @id AND n.state = 'pending' AND n.claim = @claim;

-- name: SkipNotifications :exec
-- The source has messages off: what waits about this episode is never sent to the channel.
UPDATE notifications SET state = 'skipped', updated_at = now()
WHERE organization_id = @organization_id AND channel_id = @channel_id AND episode_id = @episode_id AND state = 'pending';

-- name: HoldNotifications :exec
-- Every message of the alert that waits to be sent is held back by its silence.
UPDATE notifications n SET state = 'held', silenced = true, claim = n.claim + 1, updated_at = now()
FROM alert_episodes e
WHERE e.organization_id = n.organization_id AND e.id = n.episode_id
    AND n.organization_id = @organization_id AND e.alert_id = @alert_id AND n.state = 'pending';

-- name: ReleaseNotifications :exec
-- The silence is over: the message about the open episode that it held back becomes due. A message
-- that still waits for a judgment keeps waiting. A longer wait, of a claim or a retry, ends.
UPDATE notifications n SET state = 'pending', silenced = false, tries = 0, last_error = '',
    claim = n.claim + 1,
    next_try_at = CASE WHEN n.tries = 0 AND n.next_try_at > sqlc.arg(now)::timestamptz AND n.next_try_at <= sqlc.arg(waiting_until)::timestamptz
        THEN n.next_try_at ELSE sqlc.arg(now)::timestamptz END,
    updated_at = now()
FROM alert_episodes e
WHERE e.organization_id = n.organization_id AND e.id = n.episode_id
    AND n.organization_id = @organization_id AND e.alert_id = @alert_id AND e.ended_at IS NULL
    AND n.kind = 'opened' AND n.state = 'held' AND n.silenced;

-- name: ForgetSilence :exec
-- What a silence held back about the open episode and did not release is never sent. Only the
-- messages of a source with messages off are left at this point.
UPDATE notifications n SET state = 'skipped', silenced = false, updated_at = now()
FROM alert_episodes e
WHERE e.organization_id = n.organization_id AND e.id = n.episode_id
    AND n.organization_id = @organization_id AND e.alert_id = @alert_id AND e.ended_at IS NULL
    AND n.silenced AND n.state = 'held';

-- name: MarkNotification :exec
-- A message that Telegram took is always sent, or the end of a silence would send it again. Any
-- other result counts only while the claim does.
UPDATE notifications SET state = @state::text, tries = @tries, next_try_at = @next_try_at, last_error = @last_error, updated_at = now()
WHERE organization_id = @organization_id AND id = @id
    AND (@state::text = 'sent' OR (state = 'pending' AND claim = @claim));

-- name: TaskReference :one
SELECT root.number, root.url
FROM tickets t
JOIN tickets root ON root.organization_id=t.organization_id AND root.id=coalesce(t.shared_ticket_id,t.id)
WHERE t.organization_id = @organization_id AND t.alert_id = @alert_id
    AND t.project_name IS NOT NULL AND root.number IS NOT NULL
ORDER BY t.requested_at DESC,t.id DESC LIMIT 1;

-- name: NamedTask :exec
INSERT INTO windkraft_notices(organization_id,channel_id,episode_id,kind,state,next_try_at)
VALUES (@organization_id,@channel_id,@episode_id,'task','sent',now())
ON CONFLICT (organization_id,channel_id,episode_id) WHERE kind='task'
DO UPDATE SET state='sent',updated_at=now();

-- name: QueueTaskReferences :exec
-- A confirmation can arrive while a channel is sending. Check after both commits.
INSERT INTO windkraft_notices(organization_id,channel_id,episode_id,kind,next_try_at)
SELECT DISTINCT n.organization_id,n.channel_id,n.episode_id,'task',@now::timestamptz
FROM tickets t
JOIN tickets root ON root.organization_id=t.organization_id AND root.id=coalesce(t.shared_ticket_id,t.id)
JOIN notifications n ON n.organization_id=t.organization_id AND n.episode_id=t.episode_id
LEFT JOIN summary_messages sm ON sm.organization_id=n.organization_id AND sm.id=n.summary_message_id
WHERE t.organization_id = @organization_id AND t.project_name IS NOT NULL AND root.number IS NOT NULL
    AND (n.state='sent' OR sm.state='sent')
    AND (t.episode_id=sqlc.narg(episode_id)::uuid OR root.id=sqlc.narg(sender)::uuid OR sm.id=sqlc.narg(summary_id)::uuid)
ON CONFLICT DO NOTHING;

-- name: ClaimNotices :many
UPDATE windkraft_notices SET next_try_at = @lease_until,updated_at=now()
WHERE id IN (SELECT w.id FROM windkraft_notices w WHERE w.state='pending' AND w.next_try_at <= @now
ORDER BY w.next_try_at,w.id LIMIT @max_rows FOR UPDATE SKIP LOCKED)
RETURNING id,organization_id,channel_id,kind,episode_id,tries;

-- name: NoticeAlert :one
SELECT a.id FROM alerts a
JOIN alert_episodes e ON e.organization_id=a.organization_id AND e.alert_id=a.id
JOIN sources s ON s.organization_id=a.organization_id AND s.id=a.source_id
JOIN windkraft_notices w ON w.organization_id=e.organization_id AND w.episode_id=e.id
WHERE w.organization_id = @organization_id AND w.id = @id AND w.state='pending'
    AND e.acknowledged_at IS NULL AND (a.silenced_until IS NULL OR a.silenced_until <= @now::timestamptz)
    AND s.notify AND s.deleted_at IS NULL;

-- name: FinishNotice :exec
UPDATE windkraft_notices SET state = @state, tries = @tries, next_try_at = @next_try_at,updated_at=now()
WHERE organization_id = @organization_id AND id = @id AND state='pending';
