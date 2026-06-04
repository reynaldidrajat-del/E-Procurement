-- Migration 008: Bids, Bid Items, Bid Revisions
-- Requirements: 8.1-8.9

-- Bids
CREATE TABLE bids (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    submission_reference VARCHAR(50) NOT NULL UNIQUE,
    revision_number INT NOT NULL DEFAULT 1,
    technical_response TEXT,
    commercial_response TEXT,
    total_price_encrypted BYTEA,
    total_price NUMERIC(15,2),
    discount_percentage NUMERIC(5,2),
    tax_amount NUMERIC(15,2),
    delivery_days INT,
    payment_terms TEXT,
    warranty_months INT,
    validity_days INT NOT NULL CHECK (validity_days >= 30),
    deviation_statement TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'withdrawn', 'locked')),
    submitted_by UUID REFERENCES users(id),
    submitted_at TIMESTAMPTZ,
    locked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Bid items (unit prices)
CREATE TABLE bid_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bid_id UUID NOT NULL REFERENCES bids(id) ON DELETE CASCADE,
    rfq_item_id UUID NOT NULL REFERENCES rfq_items(id),
    unit_price_encrypted BYTEA,
    unit_price NUMERIC(15,2),
    quantity NUMERIC(12,2) NOT NULL,
    total_price NUMERIC(15,2),
    notes TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Bid revisions (audit trail)
CREATE TABLE bid_revisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bid_id UUID NOT NULL REFERENCES bids(id) ON DELETE CASCADE,
    revision_number INT NOT NULL,
    action VARCHAR(20) NOT NULL CHECK (action IN ('submitted', 'withdrawn', 'resubmitted')),
    submitted_by UUID NOT NULL REFERENCES users(id),
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    snapshot JSONB NOT NULL
);

-- Indexes
CREATE INDEX idx_bids_rfq_id ON bids(rfq_id);
CREATE INDEX idx_bids_vendor_id ON bids(vendor_id);
CREATE INDEX idx_bids_status ON bids(status);
CREATE INDEX idx_bids_submitted_at ON bids(submitted_at);
CREATE INDEX idx_bid_items_bid_id ON bid_items(bid_id);
CREATE INDEX idx_bid_items_rfq_item_id ON bid_items(rfq_item_id);
CREATE INDEX idx_bid_revisions_bid_id ON bid_revisions(bid_id);
