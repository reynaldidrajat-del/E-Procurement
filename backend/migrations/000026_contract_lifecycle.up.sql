-- Migration 026: Contract Lifecycle Management

CREATE TABLE contract_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(80) NOT NULL UNIQUE,
    name VARCHAR(180) NOT NULL,
    procurement_route VARCHAR(80) NOT NULL,
    category VARCHAR(120) NOT NULL,
    contract_type VARCHAR(80) NOT NULL,
    content_template TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contract_clause_library (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    clause_code VARCHAR(80) NOT NULL UNIQUE,
    title VARCHAR(180) NOT NULL,
    clause_type VARCHAR(80) NOT NULL,
    risk_level VARCHAR(20) NOT NULL CHECK (risk_level IN ('low', 'medium', 'high', 'restricted')),
    body TEXT NOT NULL,
    requires_legal_review BOOLEAN NOT NULL DEFAULT false,
    approval_history JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contract_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    award_reference VARCHAR(120) NOT NULL,
    rfq_id UUID REFERENCES rfqs(id),
    sourcing_event_id UUID REFERENCES sourcing_events(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    project_id UUID NOT NULL REFERENCES projects(id),
    requested_by UUID NOT NULL REFERENCES users(id),
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'legal_review', 'approved', 'converted', 'cancelled')),
    scope_summary TEXT NOT NULL,
    estimated_value NUMERIC(15,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contract_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID REFERENCES contracts(id) ON DELETE CASCADE,
    contract_request_id UUID REFERENCES contract_requests(id) ON DELETE CASCADE,
    title VARCHAR(220) NOT NULL,
    document_type VARCHAR(60) NOT NULL CHECK (document_type IN ('draft_contract', 'final_contract', 'amendment', 'appendix', 'notice')),
    version INT NOT NULL DEFAULT 1,
    content TEXT NOT NULL,
    file_id UUID,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'review', 'changes_requested', 'approved', 'signature_requested', 'signed', 'void')),
    generated_from_template_id UUID REFERENCES contract_templates(id),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (contract_id IS NOT NULL OR contract_request_id IS NOT NULL),
    UNIQUE (contract_id, title, version),
    UNIQUE (contract_request_id, title, version)
);

CREATE TABLE contract_document_reviews (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID NOT NULL REFERENCES contract_documents(id) ON DELETE CASCADE,
    reviewer_id UUID NOT NULL REFERENCES users(id),
    review_status VARCHAR(30) NOT NULL CHECK (review_status IN ('pending', 'approved', 'changes_requested')),
    comments TEXT,
    redline TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contract_signature_requests (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    document_id UUID NOT NULL REFERENCES contract_documents(id) ON DELETE CASCADE,
    provider VARCHAR(80) NOT NULL,
    external_envelope_id VARCHAR(180) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'requested'
        CHECK (status IN ('requested', 'sent', 'signed', 'declined', 'expired', 'cancelled')),
    requested_by UUID NOT NULL REFERENCES users(id),
    requested_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    signed_at TIMESTAMPTZ
);

CREATE TABLE contract_obligations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    obligation_type VARCHAR(80) NOT NULL,
    title VARCHAR(220) NOT NULL,
    owner_user_id UUID REFERENCES users(id),
    due_date DATE NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'in_progress', 'completed', 'overdue', 'waived')),
    evidence_file_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contract_guarantees (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    guarantee_type VARCHAR(60) NOT NULL CHECK (guarantee_type IN ('insurance', 'performance_bond', 'advance_payment_bond', 'retention_bond')),
    provider_name VARCHAR(180) NOT NULL,
    reference_number VARCHAR(120) NOT NULL,
    amount NUMERIC(15,2) NOT NULL,
    expiry_date DATE NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'expired', 'released', 'claimed')),
    file_id UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contract_compliance_checks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    object_type VARCHAR(30) NOT NULL CHECK (object_type IN ('pr', 'po', 'invoice')),
    object_id UUID NOT NULL,
    status VARCHAR(30) NOT NULL CHECK (status IN ('passed', 'warning', 'failed')),
    checks JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE contract_variation_impact_assessments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    variation_order_id UUID NOT NULL REFERENCES variation_orders(id) ON DELETE CASCADE,
    contract_id UUID NOT NULL REFERENCES contracts(id) ON DELETE CASCADE,
    budget_impact NUMERIC(15,2) NOT NULL,
    schedule_impact_days INT NOT NULL DEFAULT 0,
    cumulative_vo_percentage NUMERIC(7,2) NOT NULL,
    approval_threshold VARCHAR(40) NOT NULL,
    risk_level VARCHAR(20) NOT NULL CHECK (risk_level IN ('low', 'medium', 'high')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_contract_requests_status ON contract_requests(status);
CREATE INDEX idx_contract_requests_vendor ON contract_requests(vendor_id);
CREATE INDEX idx_contract_documents_contract ON contract_documents(contract_id, status);
CREATE INDEX idx_contract_document_reviews_document ON contract_document_reviews(document_id);
CREATE INDEX idx_contract_obligations_contract ON contract_obligations(contract_id, status, due_date);
CREATE INDEX idx_contract_guarantees_contract ON contract_guarantees(contract_id, expiry_date);
CREATE INDEX idx_contract_compliance_object ON contract_compliance_checks(object_type, object_id);

INSERT INTO contract_templates (code, name, procurement_route, category, contract_type, content_template) VALUES
('WORKS-LUMP-SUM', 'Works Lump Sum Contract', 'formal_tender', 'construction', 'works', 'Contract {{contract_id}} for {{title}} generated on {{date}}. Scope, price, milestone, bond, insurance, variation, and termination clauses apply.'),
('SERVICES-SOW', 'Services Statement of Work', 'competitive_rfq', 'services', 'services', 'Statement of Work {{contract_id}} for {{title}} generated on {{date}}. Service levels, deliverables, acceptance, and payment milestones apply.'),
('SUPPLY-STANDARD', 'Supply Standard Terms', 'simple_rfq', 'materials', 'supply', 'Supply contract {{contract_id}} for {{title}} generated on {{date}}. Delivery, inspection, warranty, and invoice matching terms apply.')
ON CONFLICT (code) DO NOTHING;

INSERT INTO contract_clause_library (clause_code, title, clause_type, risk_level, body, requires_legal_review) VALUES
('INSURANCE-BASE', 'Insurance Requirements', 'insurance', 'medium', 'Supplier must maintain insurance coverage required by the contract and submit valid evidence before commencement.', true),
('VO-CONTROL', 'Variation Order Control', 'variation', 'high', 'No variation is valid unless approved through the authorized variation order workflow with budget and schedule impact assessment.', true),
('RENEWAL-NOTICE', 'Renewal and Expiry Notice', 'renewal', 'medium', 'Contract owner must review renewal or close-out action before the contract expiry notice window.', false),
('COMPLIANCE-BUYING', 'Buying Compliance', 'compliance', 'high', 'Purchase requests, purchase orders, and invoices must match contract supplier, validity, price, and milestone terms.', true)
ON CONFLICT (clause_code) DO NOTHING;
