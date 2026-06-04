-- Migration 027: Finance, ERP, Tax, and Payment Integration

CREATE TABLE finance_tax_codes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(40) NOT NULL UNIQUE,
    description VARCHAR(220) NOT NULL,
    tax_rate NUMERIC(7,4) NOT NULL DEFAULT 0,
    withholding_rate NUMERIC(7,4) NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE finance_tolerance_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tolerance_type VARCHAR(40) NOT NULL UNIQUE
        CHECK (tolerance_type IN ('quantity', 'price', 'tax', 'freight', 'retention', 'progress_claim')),
    percent_tolerance NUMERIC(7,4) NOT NULL DEFAULT 0,
    amount_tolerance NUMERIC(15,2) NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    updated_by UUID REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE invoice_accounting_distributions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    line_number INT NOT NULL,
    gl_account VARCHAR(80) NOT NULL,
    cost_center VARCHAR(80),
    wbs_id UUID REFERENCES wbs(id),
    cost_code_id UUID REFERENCES cost_codes(id),
    amount NUMERIC(15,2) NOT NULL,
    distribution_percent NUMERIC(7,4) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(invoice_id, line_number)
);

CREATE TABLE invoice_tax_details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    tax_code_id UUID NOT NULL REFERENCES finance_tax_codes(id),
    taxable_amount NUMERIC(15,2) NOT NULL,
    tax_amount NUMERIC(15,2) NOT NULL,
    withholding_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE invoice_adjustment_notes (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    note_number VARCHAR(100) NOT NULL,
    note_type VARCHAR(20) NOT NULL CHECK (note_type IN ('credit', 'debit')),
    reason TEXT NOT NULL,
    amount NUMERIC(15,2) NOT NULL,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(invoice_id, note_number)
);

CREATE TABLE ap_postings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_id UUID NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    idempotency_key VARCHAR(160) NOT NULL UNIQUE,
    erp_document_number VARCHAR(120),
    posting_status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (posting_status IN ('pending', 'posted', 'failed', 'retrying', 'cancelled')),
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    error_message TEXT,
    posted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE payment_proposals (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    proposal_number VARCHAR(80) NOT NULL UNIQUE,
    vendor_id UUID REFERENCES vendors(id),
    due_on_or_before DATE NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'approved', 'cancelled', 'converted')),
    total_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE payment_proposal_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    proposal_id UUID NOT NULL REFERENCES payment_proposals(id) ON DELETE CASCADE,
    invoice_id UUID NOT NULL REFERENCES invoices(id),
    amount NUMERIC(15,2) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'proposed'
        CHECK (status IN ('proposed', 'approved', 'removed', 'paid')),
    UNIQUE(proposal_id, invoice_id)
);

CREATE TABLE payment_runs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    run_number VARCHAR(80) NOT NULL UNIQUE,
    proposal_id UUID REFERENCES payment_proposals(id),
    status VARCHAR(30) NOT NULL DEFAULT 'created'
        CHECK (status IN ('created', 'sent_to_bank', 'completed', 'failed', 'cancelled')),
    bank_reference VARCHAR(120),
    total_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE TABLE payment_remittances (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    payment_run_id UUID NOT NULL REFERENCES payment_runs(id) ON DELETE CASCADE,
    invoice_id UUID NOT NULL REFERENCES invoices(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    amount NUMERIC(15,2) NOT NULL,
    remittance_reference VARCHAR(120) NOT NULL,
    visible_to_supplier BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(payment_run_id, invoice_id)
);

CREATE TABLE finance_integration_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type VARCHAR(80) NOT NULL,
    object_type VARCHAR(40) NOT NULL,
    object_id UUID NOT NULL,
    idempotency_key VARCHAR(160) NOT NULL UNIQUE,
    status VARCHAR(30) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'sent', 'failed', 'retrying', 'reconciled')),
    attempts INT NOT NULL DEFAULT 0,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    last_error TEXT,
    next_retry_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_invoice_accounting_distributions_invoice ON invoice_accounting_distributions(invoice_id);
CREATE INDEX idx_invoice_tax_details_invoice ON invoice_tax_details(invoice_id);
CREATE INDEX idx_ap_postings_invoice ON ap_postings(invoice_id, posting_status);
CREATE INDEX idx_payment_proposals_status ON payment_proposals(status);
CREATE INDEX idx_payment_runs_status ON payment_runs(status);
CREATE INDEX idx_payment_remittances_vendor ON payment_remittances(vendor_id, created_at DESC);
CREATE INDEX idx_finance_integration_events_status ON finance_integration_events(status, next_retry_at);

INSERT INTO finance_tax_codes (code, description, tax_rate, withholding_rate) VALUES
('VAT11', 'VAT 11%', 11, 0),
('WHT23', 'Withholding Article 23', 0, 2),
('NONVAT', 'Non VAT', 0, 0)
ON CONFLICT (code) DO NOTHING;

INSERT INTO finance_tolerance_configs (tolerance_type, percent_tolerance, amount_tolerance) VALUES
('quantity', 0, 0),
('price', 0, 0),
('tax', 1, 10000),
('freight', 2, 50000),
('retention', 0, 0),
('progress_claim', 0, 0)
ON CONFLICT (tolerance_type) DO NOTHING;
