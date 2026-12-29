-- SPDX-License-Identifier: Elastic-2.0

-- name: InsertUser :one
-- A second sign-in of the same person at the same time waits for the first and changes nothing.
INSERT INTO users (id, issuer, subject, email, name)
VALUES (@id, @issuer, @subject, @email, @name)
ON CONFLICT (issuer, subject) DO NOTHING
RETURNING id;

-- name: UpdateUser :one
UPDATE users SET email = @email, name = @name, updated_at = now()
WHERE issuer = @issuer AND subject = @subject
RETURNING id;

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

-- name: InsertSession :exec
INSERT INTO web_sessions (id, token_hash, user_id, expires_at) VALUES (@id, @token_hash, @user_id, @expires_at);

-- name: GetSession :one
SELECT s.id, s.expires_at, u.id AS user_id, u.email, u.name FROM web_sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = @token_hash;

-- name: DeleteSession :exec
DELETE FROM web_sessions WHERE id = @id;

-- name: DeleteExpiredSessions :exec
DELETE FROM web_sessions WHERE expires_at < @now;

-- name: InsertLoginAttempt :exec
INSERT INTO login_attempts (state_hash, nonce_hash, cookie_hash, locale, expires_at)
VALUES (@state_hash, @nonce_hash, @cookie_hash, @locale, @expires_at);

-- name: TakeLoginAttempt :one
DELETE FROM login_attempts WHERE state_hash = @state_hash
RETURNING nonce_hash, cookie_hash, locale, expires_at;

-- name: DeleteExpiredLoginAttempts :exec
DELETE FROM login_attempts WHERE expires_at < @now;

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
