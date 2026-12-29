-- SPDX-License-Identifier: Elastic-2.0

-- name: AccountsActivated :one
SELECT EXISTS (SELECT 1 FROM account_activations);

-- name: LockLegacyAccounts :exec
-- Stops every writer of the version before, and no reader.
LOCK TABLE users, memberships, web_sessions, login_attempts IN SHARE ROW EXCLUSIVE MODE;

-- name: LegacyUsers :many
SELECT id, issuer, subject, email, name, created_at, updated_at FROM users
WHERE id > @after ORDER BY id LIMIT @max_rows;

-- name: SharedAccountIDs :many
SELECT id FROM accounts_go.accounts ORDER BY id LIMIT @max_rows;

-- name: ImportAccounts :execrows
INSERT INTO accounts_go.accounts (id, email, email_key, created_at, updated_at)
SELECT u.id, u.email, k.email_key, u.created_at, u.updated_at
FROM (SELECT unnest(@ids::uuid[]) AS id, unnest(@email_keys::text[]) AS email_key) k
JOIN users u ON u.id = k.id;

-- name: ImportIdentities :execrows
INSERT INTO accounts_go.oidc_identities (issuer, subject, account_id, created_at)
SELECT issuer, subject, id, created_at FROM users WHERE id = ANY (@ids::uuid[]);

-- name: ImportIdentityEmails :execrows
INSERT INTO accounts_go.oidc_identity_emails (id, issuer, subject, email, created_at, updated_at)
SELECT uuidv7(), issuer, subject, email, created_at, updated_at FROM users WHERE id = ANY (@ids::uuid[]);

-- name: ImportProfiles :execrows
-- An empty name stays unset. The users keep what they had.
INSERT INTO accounts_go.account_profiles (id, account_id, display_name, created_at, updated_at)
SELECT uuidv7(), u.id, nullif(n.name, ''), u.created_at, u.updated_at
FROM (SELECT unnest(@ids::uuid[]) AS id, unnest(@names::text[]) AS name) n
JOIN users u ON u.id = n.id;

-- name: EndLegacySessions :execrows
DELETE FROM web_sessions;

-- name: EndLegacyAttempts :execrows
DELETE FROM login_attempts;

-- name: RecordActivation :exec
INSERT INTO account_activations (imported_accounts) VALUES (@imported);

-- name: GetSession :one
-- A session counts only while the account is active and is a user of the board.
SELECT s.id, s.csrf_hash, a.id AS account_id, a.email, coalesce(p.display_name, '')::text AS name
FROM accounts_go.sessions s
JOIN accounts_go.accounts a ON a.id = s.account_id
JOIN users u ON u.id = a.id
LEFT JOIN accounts_go.account_profiles p ON p.account_id = a.id
WHERE s.token_hash = @token_hash AND s.revoked_at IS NULL AND s.expires_at > sqlc.arg(now)::timestamptz AND a.deleted_at IS NULL;

-- name: RevokeSession :exec
UPDATE accounts_go.sessions SET revoked_at = sqlc.arg(now)::timestamptz, updated_at = sqlc.arg(now)::timestamptz
WHERE id = @id AND revoked_at IS NULL;

-- name: LockActiveAccount :one
SELECT email FROM accounts_go.accounts WHERE id = @id AND deleted_at IS NULL FOR UPDATE;

-- name: IdentityEmail :one
SELECT coalesce(e.email, '')::text AS email FROM accounts_go.oidc_identities i
LEFT JOIN accounts_go.oidc_identity_emails e ON e.issuer = i.issuer AND e.subject = i.subject
WHERE i.issuer = @issuer AND i.subject = @subject AND i.account_id = @account_id;

-- name: SaveIdentityEmail :exec
INSERT INTO accounts_go.oidc_identity_emails (id, issuer, subject, email, created_at, updated_at)
VALUES (uuidv7(), @issuer, @subject, @email, @now, @now)
ON CONFLICT (issuer, subject) DO UPDATE SET email = excluded.email, updated_at = excluded.updated_at;

-- name: UpdateAccountEmail :exec
WITH changed AS (
    UPDATE accounts_go.accounts SET email = @email, email_key = @email_key, updated_at = @now, email_verified_at = NULL
    WHERE id = @id AND email <> @email RETURNING id
)
DELETE FROM accounts_go.account_mail_tokens WHERE account_id IN (SELECT id FROM changed);

