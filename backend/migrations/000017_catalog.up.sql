-- Migration 017: Catalog Materials and Catalog Services
-- Requirements: 4.1-4.9

-- Catalog Materials
CREATE TABLE catalog_materials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    category VARCHAR(200) NOT NULL,
    subcategory VARCHAR(200),
    name VARCHAR(200) NOT NULL,
    brand VARCHAR(200),
    specification VARCHAR(1000),
    unit VARCHAR(50) NOT NULL,
    indicative_price NUMERIC(15,2),
    currency VARCHAR(10),
    price_validity_days INT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'rejected')),
    rejection_reason TEXT,
    unspsc_code VARCHAR(20),
    internal_category VARCHAR(200),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejected_by UUID REFERENCES users(id),
    rejected_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Catalog Services
CREATE TABLE catalog_services (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    category VARCHAR(200) NOT NULL,
    service_name VARCHAR(200) NOT NULL,
    scope_description VARCHAR(2000),
    experience_years INT,
    manpower_capacity INT,
    service_coverage_area TEXT,
    certifications TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'approved', 'rejected')),
    rejection_reason TEXT,
    unspsc_code VARCHAR(20),
    internal_category VARCHAR(200),
    approved_by UUID REFERENCES users(id),
    approved_at TIMESTAMPTZ,
    rejected_by UUID REFERENCES users(id),
    rejected_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_catalog_materials_vendor_id ON catalog_materials(vendor_id);
CREATE INDEX idx_catalog_materials_status ON catalog_materials(status);
CREATE INDEX idx_catalog_materials_category ON catalog_materials(category);
CREATE INDEX idx_catalog_materials_subcategory ON catalog_materials(subcategory);
CREATE INDEX idx_catalog_materials_brand ON catalog_materials(brand);
CREATE INDEX idx_catalog_materials_name ON catalog_materials(name);

CREATE INDEX idx_catalog_services_vendor_id ON catalog_services(vendor_id);
CREATE INDEX idx_catalog_services_status ON catalog_services(status);
CREATE INDEX idx_catalog_services_category ON catalog_services(category);
CREATE INDEX idx_catalog_services_service_name ON catalog_services(service_name);

-- Full-text search index for specification field
CREATE INDEX idx_catalog_materials_spec_fts ON catalog_materials USING gin(to_tsvector('english', COALESCE(specification, '')));
