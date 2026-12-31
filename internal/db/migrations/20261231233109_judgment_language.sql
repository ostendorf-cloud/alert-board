-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE organization_model_settings ADD COLUMN judgment_language text NOT NULL DEFAULT 'en-US';
ALTER TABLE organization_model_settings ADD CONSTRAINT judgment_language_valid
    CHECK (judgment_language IN ('en-US', 'de-DE')) NOT VALID;

-- +goose StatementBegin
DO $$
BEGIN
    IF to_regclass('language_rollback.preferences') IS NOT NULL THEN
        UPDATE organization_model_settings s SET judgment_language = p.judgment_language
        FROM language_rollback.preferences p WHERE p.id = s.id;
        DROP TABLE language_rollback.preferences;
        DROP SCHEMA language_rollback;
    END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE organization_model_settings VALIDATE CONSTRAINT judgment_language_valid;

-- +goose Down
CREATE SCHEMA language_rollback;
REVOKE ALL ON SCHEMA language_rollback FROM PUBLIC;
LOCK TABLE organization_model_settings IN ACCESS EXCLUSIVE MODE;
CREATE TABLE language_rollback.preferences AS
SELECT id, judgment_language FROM organization_model_settings WHERE judgment_language <> 'en-US';
ALTER TABLE organization_model_settings DROP COLUMN judgment_language;
