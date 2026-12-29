-- SPDX-License-Identifier: Elastic-2.0

-- sqlc reads this to type the queries that join the shared accounts. It is never applied: the
-- library accounts-go creates and changes its schema. A test compares it with the real one. It has
-- only the columns that the queries of alert-board name.
CREATE SCHEMA accounts_go;
CREATE TABLE accounts_go.accounts (
    id uuid PRIMARY KEY,
    email text NOT NULL,
    email_key text NOT NULL UNIQUE,
    email_verified_at timestamptz,
    deleted_at timestamptz,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE TABLE accounts_go.account_mail_tokens (account_id uuid NOT NULL);
CREATE TABLE accounts_go.sessions (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    csrf_hash bytea NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    updated_at timestamptz NOT NULL
);
CREATE TABLE accounts_go.oidc_identities (
    issuer text NOT NULL,
    subject text NOT NULL,
    account_id uuid NOT NULL,
    created_at timestamptz NOT NULL,
    PRIMARY KEY (issuer, subject)
);
CREATE TABLE accounts_go.oidc_identity_emails (
    id uuid PRIMARY KEY,
    issuer text NOT NULL,
    subject text NOT NULL,
    email text NOT NULL,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL,
    UNIQUE (issuer, subject)
);
CREATE TABLE accounts_go.account_profiles (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL UNIQUE,
    display_name text,
    created_at timestamptz NOT NULL,
    updated_at timestamptz NOT NULL
);
CREATE TABLE accounts_go.account_deletions (
    account_id uuid PRIMARY KEY,
    requested_at timestamptz NOT NULL,
    completed_at timestamptz
);
CREATE TABLE accounts_go.api_keys (
    id uuid PRIMARY KEY,
    account_id uuid NOT NULL,
    name text NOT NULL,
    scope text NOT NULL,
    created_at timestamptz NOT NULL,
    last_used_at timestamptz,
    revoked_at timestamptz,
    expires_at timestamptz
);
CREATE TABLE accounts_go.credential_authorizations (
    id uuid PRIMARY KEY,
    session_id uuid NOT NULL,
    stage text NOT NULL,
    key_version text,
    secret_ciphertext bytea,
    credential_digest bytea,
    verified boolean,
    failed_attempts integer NOT NULL,
    locked_until timestamptz,
    updated_at timestamptz NOT NULL,
    expires_at timestamptz NOT NULL
);
CREATE TABLE accounts_go.totp_enrollments (
    id uuid PRIMARY KEY,
    session_id uuid,
    pending_expires_at timestamptz NOT NULL,
    confirmed_at timestamptz,
    retired_at timestamptz,
    failed_attempts integer NOT NULL,
    locked_until timestamptz,
    updated_at timestamptz NOT NULL
);
CREATE TABLE accounts_go.oidc_attempts (state_hash bytea PRIMARY KEY, session_id uuid, expires_at timestamptz NOT NULL);
CREATE TABLE accounts_go.oidc_returns (id uuid PRIMARY KEY, expires_at timestamptz NOT NULL);
CREATE TABLE accounts_go.passkey_ceremonies (browser_hash bytea PRIMARY KEY, session_id uuid, expires_at timestamptz NOT NULL);
CREATE TABLE accounts_go.deletion_challenges (challenge_hash bytea PRIMARY KEY, session_id uuid NOT NULL, expires_at timestamptz NOT NULL);
