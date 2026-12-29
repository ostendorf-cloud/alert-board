-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE api_tokens DROP CONSTRAINT api_tokens_scope_check;
ALTER TABLE api_tokens ADD CONSTRAINT api_tokens_scope_check CHECK (scope IN ('read', 'judge', 'manage')) NOT VALID;
ALTER TABLE api_tokens VALIDATE CONSTRAINT api_tokens_scope_check;

ALTER TABLE sources ADD COLUMN secret_renewed_at timestamptz;
ALTER TABLE heartbeats ADD COLUMN secret_renewed_at timestamptz;
ALTER TABLE channels ADD COLUMN secret_renewed_at timestamptz;

-- +goose StatementBegin
DO $$
BEGIN
    IF to_regclass('manage_rollback.api_tokens') IS NOT NULL THEN
        INSERT INTO api_tokens (id, organization_id, name, token_hash, scope, last_used_at, revoked_at, created_at, updated_at)
        SELECT id, organization_id, name, token_hash, scope, last_used_at, revoked_at, created_at, updated_at
        FROM manage_rollback.api_tokens;

        -- An older version replaces a secret without its time. The time counts only for the same secret.
        UPDATE sources s SET secret_renewed_at = a.secret_renewed_at FROM manage_rollback.sources a
        WHERE (s.id, s.organization_id, s.token_hash) = (a.id, a.organization_id, a.token_hash);
        UPDATE heartbeats h SET secret_renewed_at = a.secret_renewed_at FROM manage_rollback.heartbeats a
        WHERE (h.id, h.organization_id, h.token_hash) = (a.id, a.organization_id, a.token_hash);
        UPDATE channels c SET secret_renewed_at = a.secret_renewed_at FROM manage_rollback.channels a
        WHERE (c.id, c.organization_id, c.bot_token, c.key_id) = (a.id, a.organization_id, a.bot_token, a.key_id);
        DROP TABLE manage_rollback.api_tokens, manage_rollback.sources, manage_rollback.heartbeats, manage_rollback.channels;
        DROP SCHEMA manage_rollback;
    END IF;
END $$;
-- +goose StatementEnd

-- A deleted entry keeps a marker in place of its hash, so that its secret can be used again. The
-- marker is longer than a SHA-256, so no secret has it as its hash.
UPDATE sources SET token_hash = convert_to('deleted:' || id::text, 'UTF8') WHERE deleted_at IS NOT NULL;
UPDATE heartbeats SET token_hash = convert_to('deleted:' || id::text, 'UTF8') WHERE deleted_at IS NOT NULL;

-- +goose Down
CREATE SCHEMA manage_rollback;
REVOKE ALL ON SCHEMA manage_rollback FROM PUBLIC;
LOCK TABLE api_tokens, sources, heartbeats, channels IN ACCESS EXCLUSIVE MODE;
CREATE TABLE manage_rollback.api_tokens AS
SELECT id, organization_id, name, token_hash, scope, last_used_at, revoked_at, created_at, updated_at
FROM api_tokens WHERE scope = 'manage';
CREATE TABLE manage_rollback.sources AS
SELECT id, organization_id, token_hash, secret_renewed_at FROM sources WHERE secret_renewed_at IS NOT NULL;
CREATE TABLE manage_rollback.heartbeats AS
SELECT id, organization_id, token_hash, secret_renewed_at FROM heartbeats WHERE secret_renewed_at IS NOT NULL;
CREATE TABLE manage_rollback.channels AS
SELECT id, organization_id, bot_token, key_id, secret_renewed_at FROM channels WHERE secret_renewed_at IS NOT NULL;

-- The older version knows no such scope. The tokens stop working and never turn into read tokens.
DELETE FROM api_tokens WHERE scope = 'manage';
ALTER TABLE api_tokens DROP CONSTRAINT api_tokens_scope_check;
ALTER TABLE api_tokens ADD CONSTRAINT api_tokens_scope_check CHECK (scope IN ('read', 'judge')) NOT VALID;
ALTER TABLE api_tokens VALIDATE CONSTRAINT api_tokens_scope_check;
ALTER TABLE sources DROP COLUMN secret_renewed_at;
ALTER TABLE heartbeats DROP COLUMN secret_renewed_at;
ALTER TABLE channels DROP COLUMN secret_renewed_at;
