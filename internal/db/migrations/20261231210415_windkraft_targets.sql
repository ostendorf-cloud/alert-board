-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE targets
    DROP CONSTRAINT targets_kind_check,
    ALTER COLUMN repository DROP NOT NULL,
    ALTER COLUMN repository_id DROP NOT NULL,
    ALTER COLUMN installation_id DROP NOT NULL,
    ADD COLUMN server_url text,
    ADD COLUMN project_id uuid,
    ADD COLUMN project_name text,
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
    ADD COLUMN project_name text,
    DROP CONSTRAINT tickets_check,
    ADD CHECK ((repository IS NULL) <> (project_name IS NULL)),
    ADD CHECK (url IS NULL OR number IS NOT NULL),
    ADD CHECK (repository IS NULL OR number IS NULL OR url IS NOT NULL);
