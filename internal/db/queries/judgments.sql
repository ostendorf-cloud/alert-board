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
    AND NOT (a.organization_id = ANY(sqlc.arg(active)::uuid[]))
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
    needs_person, auto_resolvable, flapping, reason, judged_at, fixable, fix_reason, task_activation, task_context, task_pending)
VALUES (@id, @organization_id, @alert_id, @episode_id, @api_token_id, @model, @revision, @relevant,
    @needs_person, @auto_resolvable, @flapping, @reason, @judged_at, @fixable, @fix_reason, @task_activation, @task_context,
    (@relevant AND coalesce(@fixable,false) AND (SELECT o.task_enabled FROM organizations o WHERE o.id = @organization_id)))
ON CONFLICT (episode_id, api_token_id) DO UPDATE SET
    task_activation = excluded.task_activation, task_context = excluded.task_context, task_pending = excluded.task_pending,
    fixable = excluded.fixable, fix_reason = excluded.fix_reason, model = excluded.model, revision = excluded.revision, relevant = excluded.relevant,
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
    j.needs_person, j.auto_resolvable, j.flapping, j.fixable, j.fix_reason, j.reason, j.judged_at,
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
SELECT a.id, e.id AS episode_id, a.title, a.severity, coalesce(s.name, h.name)::text AS source_name, e.started_at
FROM alerts a
JOIN alert_episodes e ON e.organization_id = a.organization_id AND e.alert_id = a.id AND e.ended_at IS NULL
LEFT JOIN sources s ON s.id = a.source_id AND s.organization_id = a.organization_id
LEFT JOIN heartbeats h ON h.id = a.heartbeat_id AND h.organization_id = a.organization_id
WHERE a.organization_id = @organization_id AND a.state = 'open' AND a.id <> @alert_id
ORDER BY a.id DESC LIMIT @max_rows;

-- name: CurrentJudgments :many
WITH votes AS (
    SELECT j.episode_id, j.revision, j.needs_person, j.relevant, (j.api_token_id IS NOT NULL)::boolean AS external,
        ARRAY(SELECT r.alert_id FROM judgment_related_alerts r
            JOIN alert_episodes target ON target.organization_id = r.organization_id AND target.alert_id = r.alert_id
            WHERE r.organization_id = j.organization_id AND r.judgment_id = j.id AND r.alert_id <> j.alert_id
              AND target.ended_at IS NULL AND target.created_at <= j.judged_at AND e.created_at <= j.judged_at
            ORDER BY r.alert_id)::uuid[] AS related_alert_ids
    FROM judgments j
    JOIN alert_episodes e ON e.organization_id = j.organization_id AND e.id = j.episode_id
    JOIN alerts a ON a.organization_id = j.organization_id AND a.id = j.alert_id
    WHERE j.organization_id = @organization_id AND j.episode_id = ANY(@episode_ids::uuid[])
        AND e.ended_at IS NULL AND a.revision = j.revision
), grouped AS (
    SELECT episode_id, revision, bool_or(needs_person)::boolean AS needs_person,
        bool_or(relevant)::boolean AS relevant, bool_or(external)::boolean AS external,
        (count(DISTINCT (needs_person, relevant, related_alert_ids)) > 1)::boolean AS disputed,
        min(related_alert_ids)::uuid[] AS links
    FROM votes
    GROUP BY episode_id, revision
)
SELECT episode_id, revision, needs_person, relevant, external, disputed,
    (CASE WHEN disputed THEN '{}'::uuid[] ELSE links END)::uuid[] AS related_alert_ids
FROM grouped
ORDER BY episode_id, revision
LIMIT cardinality(@episode_ids::uuid[]);

-- name: PendingTasks :many
SELECT organization_id, id FROM judgments WHERE task_pending ORDER BY updated_at,id LIMIT @max_rows;

-- name: PostponeTasks :exec
UPDATE judgments SET updated_at = now() WHERE organization_id = @organization_id AND task_pending;

-- name: FinishTasks :exec
UPDATE judgments SET task_pending = false, updated_at = now()
WHERE organization_id = @organization_id AND id = ANY(@ids::uuid[]) AND task_pending;

-- name: TaskCandidates :many
-- An alert below the lowest severity creates no task, but a related one can share the task it already has.
SELECT j.id, j.alert_id, j.episode_id,
    (j.task_pending AND (o.task_severity = 'info' OR a.severity = 'critical' OR (o.task_severity = 'warning' AND a.severity = 'warning')))::boolean AS task_pending,
    j.task_activation, j.fix_reason,
    a.title, a.description, a.labels, a.link, s.name, e.started_at,
    (SELECT count(*) FROM alert_episodes earlier
        WHERE earlier.organization_id = e.organization_id AND earlier.alert_id = e.alert_id AND earlier.sequence < e.sequence) AS recurrences,
    coalesce(s.override_target_id,o.default_target_id)::uuid AS destination,
    coalesce((SELECT array_agg(r.alert_id) FROM judgment_related_alerts r
        JOIN alert_episodes other ON other.organization_id = r.organization_id AND other.alert_id = r.alert_id
        WHERE r.judgment_id = j.id AND r.organization_id = j.organization_id
        AND other.ended_at IS NULL AND other.id = ANY(j.task_context)),'{}')::uuid[] AS related,
    coalesce(cardinality(j.task_context),0)::integer AS context_size
FROM judgments j
JOIN alerts a ON a.organization_id=j.organization_id AND a.id=j.alert_id
JOIN alert_episodes e ON e.organization_id=j.organization_id AND e.id=j.episode_id AND e.alert_id=a.id
JOIN sources s ON s.organization_id=a.organization_id AND s.id=a.source_id
JOIN organizations o ON o.id=a.organization_id
WHERE j.organization_id = @organization_id AND j.api_token_id IS NULL AND j.fixable AND j.relevant
    AND j.revision=a.revision AND e.ended_at IS NULL AND a.state='open' AND NOT s.route_blocked AND NOT s.tasks_excluded
    AND s.deleted_at IS NULL AND o.task_enabled AND j.task_activation=sqlc.arg(activation)::uuid
    AND ((j.task_pending AND (o.task_severity = 'info' OR a.severity = 'critical' OR (o.task_severity = 'warning' AND a.severity = 'warning')))
        OR EXISTS (SELECT FROM tickets t
        WHERE t.organization_id = a.organization_id AND t.alert_id = a.id AND t.project_name IS NOT NULL))
ORDER BY a.id FOR NO KEY UPDATE OF a;

-- name: TaskHistory :many
-- A refused request created no task. It counts only for the episode it was made for.
SELECT t.alert_id,t.episode_id,t.target_id,root.id AS sender,root.refused
FROM tickets t
JOIN tickets root ON root.organization_id=t.organization_id AND root.id=coalesce(t.shared_ticket_id,t.id)
WHERE t.organization_id = @organization_id AND t.alert_id=ANY(@ids::uuid[]) AND t.project_name IS NOT NULL
    AND (NOT root.refused OR t.episode_id=ANY(@episodes::uuid[]))
ORDER BY t.requested_at DESC,t.id DESC;
