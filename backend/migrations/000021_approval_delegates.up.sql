-- Migration 021: Approval delegates

CREATE TABLE approval_delegates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    delegate_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id UUID NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    start_date DATE NOT NULL,
    end_date DATE,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT approval_delegates_date_order CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX idx_approval_delegates_user_id ON approval_delegates(user_id);
CREATE INDEX idx_approval_delegates_delegate_user_id ON approval_delegates(delegate_user_id);
CREATE INDEX idx_approval_delegates_role_id ON approval_delegates(role_id);
CREATE INDEX idx_approval_delegates_active_window ON approval_delegates(delegate_user_id, role_id, is_active, start_date, end_date);
