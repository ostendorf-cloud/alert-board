-- SPDX-License-Identifier: Elastic-2.0

-- name: InsertSource :one
INSERT INTO sources (id, organization_id, kind, name, token_hash, notify, default_severity, stale_after_hours)
VALUES (@id, @organization_id, @kind, @name, @token_hash, @notify, coalesce(sqlc.narg(default_severity)::text, 'warning'), @stale_after_hours)
RETURNING id, kind, name, notify, default_severity, stale_after_hours, last_delivery_at, secret_renewed_at, created_at;

-- name: ListSources :many
SELECT id, kind, name, notify, default_severity, stale_after_hours, last_delivery_at, secret_renewed_at, created_at FROM sources
WHERE organization_id = @organization_id AND deleted_at IS NULL AND id > @after
ORDER BY id LIMIT @max_rows;

-- name: FindSourceByName :one
-- Several may have the name, because a person may use one twice. The first one answers.
SELECT id FROM sources
WHERE organization_id = @organization_id AND name = @name AND deleted_at IS NULL
ORDER BY id LIMIT 1;

-- name: GetSource :one
SELECT id, kind, name, notify, default_severity, stale_after_hours, last_delivery_at, secret_renewed_at, created_at FROM sources
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: UpdateSource :one
UPDATE sources SET name = coalesce(sqlc.narg(name), name), notify = coalesce(sqlc.narg(notify), notify),
    default_severity = coalesce(sqlc.narg(default_severity)::text, default_severity),
    stale_after_hours = coalesce(sqlc.narg(stale_after_hours), stale_after_hours), updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL
RETURNING id, kind, name, notify, default_severity, stale_after_hours, last_delivery_at, secret_renewed_at, created_at;

-- name: ReplaceSourceToken :one
-- No row when the token is the current one.
UPDATE sources SET token_hash = @token_hash, secret_renewed_at = @now, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL AND token_hash <> @token_hash
RETURNING id, kind, name, notify, default_severity, stale_after_hours, last_delivery_at, secret_renewed_at, created_at;

-- name: DeleteSource :execrows
-- The marker is no hash of a token, so the token can be used again.
UPDATE sources SET deleted_at = @now, token_hash = convert_to('deleted:' || id::text, 'UTF8'), updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: FindSourceByToken :one
SELECT id, organization_id, kind, name FROM sources
WHERE token_hash = @token_hash AND deleted_at IS NULL;

-- name: LockSourceForDelivery :one
-- Keep the source locked for the whole batch so deliveries, rotation and deletion take turns.
UPDATE sources SET last_delivery_at = @now, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND token_hash = @token_hash AND deleted_at IS NULL
RETURNING notify, default_severity;

-- name: ListRoutes :many
SELECT id, override_target_id, route_blocked FROM sources
WHERE organization_id = @organization_id AND deleted_at IS NULL AND override_target_id IS NOT NULL ORDER BY id;

-- name: ListExcludedSources :many
SELECT id FROM sources WHERE organization_id = @organization_id AND deleted_at IS NULL AND tasks_excluded ORDER BY id;

-- name: BlockRoute :exec
UPDATE sources SET route_blocked = true, updated_at = now()
WHERE organization_id = @organization_id AND override_target_id = @override_target_id;

-- name: ResetRoutes :exec
UPDATE sources SET override_target_id = NULL, route_blocked = false, tasks_excluded = false, updated_at = now()
WHERE organization_id = @organization_id AND (override_target_id IS NOT NULL OR tasks_excluded) AND deleted_at IS NULL;

-- name: AssignRoute :execrows
UPDATE sources SET override_target_id = @override_target_id, route_blocked = @route_blocked, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: ExcludeSources :execrows
UPDATE sources SET tasks_excluded = true, updated_at = now()
WHERE organization_id = @organization_id AND id = ANY(@ids::uuid[]) AND deleted_at IS NULL;
