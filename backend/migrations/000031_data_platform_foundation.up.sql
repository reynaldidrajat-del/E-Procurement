-- Migration 031: Data platform foundation

CREATE TABLE analytics_kpi_snapshots (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    snapshot_key VARCHAR(120) NOT NULL,
    metric_name VARCHAR(120) NOT NULL,
    metric_scope VARCHAR(80) NOT NULL DEFAULT 'global',
    metric_value NUMERIC(18, 4) NOT NULL,
    dimensions JSONB NOT NULL DEFAULT '{}'::jsonb,
    captured_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE report_cache_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cache_key VARCHAR(180) NOT NULL UNIQUE,
    report_type VARCHAR(80) NOT NULL,
    filter_hash VARCHAR(128) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    expires_at TIMESTAMPTZ NOT NULL,
    generated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    generated_by UUID REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE report_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_key VARCHAR(120) NOT NULL UNIQUE,
    report_type VARCHAR(80) NOT NULL,
    delivery_channel VARCHAR(40) NOT NULL CHECK (delivery_channel IN ('email', 'in_app', 'webhook')),
    recipients JSONB NOT NULL DEFAULT '[]'::jsonb,
    filter_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    schedule_cron VARCHAR(80) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT true,
    next_run_at TIMESTAMPTZ,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE data_quality_findings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    finding_key VARCHAR(160) NOT NULL UNIQUE,
    entity_type VARCHAR(80) NOT NULL,
    entity_id UUID,
    rule_name VARCHAR(160) NOT NULL,
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    status VARCHAR(30) NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'acknowledged', 'resolved', 'dismissed')),
    description TEXT NOT NULL,
    recommended_action TEXT,
    detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES users(id) ON DELETE SET NULL
);

CREATE TABLE analytics_query_performance_samples (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    query_key VARCHAR(160) NOT NULL,
    route_path VARCHAR(180) NOT NULL,
    duration_ms INT NOT NULL CHECK (duration_ms >= 0),
    row_count INT NOT NULL DEFAULT 0 CHECK (row_count >= 0),
    cache_hit BOOLEAN NOT NULL DEFAULT false,
    sampled_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE analytics_benchmark_metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    benchmark_key VARCHAR(120) NOT NULL UNIQUE,
    metric_name VARCHAR(120) NOT NULL,
    category VARCHAR(120),
    benchmark_value NUMERIC(18, 4) NOT NULL,
    source VARCHAR(160) NOT NULL,
    effective_from DATE NOT NULL,
    effective_to DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_kpi_snapshots_key_time ON analytics_kpi_snapshots(snapshot_key, captured_at DESC);
CREATE INDEX idx_report_cache_expiry ON report_cache_entries(expires_at);
CREATE INDEX idx_report_subscriptions_next ON report_subscriptions(is_active, next_run_at);
CREATE INDEX idx_quality_findings_status ON data_quality_findings(status, severity, detected_at DESC);
CREATE INDEX idx_quality_findings_entity ON data_quality_findings(entity_type, entity_id);
CREATE INDEX idx_query_perf_key_time ON analytics_query_performance_samples(query_key, sampled_at DESC);
CREATE INDEX idx_benchmark_metrics_name ON analytics_benchmark_metrics(metric_name, category);

INSERT INTO data_quality_findings (
    finding_key, entity_type, rule_name, severity, description, recommended_action
)
VALUES
    ('vendors-missing-classification-baseline', 'vendor', 'Vendor classification completeness', 'warning', 'Some suppliers may be missing preferred category or risk classification metadata.', 'Review supplier profile classifications during onboarding and periodic review.'),
    ('spend-uncategorized-baseline', 'spend', 'Spend category completeness', 'warning', 'Some spend records may not have UNSPSC/category governance applied.', 'Use the Spend Control Tower classification workbench to complete mappings.')
ON CONFLICT (finding_key) DO NOTHING;

INSERT INTO analytics_benchmark_metrics (
    benchmark_key, metric_name, category, benchmark_value, source, effective_from
)
VALUES
    ('invoice-touchless-target-2026', 'touchless_invoice_rate', 'finance', 75, 'internal_target', '2026-01-01'),
    ('classified-spend-target-2026', 'classified_spend_percentage', 'governance', 95, 'internal_target', '2026-01-01')
ON CONFLICT (benchmark_key) DO NOTHING;
