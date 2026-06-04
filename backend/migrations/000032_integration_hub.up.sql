-- Migration 032: Shared integration hub

CREATE TABLE integration_connectors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    connector_key VARCHAR(120) NOT NULL UNIQUE,
    connector_type VARCHAR(40) NOT NULL CHECK (connector_type IN ('erp', 'tax', 'bank', 'email', 'chat', 'esignature', 'identity', 'file_scan', 'supplier_network', 'webhook')),
    display_name VARCHAR(180) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'disabled', 'error')),
    base_url TEXT,
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_health_status VARCHAR(20) NOT NULL DEFAULT 'unknown' CHECK (last_health_status IN ('unknown', 'healthy', 'degraded', 'down')),
    last_health_checked_at TIMESTAMPTZ,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE integration_endpoints (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    connector_id UUID NOT NULL REFERENCES integration_connectors(id) ON DELETE CASCADE,
    endpoint_key VARCHAR(120) NOT NULL,
    method VARCHAR(10) NOT NULL CHECK (method IN ('GET', 'POST', 'PUT', 'PATCH', 'DELETE')),
    path_template TEXT NOT NULL,
    timeout_seconds INT NOT NULL DEFAULT 30 CHECK (timeout_seconds > 0),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(connector_id, endpoint_key)
);

CREATE TABLE integration_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_key VARCHAR(160) NOT NULL UNIQUE,
    connector_id UUID NOT NULL REFERENCES integration_connectors(id) ON DELETE CASCADE,
    job_type VARCHAR(80) NOT NULL,
    object_type VARCHAR(80) NOT NULL,
    object_id UUID,
    idempotency_key VARCHAR(160) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'processing', 'succeeded', 'failed', 'dead_letter')),
    attempts INT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE integration_job_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES integration_jobs(id) ON DELETE CASCADE,
    attempt_number INT NOT NULL,
    request_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    response_summary JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(20) NOT NULL CHECK (status IN ('processing', 'succeeded', 'failed')),
    error_message TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);

CREATE TABLE integration_webhook_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    webhook_key VARCHAR(120) NOT NULL UNIQUE,
    connector_id UUID REFERENCES integration_connectors(id) ON DELETE SET NULL,
    event_type VARCHAR(120) NOT NULL,
    target_url TEXT NOT NULL,
    secret_ref VARCHAR(160),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE master_data_sync_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    connector_id UUID NOT NULL REFERENCES integration_connectors(id) ON DELETE CASCADE,
    sync_type VARCHAR(80) NOT NULL CHECK (sync_type IN ('vendors', 'gl_accounts', 'cost_centers', 'tax_codes', 'projects', 'users')),
    direction VARCHAR(20) NOT NULL CHECK (direction IN ('inbound', 'outbound', 'bidirectional')),
    status VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'running', 'succeeded', 'failed')),
    records_processed INT NOT NULL DEFAULT 0,
    records_failed INT NOT NULL DEFAULT 0,
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    error_summary TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE supplier_network_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    connector_id UUID REFERENCES integration_connectors(id) ON DELETE SET NULL,
    message_type VARCHAR(80) NOT NULL CHECK (message_type IN ('purchase_order', 'order_confirmation', 'service_entry', 'invoice', 'remittance', 'catalog')),
    direction VARCHAR(20) NOT NULL CHECK (direction IN ('inbound', 'outbound')),
    object_type VARCHAR(80) NOT NULL,
    object_id UUID,
    external_reference VARCHAR(160),
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(20) NOT NULL DEFAULT 'queued' CHECK (status IN ('queued', 'sent', 'received', 'failed')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_integration_connectors_type_status ON integration_connectors(connector_type, status);
CREATE INDEX idx_integration_endpoints_connector ON integration_endpoints(connector_id, is_active);
CREATE INDEX idx_integration_jobs_status_next ON integration_jobs(status, next_attempt_at);
CREATE INDEX idx_integration_jobs_connector ON integration_jobs(connector_id, created_at DESC);
CREATE INDEX idx_integration_job_attempts_job ON integration_job_attempts(job_id, attempt_number);
CREATE INDEX idx_webhook_subscriptions_event ON integration_webhook_subscriptions(event_type, is_active);
CREATE INDEX idx_master_data_sync_runs_connector ON master_data_sync_runs(connector_id, created_at DESC);
CREATE INDEX idx_supplier_network_messages_status ON supplier_network_messages(status, created_at DESC);

INSERT INTO integration_connectors (connector_key, connector_type, display_name, status, config)
VALUES
    ('finance-erp-default', 'erp', 'Finance ERP Connector', 'active', '{"mode":"noop","source":"finance_module"}'::jsonb),
    ('smtp-email-default', 'email', 'SMTP Email Connector', 'active', '{"env_prefix":"EP_SMTP"}'::jsonb),
    ('signature-manual-default', 'esignature', 'Manual Signature Provider', 'active', '{"mode":"manual"}'::jsonb),
    ('clamav-file-scan-default', 'file_scan', 'File Scanning Adapter', 'active', '{"env_key":"EP_CLAMAV_ADDR","fallback":"signature"}'::jsonb)
ON CONFLICT (connector_key) DO NOTHING;
