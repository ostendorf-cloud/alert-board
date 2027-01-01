-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE judgments VALIDATE CONSTRAINT judgments_fix_check;

-- +goose Down
ALTER TABLE judgments DROP CONSTRAINT judgments_fix_check,
    ADD CONSTRAINT judgments_fix_check CHECK (
        (fixable IS NULL AND fix_reason IS NULL) OR
        (api_token_id IS NULL AND fixable IS NOT NULL AND fix_reason IS NOT NULL
         AND fix_reason ~ '[^[:space:]]' AND char_length(fix_reason) <= 300)
    ) NOT VALID;
