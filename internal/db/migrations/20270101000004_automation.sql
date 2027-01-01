-- SPDX-License-Identifier: Elastic-2.0

-- +goose NO TRANSACTION
-- +goose Up
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS ticket_sender ON tickets (organization_id,target_id,id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS ticket_followers ON tickets (organization_id,target_id,shared_ticket_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS task_counts ON tickets (organization_id,automatic_reserved_at) WHERE automatic_reserved_at IS NOT NULL;
CREATE INDEX CONCURRENTLY IF NOT EXISTS task_queue ON judgments (updated_at,id) WHERE task_pending;
CREATE INDEX CONCURRENTLY IF NOT EXISTS task_defaults ON organizations (id,default_target_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS task_routes ON sources (organization_id,override_target_id);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS ticket_sender;
DROP INDEX CONCURRENTLY IF EXISTS ticket_followers;
DROP INDEX CONCURRENTLY IF EXISTS task_counts;
DROP INDEX CONCURRENTLY IF EXISTS task_queue;
DROP INDEX CONCURRENTLY IF EXISTS task_defaults;
DROP INDEX CONCURRENTLY IF EXISTS task_routes;
