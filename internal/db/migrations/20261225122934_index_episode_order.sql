-- SPDX-License-Identifier: Elastic-2.0

-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS alert_episodes_sequence_idx ON alert_episodes (organization_id, alert_id, sequence DESC);
DROP INDEX CONCURRENTLY IF EXISTS alert_episodes_alert_idx;
