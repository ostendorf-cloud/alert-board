-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
-- The order in which the episodes of an alert began. No clock decides it: every insert holds the
-- lock of the alert.
ALTER TABLE alert_episodes ADD COLUMN sequence bigint NOT NULL GENERATED ALWAYS AS IDENTITY;
-- What the alert said when the episode ended. Null while it lasts, then the alert has both.
ALTER TABLE alert_episodes ADD COLUMN title text;
ALTER TABLE alert_episodes ADD COLUMN severity text CHECK (severity IN ('critical', 'warning', 'info', 'unknown'));
-- The order in which messages were queued, also under the lock of the alert.
ALTER TABLE notifications ADD COLUMN sequence bigint NOT NULL GENERATED ALWAYS AS IDENTITY;
-- The newest Up of a monitor of Uptime Kuma, by the clock of Uptime Kuma, and when it arrived, by
-- the clock of the server.
ALTER TABLE alerts ADD COLUMN last_up_at timestamptz;
ALTER TABLE alerts ADD COLUMN last_up_received_at timestamptz;
