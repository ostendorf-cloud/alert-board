-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE organizations VALIDATE CONSTRAINT organizations_task_severity_check;
ALTER TABLE sources VALIDATE CONSTRAINT sources_tasks_excluded_check;

-- +goose Down
ALTER TABLE organizations DROP CONSTRAINT organizations_task_severity_check;
ALTER TABLE sources DROP CONSTRAINT sources_tasks_excluded_check;
ALTER TABLE organizations ADD CONSTRAINT organizations_task_severity_check CHECK (task_severity IN ('critical','warning','info')) NOT VALID;
ALTER TABLE sources ADD CONSTRAINT sources_tasks_excluded_check CHECK (NOT tasks_excluded OR override_target_id IS NULL) NOT VALID;
