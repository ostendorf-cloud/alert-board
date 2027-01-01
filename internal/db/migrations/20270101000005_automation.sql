-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE tickets ADD CONSTRAINT ticket_sender UNIQUE USING INDEX ticket_sender;
ALTER TABLE organizations ADD CONSTRAINT organizations_task_0 CHECK (task_state IN ('new','backlog') AND task_limit > 0 AND (NOT task_enabled OR default_target_id IS NOT NULL)) NOT VALID;
ALTER TABLE organizations ADD CONSTRAINT organizations_task_1 FOREIGN KEY (id, default_target_id) REFERENCES targets (organization_id,id) DEFERRABLE INITIALLY DEFERRED NOT VALID;
ALTER TABLE sources ADD CONSTRAINT sources_task_0 CHECK (NOT route_blocked OR override_target_id IS NOT NULL) NOT VALID;
ALTER TABLE sources ADD CONSTRAINT sources_task_1 FOREIGN KEY (organization_id, override_target_id) REFERENCES targets (organization_id,id) DEFERRABLE INITIALLY DEFERRED NOT VALID;
ALTER TABLE judgments ADD CONSTRAINT judgments_task_0 CHECK (NOT task_pending OR (api_token_id IS NULL AND relevant AND fixable IS TRUE AND task_activation IS NOT NULL)) NOT VALID;
ALTER TABLE tickets ADD CONSTRAINT tickets_task_0 CHECK (shared_ticket_id IS NULL OR (id <> shared_ticket_id AND automatic_reserved_at IS NULL AND number IS NULL)) NOT VALID;
ALTER TABLE tickets ADD CONSTRAINT tickets_task_1 FOREIGN KEY (organization_id,target_id,shared_ticket_id) REFERENCES tickets (organization_id,target_id,id) NOT VALID;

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
ALTER TABLE organizations DROP CONSTRAINT organizations_task_0;
ALTER TABLE organizations DROP CONSTRAINT organizations_task_1;
ALTER TABLE sources DROP CONSTRAINT sources_task_0;
ALTER TABLE sources DROP CONSTRAINT sources_task_1;
ALTER TABLE judgments DROP CONSTRAINT judgments_task_0;
ALTER TABLE tickets DROP CONSTRAINT tickets_task_0;
ALTER TABLE tickets DROP CONSTRAINT tickets_task_1;
ALTER TABLE tickets DROP CONSTRAINT ticket_sender;
CREATE UNIQUE INDEX ticket_sender ON tickets (organization_id,target_id,id);
