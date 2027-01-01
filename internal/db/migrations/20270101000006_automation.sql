-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE organizations VALIDATE CONSTRAINT organizations_task_0;
ALTER TABLE organizations VALIDATE CONSTRAINT organizations_task_1;
ALTER TABLE sources VALIDATE CONSTRAINT sources_task_0;
ALTER TABLE sources VALIDATE CONSTRAINT sources_task_1;
ALTER TABLE judgments VALIDATE CONSTRAINT judgments_task_0;
ALTER TABLE tickets VALIDATE CONSTRAINT tickets_task_0;
ALTER TABLE tickets VALIDATE CONSTRAINT tickets_task_1;

-- +goose Down
ALTER TABLE organizations DROP CONSTRAINT organizations_task_0;
ALTER TABLE organizations DROP CONSTRAINT organizations_task_1;
ALTER TABLE sources DROP CONSTRAINT sources_task_0;
ALTER TABLE sources DROP CONSTRAINT sources_task_1;
ALTER TABLE judgments DROP CONSTRAINT judgments_task_0;
ALTER TABLE tickets DROP CONSTRAINT tickets_task_0;
ALTER TABLE tickets DROP CONSTRAINT tickets_task_1;
ALTER TABLE organizations ADD CONSTRAINT organizations_task_0 CHECK (task_state IN ('new','backlog') AND task_limit > 0 AND (NOT task_enabled OR default_target_id IS NOT NULL)) NOT VALID;
ALTER TABLE organizations ADD CONSTRAINT organizations_task_1 FOREIGN KEY (id, default_target_id) REFERENCES targets (organization_id,id) DEFERRABLE INITIALLY DEFERRED NOT VALID;
ALTER TABLE sources ADD CONSTRAINT sources_task_0 CHECK (NOT route_blocked OR override_target_id IS NOT NULL) NOT VALID;
ALTER TABLE sources ADD CONSTRAINT sources_task_1 FOREIGN KEY (organization_id, override_target_id) REFERENCES targets (organization_id,id) DEFERRABLE INITIALLY DEFERRED NOT VALID;
ALTER TABLE judgments ADD CONSTRAINT judgments_task_0 CHECK (NOT task_pending OR (api_token_id IS NULL AND relevant AND fixable IS TRUE AND task_activation IS NOT NULL)) NOT VALID;
ALTER TABLE tickets ADD CONSTRAINT tickets_task_0 CHECK (shared_ticket_id IS NULL OR (id <> shared_ticket_id AND automatic_reserved_at IS NULL AND number IS NULL)) NOT VALID;
ALTER TABLE tickets ADD CONSTRAINT tickets_task_1 FOREIGN KEY (organization_id,target_id,shared_ticket_id) REFERENCES tickets (organization_id,target_id,id) NOT VALID;
