-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE alert_episodes ADD COLUMN acknowledged_at timestamptz;
ALTER TABLE alerts ADD COLUMN silenced_until timestamptz;
-- A silence holds a message back with the state that a judgment uses. This says that a silence did
-- it, so that only such a message is sent when the silence ends.
ALTER TABLE notifications ADD COLUMN silenced boolean NOT NULL DEFAULT false;
