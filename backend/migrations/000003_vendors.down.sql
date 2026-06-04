-- Rollback Migration 003: Vendors, Vendor Contacts, Vendor Bank Accounts, Vendor Documents

DROP TABLE IF EXISTS vendor_documents;
DROP TABLE IF EXISTS vendor_bank_accounts;
DROP TABLE IF EXISTS vendor_contacts;

-- Remove FK from users before dropping vendors
ALTER TABLE users DROP CONSTRAINT IF EXISTS fk_users_vendor_id;

DROP TABLE IF EXISTS vendors;
