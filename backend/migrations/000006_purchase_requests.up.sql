-- Migration 006: Purchase Requests, PR Line Items
-- Requirements: 6.1-6.5

CREATE TABLE purchase_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pr_number VARCHAR(50) NOT NULL UNIQUE,
    project_id UUID NOT NULL REFERENCES projects(id),
    wbs_id UUID NOT NULL REFERENCES wbs(id),
    cost_code_id UUID NOT NULL REFERENCES cost_codes(id),
    budget_line_id UUID NOT NULL REFERENCES budget_lines(id),
    title VARCHAR(200) NOT NULL,
    description TEXT,
    priority VARCHAR(20) NOT NULL DEFAULT 'normal'
        CHECK (priority IN ('low', 'normal', 'high', 'urgent')),
    required_date DATE,
    estimated_value NUMERIC(15,2) NOT NULL DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'budget_checked', 'approved',
            'rejected', 'in_procurement', 'completed', 'cancelled')),
    budget_check_passed BOOLEAN,
    budget_check_at TIMESTAMPTZ,
    submitted_by UUID REFERENCES users(id),
    submitted_at TIMESTAMPTZ,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE pr_line_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pr_id UUID NOT NULL REFERENCES purchase_requests(id) ON DELETE CASCADE,
    item_code VARCHAR(50),
    description TEXT NOT NULL,
    specification TEXT,
    quantity NUMERIC(12,2) NOT NULL,
    unit VARCHAR(50) NOT NULL,
    estimated_unit_price NUMERIC(15,2),
    estimated_total NUMERIC(15,2),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_purchase_requests_project_id ON purchase_requests(project_id);
CREATE INDEX idx_purchase_requests_wbs_id ON purchase_requests(wbs_id);
CREATE INDEX idx_purchase_requests_cost_code_id ON purchase_requests(cost_code_id);
CREATE INDEX idx_purchase_requests_budget_line_id ON purchase_requests(budget_line_id);
CREATE INDEX idx_purchase_requests_status ON purchase_requests(status);
CREATE INDEX idx_purchase_requests_created_by ON purchase_requests(created_by);
CREATE INDEX idx_pr_line_items_pr_id ON pr_line_items(pr_id);
