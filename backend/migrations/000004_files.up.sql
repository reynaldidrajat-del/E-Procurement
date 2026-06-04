-- Migration 004: Files table
-- Requirements: 3.7, 3.8

CREATE TABLE files (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    original_name VARCHAR(500) NOT NULL,
    stored_name VARCHAR(500) NOT NULL,
    storage_path VARCHAR(1000) NOT NULL,
    mime_type VARCHAR(100) NOT NULL,
    size_bytes BIGINT NOT NULL,
    checksum VARCHAR(128) NOT NULL,
    version INT NOT NULL DEFAULT 1,
    parent_file_id UUID REFERENCES files(id),
    scan_status VARCHAR(20) NOT NULL DEFAULT 'pending_scan'
        CHECK (scan_status IN ('pending_scan', 'clean', 'infected', 'scan_failed')),
    uploaded_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Add FK from vendor_documents.file_id to files.id
ALTER TABLE vendor_documents ADD CONSTRAINT fk_vendor_documents_file_id FOREIGN KEY (file_id) REFERENCES files(id);

-- Indexes
CREATE INDEX idx_files_uploaded_by ON files(uploaded_by);
CREATE INDEX idx_files_parent_file_id ON files(parent_file_id);
CREATE INDEX idx_files_scan_status ON files(scan_status);
