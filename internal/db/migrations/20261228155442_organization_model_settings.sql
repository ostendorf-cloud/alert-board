-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
CREATE TABLE organization_model_settings (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL UNIQUE REFERENCES organizations (id),
    enabled boolean NOT NULL DEFAULT false,
    own_country text CHECK (own_country ~ '\S'),
    confirmed_recipient text CHECK (confirmed_recipient ~ '\S'),
    activation_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CHECK (enabled = (activation_id IS NOT NULL)),
    CHECK (enabled = (confirmed_recipient IS NOT NULL))
);

ALTER TABLE judgment_requests ADD COLUMN activation_id uuid;

-- +goose StatementBegin
DO $$
BEGIN
    IF to_regclass('model_rollback.settings') IS NOT NULL THEN
        INSERT INTO organization_model_settings
            (id, organization_id, enabled, own_country, confirmed_recipient, activation_id, created_at, updated_at)
        SELECT id, organization_id, enabled, own_country, confirmed_recipient, activation_id, created_at, updated_at
        FROM model_rollback.settings;

        -- An older worker can replace a request in place. Never authorize a different revision.
        UPDATE judgment_requests r SET activation_id = a.activation_id
        FROM model_rollback.requests a
        WHERE (r.id, r.organization_id, r.alert_id, r.episode_id, r.revision, r.updated_at)
            = (a.id, a.organization_id, a.alert_id, a.episode_id, a.revision, a.updated_at);
        DROP TABLE model_rollback.requests, model_rollback.settings;
        DROP SCHEMA model_rollback;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
CREATE SCHEMA model_rollback;
REVOKE ALL ON SCHEMA model_rollback FROM PUBLIC;
LOCK TABLE judgment_requests, organization_model_settings IN ACCESS EXCLUSIVE MODE;
CREATE TABLE model_rollback.settings AS
SELECT id, organization_id, enabled, own_country, confirmed_recipient, activation_id, created_at, updated_at
FROM organization_model_settings;
CREATE TABLE model_rollback.requests AS
SELECT id, organization_id, alert_id, episode_id, revision, updated_at, activation_id
FROM judgment_requests WHERE activation_id IS NOT NULL;
ALTER TABLE judgment_requests DROP COLUMN activation_id;
DROP TABLE organization_model_settings;
