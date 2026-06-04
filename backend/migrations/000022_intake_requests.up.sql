-- Migration 022: Guided Intake Requests
-- Phase 1 baseline: guided procurement front door before PR creation.

CREATE SEQUENCE IF NOT EXISTS intake_request_number_seq;

CREATE TABLE intake_routing_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_type VARCHAR(50) NOT NULL,
    category VARCHAR(200),
    min_amount NUMERIC(15,2),
    max_amount NUMERIC(15,2),
    preferred_route VARCHAR(50) NOT NULL,
    required_approval_role VARCHAR(100),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (request_type IN (
        'material_purchase',
        'service_subcontract',
        'consultant_professional_service',
        'emergency_procurement',
        'variation_related_purchase',
        'contract_call_off',
        'non_catalog_request'
    )),
    CHECK (preferred_route IN (
        'simple_rfq',
        'competitive_rfq',
        'technical_commercial_rfq',
        'formal_tender',
        'two_envelope_tender',
        'direct_appointment',
        'emergency_purchase'
    ))
);

CREATE TABLE intake_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_number VARCHAR(50) NOT NULL UNIQUE,
    request_type VARCHAR(50) NOT NULL,
    project_id UUID REFERENCES projects(id),
    wbs_id UUID REFERENCES wbs(id),
    cost_code_id UUID REFERENCES cost_codes(id),
    budget_line_id UUID REFERENCES budget_lines(id),
    category VARCHAR(200),
    title VARCHAR(200) NOT NULL,
    description TEXT,
    required_date DATE,
    estimated_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    urgency VARCHAR(20) NOT NULL DEFAULT 'normal'
        CHECK (urgency IN ('low', 'normal', 'high', 'urgent')),
    answers JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'needs_revision', 'converted_to_pr', 'cancelled')),
    policy_status VARCHAR(20) NOT NULL DEFAULT 'not_checked'
        CHECK (policy_status IN ('not_checked', 'passed', 'warning', 'blocked')),
    policy_result JSONB NOT NULL DEFAULT '{}'::jsonb,
    matched_package_id UUID REFERENCES procurement_packages(id),
    duplicate_of UUID REFERENCES intake_requests(id),
    created_by UUID NOT NULL REFERENCES users(id),
    submitted_at TIMESTAMPTZ,
    converted_pr_id UUID REFERENCES purchase_requests(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (request_type IN (
        'material_purchase',
        'service_subcontract',
        'consultant_professional_service',
        'emergency_procurement',
        'variation_related_purchase',
        'contract_call_off',
        'non_catalog_request'
    ))
);

CREATE INDEX idx_intake_requests_created_by ON intake_requests(created_by);
CREATE INDEX idx_intake_requests_project_id ON intake_requests(project_id);
CREATE INDEX idx_intake_requests_status ON intake_requests(status);
CREATE INDEX idx_intake_requests_policy_status ON intake_requests(policy_status);
CREATE INDEX idx_intake_requests_request_type ON intake_requests(request_type);
CREATE INDEX idx_intake_requests_required_date ON intake_requests(required_date);
CREATE INDEX idx_intake_routing_rules_request_type ON intake_routing_rules(request_type);
CREATE INDEX idx_intake_routing_rules_active ON intake_routing_rules(is_active);

INSERT INTO intake_routing_rules (request_type, category, min_amount, max_amount, preferred_route, required_approval_role)
VALUES
    ('material_purchase', NULL, 0, 50000000, 'simple_rfq', 'procurement_staff'),
    ('material_purchase', NULL, 50000000.01, 500000000, 'competitive_rfq', 'procurement_manager'),
    ('material_purchase', NULL, 500000000.01, NULL, 'formal_tender', 'procurement_head'),
    ('service_subcontract', NULL, 0, 250000000, 'technical_commercial_rfq', 'procurement_manager'),
    ('service_subcontract', NULL, 250000000.01, NULL, 'two_envelope_tender', 'procurement_head'),
    ('consultant_professional_service', NULL, 0, NULL, 'technical_commercial_rfq', 'project_manager'),
    ('emergency_procurement', NULL, 0, NULL, 'emergency_purchase', 'director'),
    ('variation_related_purchase', NULL, 0, NULL, 'direct_appointment', 'project_manager'),
    ('contract_call_off', NULL, 0, NULL, 'direct_appointment', 'contract_manager'),
    ('non_catalog_request', NULL, 0, 100000000, 'competitive_rfq', 'procurement_staff'),
    ('non_catalog_request', NULL, 100000000.01, NULL, 'formal_tender', 'procurement_manager')
ON CONFLICT DO NOTHING;
