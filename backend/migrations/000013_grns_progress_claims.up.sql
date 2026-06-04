-- Migration 013: GRNs, GRN Line Items, Progress Claims
-- Requirements: 14.1-14.7

-- Goods Receipt Notes
CREATE TABLE grns (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    grn_number VARCHAR(50) NOT NULL,
    po_id UUID NOT NULL REFERENCES purchase_orders(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    project_id UUID NOT NULL REFERENCES projects(id),
    received_date DATE NOT NULL,
    receiver_id UUID NOT NULL REFERENCES users(id),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, grn_number)
);

-- GRN Line Items
CREATE TABLE grn_line_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    grn_id UUID NOT NULL REFERENCES grns(id) ON DELETE CASCADE,
    po_line_item_id UUID NOT NULL REFERENCES po_line_items(id),
    ordered_quantity NUMERIC(12,2) NOT NULL,
    received_quantity NUMERIC(12,2) NOT NULL,
    accepted_quantity NUMERIC(12,2) NOT NULL,
    rejected_quantity NUMERIC(12,2) NOT NULL DEFAULT 0,
    quality_status VARCHAR(30) NOT NULL
        CHECK (quality_status IN ('accepted', 'accepted_with_deviation',
            'rejected', 'pending_inspection')),
    rejection_note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Progress Claims
CREATE TABLE progress_claims (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    claim_number VARCHAR(50) NOT NULL,
    contract_id UUID NOT NULL REFERENCES contracts(id),
    period_start DATE NOT NULL,
    period_end DATE NOT NULL,
    claimed_progress NUMERIC(5,2) NOT NULL CHECK (claimed_progress BETWEEN 0 AND 100),
    previous_cumulative NUMERIC(5,2) NOT NULL DEFAULT 0,
    current_progress NUMERIC(5,2) NOT NULL,
    cumulative_progress NUMERIC(5,2) NOT NULL CHECK (cumulative_progress <= 100),
    retention_percentage NUMERIC(5,2) NOT NULL,
    deductions JSONB DEFAULT '[]',
    status VARCHAR(30) NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'qs_verified', 'approved', 'rejected')),
    qs_verified_by UUID REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(contract_id, claim_number)
);

-- Indexes
CREATE INDEX idx_grns_po_id ON grns(po_id);
CREATE INDEX idx_grns_vendor_id ON grns(vendor_id);
CREATE INDEX idx_grns_project_id ON grns(project_id);
CREATE INDEX idx_grns_receiver_id ON grns(receiver_id);
CREATE INDEX idx_grn_line_items_grn_id ON grn_line_items(grn_id);
CREATE INDEX idx_grn_line_items_po_line_item_id ON grn_line_items(po_line_item_id);
CREATE INDEX idx_progress_claims_contract_id ON progress_claims(contract_id);
CREATE INDEX idx_progress_claims_status ON progress_claims(status);
