-- Create budget_increase_requests table for tracking overbudget increase requests
-- Requirements: 8.2, 8.3

CREATE TABLE budget_increase_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id UUID NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
    requested_amount NUMERIC(18,2) NOT NULL CHECK (requested_amount > 0),
    justification TEXT NOT NULL,
    supporting_documents JSONB DEFAULT '[]',
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'rejected')),
    requested_by UUID NOT NULL REFERENCES users(id),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejected_reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_budget_increase_requests_project_id ON budget_increase_requests(project_id);
CREATE INDEX idx_budget_increase_requests_status ON budget_increase_requests(status);
CREATE INDEX idx_budget_increase_requests_requested_by ON budget_increase_requests(requested_by);
