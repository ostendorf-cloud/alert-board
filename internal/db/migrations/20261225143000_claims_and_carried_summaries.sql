-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
-- claim is the number of the current claim. A claim, a hold and a release each raise it, so a
-- sender sees that its claim no longer counts.
ALTER TABLE notifications ADD COLUMN claim bigint NOT NULL DEFAULT 0;
-- summary_message_id is the daily summary that lists what this message would have said.
ALTER TABLE summary_messages ADD CONSTRAINT summary_messages_organization_id_id_key UNIQUE (organization_id, id);
ALTER TABLE notifications ADD COLUMN summary_message_id uuid;
ALTER TABLE notifications ADD CONSTRAINT notifications_summary_message_fkey
    FOREIGN KEY (organization_id, summary_message_id) REFERENCES summary_messages (organization_id, id) NOT VALID;
-- A skipped message is never sent, because its source had messages off. The next migration checks
-- the stored rows, without a lock that stops reads and writes.
ALTER TABLE notifications DROP CONSTRAINT notifications_state_check;
ALTER TABLE notifications ADD CONSTRAINT notifications_state_check
    CHECK (state IN ('pending', 'sent', 'failed', 'held', 'skipped')) NOT VALID;
