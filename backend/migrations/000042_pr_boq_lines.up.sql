-- PR BOQ Lines: stores the BOQ line selections made during PR creation.
-- Links purchase requests to specific BOQ lines with the quantity to procure.
CREATE TABLE IF NOT EXISTS pr_boq_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    pr_id UUID NOT NULL REFERENCES purchase_requests(id) ON DELETE CASCADE,
    wbs_id UUID NOT NULL REFERENCES wbs(id) ON DELETE CASCADE,
    boq_line_id UUID NOT NULL REFERENCES boq_lines(id) ON DELETE CASCADE,
    quantity NUMERIC(18,4) NOT NULL CHECK (quantity > 0),
    unit_price NUMERIC(18,2) NOT NULL CHECK (unit_price >= 0),
    total NUMERIC(18,2) NOT NULL CHECK (total >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_pr_boq_lines_pr ON pr_boq_lines(pr_id);
CREATE INDEX idx_pr_boq_lines_boq ON pr_boq_lines(boq_line_id);
