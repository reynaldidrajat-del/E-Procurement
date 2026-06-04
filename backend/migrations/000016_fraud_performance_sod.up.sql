-- Migration 016: Fraud Flags, Performance Reviews, SOD Actions
-- Requirements: 16.1-16.5, 18.1-18.5, 26.1-26.5

-- Fraud Flags
CREATE TABLE fraud_flags (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flag_type VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('low', 'medium', 'high', 'critical')),
    object_type VARCHAR(100) NOT NULL,
    object_id UUID NOT NULL,
    vendor_id UUID REFERENCES vendors(id),
    description TEXT NOT NULL,
    evidence JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'open'
        CHECK (status IN ('open', 'investigating', 'resolved', 'dismissed')),
    detected_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES users(id)
);

-- Performance Reviews
CREATE TABLE performance_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    po_id UUID REFERENCES purchase_orders(id),
    contract_id UUID REFERENCES contracts(id),
    reviewer_id UUID NOT NULL REFERENCES users(id),
    delivery_timeliness INT NOT NULL CHECK (delivery_timeliness BETWEEN 1 AND 5),
    quality_compliance INT NOT NULL CHECK (quality_compliance BETWEEN 1 AND 5),
    document_completeness INT NOT NULL CHECK (document_completeness BETWEEN 1 AND 5),
    communication INT NOT NULL CHECK (communication BETWEEN 1 AND 5),
    hse_compliance INT NOT NULL CHECK (hse_compliance BETWEEN 1 AND 5),
    claim_dispute_history INT NOT NULL CHECK (claim_dispute_history BETWEEN 1 AND 5),
    overall_score NUMERIC(3,2) NOT NULL,
    remarks TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'submitted', 'overdue')),
    triggered_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    submitted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Segregation of Duties tracking
CREATE TABLE sod_actions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id),
    action_type VARCHAR(100) NOT NULL,
    object_type VARCHAR(100) NOT NULL,
    object_id UUID NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(user_id, action_type, object_type, object_id)
);

-- Indexes
CREATE INDEX idx_fraud_flags_object ON fraud_flags(object_type, object_id);
CREATE INDEX idx_fraud_flags_vendor_id ON fraud_flags(vendor_id);
CREATE INDEX idx_fraud_flags_status ON fraud_flags(status);
CREATE INDEX idx_fraud_flags_severity ON fraud_flags(severity);
CREATE INDEX idx_fraud_flags_detected_at ON fraud_flags(detected_at);
CREATE INDEX idx_performance_reviews_vendor_id ON performance_reviews(vendor_id);
CREATE INDEX idx_performance_reviews_po_id ON performance_reviews(po_id);
CREATE INDEX idx_performance_reviews_contract_id ON performance_reviews(contract_id);
CREATE INDEX idx_performance_reviews_reviewer_id ON performance_reviews(reviewer_id);
CREATE INDEX idx_performance_reviews_status ON performance_reviews(status);
CREATE INDEX idx_sod_actions_user_id ON sod_actions(user_id);
CREATE INDEX idx_sod_actions_object ON sod_actions(object_type, object_id);
