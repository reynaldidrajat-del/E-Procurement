-- Migration 041: WBS-level Budget Transfers
-- Supports budget reallocation between WBS allocations within the same project.

CREATE TABLE wbs_budget_transfers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    transfer_number VARCHAR(30) NOT NULL UNIQUE,
    source_wbs_id UUID NOT NULL REFERENCES wbs(id) ON DELETE RESTRICT,
    dest_wbs_id UUID NOT NULL REFERENCES wbs(id) ON DELETE RESTRICT,
    amount NUMERIC(18,2) NOT NULL CHECK (amount > 0),
    reason TEXT NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'approved'
        CHECK (status IN ('approved', 'pending', 'rejected')),
    requested_by UUID NOT NULL REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wbs_budget_transfers_project ON wbs_budget_transfers(project_id);
CREATE INDEX idx_wbs_budget_transfers_source ON wbs_budget_transfers(source_wbs_id);
CREATE INDEX idx_wbs_budget_transfers_dest ON wbs_budget_transfers(dest_wbs_id);
