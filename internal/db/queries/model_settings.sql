-- SPDX-License-Identifier: Elastic-2.0

-- name: ModelSettings :one
SELECT enabled, own_country, confirmed_recipient, activation_id, judgment_language
FROM organization_model_settings WHERE organization_id = @organization_id;

-- name: ModelOwnerEmail :one
SELECT min(u.email)::text AS email
FROM memberships m JOIN users u ON u.id = m.user_id
WHERE m.organization_id = @organization_id AND m.role = 'owner'
HAVING count(*) = 1;

-- name: SetModelCountry :exec
-- Changing or removing credentials always ends consent.
INSERT INTO organization_model_settings (organization_id, own_country)
VALUES (@organization_id, sqlc.narg(own_country))
ON CONFLICT (organization_id) DO UPDATE SET
    own_country = excluded.own_country, enabled = false,
    confirmed_recipient = NULL, activation_id = NULL, updated_at = now();

-- name: SetModelActivation :exec
INSERT INTO organization_model_settings (organization_id, enabled, confirmed_recipient, activation_id)
VALUES (@organization_id, @enabled, sqlc.narg(confirmed_recipient), CASE WHEN @enabled THEN uuidv7() END)
ON CONFLICT (organization_id) DO UPDATE SET
    enabled = excluded.enabled, confirmed_recipient = excluded.confirmed_recipient,
    activation_id = excluded.activation_id, updated_at = now();

-- name: LockModelSettings :exec
-- Use a different namespace from ai-go's credential edits (seed zero).
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(organization_id)::uuid::text, 1));

-- name: EnabledOrganizations :many
SELECT organization_id FROM organization_model_settings
WHERE enabled AND organization_id > @after
ORDER BY organization_id LIMIT @max_rows;

-- name: LockActivation :one
SELECT activation_id FROM organization_model_settings
WHERE organization_id = @organization_id FOR SHARE;

-- name: SetJudgmentLanguage :exec
INSERT INTO organization_model_settings (organization_id, judgment_language)
VALUES (@organization_id, @judgment_language)
ON CONFLICT (organization_id) DO UPDATE SET
    judgment_language = excluded.judgment_language, updated_at = now();
