-- SPDX-License-Identifier: Elastic-2.0

-- name: InsertHeartbeat :one
INSERT INTO heartbeats (id, organization_id, name, interval_seconds, grace_seconds, token_hash)
VALUES (@id, @organization_id, @name, @interval_seconds, @grace_seconds, @token_hash)
RETURNING id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at;

-- name: ListHeartbeats :many
SELECT id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at FROM heartbeats
WHERE organization_id = @organization_id AND deleted_at IS NULL AND id > @after
ORDER BY id LIMIT @max_rows;

-- name: FindHeartbeatByName :one
-- Several may have the name, because a person may use one twice. The first one answers.
SELECT id FROM heartbeats
WHERE organization_id = @organization_id AND name = @name AND deleted_at IS NULL
ORDER BY id LIMIT 1;

-- name: GetHeartbeat :one
SELECT id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at FROM heartbeats
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: LockHeartbeat :one
SELECT id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at FROM heartbeats
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL
FOR UPDATE;

-- name: LockHeartbeatByToken :one
SELECT id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at FROM heartbeats WHERE token_hash = @token_hash AND deleted_at IS NULL FOR UPDATE;

-- name: SaveHeartbeat :one
UPDATE heartbeats SET name = @name, interval_seconds = @interval_seconds, grace_seconds = @grace_seconds,
    state = @state, last_ping_at = @last_ping_at, deadline_at = @deadline_at, updated_at = now()
WHERE organization_id = @organization_id AND id = @id
RETURNING id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at;

-- name: ReplaceHeartbeatToken :one
-- No row when the secret is the current one.
UPDATE heartbeats SET token_hash = @token_hash, secret_renewed_at = @now, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL AND token_hash <> @token_hash
RETURNING id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at;

-- name: DeleteHeartbeat :execrows
-- The marker is no hash of a secret, so the secret can be used again.
UPDATE heartbeats SET deleted_at = @now, token_hash = convert_to('deleted:' || id::text, 'UTF8'), updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: LockOverdueHeartbeats :many
-- A locked Heartbeat holds up no other: the next check looks at it again.
SELECT id, organization_id, name, interval_seconds, grace_seconds, token_hash, state, last_ping_at, deadline_at, deleted_at, created_at, updated_at, secret_renewed_at FROM heartbeats
WHERE state = 'up' AND deleted_at IS NULL AND deadline_at <= @now
ORDER BY deadline_at LIMIT @max_rows
FOR UPDATE SKIP LOCKED;

-- name: PostponeMissedHeartbeats :execrows
-- Every ping that was due while nothing checked gets one new interval and grace period. A ping is
-- due one grace period before its deadline.
UPDATE heartbeats SET deadline_at = sqlc.arg(now)::timestamptz + make_interval(secs => interval_seconds + grace_seconds), updated_at = now()
WHERE state = 'up' AND deleted_at IS NULL AND deadline_at > sqlc.arg(since)::timestamptz
    AND deadline_at - make_interval(secs => grace_seconds) <= sqlc.arg(now)::timestamptz;

-- name: LimitLockWait :exec
-- Bounds every wait for a row lock in the rest of the transaction.
SELECT set_config('lock_timeout', @timeout::text, true);

-- name: TryCheckerLock :one
SELECT pg_try_advisory_xact_lock(@key::bigint);

-- name: GetLastCheck :one
SELECT last_checked_at FROM checker_state WHERE id;

-- name: SetLastCheck :exec
INSERT INTO checker_state (id, last_checked_at) VALUES (true, @now)
ON CONFLICT (id) DO UPDATE SET last_checked_at = excluded.last_checked_at, updated_at = now();
