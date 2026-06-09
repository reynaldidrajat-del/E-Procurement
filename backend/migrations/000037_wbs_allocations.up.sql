-- Migration 037: WBS Budget Allocations
-- Requirements: 3.1, 3.4
-- Tracks per-WBS budget allocation, committed, and spent amounts

CREATE TABLE wbs_allocations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    wbs_id UUID NOT NULL REFERENCES wbs(id) ON DELETE CASCADE,
    allocated_budget NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (allocated_budget >= 0),
    committed_amount NUMERIC(18,2) NOT NULL DEFAULT 0,
    spent_amount NUMERIC(18,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, wbs_id)
);

CREATE INDEX idx_wbs_allocations_project_id ON wbs_allocations(project_id);
CREATE INDEX idx_wbs_allocations_wbs_id ON wbs_allocations(wbs_id);
