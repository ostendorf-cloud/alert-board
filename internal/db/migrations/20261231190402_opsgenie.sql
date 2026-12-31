-- SPDX-License-Identifier: Elastic-2.0

-- +goose Up
ALTER TABLE sources
    DROP CONSTRAINT sources_kind_check,
    ADD COLUMN default_severity text NOT NULL DEFAULT 'warning',
    ADD CONSTRAINT sources_kind_check CHECK (kind IN ('alertmanager', 'uptime_kuma', 'opsgenie')) NOT VALID,
    ADD CONSTRAINT sources_default_severity_check CHECK (default_severity IN ('critical', 'warning', 'info')) NOT VALID;
ALTER TABLE sources VALIDATE CONSTRAINT sources_kind_check;
ALTER TABLE sources VALIDATE CONSTRAINT sources_default_severity_check;

-- +goose Down
ALTER TABLE sources DROP CONSTRAINT sources_kind_check,
    ADD CONSTRAINT sources_kind_check CHECK (kind IN ('alertmanager', 'uptime_kuma')) NOT VALID;
ALTER TABLE sources VALIDATE CONSTRAINT sources_kind_check;
ALTER TABLE sources DROP COLUMN default_severity;
