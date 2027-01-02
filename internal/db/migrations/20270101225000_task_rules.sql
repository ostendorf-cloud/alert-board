-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE organizations ADD COLUMN task_severity text NOT NULL DEFAULT 'info';
ALTER TABLE sources ADD COLUMN tasks_excluded boolean NOT NULL DEFAULT false;
ALTER TABLE organizations ADD CONSTRAINT organizations_task_severity_check CHECK (task_severity IN ('critical','warning','info')) NOT VALID;
ALTER TABLE sources ADD CONSTRAINT sources_tasks_excluded_check CHECK (NOT tasks_excluded OR override_target_id IS NULL) NOT VALID;

-- +goose Down
LOCK TABLE organizations, sources IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM organizations WHERE task_severity <> 'info')
       OR EXISTS (SELECT FROM sources WHERE tasks_excluded) THEN
        RAISE EXCEPTION 'Keep the task settings and fix forward';
    END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE organizations DROP CONSTRAINT organizations_task_severity_check;
ALTER TABLE sources DROP CONSTRAINT sources_tasks_excluded_check;
ALTER TABLE organizations DROP COLUMN task_severity;
ALTER TABLE sources DROP COLUMN tasks_excluded;
