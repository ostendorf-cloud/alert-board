-- SPDX-License-Identifier: Elastic-2.0

-- Only for sqlc. ai-go owns both tables.
CREATE TABLE ai_subject_totals (subject_id text NOT NULL, source text NOT NULL, day date, tokens bigint);
CREATE TABLE ai_operator_totals (day date, tokens bigint);
