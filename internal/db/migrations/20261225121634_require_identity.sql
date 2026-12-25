-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
-- An account is found by issuer and subject, so a blank one would be shared by several people.
-- The rules stay NOT VALID: they hold for every new and changed row, and an account that breaks
-- them does not stop the migration.
ALTER TABLE users
    ADD CONSTRAINT users_issuer_check CHECK (issuer ~ '\S') NOT VALID,
    ADD CONSTRAINT users_subject_check CHECK (subject ~ '\S') NOT VALID;
-- After the rules, so that no such account can get a new session in between.
DELETE FROM web_sessions s USING users u
WHERE u.id = s.user_id AND (u.issuer !~ '\S' OR u.subject !~ '\S');
