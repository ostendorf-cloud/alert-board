-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
-- A held message is one that a judgment keeps back. The new rule is checked for new rows at once and
-- for the stored ones in the next migration, which holds no lock that stops reads and writes.
ALTER TABLE notifications DROP CONSTRAINT notifications_state_check;
ALTER TABLE notifications ADD CONSTRAINT notifications_state_check
    CHECK (state IN ('pending', 'sent', 'failed', 'held')) NOT VALID;

ALTER TABLE api_tokens ADD COLUMN scope text NOT NULL DEFAULT 'read' CHECK (scope IN ('read', 'judge'));
ALTER TABLE api_tokens ADD CONSTRAINT api_tokens_organization_id_id_key UNIQUE (organization_id, id);

CREATE TABLE judgments (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    alert_id        uuid NOT NULL,
    episode_id      uuid NOT NULL,
    -- api_token_id is null for the built-in model, and model is empty for a token.
    api_token_id    uuid,
    model           text NOT NULL DEFAULT '',
    revision        bigint NOT NULL,
    relevant        boolean NOT NULL,
    needs_person    boolean NOT NULL,
    auto_resolvable boolean NOT NULL,
    flapping        boolean NOT NULL,
    reason          text NOT NULL CHECK (char_length(reason) BETWEEN 1 AND 500),
    judged_at       timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (organization_id, id),
    UNIQUE NULLS NOT DISTINCT (episode_id, api_token_id),
    FOREIGN KEY (organization_id, alert_id) REFERENCES alerts (organization_id, id),
    FOREIGN KEY (organization_id, episode_id) REFERENCES alert_episodes (organization_id, id),
    FOREIGN KEY (organization_id, api_token_id) REFERENCES api_tokens (organization_id, id)
);
CREATE INDEX judgments_alert_idx ON judgments (organization_id, alert_id);
CREATE INDEX judgments_episode_idx ON judgments (organization_id, episode_id);
CREATE INDEX judgments_token_idx ON judgments (organization_id, api_token_id);

CREATE TABLE judgment_related_alerts (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    judgment_id     uuid NOT NULL,
    alert_id        uuid NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (judgment_id, alert_id),
    FOREIGN KEY (organization_id, judgment_id) REFERENCES judgments (organization_id, id),
    FOREIGN KEY (organization_id, alert_id) REFERENCES alerts (organization_id, id)
);
CREATE INDEX judgment_related_alerts_judgment_idx ON judgment_related_alerts (organization_id, judgment_id);
CREATE INDEX judgment_related_alerts_alert_idx ON judgment_related_alerts (organization_id, alert_id);

-- The queue of alerts that the built-in model has to judge. A finished row is deleted.
CREATE TABLE judgment_requests (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    alert_id        uuid NOT NULL UNIQUE,
    episode_id      uuid NOT NULL,
    revision        bigint NOT NULL,
    hold_until      timestamptz NOT NULL,
    next_try_at     timestamptz NOT NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (organization_id, alert_id) REFERENCES alerts (organization_id, id),
    FOREIGN KEY (organization_id, episode_id) REFERENCES alert_episodes (organization_id, id)
);
CREATE INDEX judgment_requests_due_idx ON judgment_requests (next_try_at);
CREATE INDEX judgment_requests_alert_idx ON judgment_requests (organization_id, alert_id);
CREATE INDEX judgment_requests_episode_idx ON judgment_requests (organization_id, episode_id);

CREATE TABLE ai_usage (
    organization_id uuid NOT NULL REFERENCES organizations (id),
    day             date NOT NULL,
    input_tokens    bigint NOT NULL DEFAULT 0,
    output_tokens   bigint NOT NULL DEFAULT 0,
    calls           bigint NOT NULL DEFAULT 0,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, day)
);

-- A table of its own: pods of the previous version read notifications during an update and expect
-- an episode there.
CREATE TABLE summary_messages (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id),
    channel_id      uuid NOT NULL,
    period_start    timestamptz NOT NULL,
    period_end      timestamptz NOT NULL,
    state           text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending', 'sent', 'failed', 'skipped')),
    tries           integer NOT NULL DEFAULT 0,
    next_try_at     timestamptz NOT NULL,
    last_error      text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (channel_id, period_end),
    FOREIGN KEY (organization_id, channel_id) REFERENCES channels (organization_id, id)
);
CREATE INDEX summary_messages_due_idx ON summary_messages (next_try_at) WHERE state = 'pending';
CREATE INDEX summary_messages_channel_idx ON summary_messages (organization_id, channel_id, updated_at DESC);