-- name: AddressVerified :one
SELECT (email_verified_at IS NOT NULL)::boolean FROM accounts_go.accounts WHERE id = @id AND deleted_at IS NULL;

-- name: ExportAccount :one
SELECT id, email, created_at FROM accounts_go.accounts WHERE id = @id AND deleted_at IS NULL;

-- name: ExportIdentities :many
SELECT i.issuer, i.subject, i.created_at, e.email FROM accounts_go.oidc_identities i
LEFT JOIN accounts_go.oidc_identity_emails e ON e.issuer = i.issuer AND e.subject = i.subject
WHERE i.account_id = @account_id ORDER BY i.created_at, i.issuer, i.subject LIMIT @max_rows;

-- name: ExportKeys :many
SELECT id, name, scope, created_at, last_used_at, revoked_at, expires_at FROM accounts_go.api_keys
WHERE account_id = @account_id ORDER BY id LIMIT @max_rows;

-- name: ExportMemberships :many
SELECT o.id, o.name, m.role, m.created_at FROM memberships m
JOIN organizations o ON o.id = m.organization_id
WHERE m.user_id = @user_id ORDER BY o.id LIMIT @max_rows;

-- The prune statements follow accounts-go: a failed attempt outlives its setup, and only an active
-- lock outlives its session.
-- name: PruneAuthorizations :exec
WITH retained AS (
    UPDATE accounts_go.credential_authorizations
    SET stage = 'throttle', key_version = NULL, secret_ciphertext = NULL, credential_digest = NULL, verified = NULL,
        updated_at = sqlc.arg(now)::timestamptz
    WHERE expires_at <= sqlc.arg(now)::timestamptz AND key_version IS NOT NULL AND failed_attempts > 0
      AND (locked_until IS NULL OR locked_until > sqlc.arg(now)::timestamptz)
)
DELETE FROM accounts_go.credential_authorizations a
WHERE a.expires_at <= sqlc.arg(now)::timestamptz AND (a.failed_attempts = 0 OR a.locked_until <= sqlc.arg(now)::timestamptz);

-- name: PruneThrottles :exec
DELETE FROM accounts_go.credential_authorizations a USING accounts_go.sessions s
WHERE a.session_id = s.id AND s.expires_at <= sqlc.arg(now)::timestamptz
  AND a.stage = 'throttle' AND (a.locked_until IS NULL OR a.locked_until <= sqlc.arg(now)::timestamptz);

-- name: PruneAttempts :exec
DELETE FROM accounts_go.oidc_attempts WHERE expires_at <= @now;

-- name: PruneReturns :exec
-- The outcome of a sign-in that nobody fetched holds an email address.
DELETE FROM accounts_go.oidc_returns WHERE expires_at <= @now;

-- name: PruneCeremonies :exec
DELETE FROM accounts_go.passkey_ceremonies WHERE expires_at <= @now;

-- name: PruneDeletionChallenges :exec
DELETE FROM accounts_go.deletion_challenges WHERE expires_at <= @now;

-- name: PruneEnrollments :exec
WITH detached AS (
    UPDATE accounts_go.totp_enrollments f SET session_id = NULL, updated_at = sqlc.arg(now)::timestamptz
    FROM accounts_go.sessions s
    WHERE f.session_id = s.id AND s.expires_at <= sqlc.arg(now)::timestamptz
      AND (f.confirmed_at IS NOT NULL OR f.retired_at IS NOT NULL)
)
DELETE FROM accounts_go.totp_enrollments p
WHERE p.confirmed_at IS NULL AND p.retired_at IS NULL AND p.pending_expires_at <= sqlc.arg(now)::timestamptz
  AND (p.failed_attempts = 0 OR p.locked_until <= sqlc.arg(now)::timestamptz);

-- name: DeleteExpiredSessions :exec
DELETE FROM accounts_go.sessions s
WHERE s.expires_at <= sqlc.arg(now)::timestamptz
  AND NOT EXISTS (SELECT 1 FROM accounts_go.credential_authorizations c WHERE c.session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM accounts_go.totp_enrollments t WHERE t.session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM accounts_go.deletion_challenges d WHERE d.session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM accounts_go.oidc_attempts o WHERE o.session_id = s.id)
  AND NOT EXISTS (SELECT 1 FROM accounts_go.passkey_ceremonies y WHERE y.session_id = s.id);
