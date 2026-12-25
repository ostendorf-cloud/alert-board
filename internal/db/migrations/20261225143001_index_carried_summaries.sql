-- SPDX-License-Identifier: Elastic-2.0

-- +goose NO TRANSACTION
-- +goose Up
ALTER TABLE notifications VALIDATE CONSTRAINT notifications_state_check;
ALTER TABLE notifications VALIDATE CONSTRAINT notifications_summary_message_fkey;
CREATE INDEX CONCURRENTLY IF NOT EXISTS notifications_summary_message_idx ON notifications (organization_id, summary_message_id);
-- The summary looks for the held messages of a channel.
CREATE INDEX CONCURRENTLY IF NOT EXISTS notifications_held_idx ON notifications (organization_id, channel_id) WHERE state = 'held';
