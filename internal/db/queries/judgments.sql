-- SPDX-License-Identifier: Elastic-2.0

-- name: UpsertJudgmentRequest :one
-- One request per alert. The wait of an open request of the same episode stays while it lasts, so
-- changes in quick succession cannot extend it.
INSERT INTO judgment_requests (id, organization_id, alert_id, episode_id, revision, hold_until, next_try_at, activation_id)
VALUES (@id, @organization_id, @alert_id, @episode_id, @revision, @hold_until, @now,
    (SELECT s.activation_id FROM organization_model_settings s WHERE s.organization_id = @organization_id))
ON CONFLICT (alert_id) DO UPDATE SET
    hold_until = CASE WHEN judgment_requests.episode_id = excluded.episode_id AND judgment_requests.hold_until > excluded.next_try_at
        THEN judgment_requests.hold_until ELSE excluded.hold_until END,
    activation_id = excluded.activation_id, episode_id = excluded.episode_id, revision = excluded.revision, next_try_at = excluded.next_try_at, updated_at = now()
RETURNING hold_until;

-- name: ClaimJudgmentRequests :many
UPDATE judgment_requests SET next_try_at = @lease_until, updated_at = now()
WHERE id IN (
    SELECT r.id FROM judgment_requests r
    WHERE r.next_try_at <= @now
    ORDER BY r.next_try_at LIMIT @max_rows
    FOR UPDATE SKIP LOCKED
)
RETURNING organization_id, alert_id, episode_id, revision, activation_id, hold_until;

-- name: LockJudgmentRequest :one
SELECT id, episode_id, revision, hold_until, activation_id FROM judgment_requests
WHERE organization_id = @organization_id AND alert_id = @alert_id
FOR UPDATE;

-- name: DeleteJudgmentRequest :exec
DELETE FROM judgment_requests WHERE organization_id = @organization_id AND id = @id;

-- name: LockHeldAlerts :many
-- The open alerts whose message only a judgment holds back, of sources with messages on.
SELECT sqlc.embed(a), e.id AS episode_id FROM alerts a
JOIN alert_episodes e ON e.organization_id = a.organization_id AND e.alert_id = a.id AND e.ended_at IS NULL
LEFT JOIN sources s ON s.organization_id = a.organization_id AND s.id = a.source_id
WHERE a.state = 'open' AND coalesce(s.notify, true)
    AND EXISTS (
        SELECT 1 FROM notifications n
        WHERE n.organization_id = e.organization_id AND n.episode_id = e.id AND n.kind = 'opened' AND n.state = 'held' AND NOT n.silenced
    )
ORDER BY a.id LIMIT @max_rows
FOR NO KEY UPDATE OF a SKIP LOCKED;

-- name: HoldOpenedMessages :many
-- Only a message that still waits for the judgment can be held: never tried, not yet due, and not
-- claimed by a sender, whose lease is longer than any wait. One that a silence holds back meanwhile
-- is held by the judgment from then on, and stays back when the silence ends.
UPDATE notifications SET state = 'held', silenced = false, claim = claim + 1, updated_at = now()
WHERE organization_id = @organization_id AND episode_id = @episode_id AND kind = 'opened'
    AND (state = 'pending' OR (state = 'held' AND silenced)) AND tries = 0 AND next_try_at > @now AND next_try_at <= @waiting_until
RETURNING channel_id;

-- name: HoldResolvedMessages :exec
UPDATE notifications SET state = 'held', silenced = false, claim = claim + 1, updated_at = now()
WHERE organization_id = @organization_id AND episode_id = @episode_id AND kind = 'resolved'
    AND (state = 'pending' OR (state = 'held' AND silenced)) AND tries = 0 AND channel_id = ANY(@channel_ids::uuid[]);

-- name: ReleaseMessages :exec
-- A held message and one that waits for a judgment become due. What a silence held back about an
-- episode that is over stays back.
UPDATE notifications n SET state = 'pending', next_try_at = @now, claim = n.claim + 1, updated_at = now()
FROM alert_episodes e
WHERE e.organization_id = n.organization_id AND e.id = n.episode_id
    AND n.organization_id = @organization_id AND n.episode_id = @episode_id
    AND NOT (n.silenced AND e.ended_at IS NOT NULL)
    AND (n.state = 'held' OR (n.state = 'pending' AND n.tries = 0 AND n.next_try_at > @now AND n.next_try_at <= @waiting_until));

-- name: WaitAgain :exec
-- The content of an alert changed: its held messages wait for the new judgment.
UPDATE notifications SET state = 'pending', next_try_at = @hold_until, claim = claim + 1, updated_at = now()
WHERE organization_id = @organization_id AND episode_id = @episode_id AND state = 'held';

-- name: ExternalNeedsPerson :one
SELECT EXISTS (
    SELECT 1 FROM judgments
    WHERE organization_id = @organization_id AND episode_id = @episode_id AND api_token_id IS NOT NULL AND needs_person
);

