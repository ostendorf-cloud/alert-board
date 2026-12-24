-- SPDX-License-Identifier: Elastic-2.0

-- +goose NO TRANSACTION
-- +goose Up
-- The worker looks for the silences whose time has come.
CREATE INDEX CONCURRENTLY IF NOT EXISTS alerts_silenced_until_idx ON alerts (silenced_until) WHERE silenced_until IS NOT NULL;
