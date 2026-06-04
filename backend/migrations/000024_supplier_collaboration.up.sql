-- Migration 024: Supplier lifecycle and collaboration baseline.

CREATE TABLE supplier_qualification_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(160) NOT NULL,
    vendor_type VARCHAR(80),
    category VARCHAR(160),
    questions JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE supplier_qualification_responses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    template_id UUID NOT NULL REFERENCES supplier_qualification_templates(id),
    responses JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(30) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'rejected')),
    submitted_at TIMESTAMPTZ,
    reviewed_by UUID REFERENCES users(id),
    reviewed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (vendor_id, template_id)
);

CREATE TABLE supplier_required_document_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_type VARCHAR(80),
    category VARCHAR(160),
    document_type VARCHAR(80) NOT NULL,
    is_mandatory BOOLEAN NOT NULL DEFAULT true,
    requires_expiry BOOLEAN NOT NULL DEFAULT false,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE supplier_collaboration_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    object_type VARCHAR(40) NOT NULL
        CHECK (object_type IN ('rfq', 'po', 'contract', 'invoice', 'vendor')),
    object_id UUID NOT NULL,
    event_type VARCHAR(80) NOT NULL,
    event_summary TEXT NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE po_line_acknowledgements (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    po_id UUID NOT NULL REFERENCES purchase_orders(id),
    po_line_item_id UUID NOT NULL REFERENCES po_line_items(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    status VARCHAR(30) NOT NULL
        CHECK (status IN ('accepted', 'rejected', 'propose_change')),
    proposed_quantity NUMERIC(15,2),
    proposed_unit_price NUMERIC(15,2),
    confirmed_delivery_date DATE,
    notes TEXT,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (po_line_item_id)
);

CREATE TABLE supplier_service_notices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    po_id UUID NOT NULL REFERENCES purchase_orders(id),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    notice_type VARCHAR(40) NOT NULL
        CHECK (notice_type IN ('delivery_notice', 'service_entry')),
    planned_date DATE NOT NULL,
    reference_number VARCHAR(100),
    notes TEXT,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE supplier_messages (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id),
    object_type VARCHAR(40) NOT NULL
        CHECK (object_type IN ('rfq', 'po', 'contract', 'invoice', 'vendor')),
    object_id UUID NOT NULL,
    sender_user_id UUID REFERENCES users(id),
    message TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_supplier_collab_events_vendor ON supplier_collaboration_events(vendor_id, created_at DESC);
CREATE INDEX idx_supplier_collab_events_object ON supplier_collaboration_events(object_type, object_id, created_at DESC);
CREATE INDEX idx_po_line_ack_po ON po_line_acknowledgements(po_id);
CREATE INDEX idx_service_notices_po ON supplier_service_notices(po_id, created_at DESC);
CREATE INDEX idx_supplier_messages_object ON supplier_messages(object_type, object_id, created_at DESC);

INSERT INTO supplier_required_document_rules (vendor_type, category, document_type, requires_expiry)
VALUES
    (NULL, NULL, 'nib', false),
    (NULL, NULL, 'npwp', false),
    (NULL, NULL, 'bank_statement', false),
    ('contractor', NULL, 'business_license', true),
    ('contractor', 'construction', 'safety_certificate', true),
    ('supplier', 'material', 'product_certificate', true)
ON CONFLICT DO NOTHING;
