-- Migration 000040: PR Addendum Lines
-- Requirements: 6.1, 6.2, 6.3
-- Supports addendum additions and reductions during PR creation

CREATE TABLE pr_addendum_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pr_id UUID NOT NULL REFERENCES purchase_requests(id) ON DELETE CASCADE,
    boq_line_id UUID REFERENCES boq_lines(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('addition', 'reduction')),
    item_description TEXT NOT NULL,
    original_quantity NUMERIC(18,4),
    adjusted_quantity NUMERIC(18,4) NOT NULL,
    original_unit_price NUMERIC(18,2),
    adjusted_unit_price NUMERIC(18,2) NOT NULL,
    original_value NUMERIC(18,2),
    adjusted_value NUMERIC(18,2) NOT NULL,
    reason TEXT NOT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pr_addendum_pr ON pr_addendum_lines(pr_id);
