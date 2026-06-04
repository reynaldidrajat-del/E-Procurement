-- Migration 005: Procurement Plans, Procurement Packages
-- Requirements: 5.1-5.5

CREATE TABLE procurement_plans (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id),
    plan_name VARCHAR(200) NOT NULL,
    fiscal_year INT NOT NULL CHECK (fiscal_year BETWEEN 2000 AND 2100),
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'locked', 'revised')),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    locked_at TIMESTAMPTZ,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE procurement_packages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    plan_id UUID NOT NULL REFERENCES procurement_plans(id) ON DELETE CASCADE,
    package_code VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    wbs_id UUID REFERENCES wbs(id),
    cost_code_id UUID REFERENCES cost_codes(id),
    budget_line_id UUID REFERENCES budget_lines(id),
    estimated_value NUMERIC(15,2) NOT NULL DEFAULT 0,
    procurement_route VARCHAR(50) NOT NULL
        CHECK (procurement_route IN ('simple_rfq', 'competitive_rfq',
            'technical_commercial_rfq', 'formal_tender',
            'two_envelope_tender', 'direct_appointment', 'emergency_purchase')),
    risk_level VARCHAR(20) NOT NULL DEFAULT 'low'
        CHECK (risk_level IN ('low', 'medium', 'high', 'restricted')),
    planned_rfq_date DATE,
    planned_po_date DATE,
    planned_delivery_date DATE,
    status VARCHAR(20) NOT NULL DEFAULT 'planned'
        CHECK (status IN ('planned', 'in_progress', 'completed', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(plan_id, package_code)
);

-- Indexes
CREATE INDEX idx_procurement_plans_project_id ON procurement_plans(project_id);
CREATE INDEX idx_procurement_plans_status ON procurement_plans(status);
CREATE INDEX idx_procurement_packages_plan_id ON procurement_packages(plan_id);
CREATE INDEX idx_procurement_packages_wbs_id ON procurement_packages(wbs_id);
CREATE INDEX idx_procurement_packages_cost_code_id ON procurement_packages(cost_code_id);
CREATE INDEX idx_procurement_packages_budget_line_id ON procurement_packages(budget_line_id);
CREATE INDEX idx_procurement_packages_status ON procurement_packages(status);
