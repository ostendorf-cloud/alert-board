-- SPDX-License-Identifier: Elastic-2.0

-- name: LockOrganizationsOfUser :many
-- Serializes everything that changes who owns these organizations: a new membership needs a share
-- lock on the same row.
SELECT o.id FROM organizations o
WHERE EXISTS (SELECT 1 FROM memberships m WHERE m.organization_id = o.id AND m.user_id = @user_id)
ORDER BY o.id FOR UPDATE OF o;

-- name: DeletionImpact :many
-- An owner whose deletion was accepted does not count as one who stays.
SELECT o.id, o.name,
    (m.role = 'owner' AND NOT EXISTS (
        SELECT 1 FROM memberships r
        WHERE r.organization_id = o.id AND r.role = 'owner' AND r.user_id <> m.user_id
          AND NOT EXISTS (SELECT 1 FROM accounts_go.account_deletions d WHERE d.account_id = r.user_id)
    ))::boolean AS last_owner,
    (SELECT count(*) FROM memberships c WHERE c.organization_id = o.id AND c.user_id <> m.user_id) AS other_members
FROM memberships m JOIN organizations o ON o.id = m.organization_id
WHERE m.user_id = @user_id ORDER BY o.id LIMIT @max_rows;

-- name: SaveDeletionConfirmation :exec
INSERT INTO account_deletion_confirmations (user_id, organization_ids) VALUES (@user_id, @organization_ids::uuid[])
ON CONFLICT (user_id) DO UPDATE SET organization_ids = excluded.organization_ids, updated_at = now();

-- name: GetDeletionConfirmation :one
SELECT organization_ids FROM account_deletion_confirmations WHERE user_id = @user_id;

-- name: DeleteDeletionConfirmation :exec
DELETE FROM account_deletion_confirmations c WHERE c.user_id = @user_id
  AND NOT EXISTS (SELECT 1 FROM accounts_go.account_deletions d WHERE d.account_id = c.user_id);

-- name: DeleteAbandonedConfirmations :exec
DELETE FROM account_deletion_confirmations c WHERE c.updated_at < now() - interval '1 hour'
  AND NOT EXISTS (SELECT 1 FROM accounts_go.account_deletions d WHERE d.account_id = c.user_id);

-- name: PendingDeletion :one
SELECT EXISTS (SELECT 1 FROM accounts_go.account_deletions WHERE account_id = @account_id AND completed_at IS NULL);

-- name: LockUser :one
SELECT id FROM users WHERE id = @id FOR UPDATE;

-- The rest of a deleted organization, in the order of the foreign keys.
-- name: EraseTickets :exec
DELETE FROM tickets WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseTargets :exec
DELETE FROM targets WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseRelatedAlerts :exec
DELETE FROM judgment_related_alerts WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseJudgments :exec
DELETE FROM judgments WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseJudgmentRequests :exec
DELETE FROM judgment_requests WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseNotifications :exec
DELETE FROM notifications WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseSummaryMessages :exec
DELETE FROM summary_messages WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseChannels :exec
DELETE FROM channels WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseEpisodes :exec
DELETE FROM alert_episodes WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseAlerts :exec
DELETE FROM alerts WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseHeartbeats :exec
DELETE FROM heartbeats WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseSources :exec
DELETE FROM sources WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseAPITokens :exec
DELETE FROM api_tokens WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseUsage :exec
DELETE FROM ai_usage WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseModelSettings :exec
DELETE FROM organization_model_settings WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseMemberships :exec
DELETE FROM memberships WHERE organization_id = ANY (@ids::uuid[]);
-- name: EraseOrganizations :exec
DELETE FROM organizations WHERE id = ANY (@ids::uuid[]);
-- name: EraseModels :exec
SELECT erase_organization_models(id) FROM unnest(@ids::uuid[]) AS id;

-- name: LeaveOrganizations :exec
DELETE FROM memberships WHERE user_id = @user_id;
-- name: EndSessionsOfUser :exec
DELETE FROM web_sessions WHERE user_id = @user_id;
-- name: EraseConfirmation :exec
DELETE FROM account_deletion_confirmations WHERE user_id = @user_id;
-- name: EraseUser :exec
DELETE FROM users WHERE id = @id;
