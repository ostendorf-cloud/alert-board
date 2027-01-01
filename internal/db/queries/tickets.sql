-- SPDX-License-Identifier: Elastic-2.0

-- name: UpsertTarget :exec
-- Adding a removed repository again revives its row and renews the installation.
INSERT INTO targets (id, organization_id, kind, repository, repository_id, installation_id)
VALUES (@id, @organization_id, 'github', @repository, @repository_id, @installation_id)
ON CONFLICT (organization_id, repository_id) DO UPDATE
SET repository = excluded.repository, installation_id = excluded.installation_id, deleted_at = NULL, updated_at = now();

-- name: ListTargets :many
SELECT id, kind, repository, server_url, project_id, project_name, created_at FROM targets
WHERE organization_id = @organization_id AND deleted_at IS NULL AND id > @after
ORDER BY id LIMIT @max_rows;

-- name: GetTarget :one
SELECT id, organization_id, kind, repository, repository_id, installation_id, deleted_at, created_at, updated_at, server_url, project_id, project_name, token, key_id FROM targets
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: RenameTarget :exec
UPDATE targets SET repository = @repository, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND repository <> @repository;

-- name: DeleteTarget :execrows
UPDATE targets SET deleted_at = @now, token = NULL, key_id = NULL, updated_at = now()
WHERE organization_id = @organization_id AND id = @id AND deleted_at IS NULL;

-- name: ClaimTicket :one
-- One ticket per episode and target. A row is claimed again only while it has no number and the claim
-- before it is older than retry_before. No row means that it exists or is being created.
INSERT INTO tickets (id, organization_id, alert_id, episode_id, target_id, repository, project_name, requested_at)
VALUES (@id, @organization_id, @alert_id, @episode_id, @target_id, @repository, @project_name, @requested_at)
ON CONFLICT (episode_id, target_id) DO UPDATE
SET refused = false, repository = excluded.repository, project_name = excluded.project_name, requested_at = excluded.requested_at, updated_at = now()
WHERE tickets.number IS NULL AND tickets.shared_ticket_id IS NULL AND (tickets.refused OR tickets.requested_at < sqlc.arg(retry_before)::timestamptz)
RETURNING id, organization_id, alert_id, episode_id, target_id, repository, number, url, requested_at, created_at, updated_at, project_name, automatic_reserved_at, shared_ticket_id, refused;

-- name: ConfirmTicket :one
UPDATE tickets SET repository = @repository, number = sqlc.arg(number)::bigint, url = sqlc.narg(url)::text, updated_at = now()
WHERE organization_id = @organization_id AND id = @id
RETURNING id, organization_id, alert_id, episode_id, target_id, repository, number, url, requested_at, created_at, updated_at, project_name, automatic_reserved_at, shared_ticket_id, refused;

-- name: ReleaseTicket :exec
-- Removes a claim that led to no issue. The claim of a later call stays.
WITH retained AS (
    UPDATE tickets t SET refused=true,updated_at=now()
    WHERE t.organization_id = @organization_id AND t.id = @id AND t.requested_at = @requested_at AND t.number IS NULL
        AND EXISTS (SELECT FROM tickets f WHERE f.organization_id=t.organization_id AND f.shared_ticket_id=t.id)
    RETURNING t.id
)
DELETE FROM tickets
WHERE tickets.organization_id = @organization_id AND tickets.id = @id AND tickets.requested_at = @requested_at AND number IS NULL AND NOT EXISTS (SELECT FROM retained);

-- name: ListTickets :many
SELECT sqlc.embed(t), g.kind, root.number AS confirmed, root.url AS link, root.refused AS rejected, root.automatic_reserved_at AS reserved FROM tickets t
JOIN tickets root ON root.organization_id=t.organization_id AND root.id=coalesce(t.shared_ticket_id,t.id)
JOIN targets g ON g.id = t.target_id AND g.organization_id = t.organization_id
WHERE t.organization_id = @organization_id AND t.alert_id = @alert_id
ORDER BY t.requested_at DESC, t.id DESC LIMIT @max_rows;


-- name: UpsertWindkraftTarget :one
INSERT INTO targets (id, organization_id, kind, server_url, project_id, project_name, token, key_id)
VALUES (@id, @organization_id, 'windkraft', @server_url, @project_id, @project_name, @token, @key_id)
ON CONFLICT (organization_id, server_url, project_id) DO UPDATE
SET project_name = excluded.project_name, token = excluded.token, key_id = excluded.key_id,
    deleted_at = NULL, updated_at = now()
RETURNING id, created_at;

-- name: ReserveTask :exec
INSERT INTO tickets (id,organization_id,alert_id,episode_id,target_id,project_name,requested_at,automatic_reserved_at,shared_ticket_id)
VALUES (@id,@organization_id,@alert_id,@episode_id,@target_id,@project_name,@requested_at,@automatic_reserved_at,@shared_ticket_id);

-- name: RefuseTask :exec
UPDATE tickets SET refused=true,updated_at=now() WHERE organization_id = @organization_id AND id = @id AND number IS NULL;

-- name: QueueLimit :exec
INSERT INTO windkraft_notices(organization_id,channel_id,kind,utc_day,next_try_at)
SELECT organization_id,id,'limit',@utc_day,@now FROM channels
WHERE channels.organization_id = @organization_id AND deleted_at IS NULL ON CONFLICT DO NOTHING;
