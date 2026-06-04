-- Migration 028: Spend Control Tower and Governance Analytics

CREATE TABLE spend_category_classifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_category VARCHAR(200) NOT NULL UNIQUE,
    internal_category VARCHAR(200) NOT NULL,
    unspsc_code VARCHAR(20),
    confidence_score NUMERIC(5,2) NOT NULL DEFAULT 100,
    steward_user_id UUID REFERENCES users(id),
    status VARCHAR(30) NOT NULL DEFAULT 'approved'
        CHECK (status IN ('draft', 'approved', 'needs_review')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE savings_pipeline_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    source_object_type VARCHAR(40) NOT NULL CHECK (source_object_type IN ('plan', 'rfq', 'sourcing_event', 'award', 'contract')),
    source_object_id UUID,
    project_id UUID REFERENCES projects(id),
    vendor_id UUID REFERENCES vendors(id),
    category VARCHAR(200) NOT NULL,
    stage VARCHAR(30) NOT NULL CHECK (stage IN ('identified', 'negotiated', 'awarded', 'realized')),
    baseline_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    current_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    savings_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    owner_user_id UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE analytics_saved_report_views (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(160) NOT NULL,
    report_type VARCHAR(80) NOT NULL,
    filters JSONB NOT NULL DEFAULT '{}'::jsonb,
    visibility VARCHAR(30) NOT NULL DEFAULT 'private'
        CHECK (visibility IN ('private', 'team', 'public')),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE analytics_scheduled_reports (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    saved_view_id UUID NOT NULL REFERENCES analytics_saved_report_views(id) ON DELETE CASCADE,
    schedule_cron VARCHAR(80) NOT NULL,
    delivery_channel VARCHAR(30) NOT NULL CHECK (delivery_channel IN ('email', 'webhook')),
    recipients JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT true,
    next_run_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE analytics_refresh_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_type VARCHAR(80) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    started_at TIMESTAMPTZ,
    completed_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE analytics_export_jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    export_type VARCHAR(40) NOT NULL CHECK (export_type IN ('ocds', 'spend_cube', 'saved_view')),
    status VARCHAR(30) NOT NULL DEFAULT 'queued'
        CHECK (status IN ('queued', 'processing', 'completed', 'failed')),
    requested_by UUID NOT NULL REFERENCES users(id),
    filters JSONB NOT NULL DEFAULT '{}'::jsonb,
    file_id UUID,
    row_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE MATERIALIZED VIEW analytics_spend_cube AS
SELECT
    po.id AS source_id,
    'purchase_order'::text AS source_type,
    po.project_id,
    r.wbs_id AS wbs_id,
    r.cost_code_id AS cost_code_id,
    COALESCE(scc.internal_category, 'Unclassified') AS category,
    po.vendor_id,
    NULL::uuid AS contract_id,
    po.created_by AS buyer_id,
    COALESCE(r.procurement_route, 'unknown') AS procurement_route,
    date_trunc('month', po.created_at)::date AS spend_month,
    po.status,
    po.total_value AS amount
FROM purchase_orders po
LEFT JOIN rfqs r ON r.id = po.rfq_id
LEFT JOIN spend_category_classifications scc ON lower(scc.source_category) = lower(COALESCE((SELECT ri.category FROM rfq_items ri WHERE ri.rfq_id = r.id AND ri.category IS NOT NULL LIMIT 1), r.title, 'Unclassified'))
UNION ALL
SELECT
    c.id AS source_id,
    'contract'::text AS source_type,
    c.project_id,
    NULL::uuid AS wbs_id,
    NULL::uuid AS cost_code_id,
    COALESCE(scc.internal_category, c.contract_type, 'Unclassified') AS category,
    c.vendor_id,
    c.id AS contract_id,
    c.created_by AS buyer_id,
    'contract'::text AS procurement_route,
    date_trunc('month', c.created_at)::date AS spend_month,
    c.status,
    c.current_value AS amount
FROM contracts c
LEFT JOIN spend_category_classifications scc ON lower(scc.source_category) = lower(c.contract_type);

CREATE UNIQUE INDEX idx_analytics_spend_cube_source ON analytics_spend_cube(source_type, source_id);
CREATE INDEX idx_analytics_spend_cube_project ON analytics_spend_cube(project_id, spend_month);
CREATE INDEX idx_analytics_spend_cube_vendor ON analytics_spend_cube(vendor_id);
CREATE INDEX idx_analytics_spend_cube_category ON analytics_spend_cube(category);
CREATE INDEX idx_savings_pipeline_stage ON savings_pipeline_items(stage);
CREATE INDEX idx_saved_report_views_created_by ON analytics_saved_report_views(created_by);
CREATE INDEX idx_scheduled_reports_next_run ON analytics_scheduled_reports(is_active, next_run_at);
CREATE INDEX idx_analytics_export_jobs_status ON analytics_export_jobs(status);

INSERT INTO spend_category_classifications (source_category, internal_category, unspsc_code, status) VALUES
('Concrete', 'Construction Materials', '30111500', 'approved'),
('construction', 'Construction Works', '72100000', 'approved'),
('services', 'Professional Services', '80100000', 'approved')
ON CONFLICT (source_category) DO NOTHING;
