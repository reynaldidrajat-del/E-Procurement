-- Migration 023: Configurable guided intake request type templates.

CREATE TABLE intake_request_types (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    request_type VARCHAR(50) NOT NULL UNIQUE,
    label VARCHAR(120) NOT NULL,
    description TEXT NOT NULL,
    route_hint TEXT NOT NULL,
    questions JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order INT NOT NULL DEFAULT 100,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (request_type IN (
        'material_purchase',
        'service_subcontract',
        'consultant_professional_service',
        'emergency_procurement',
        'variation_related_purchase',
        'contract_call_off',
        'non_catalog_request'
    ))
);

INSERT INTO intake_request_types (request_type, label, description, route_hint, questions, sort_order)
VALUES
    ('material_purchase', 'Material Purchase', 'Catalog or non-catalog materials required by a project WBS/cost code.', 'Catalog first, then RFQ if no preferred source exists.', '[{"key":"material_specification","label":"Material specification","type":"textarea","required":true,"help_text":"Include grade, standard, dimensions, brand preference, or performance requirements."},{"key":"delivery_location","label":"Delivery location","type":"text","required":true},{"key":"preferred_brand","label":"Preferred brand","type":"text","required":false}]', 10),
    ('service_subcontract', 'Service / Subcontract', 'Subcontracted site work, installation, maintenance, or specialist trade service.', 'Technical/commercial RFQ or tender based on risk and amount.', '[{"key":"scope_of_work","label":"Scope of work","type":"textarea","required":true},{"key":"site_access_constraints","label":"Site access constraints","type":"textarea","required":false},{"key":"target_start_date","label":"Target start date","type":"text","required":false,"placeholder":"YYYY-MM-DD"}]', 20),
    ('consultant_professional_service', 'Consultant / Professional Service', 'Design, engineering, legal, QS, project management, or other professional service.', 'Weighted technical/commercial evaluation.', '[{"key":"deliverables","label":"Deliverables","type":"textarea","required":true},{"key":"required_credentials","label":"Required credentials","type":"textarea","required":false}]', 30),
    ('emergency_procurement', 'Emergency Procurement', 'Urgent procurement needed to protect safety, site continuity, or compliance.', 'Emergency purchase with director-level justification.', '[{"key":"emergency_justification","label":"Emergency justification","type":"textarea","required":true,"help_text":"State the incident, impact, and why normal procurement lead time cannot be used."},{"key":"risk_if_delayed","label":"Risk if delayed","type":"textarea","required":true}]', 40),
    ('variation_related_purchase', 'Variation-Related Purchase', 'Purchase triggered by approved or pending variation/change instruction.', 'Route depends on contract linkage and approved VO value.', '[{"key":"variation_reference","label":"Variation reference","type":"text","required":true},{"key":"change_reason","label":"Change reason","type":"textarea","required":true}]', 50),
    ('contract_call_off', 'Contract Call-Off', 'Release against an existing contract, framework, or standing agreement.', 'Direct call-off after contract compliance check.', '[{"key":"contract_reference","label":"Contract reference","type":"text","required":true},{"key":"call_off_scope","label":"Call-off scope","type":"textarea","required":true}]', 60),
    ('non_catalog_request', 'Non-Catalog Request', 'Request that is not covered by current approved catalog materials or services.', 'Buyer triage required before RFQ/tender creation.', '[{"key":"why_catalog_not_suitable","label":"Why catalog is not suitable","type":"textarea","required":true},{"key":"suggested_supplier","label":"Suggested supplier","type":"text","required":false}]', 70)
ON CONFLICT (request_type) DO UPDATE
SET label = EXCLUDED.label,
    description = EXCLUDED.description,
    route_hint = EXCLUDED.route_hint,
    questions = EXCLUDED.questions,
    sort_order = EXCLUDED.sort_order,
    is_active = true,
    updated_at = NOW();
