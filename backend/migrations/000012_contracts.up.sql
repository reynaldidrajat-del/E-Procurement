-- Migration 012: Contracts, Contract Milestones, Variation Orders
-- Requirements: 13.1-13.6

-- Contracts
CREATE TABLE contracts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_number VARCHAR(50) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    project_id UUID NOT NULL REFERENCES projects(id),
    scope TEXT NOT NULL,
    original_value NUMERIC(15,2) NOT NULL,
    current_value NUMERIC(15,2) NOT NULL,
    contract_type VARCHAR(50) NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    revised_end_date DATE,
    payment_terms TEXT,
    retention_percentage NUMERIC(5,2) DEFAULT 0,
    liquidated_damages_rate NUMERIC(5,2),
    defect_liability_days INT,
    insurance_requirements TEXT,
    performance_bond_percentage NUMERIC(5,2),
    advance_payment_bond_percentage NUMERIC(5,2),
    change_order_rules TEXT,
    termination_clause TEXT,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'pending_legal', 'issued', 'active',
            'completed', 'terminated', 'suspended')),
    legal_reviewer_id UUID REFERENCES users(id),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Contract Milestones
CREATE TABLE contract_milestones (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    due_date DATE NOT NULL,
    deliverable TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'in_progress', 'completed', 'overdue')),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Variation Orders
CREATE TABLE variation_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vo_number VARCHAR(50) NOT NULL UNIQUE,
    contract_id UUID NOT NULL REFERENCES contracts(id),
    reason TEXT NOT NULL,
    scope_change TEXT NOT NULL,
    quantity_change NUMERIC(12,2),
    price_change NUMERIC(15,2) NOT NULL,
    schedule_impact_days INT DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'rejected')),
    rejection_reason TEXT,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_contracts_vendor_id ON contracts(vendor_id);
CREATE INDEX idx_contracts_project_id ON contracts(project_id);
CREATE INDEX idx_contracts_status ON contracts(status);
CREATE INDEX idx_contracts_created_by ON contracts(created_by);
CREATE INDEX idx_contract_milestones_contract_id ON contract_milestones(contract_id);
CREATE INDEX idx_contract_milestones_status ON contract_milestones(status);
CREATE INDEX idx_contract_milestones_due_date ON contract_milestones(due_date);
CREATE INDEX idx_variation_orders_contract_id ON variation_orders(contract_id);
CREATE INDEX idx_variation_orders_status ON variation_orders(status);
