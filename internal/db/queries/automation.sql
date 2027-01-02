-- SPDX-License-Identifier: Elastic-2.0

-- name: LockAutomation :one
SELECT task_enabled, task_state, task_limit, task_severity, default_target_id FROM organizations WHERE id = @id FOR NO KEY UPDATE;

-- name: SetAutomation :exec
UPDATE organizations SET task_enabled = @task_enabled, task_state = @task_state,
    task_limit = @task_limit, task_severity = @task_severity, default_target_id = @default_target_id, updated_at = now()
WHERE id = @id;

-- name: CountReservations :one
SELECT count(*) FROM tickets WHERE organization_id = @organization_id
    AND automatic_reserved_at >= @day_start::timestamptz AND automatic_reserved_at < @day_end::timestamptz;

-- name: RemoveDefault :exec
UPDATE organizations SET task_enabled = false, default_target_id = NULL, updated_at = now()
WHERE id = @id AND default_target_id = @default_target_id;

-- name: CancelAutomation :exec
UPDATE judgments SET task_pending = false, updated_at = now() WHERE organization_id = @organization_id AND task_pending;

-- name: CurrentBudget :one
SELECT coalesce((SELECT tokens FROM ai_subject_totals WHERE subject_id = @subject_id AND source = @source
    AND day = (now() AT TIME ZONE 'UTC')::date),0)::bigint AS used,
    coalesce((SELECT tokens FROM ai_operator_totals WHERE day = (now() AT TIME ZONE 'UTC')::date),0)::bigint AS total;
