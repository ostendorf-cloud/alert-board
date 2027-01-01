-- SPDX-License-Identifier: Elastic-2.0

DO $$
DECLARE
    runtime_role text := current_setting('alert_board.runtime_role');
BEGIN
    EXECUTE format('GRANT USAGE ON SCHEMA public TO %I', runtime_role);
    EXECUTE format('REVOKE ALL ON public.ai_models, public.ai_operator_totals,
        public.ai_subject_totals, public.ai_reservations FROM %I', runtime_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE ON public.ai_operator_totals,
        public.ai_subject_totals, public.ai_reservations TO %I', runtime_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON public.ai_models,
        public.users, public.organizations, public.memberships, public.web_sessions, public.login_attempts, public.api_tokens,
        public.sources, public.heartbeats, public.alerts, public.alert_episodes, public.channels, public.notifications,
        public.checker_state, public.judgments, public.judgment_related_alerts, public.judgment_requests, public.ai_usage,
        public.windkraft_notices, public.summary_messages, public.targets, public.tickets, public.organization_model_settings,
        public.account_deletion_confirmations TO %I', runtime_role);
    EXECUTE format('REVOKE ALL ON public.account_activations FROM %I', runtime_role);
    EXECUTE format('GRANT SELECT ON public.account_activations TO %I', runtime_role);
    EXECUTE format('GRANT EXECUTE ON FUNCTION public.erase_organization_models(uuid) TO %I', runtime_role);

    -- The rights of docs/serve.sql of accounts-go. The address of an identity can also change here.
    EXECUTE format('GRANT USAGE ON SCHEMA accounts_go TO %I', runtime_role);
    EXECUTE format('REVOKE ALL ON ALL TABLES IN SCHEMA accounts_go FROM %I', runtime_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE, DELETE ON accounts_go.invitations, accounts_go.invitation_flows,
        accounts_go.invitation_acceptances, accounts_go.email_sign_ins, accounts_go.accounts, accounts_go.sessions,
        accounts_go.totp_enrollments, accounts_go.totp_recovery_codes, accounts_go.totp_challenges,
        accounts_go.passkey_credentials, accounts_go.account_mail_tokens, accounts_go.api_keys,
        accounts_go.deletion_challenges, accounts_go.credential_authorizations, accounts_go.oidc_returns, accounts_go.apple_refresh_tokens TO %I', runtime_role);
    EXECUTE format('GRANT SELECT, INSERT, DELETE ON accounts_go.passkey_ceremonies, accounts_go.oidc_identities,
        accounts_go.oidc_attempts TO %I', runtime_role);
    EXECUTE format('GRANT SELECT, INSERT, UPDATE ON accounts_go.account_deletions, accounts_go.account_profiles,
        accounts_go.oidc_identity_emails TO %I', runtime_role);
    EXECUTE format('GRANT SELECT, UPDATE, DELETE ON accounts_go.microsoft_identity_imports TO %I', runtime_role);
END $$;
