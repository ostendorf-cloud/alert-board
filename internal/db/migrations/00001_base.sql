-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
CREATE TABLE users (
    id         uuid PRIMARY KEY,
    issuer     text NOT NULL,
    subject    text NOT NULL,
    email      text NOT NULL,
    name       text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (issuer, subject)
);

CREATE TABLE organizations (
    id         uuid PRIMARY KEY,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE memberships (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    user_id         uuid NOT NULL REFERENCES users (id),
    role            text NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, user_id)
);
CREATE INDEX memberships_user_idx ON memberships (user_id);

CREATE TABLE web_sessions (
    id         uuid PRIMARY KEY,
    token_hash bytea NOT NULL UNIQUE,
    user_id    uuid NOT NULL REFERENCES users (id),
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX web_sessions_user_idx ON web_sessions (user_id);

CREATE TABLE login_attempts (
    state_hash   bytea PRIMARY KEY,
    nonce_hash   bytea NOT NULL,
    cookie_hash  bytea NOT NULL,
    locale       text NOT NULL CHECK (locale IN ('en-US', 'de-DE')),
    expires_at   timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE api_tokens (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    name            text NOT NULL,
    token_hash      bytea NOT NULL UNIQUE,
    last_used_at    timestamptz,
    revoked_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX api_tokens_organization_idx ON api_tokens (organization_id, id);

CREATE TABLE sources (
    id                uuid PRIMARY KEY,
    organization_id   uuid NOT NULL REFERENCES organizations (id),
    kind              text NOT NULL CHECK (kind IN ('alertmanager', 'uptime_kuma')),
    name              text NOT NULL,
    token_hash        bytea NOT NULL UNIQUE,
    notify            boolean NOT NULL DEFAULT false,
    stale_after_hours integer NOT NULL DEFAULT 24 CHECK (stale_after_hours BETWEEN 1 AND 720),
    last_delivery_at  timestamptz,
    deleted_at        timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id)
);

CREATE TABLE heartbeats (
    id               uuid PRIMARY KEY,
    organization_id  uuid NOT NULL REFERENCES organizations (id),
    name             text NOT NULL,
    interval_seconds integer NOT NULL CHECK (interval_seconds BETWEEN 30 AND 2678400),
    grace_seconds    integer NOT NULL CHECK (grace_seconds BETWEEN 0 AND 604800),
    token_hash       bytea NOT NULL UNIQUE,
    state            text NOT NULL DEFAULT 'waiting' CHECK (state IN ('waiting', 'up', 'down', 'paused')),
    last_ping_at     timestamptz,
    deadline_at      timestamptz,
    deleted_at       timestamptz,
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    CHECK (state <> 'up' OR deadline_at IS NOT NULL)
);
CREATE INDEX heartbeats_deadline_idx ON heartbeats (deadline_at) WHERE state = 'up' AND deleted_at IS NULL;

CREATE TABLE alerts (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    source_id       uuid,
    heartbeat_id    uuid,
    source_key      text NOT NULL,
    title           text NOT NULL,
    description     text NOT NULL DEFAULT '',
    severity        text NOT NULL CHECK (severity IN ('critical', 'warning', 'info', 'unknown')),
    state           text NOT NULL CHECK (state IN ('open', 'resolved', 'stale')),
    labels          jsonb NOT NULL DEFAULT '{}',
    link            text NOT NULL DEFAULT '',
    -- goes_stale is false for a report that a source sends only once.
    goes_stale      boolean NOT NULL,
    last_seen_at    timestamptz NOT NULL,
    revision        bigint NOT NULL DEFAULT 1,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    UNIQUE (source_id, source_key),
    UNIQUE (heartbeat_id, source_key),
    FOREIGN KEY (organization_id, source_id) REFERENCES sources (organization_id, id),
    FOREIGN KEY (organization_id, heartbeat_id) REFERENCES heartbeats (organization_id, id),
    CHECK (num_nonnulls(source_id, heartbeat_id) = 1)
);
CREATE INDEX alerts_organization_idx ON alerts (organization_id, id DESC);
CREATE INDEX alerts_state_idx ON alerts (organization_id, state, id DESC);
CREATE INDEX alerts_source_fk_idx ON alerts (organization_id, source_id);
CREATE INDEX alerts_heartbeat_fk_idx ON alerts (organization_id, heartbeat_id);
CREATE INDEX alerts_stale_idx ON alerts (last_seen_at) WHERE state = 'open' AND goes_stale;

CREATE TABLE alert_episodes (
    id                uuid PRIMARY KEY,
    organization_id   uuid NOT NULL REFERENCES organizations (id),
    alert_id          uuid NOT NULL,
    started_at        timestamptz NOT NULL,
    -- reported_start is the newest start that the source named for this episode. It differs from
    -- started_at when an alert comes back with the start it had before.
    reported_start    timestamptz NOT NULL,
    ended_at          timestamptz,
    ending            text CHECK (ending IN ('resolved', 'manual', 'stale', 'removed')),
    -- end_received_at is when alert-board learned of the end, by its own clock.
    end_received_at   timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    FOREIGN KEY (organization_id, alert_id) REFERENCES alerts (organization_id, id),
    CHECK ((ended_at IS NULL) = (ending IS NULL))
);
CREATE INDEX alert_episodes_alert_idx ON alert_episodes (organization_id, alert_id, id DESC);
CREATE UNIQUE INDEX alert_episodes_open_idx ON alert_episodes (alert_id) WHERE ended_at IS NULL;

CREATE TABLE channels (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    kind            text NOT NULL CHECK (kind IN ('telegram')),
    name            text NOT NULL,
    chat_id         text NOT NULL,
    language        text NOT NULL CHECK (language IN ('en-US', 'de-DE')),
    bot_token       bytea NOT NULL,
    key_id          text NOT NULL,
    deleted_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id)
);

CREATE TABLE notifications (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    channel_id      uuid NOT NULL,
    episode_id      uuid NOT NULL,
    kind            text NOT NULL CHECK (kind IN ('opened', 'resolved')),
    state           text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'sent', 'failed')),
    tries           integer NOT NULL DEFAULT 0,
    next_try_at     timestamptz NOT NULL,
    last_error      text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (channel_id, episode_id, kind),
    FOREIGN KEY (organization_id, channel_id) REFERENCES channels (organization_id, id),
    FOREIGN KEY (organization_id, episode_id) REFERENCES alert_episodes (organization_id, id)
);
CREATE INDEX notifications_due_idx ON notifications (next_try_at) WHERE state = 'pending';
CREATE INDEX notifications_channel_idx ON notifications (organization_id, channel_id, updated_at DESC);
CREATE INDEX notifications_episode_idx ON notifications (organization_id, episode_id);

CREATE TABLE checker_state (
    id              boolean PRIMARY KEY DEFAULT true CHECK (id),
    last_checked_at timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE checker_state;
DROP TABLE notifications;
DROP TABLE channels;
DROP TABLE alert_episodes;
DROP TABLE alerts;
DROP TABLE heartbeats;
DROP TABLE sources;
DROP TABLE api_tokens;
DROP TABLE login_attempts;
DROP TABLE web_sessions;
DROP TABLE memberships;
DROP TABLE organizations;
DROP TABLE users;
