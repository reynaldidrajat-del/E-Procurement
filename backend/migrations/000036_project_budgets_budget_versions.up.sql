-- Migration 036: Project Budgets and Budget Versions
-- Requirements: 2.1, 2.2, 2.5, 9.1, 9.2

-- Project Budgets (versioned top-level budget for a project)
CREATE TABLE project_budgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    total_amount NUMERIC(18,2) NOT NULL CHECK (total_amount > 0),
    currency VARCHAR(3) NOT NULL DEFAULT 'IDR',
    version INT NOT NULL DEFAULT 1,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'active', 'revised')),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, version)
);

-- Budget Version History
CREATE TABLE budget_versions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    version_number INT NOT NULL,
    previous_total NUMERIC(18,2) NOT NULL,
    new_total NUMERIC(18,2) NOT NULL,
    increase_amount NUMERIC(18,2) NOT NULL,
    committed_at_change NUMERIC(18,2) NOT NULL DEFAULT 0,
    spent_at_change NUMERIC(18,2) NOT NULL DEFAULT 0,
    remaining_at_change NUMERIC(18,2) NOT NULL,
    change_reason TEXT NOT NULL,
    approved_by UUID REFERENCES users(id),
    effective_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (project_id, version_number)
);

-- Indexes for efficient lookups
CREATE INDEX idx_project_budgets_project_id ON project_budgets(project_id);
CREATE INDEX idx_project_budgets_status ON project_budgets(status);
CREATE INDEX idx_budget_versions_project_id ON budget_versions(project_id);
