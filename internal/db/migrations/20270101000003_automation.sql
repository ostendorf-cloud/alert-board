-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE organizations ADD COLUMN task_enabled boolean NOT NULL DEFAULT false, ADD COLUMN default_target_id uuid, ADD COLUMN task_state text NOT NULL DEFAULT 'new', ADD COLUMN task_limit integer NOT NULL DEFAULT 5;
ALTER TABLE sources ADD COLUMN override_target_id uuid, ADD COLUMN route_blocked boolean NOT NULL DEFAULT false;
ALTER TABLE judgments ADD COLUMN task_pending boolean NOT NULL DEFAULT false, ADD COLUMN task_activation uuid, ADD COLUMN task_context uuid[];
ALTER TABLE tickets ADD COLUMN automatic_reserved_at timestamptz, ADD COLUMN shared_ticket_id uuid, ADD COLUMN refused boolean NOT NULL DEFAULT false;
CREATE TABLE windkraft_notices (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
    channel_id uuid NOT NULL,
    kind text NOT NULL CHECK (kind IN ('task','limit')),
    episode_id uuid,
    utc_day date,
    tries integer NOT NULL DEFAULT 0 CHECK (tries >= 0),
    state text NOT NULL DEFAULT 'pending' CHECK (state IN ('pending','sent','failed')),
    next_try_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    FOREIGN KEY (organization_id,channel_id) REFERENCES channels(organization_id,id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id,episode_id) REFERENCES alert_episodes(organization_id,id) ON DELETE CASCADE,
    CHECK ((kind = 'task') = (episode_id IS NOT NULL) AND (kind = 'limit') = (utc_day IS NOT NULL))
);
CREATE INDEX notices_channel ON windkraft_notices (organization_id,channel_id);
CREATE INDEX notices_episode ON windkraft_notices (organization_id,episode_id);
CREATE UNIQUE INDEX task_notice ON windkraft_notices (organization_id,channel_id,episode_id) WHERE kind = 'task';
CREATE UNIQUE INDEX limit_notice ON windkraft_notices (organization_id,channel_id,utc_day) WHERE kind = 'limit';
CREATE INDEX notices_pending ON windkraft_notices (next_try_at,id) WHERE state = 'pending';

-- +goose Down
LOCK TABLE organizations, sources, judgments, tickets, windkraft_notices IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM organizations WHERE task_enabled OR default_target_id IS NOT NULL OR task_state <> 'new' OR task_limit <> 5)
       OR EXISTS (SELECT FROM sources WHERE override_target_id IS NOT NULL)
       OR EXISTS (SELECT FROM judgments WHERE task_activation IS NOT NULL OR task_pending)
       OR EXISTS (SELECT FROM tickets WHERE automatic_reserved_at IS NOT NULL OR shared_ticket_id IS NOT NULL OR refused)
       OR EXISTS (SELECT FROM windkraft_notices) THEN
        RAISE EXCEPTION 'Keep task history and fix forward';
    END IF;
END $$;
-- +goose StatementEnd
DROP TABLE windkraft_notices;
ALTER TABLE organizations DROP COLUMN task_enabled, DROP COLUMN default_target_id, DROP COLUMN task_state, DROP COLUMN task_limit;
ALTER TABLE sources DROP COLUMN override_target_id, DROP COLUMN route_blocked;
ALTER TABLE judgments DROP COLUMN task_pending, DROP COLUMN task_activation, DROP COLUMN task_context;
ALTER TABLE tickets DROP COLUMN automatic_reserved_at, DROP COLUMN shared_ticket_id, DROP COLUMN refused;
