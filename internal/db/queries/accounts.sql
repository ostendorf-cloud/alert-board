-- SPDX-License-Identifier: Elastic-2.0

-- name: UserOfIdentity :one
-- A person who signed in with a version before the shared accounts keeps the ID.
SELECT id FROM users WHERE issuer = @issuer AND subject = @subject;

-- name: UserExists :one
SELECT EXISTS (SELECT 1 FROM users WHERE id = @id);

-- name: InsertUser :execrows
INSERT INTO users (id, issuer, subject, email, name)
VALUES (@id, @issuer, @subject, @email, @name)
ON CONFLICT DO NOTHING;

-- name: UpdateUserEmail :exec
UPDATE users SET email = @email, updated_at = now() WHERE id = @id;

-- name: InsertOrganization :exec
INSERT INTO organizations (id, name) VALUES (@id, @name);

-- name: InsertMembership :exec
INSERT INTO memberships (organization_id, user_id, role) VALUES (@organization_id, @user_id, @role);

-- name: ListOrganizationsOfUser :many
SELECT o.id, o.name, m.role FROM organizations o
JOIN memberships m ON m.organization_id = o.id
WHERE m.user_id = @user_id AND o.id > @after
ORDER BY o.id LIMIT @max_rows;

-- name: GetMembershipRole :one
SELECT role FROM memberships WHERE organization_id = @organization_id AND user_id = @user_id;

-- name: LockOrganization :one
-- Lets the creates of tokens take turns. Rows that only refer to the organization do not wait.
SELECT id FROM organizations WHERE id = @id FOR NO KEY UPDATE;

-- name: InsertAPIToken :one
INSERT INTO api_tokens (id, organization_id, name, token_hash, scope)
VALUES (@id, @organization_id, @name, @token_hash, @scope)
RETURNING id, name, scope, created_at, last_used_at, revoked_at;

-- name: ListAPITokens :many
SELECT id, name, scope, created_at, last_used_at, revoked_at FROM api_tokens
WHERE organization_id = @organization_id AND id > @after
ORDER BY id LIMIT @max_rows;

-- name: RevokeAPIToken :execrows
UPDATE api_tokens SET revoked_at = coalesce(revoked_at, @now), updated_at = now()
WHERE organization_id = @organization_id AND id = @id;

-- name: FindAPIToken :one
SELECT id, organization_id, name, scope, last_used_at FROM api_tokens
WHERE token_hash = @token_hash AND revoked_at IS NULL;

-- name: TouchAPIToken :exec
UPDATE api_tokens SET last_used_at = @now, updated_at = now()
WHERE organization_id = @organization_id AND id = @id;
