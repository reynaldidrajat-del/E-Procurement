-- Migration 007: RFQs, RFQ Items, RFQ Vendors
-- Requirements: 7.1-7.10

CREATE TABLE rfqs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_number VARCHAR(50) NOT NULL UNIQUE,
    project_id UUID NOT NULL REFERENCES projects(id),
    wbs_id UUID NOT NULL REFERENCES wbs(id),
    cost_code_id UUID NOT NULL REFERENCES cost_codes(id),
    package_id UUID REFERENCES procurement_packages(id),
    pr_id UUID REFERENCES purchase_requests(id),
    title VARCHAR(200) NOT NULL,
    level INT NOT NULL CHECK (level BETWEEN 0 AND 5),
    procurement_route VARCHAR(50) NOT NULL
        CHECK (procurement_route IN ('simple_rfq', 'competitive_rfq',
            'technical_commercial_rfq', 'formal_tender',
            'two_envelope_tender', 'direct_appointment', 'emergency_purchase')),
    scope_of_work TEXT NOT NULL,
    submission_deadline TIMESTAMPTZ NOT NULL,
    bid_validity_days INT NOT NULL CHECK (bid_validity_days >= 14),
    payment_terms TEXT,
    evaluation_method VARCHAR(50) NOT NULL,
    technical_weight INT NOT NULL CHECK (technical_weight BETWEEN 0 AND 100),
    commercial_weight INT NOT NULL CHECK (commercial_weight BETWEEN 0 AND 100),
    clarification_deadline TIMESTAMPTZ,
    sealed_bidding BOOLEAN NOT NULL DEFAULT false,
    bid_opening_time TIMESTAMPTZ,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'published', 'clarification', 'closed',
            'evaluation', 'awarded', 'cancelled')),
    direct_appointment_justification TEXT,
    min_vendors_required INT NOT NULL DEFAULT 2,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_weights_sum CHECK (technical_weight + commercial_weight = 100)
);

-- RFQ Items
CREATE TABLE rfq_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id) ON DELETE CASCADE,
    item_code VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(100),
    specification TEXT,
    drawing_reference VARCHAR(200),
    quantity NUMERIC(12,2) NOT NULL,
    unit VARCHAR(50) NOT NULL,
    required_delivery_date DATE,
    location TEXT,
    inclusions TEXT,
    exclusions TEXT,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- RFQ Vendor invitations
CREATE TABLE rfq_vendors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id) ON DELETE CASCADE,
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    invited_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    acknowledged_at TIMESTAMPTZ,
    status VARCHAR(20) NOT NULL DEFAULT 'invited'
        CHECK (status IN ('invited', 'acknowledged', 'declined', 'submitted')),
    UNIQUE(rfq_id, vendor_id)
);

-- Indexes
CREATE INDEX idx_rfqs_project_id ON rfqs(project_id);
CREATE INDEX idx_rfqs_wbs_id ON rfqs(wbs_id);
CREATE INDEX idx_rfqs_cost_code_id ON rfqs(cost_code_id);
CREATE INDEX idx_rfqs_package_id ON rfqs(package_id);
CREATE INDEX idx_rfqs_pr_id ON rfqs(pr_id);
CREATE INDEX idx_rfqs_status ON rfqs(status);
CREATE INDEX idx_rfqs_created_by ON rfqs(created_by);
CREATE INDEX idx_rfqs_submission_deadline ON rfqs(submission_deadline);
CREATE INDEX idx_rfq_items_rfq_id ON rfq_items(rfq_id);
CREATE INDEX idx_rfq_vendors_rfq_id ON rfq_vendors(rfq_id);
CREATE INDEX idx_rfq_vendors_vendor_id ON rfq_vendors(vendor_id);
