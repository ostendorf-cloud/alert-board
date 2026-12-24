-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
-- A target is a place where a person creates an issue from an alert.
CREATE TABLE targets (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    kind            text NOT NULL CHECK (kind IN ('github')),
    repository      text NOT NULL,
    -- The ID stays when the repository is renamed.
    repository_id   bigint NOT NULL,
    installation_id bigint NOT NULL,
    deleted_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    UNIQUE (organization_id, repository_id)
);

-- A ticket links an episode to what was created in a target. It is claimed before the call, so
-- number and url are missing until the call is confirmed.
CREATE TABLE tickets (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    alert_id        uuid NOT NULL,
    episode_id      uuid NOT NULL,
    target_id       uuid NOT NULL,
    repository      text NOT NULL,
    number          bigint,
    url             text,
    requested_at    timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (episode_id, target_id),
    FOREIGN KEY (organization_id, alert_id) REFERENCES alerts (organization_id, id),
    FOREIGN KEY (organization_id, episode_id) REFERENCES alert_episodes (organization_id, id),
    FOREIGN KEY (organization_id, target_id) REFERENCES targets (organization_id, id),
    CHECK ((number IS NULL) = (url IS NULL))
);
CREATE INDEX tickets_alert_idx ON tickets (organization_id, alert_id, requested_at DESC);
CREATE INDEX tickets_episode_idx ON tickets (organization_id, episode_id);
CREATE INDEX tickets_target_idx ON tickets (organization_id, target_id);
