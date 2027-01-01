-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE judgments ADD COLUMN fixable boolean, ADD COLUMN fix_reason text,
    ADD CONSTRAINT judgments_fix_check CHECK (
        (fixable IS NULL AND fix_reason IS NULL) OR
        (api_token_id IS NULL AND fixable IS NOT NULL AND fix_reason IS NOT NULL
         AND fix_reason ~ '[^[:space:]]' AND char_length(fix_reason) <= 300)
    ) NOT VALID;

-- +goose Down
LOCK TABLE judgments IN ACCESS EXCLUSIVE MODE;
-- +goose StatementBegin
DO $$
BEGIN
    IF EXISTS (SELECT FROM judgments WHERE fixable IS NOT NULL) THEN
        RAISE EXCEPTION 'Keep the assessments and fix forward';
    END IF;
END $$;
-- +goose StatementEnd
ALTER TABLE judgments DROP COLUMN fixable, DROP COLUMN fix_reason;
