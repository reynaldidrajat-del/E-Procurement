-- BOQ Lines: detailed line items within a WBS for Bill of Quantities
-- Requirements: 4.1, 4.2, 5.6

CREATE TABLE boq_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    wbs_id UUID NOT NULL REFERENCES wbs(id) ON DELETE CASCADE,
    item_description TEXT NOT NULL,
    category VARCHAR(50) NOT NULL CHECK (category IN ('labor', 'material', 'equipment', 'subcontract', 'other')),
    quantity NUMERIC(18,4) NOT NULL CHECK (quantity > 0),
    unit VARCHAR(20) NOT NULL,
    unit_price NUMERIC(18,2) NOT NULL CHECK (unit_price >= 0),
    total_price NUMERIC(18,2) GENERATED ALWAYS AS (quantity * unit_price) STORED,
    procured_quantity NUMERIC(18,4) NOT NULL DEFAULT 0,
    remaining_quantity NUMERIC(18,4) GENERATED ALWAYS AS (quantity - procured_quantity) STORED,
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'consumed', 'cancelled')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_boq_lines_wbs ON boq_lines(wbs_id);
CREATE INDEX idx_boq_lines_project ON boq_lines(project_id);
