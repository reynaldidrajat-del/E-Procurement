-- Migration 002: Projects, WBS, Cost Codes, Budget Lines
-- Requirements: 2.1-2.9

-- Projects
CREATE TABLE projects (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_code VARCHAR(20) NOT NULL UNIQUE,
    name VARCHAR(100) NOT NULL,
    location TEXT,
    start_date DATE,
    end_date DATE,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'active', 'on_hold', 'completed', 'cancelled')),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- WBS (hierarchical)
CREATE TABLE wbs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    parent_id UUID REFERENCES wbs(id),
    code VARCHAR(50) NOT NULL,
    name VARCHAR(200) NOT NULL,
    level INT NOT NULL CHECK (level BETWEEN 1 AND 5),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, code)
);

-- Cost codes
CREATE TABLE cost_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    code VARCHAR(50) NOT NULL,
    name VARCHAR(200) NOT NULL,
    category VARCHAR(100) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, code)
);

-- Budget lines
CREATE TABLE budget_lines (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    wbs_id UUID NOT NULL REFERENCES wbs(id),
    cost_code_id UUID NOT NULL REFERENCES cost_codes(id),
    original_budget NUMERIC(15,2) NOT NULL DEFAULT 0,
    approved_budget NUMERIC(15,2) NOT NULL DEFAULT 0,
    revised_budget NUMERIC(15,2) NOT NULL DEFAULT 0,
    committed_cost NUMERIC(15,2) NOT NULL DEFAULT 0,
    actual_cost NUMERIC(15,2) NOT NULL DEFAULT 0,
    forecast_final_cost NUMERIC(15,2) NOT NULL DEFAULT 0,
    is_locked BOOLEAN NOT NULL DEFAULT false,
    locked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(project_id, wbs_id, cost_code_id)
);

-- Indexes
CREATE INDEX idx_projects_status ON projects(status);
CREATE INDEX idx_projects_created_by ON projects(created_by);
CREATE INDEX idx_wbs_project_id ON wbs(project_id);
CREATE INDEX idx_wbs_parent_id ON wbs(parent_id);
CREATE INDEX idx_cost_codes_project_id ON cost_codes(project_id);
CREATE INDEX idx_budget_lines_project_id ON budget_lines(project_id);
CREATE INDEX idx_budget_lines_wbs_id ON budget_lines(wbs_id);
CREATE INDEX idx_budget_lines_cost_code_id ON budget_lines(cost_code_id);
