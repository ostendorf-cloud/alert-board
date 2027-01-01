-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE targets
    DROP CONSTRAINT targets_kind_check,
    ALTER COLUMN repository DROP NOT NULL,
    ALTER COLUMN repository_id DROP NOT NULL,
    ALTER COLUMN installation_id DROP NOT NULL,
    ADD COLUMN server_url text,
    ADD COLUMN project_id uuid,
    ADD COLUMN project_name text CHECK (char_length(project_name) BETWEEN 1 AND 100),
    ADD COLUMN token bytea,
    ADD COLUMN key_id text,
    ADD UNIQUE (organization_id, server_url, project_id),
    ADD CONSTRAINT targets_kind_check CHECK (
        (kind = 'github' AND repository IS NOT NULL AND repository_id IS NOT NULL
            AND installation_id IS NOT NULL AND server_url IS NULL AND project_id IS NULL
            AND project_name IS NULL AND token IS NULL AND key_id IS NULL)
        OR (kind = 'windkraft' AND repository IS NULL AND repository_id IS NULL
            AND installation_id IS NULL AND server_url IS NOT NULL AND project_id IS NOT NULL
            AND project_name IS NOT NULL AND (token IS NULL) = (deleted_at IS NOT NULL)
            AND (key_id IS NULL) = (deleted_at IS NOT NULL))
    );

ALTER TABLE tickets
    ALTER COLUMN repository DROP NOT NULL,
    ADD COLUMN project_name text CHECK (char_length(project_name) BETWEEN 1 AND 100),
    DROP CONSTRAINT tickets_check,
    ADD CONSTRAINT tickets_destination_check CHECK ((repository IS NULL) <> (project_name IS NULL)),
    ADD CONSTRAINT tickets_confirmed_url_check CHECK (url IS NULL OR number IS NOT NULL),
    ADD CONSTRAINT tickets_github_url_check CHECK (repository IS NULL OR number IS NULL OR url IS NOT NULL);

-- +goose StatementBegin
DO $$
BEGIN
    IF to_regnamespace('windkraft_rollback') IS NOT NULL THEN
        INSERT INTO targets
            (id, organization_id, kind, repository, repository_id, installation_id,
             deleted_at, created_at, updated_at, server_url, project_id, project_name, token, key_id)
        SELECT id, organization_id, kind, repository, repository_id, installation_id,
               deleted_at, created_at, updated_at, server_url, project_id, project_name, token, key_id
        FROM windkraft_rollback.targets;

        INSERT INTO tickets
            (id, organization_id, alert_id, episode_id, target_id, repository, number,
             url, requested_at, created_at, updated_at, project_name)
        SELECT id, organization_id, alert_id, episode_id, target_id, repository, number,
               url, requested_at, created_at, updated_at, project_name
        FROM windkraft_rollback.tickets;

        DROP TABLE windkraft_rollback.tickets, windkraft_rollback.targets;
        DROP SCHEMA windkraft_rollback;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
CREATE SCHEMA windkraft_rollback;
REVOKE ALL ON SCHEMA windkraft_rollback FROM PUBLIC;
LOCK TABLE tickets, targets IN ACCESS EXCLUSIVE MODE;
CREATE TABLE windkraft_rollback.targets AS
SELECT id, organization_id, kind, repository, repository_id, installation_id,
       deleted_at, created_at, updated_at, server_url, project_id, project_name, token, key_id
FROM targets WHERE kind = 'windkraft';
CREATE TABLE windkraft_rollback.tickets AS
SELECT id, organization_id, alert_id, episode_id, target_id, repository, number,
       url, requested_at, created_at, updated_at, project_name
FROM tickets WHERE project_name IS NOT NULL OR target_id IN (SELECT id FROM windkraft_rollback.targets);

-- Account and alert cleanup must also remove archived data while the older server runs.
ALTER TABLE windkraft_rollback.targets
    ADD FOREIGN KEY (organization_id) REFERENCES organizations (id) ON DELETE CASCADE;
CREATE INDEX ON windkraft_rollback.targets (organization_id);
ALTER TABLE windkraft_rollback.tickets
    ADD FOREIGN KEY (organization_id, alert_id) REFERENCES alerts (organization_id, id) ON DELETE CASCADE,
    ADD FOREIGN KEY (organization_id, episode_id) REFERENCES alert_episodes (organization_id, id) ON DELETE CASCADE;
CREATE INDEX ON windkraft_rollback.tickets (organization_id, alert_id);
CREATE INDEX ON windkraft_rollback.tickets (organization_id, episode_id);

DELETE FROM tickets WHERE id IN (SELECT id FROM windkraft_rollback.tickets);
DELETE FROM targets WHERE kind = 'windkraft';

ALTER TABLE tickets
    DROP CONSTRAINT tickets_destination_check,
    DROP CONSTRAINT tickets_confirmed_url_check,
    DROP CONSTRAINT tickets_github_url_check,
    DROP COLUMN project_name,
    ALTER COLUMN repository SET NOT NULL,
    ADD CONSTRAINT tickets_check CHECK ((number IS NULL) = (url IS NULL));

ALTER TABLE targets
    DROP CONSTRAINT targets_kind_check,
    DROP COLUMN server_url,
    DROP COLUMN project_id,
    DROP COLUMN project_name,
    DROP COLUMN token,
    DROP COLUMN key_id,
    ALTER COLUMN repository SET NOT NULL,
    ALTER COLUMN repository_id SET NOT NULL,
    ALTER COLUMN installation_id SET NOT NULL,
    ADD CONSTRAINT targets_kind_check CHECK (kind IN ('github'));
