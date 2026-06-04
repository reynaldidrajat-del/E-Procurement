-- Migration 021: Budget Transfers & Enhancements
-- Supports budget reallocation between cost codes/WBS items

-- Budget transfer requests
CREATE TABLE budget_transfers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    transfer_number VARCHAR(30) NOT NULL UNIQUE,
    description TEXT NOT NULL,
    reason TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'rejected', 'cancelled')),
    total_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    requested_by UUID NOT NULL REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejected_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Budget transfer line items (from → to)
CREATE TABLE budget_transfer_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    transfer_id UUID NOT NULL REFERENCES budget_transfers(id) ON DELETE CASCADE,
    from_budget_line_id UUID NOT NULL REFERENCES budget_lines(id),
    to_budget_line_id UUID NOT NULL REFERENCES budget_lines(id),
    amount NUMERIC(15,2) NOT NULL CHECK (amount > 0),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Add contingency and unbudgeted tracking to budget_lines
ALTER TABLE budget_lines ADD COLUMN IF NOT EXISTS is_contingency BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE budget_lines ADD COLUMN IF NOT EXISTS is_unbudgeted BOOLEAN NOT NULL DEFAULT false;
ALTER TABLE budget_lines ADD COLUMN IF NOT EXISTS notes TEXT;

-- Add total_budget field to projects for quick overview
ALTER TABLE projects ADD COLUMN IF NOT EXISTS total_budget NUMERIC(15,2) NOT NULL DEFAULT 0;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS contingency_percentage NUMERIC(5,2) NOT NULL DEFAULT 0;
ALTER TABLE projects ADD COLUMN IF NOT EXISTS currency VARCHAR(3) NOT NULL DEFAULT 'IDR';

-- Indexes
CREATE INDEX idx_budget_transfers_project_id ON budget_transfers(project_id);
CREATE INDEX idx_budget_transfers_status ON budget_transfers(status);
CREATE INDEX idx_budget_transfer_items_transfer_id ON budget_transfer_items(transfer_id);
CREATE INDEX idx_budget_transfer_items_from ON budget_transfer_items(from_budget_line_id);
CREATE INDEX idx_budget_transfer_items_to ON budget_transfer_items(to_budget_line_id);
