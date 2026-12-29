-- SPDX-License-Identifier: Elastic-2.0

SELECT EXISTS (
 SELECT FROM pg_roles r WHERE r.rolname = coalesce($1::text, session_user) AND r.rolcanlogin
 AND NOT (r.rolsuper OR r.rolbypassrls OR r.rolcreaterole OR r.rolcreatedb OR r.rolreplication)
 AND NOT EXISTS (SELECT FROM pg_auth_members WHERE member=r.oid)
 AND (($1::text IS NULL AND session_user = current_user) OR r.rolname <> session_user)
 AND NOT has_database_privilege(r.oid,current_database(),'CREATE')
 AND NOT has_schema_privilege(r.oid,'public','CREATE')
 AND NOT EXISTS (SELECT FROM pg_namespace n WHERE (n.nspname IN ('ai_rollback','ai_budget_rollback','model_rollback','account_rollback') OR starts_with(n.nspname,'ag_rb_'))
 AND has_schema_privilege(r.oid,n.oid,'USAGE,CREATE'))
 AND NOT EXISTS (SELECT FROM pg_namespace n WHERE n.nspname='accounts_go'
 AND (n.nspowner=r.oid OR has_schema_privilege(r.oid,n.oid,'CREATE')))
 AND NOT EXISTS (SELECT FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE n.nspname IN ('public','accounts_go')
 AND (c.relowner=r.oid OR (c.relname IN ('goose_db_version','ai_go_version','accounts_go_version')
 AND has_table_privilege(r.oid,c.oid,'SELECT,INSERT,UPDATE,DELETE,TRUNCATE,REFERENCES,TRIGGER,MAINTAIN'))))
 );
