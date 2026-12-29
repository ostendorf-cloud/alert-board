-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
-- The organizations a person confirmed to lose together with the account. It is a snapshot, never
-- a right: the deletion checks again who owns them.
CREATE TABLE account_deletion_confirmations (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    user_id uuid NOT NULL UNIQUE REFERENCES users (id),
    organization_ids uuid[] NOT NULL CHECK (array_position(organization_ids, NULL) IS NULL),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- The one row says that the users were moved to the shared accounts, so it never happens twice.
CREATE TABLE account_activations (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    single boolean NOT NULL DEFAULT true UNIQUE CHECK (single),
    imported_accounts bigint NOT NULL CHECK (imported_accounts >= 0),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- The server login may not delete token counts. This removes them, and the model of the
-- organization, only once the organization itself is gone.
-- +goose StatementBegin
CREATE FUNCTION erase_organization_models(organization uuid) RETURNS void
LANGUAGE plpgsql SECURITY DEFINER SET search_path = pg_catalog, pg_temp AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.organizations WHERE id = organization) THEN
        RAISE EXCEPTION 'the organization still exists';
    END IF;
    PERFORM set_config('ai.subject_id', organization::text, true);
    DELETE FROM public.ai_models WHERE subject_id = organization::text;
    DELETE FROM public.ai_reservations WHERE subject_id = organization::text;
    DELETE FROM public.ai_subject_totals WHERE subject_id = organization::text;
    PERFORM set_config('ai.subject_id', '', true);
END $$;
-- +goose StatementEnd
REVOKE ALL ON FUNCTION erase_organization_models(uuid) FROM PUBLIC;

-- +goose StatementBegin
DO $$
BEGIN
    IF to_regnamespace('account_rollback') IS NOT NULL THEN
        INSERT INTO account_deletion_confirmations (id, user_id, organization_ids, created_at, updated_at)
        SELECT id, user_id, organization_ids, created_at, updated_at FROM account_rollback.confirmations;
        INSERT INTO account_activations (id, imported_accounts, created_at, updated_at)
        SELECT id, imported_accounts, created_at, updated_at FROM account_rollback.activations;
        DROP TABLE account_rollback.confirmations, account_rollback.activations;
        DROP SCHEMA account_rollback;
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
CREATE SCHEMA account_rollback;
REVOKE ALL ON SCHEMA account_rollback FROM PUBLIC;
LOCK TABLE account_deletion_confirmations, account_activations IN ACCESS EXCLUSIVE MODE;
CREATE TABLE account_rollback.confirmations AS
SELECT id, user_id, organization_ids, created_at, updated_at FROM account_deletion_confirmations;
CREATE TABLE account_rollback.activations AS
SELECT id, imported_accounts, created_at, updated_at FROM account_activations;
DROP FUNCTION erase_organization_models(uuid);
DROP TABLE account_activations, account_deletion_confirmations;
