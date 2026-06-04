-- Rollback Migration 004: Files table

-- Remove FK from vendor_documents before dropping files
ALTER TABLE vendor_documents DROP CONSTRAINT IF EXISTS fk_vendor_documents_file_id;

DROP TABLE IF EXISTS files;
