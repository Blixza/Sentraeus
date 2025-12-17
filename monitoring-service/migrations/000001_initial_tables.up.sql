CREATE SCHEMA IF NOT EXISTS monitoring;

CREATE TYPE monitoring.service_status AS ENUM ('UP', 'DOWN', 'TIMEOUT', 'ERROR');

CREATE TABLE IF NOT EXISTS monitoring.services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL,
    name TEXT NOT NULL,
    url TEXT NOT NULL,
    method TEXT NOT NULL,
    expected_status INT NOT NULL,
    interval INT NOT NULL,
    retry_count INT NOT NULL,
    timeout INT NOT NULL,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS monitoring.service_status_history (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    service_id UUID NOT NULL REFERENCES monitoring.services(id) ON DELETE CASCADE,
    status monitoring.service_status NOT NULL,
    response_time INT NOT NULL,
    http_status INT NOT NULL,
    checked_at TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);