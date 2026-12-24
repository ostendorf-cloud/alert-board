-- SPDX-License-Identifier: Elastic-2.0

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE notifications VALIDATE CONSTRAINT notifications_state_check;
-- The summary reads the episodes that opened or ended in a period.
CREATE INDEX CONCURRENTLY IF NOT EXISTS alert_episodes_opened_idx ON alert_episodes (organization_id, created_at);
CREATE INDEX CONCURRENTLY IF NOT EXISTS alert_episodes_ended_idx ON alert_episodes (organization_id, end_received_at);
