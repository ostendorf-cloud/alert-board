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
        public.summary_messages, public.targets, public.tickets, public.organization_model_settings TO %I', runtime_role);
END $$;
