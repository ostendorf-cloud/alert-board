-- SPDX-License-Identifier: Elastic-2.0

SELECT count(*)::int FROM pg_stat_activity WHERE datname = current_database() AND usename = $1::text;
