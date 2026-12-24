-- SPDX-License-Identifier: Elastic-2.0

-- name: UpsertTarget :exec
-- Adding a removed repository again revives its row and renews the installation.
INSERT INTO targets (id, organization_id, kind, repository, repository_id, installation_id)
VALUES (@id, @organization_id, 'github', @repository, @repository_id, @installation_id)
ON CONFLICT (organization_id, repository_id) DO UPDATE
SET repository = excluded.repository, installation_id = excluded.installation_id, deleted_at = NULL, updated_at = now();

-- name: ListTargets :many
SELECT id, organization_id, kind, repository, repository_id, installation_id, deleted_at, created_at, updated_at FROM targets
WHERE organization_id = @organization_id AND deleted_at IS NULL AND id > @after
ORDER BY id LIMIT @max_rows;

-- name: GetTarget :one
SELECT id, organization_id, kind, repository, repository_id, installation_id, deleted_at, created_at, updated_at FROM targets
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: RenameTarget :exec
UPDATE targets SET repository = @repository, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND repository <> @repository;

-- name: DeleteTarget :execrows
UPDATE targets SET deleted_at = @now, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: ClaimTicket :one
-- One ticket per episode and target. A row is claimed again only while it has no url and the claim
-- before it is older than retry_before. No row means that it exists or is being created.
INSERT INTO tickets (id, organization_id, alert_id, episode_id, target_id, repository, requested_at)
VALUES (@id, @organization_id, @alert_id, @episode_id, @target_id, @repository, @requested_at)
ON CONFLICT (episode_id, target_id) DO UPDATE
SET repository = excluded.repository, requested_at = excluded.requested_at, updated_at = now()
WHERE tickets.url IS NULL AND tickets.requested_at < sqlc.arg(retry_before)::timestamptz
RETURNING id, organization_id, alert_id, episode_id, target_id, repository, number, url, requested_at, created_at, updated_at;

-- name: ConfirmTicket :one
UPDATE tickets SET repository = @repository, number = sqlc.arg(number)::bigint, url = sqlc.arg(url)::text, updated_at = now()
WHERE organization_id = @organization_id AND id = @id
RETURNING id, organization_id, alert_id, episode_id, target_id, repository, number, url, requested_at, created_at, updated_at;

-- name: ReleaseTicket :exec
-- Removes a claim that led to no issue. The claim of a later call stays.
DELETE FROM tickets
WHERE organization_id = @organization_id AND id = @id AND requested_at = @requested_at AND url IS NULL;

-- name: ListTickets :many
SELECT sqlc.embed(t), g.kind FROM tickets t
JOIN targets g ON g.id = t.target_id AND g.organization_id = t.organization_id
WHERE t.organization_id = @organization_id AND t.alert_id = @alert_id
ORDER BY t.requested_at DESC, t.id DESC LIMIT @max_rows;
