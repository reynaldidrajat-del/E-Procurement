-- Migration 010: Approval Matrix, Approval Matrix Steps, Approval Requests, Approval Steps
-- Requirements: 11.1-11.5

-- Approval Matrix (Delegation of Authority)
CREATE TABLE approval_matrix (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_type VARCHAR(50) NOT NULL,
    min_value NUMERIC(15,2),
    max_value NUMERIC(15,2),
    risk_level VARCHAR(20),
    procurement_route VARCHAR(50),
    project_id UUID REFERENCES projects(id),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Approval Matrix Steps
CREATE TABLE approval_matrix_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    matrix_id UUID NOT NULL REFERENCES approval_matrix(id) ON DELETE CASCADE,
    step_order INT NOT NULL CHECK (step_order BETWEEN 1 AND 10),
    approver_role_id UUID NOT NULL REFERENCES roles(id),
    sla_hours INT NOT NULL DEFAULT 48 CHECK (sla_hours BETWEEN 1 AND 168),
    UNIQUE(matrix_id, step_order)
);

-- Approval Requests
CREATE TABLE approval_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    object_type VARCHAR(50) NOT NULL,
    object_id UUID NOT NULL,
    matrix_id UUID NOT NULL REFERENCES approval_matrix(id),
    status VARCHAR(20) NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'in_review', 'need_revision',
            'approved', 'rejected', 'cancelled', 'expired', 'escalated')),
    submitted_by UUID NOT NULL REFERENCES users(id),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Approval Steps (actual execution)
CREATE TABLE approval_steps (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_id UUID NOT NULL REFERENCES approval_requests(id) ON DELETE CASCADE,
    step_order INT NOT NULL,
    approver_role_id UUID NOT NULL REFERENCES roles(id),
    approver_id UUID REFERENCES users(id),
    delegate_id UUID REFERENCES users(id),
    decision VARCHAR(20) CHECK (decision IN ('approved', 'rejected', 'revision_requested')),
    remarks TEXT,
    sla_deadline TIMESTAMPTZ NOT NULL,
    decided_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_approval_matrix_object_type ON approval_matrix(object_type);
CREATE INDEX idx_approval_matrix_project_id ON approval_matrix(project_id);
CREATE INDEX idx_approval_matrix_steps_matrix_id ON approval_matrix_steps(matrix_id);
CREATE INDEX idx_approval_requests_object ON approval_requests(object_type, object_id);
CREATE INDEX idx_approval_requests_status ON approval_requests(status);
CREATE INDEX idx_approval_requests_submitted_by ON approval_requests(submitted_by);
CREATE INDEX idx_approval_steps_request_id ON approval_steps(request_id);
CREATE INDEX idx_approval_steps_approver_id ON approval_steps(approver_id);
CREATE INDEX idx_approval_steps_sla_deadline ON approval_steps(sla_deadline);