-- name: UpsertJudgment :one
-- One judgment per episode and judge: a later one of the same judge replaces the earlier one.
INSERT INTO judgments (id, organization_id, alert_id, episode_id, api_token_id, model, revision, relevant,
    needs_person, auto_resolvable, flapping, reason, judged_at)
VALUES (@id, @organization_id, @alert_id, @episode_id, @api_token_id, @model, @revision, @relevant,
    @needs_person, @auto_resolvable, @flapping, @reason, @judged_at)
ON CONFLICT (episode_id, api_token_id) DO UPDATE SET
    model = excluded.model, revision = excluded.revision, relevant = excluded.relevant,
    needs_person = excluded.needs_person, auto_resolvable = excluded.auto_resolvable,
    flapping = excluded.flapping, reason = excluded.reason, judged_at = excluded.judged_at, updated_at = now()
RETURNING id;

-- name: DeleteRelatedAlerts :exec
DELETE FROM judgment_related_alerts WHERE organization_id = @organization_id AND judgment_id = @judgment_id;

-- name: InsertRelatedAlerts :exec
INSERT INTO judgment_related_alerts (organization_id, judgment_id, alert_id)
SELECT @organization_id, @judgment_id, unnest(@alert_ids::uuid[]);

-- name: CountAlerts :one
SELECT count(*) FROM alerts WHERE organization_id = @organization_id AND id = ANY(@alert_ids::uuid[]);

-- name: ListJudgments :many
-- The newest judgments of each of the episodes.
SELECT j.episode_id, j.api_token_id, j.model, coalesce(t.name, '')::text AS token_name, j.revision, j.relevant,
    j.needs_person, j.auto_resolvable, j.flapping, j.reason, j.judged_at,
    coalesce((SELECT array_agg(r.alert_id ORDER BY r.alert_id) FROM judgment_related_alerts r
        WHERE r.organization_id = j.organization_id AND r.judgment_id = j.id), '{}')::uuid[] AS related_alert_ids
FROM (
    SELECT i.id, row_number() OVER (PARTITION BY i.episode_id ORDER BY i.judged_at DESC, i.id DESC) AS place
    FROM judgments i
    WHERE i.organization_id = @organization_id AND i.episode_id = ANY(@episode_ids::uuid[])
) newest
JOIN judgments j ON j.id = newest.id
LEFT JOIN api_tokens t ON t.organization_id = j.organization_id AND t.id = j.api_token_id
WHERE newest.place <= @per_episode::bigint
ORDER BY j.episode_id, j.judged_at DESC, j.id DESC
LIMIT 2000;

-- name: GetAlertToJudge :one
SELECT a.title, a.description, a.severity, a.labels, coalesce(s.kind, 'heartbeat')::text AS source_kind,
    coalesce(s.name, h.name)::text AS source_name, e.started_at
FROM alerts a
JOIN alert_episodes e ON e.organization_id = a.organization_id AND e.alert_id = a.id AND e.id = @episode_id
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
WHERE a.organization_id = @organization_id AND a.id = @alert_id;

-- name: ListOtherOpenAlerts :many
SELECT a.id, a.title, a.severity, coalesce(s.name, h.name)::text AS source_name, e.started_at
FROM alerts a
JOIN alert_episodes e ON e.organization_id = a.organization_id AND e.alert_id = a.id AND e.ended_at IS NULL
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
WHERE a.organization_id = @organization_id AND a.state = 'open' AND a.id <> @alert_id
ORDER BY a.id DESC LIMIT @max_rows;

-- name: ReserveAIUsage :execrows
-- Books the most a call can use before it is sent, when the budget of the day has room for it. One
-- statement, so two calls cannot take the same rest. It changes no row when there is no room.
INSERT INTO ai_usage (organization_id, day, input_tokens)
SELECT @organization_id, @day, sqlc.arg(tokens)::bigint
WHERE sqlc.arg(tokens)::bigint <= sqlc.arg(budget)::bigint
ON CONFLICT (organization_id, day) DO UPDATE SET
    input_tokens = ai_usage.input_tokens + excluded.input_tokens, updated_at = now()
WHERE ai_usage.input_tokens + ai_usage.output_tokens + excluded.input_tokens <= sqlc.arg(budget)::bigint;

-- name: AddAIUsage :exec
-- input_tokens is negative when a call used less than was reserved for it.
INSERT INTO ai_usage (organization_id, day, input_tokens, output_tokens, calls)
VALUES (@organization_id, @day, @input_tokens, @output_tokens, @calls)
ON CONFLICT (organization_id, day) DO UPDATE SET
    input_tokens = ai_usage.input_tokens + excluded.input_tokens,
    output_tokens = ai_usage.output_tokens + excluded.output_tokens,
    calls = ai_usage.calls + excluded.calls, updated_at = now();
