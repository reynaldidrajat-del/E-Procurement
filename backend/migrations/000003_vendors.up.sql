-- Migration 003: Vendors, Vendor Contacts, Vendor Bank Accounts, Vendor Documents
-- Requirements: 3.1-3.13

-- Vendors
CREATE TABLE vendors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_name VARCHAR(200) NOT NULL,
    entity_type VARCHAR(50),
    nib VARCHAR(50),
    npwp VARCHAR(50),
    registered_address TEXT,
    operational_address TEXT,
    website VARCHAR(255),
    company_email VARCHAR(255) NOT NULL,
    company_phone VARCHAR(50),
    year_established INT CHECK (year_established BETWEEN 1800 AND 2100),
    employee_count INT CHECK (employee_count BETWEEN 1 AND 999999),
    service_coverage_area TEXT,
    status VARCHAR(20) NOT NULL DEFAULT 'draft'
        CHECK (status IN ('draft', 'submitted', 'under_review', 'registered',
            'qualified', 'preferred', 'restricted', 'suspended', 'blacklisted')),
    email_verified BOOLEAN NOT NULL DEFAULT false,
    email_verification_token VARCHAR(255),
    email_verification_expires_at TIMESTAMPTZ,
    cumulative_performance_score NUMERIC(3,2),
    risk_score INT CHECK (risk_score BETWEEN 0 AND 100),
    risk_level VARCHAR(20) CHECK (risk_level IN ('low', 'medium', 'high', 'restricted')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Add FK from users.vendor_id to vendors.id
ALTER TABLE users ADD CONSTRAINT fk_users_vendor_id FOREIGN KEY (vendor_id) REFERENCES vendors(id);

-- Vendor contacts
CREATE TABLE vendor_contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    name VARCHAR(200) NOT NULL,
    position VARCHAR(100),
    email VARCHAR(255),
    phone VARCHAR(50),
    contact_type VARCHAR(20) NOT NULL
        CHECK (contact_type IN ('sales', 'finance', 'technical', 'legal')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Vendor bank accounts
CREATE TABLE vendor_bank_accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    bank_name VARCHAR(200) NOT NULL,
    account_number_encrypted BYTEA NOT NULL,
    holder_name VARCHAR(200) NOT NULL,
    currency VARCHAR(10) NOT NULL DEFAULT 'IDR',
    branch VARCHAR(200),
    verification_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'verified', 'rejected')),
    rejection_reason TEXT,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Vendor documents (file_id FK added later after files table is created)
CREATE TABLE vendor_documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    vendor_id UUID NOT NULL REFERENCES vendors(id) ON DELETE CASCADE,
    document_type VARCHAR(50) NOT NULL,
    file_id UUID NOT NULL,
    issue_date DATE,
    expiry_date DATE,
    verification_status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (verification_status IN ('pending', 'verified', 'rejected')),
    rejection_reason TEXT,
    verified_by UUID REFERENCES users(id),
    verified_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_vendors_status ON vendors(status);
CREATE INDEX idx_vendors_company_email ON vendors(company_email);
CREATE INDEX idx_vendors_risk_level ON vendors(risk_level);
CREATE INDEX idx_vendor_contacts_vendor_id ON vendor_contacts(vendor_id);
CREATE INDEX idx_vendor_bank_accounts_vendor_id ON vendor_bank_accounts(vendor_id);
CREATE INDEX idx_vendor_documents_vendor_id ON vendor_documents(vendor_id);
CREATE INDEX idx_vendor_documents_file_id ON vendor_documents(file_id);
