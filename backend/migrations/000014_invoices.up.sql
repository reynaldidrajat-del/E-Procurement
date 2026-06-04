-- Migration 014: Invoices
-- Requirements: 15.1-15.9

CREATE TABLE invoices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    invoice_number VARCHAR(100) NOT NULL,
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    po_id UUID REFERENCES purchase_orders(id),
    contract_id UUID REFERENCES contracts(id),
    invoice_date DATE NOT NULL,
    value NUMERIC(15,2) NOT NULL,
    tax_invoice_number VARCHAR(100),
    status VARCHAR(30) NOT NULL DEFAULT 'submitted'
        CHECK (status IN ('submitted', 'pending_verification', 'verified',
            'approved_for_payment', 'paid', 'rejected', 'on_hold')),
    match_status VARCHAR(20) DEFAULT 'pending'
        CHECK (match_status IN ('pending', 'matched', 'discrepancy')),
    discrepancy_details JSONB,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    paid_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(vendor_id, invoice_number, po_id),
    UNIQUE(vendor_id, invoice_number, contract_id)
);

-- Indexes
CREATE INDEX idx_invoices_vendor_id ON invoices(vendor_id);
CREATE INDEX idx_invoices_po_id ON invoices(po_id);
CREATE INDEX idx_invoices_contract_id ON invoices(contract_id);
CREATE INDEX idx_invoices_status ON invoices(status);
CREATE INDEX idx_invoices_match_status ON invoices(match_status);
CREATE INDEX idx_invoices_invoice_date ON invoices(invoice_date);
