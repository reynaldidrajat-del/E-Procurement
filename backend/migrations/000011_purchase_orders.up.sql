-- Migration 011: Purchase Orders, PO Line Items
-- Requirements: 12.1-12.8

-- Purchase Orders
CREATE TABLE purchase_orders (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    po_number VARCHAR(50) NOT NULL UNIQUE,
    project_id UUID NOT NULL REFERENCES projects(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    rfq_id UUID REFERENCES rfqs(id),
    award_reference VARCHAR(100),
    total_value NUMERIC(15,2) NOT NULL,
    tax_amount NUMERIC(15,2) NOT NULL DEFAULT 0,
    payment_terms TEXT,
    warranty_months INT,
    retention_percentage NUMERIC(5,2) DEFAULT 0,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'issued', 'acknowledged',
            'partially_delivered', 'fully_delivered', 'closed', 'cancelled')),
    issued_at TIMESTAMPTZ,
    acknowledged_at TIMESTAMPTZ,
    cancellation_reason TEXT,
    budget_line_id UUID NOT NULL REFERENCES budget_lines(id),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- PO Line Items
CREATE TABLE po_line_items (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    po_id UUID NOT NULL REFERENCES purchase_orders(id) ON DELETE CASCADE,
    description TEXT NOT NULL,
    quantity NUMERIC(12,2) NOT NULL,
    unit VARCHAR(50) NOT NULL,
    unit_price NUMERIC(15,2) NOT NULL,
    tax_rate NUMERIC(5,2) DEFAULT 0,
    total_price NUMERIC(15,2) NOT NULL,
    delivery_date DATE,
    delivery_location TEXT,
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_purchase_orders_project_id ON purchase_orders(project_id);
CREATE INDEX idx_purchase_orders_vendor_id ON purchase_orders(vendor_id);
CREATE INDEX idx_purchase_orders_rfq_id ON purchase_orders(rfq_id);
CREATE INDEX idx_purchase_orders_status ON purchase_orders(status);
CREATE INDEX idx_purchase_orders_budget_line_id ON purchase_orders(budget_line_id);
CREATE INDEX idx_purchase_orders_created_by ON purchase_orders(created_by);
CREATE INDEX idx_po_line_items_po_id ON po_line_items(po_id);
