-- Vendors queries
-- Vendor CRUD, status updates, search

-- name: GetVendorByID :one
SELECT * FROM vendors WHERE id = $1;

-- name: GetVendorByEmail :one
SELECT * FROM vendors WHERE company_email = $1;

-- name: GetVendorByVerificationToken :one
SELECT * FROM vendors WHERE email_verification_token = $1;

-- name: ListVendors :many
SELECT * FROM vendors
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListVendorsByStatus :many
SELECT * FROM vendors
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: SearchVendors :many
SELECT * FROM vendors
WHERE vendor_name ILIKE '%' || $1 || '%'
ORDER BY vendor_name
LIMIT $2 OFFSET $3;

-- name: CreateVendor :one
INSERT INTO vendors (
    vendor_name, entity_type, nib, npwp,
    registered_address, operational_address, website,
    company_email, company_phone, year_established,
    employee_count, service_coverage_area, status,
    email_verification_token, email_verification_expires_at
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
RETURNING *;

-- name: UpdateVendorProfile :one
UPDATE vendors SET
    vendor_name = $2,
    entity_type = $3,
    nib = $4,
    npwp = $5,
    registered_address = $6,
    operational_address = $7,
    website = $8,
    company_email = $9,
    company_phone = $10,
    year_established = $11,
    employee_count = $12,
    service_coverage_area = $13,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateVendorStatus :exec
UPDATE vendors SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: VerifyVendorEmail :exec
UPDATE vendors SET
    email_verified = true,
    email_verification_token = NULL,
    email_verification_expires_at = NULL,
    updated_at = NOW()
WHERE id = $1;

-- name: UpdateVendorRiskScore :exec
UPDATE vendors SET
    risk_score = $2,
    risk_level = $3,
    updated_at = NOW()
WHERE id = $1;

-- name: UpdateVendorPerformanceScore :exec
UPDATE vendors SET
    cumulative_performance_score = $2,
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteVendor :exec
DELETE FROM vendors WHERE id = $1;

-- name: CountVendors :one
SELECT COUNT(*) FROM vendors;

-- name: CountVendorsByStatus :one
SELECT COUNT(*) FROM vendors WHERE status = $1;

-- Vendor Contacts

-- name: GetVendorContactByID :one
SELECT * FROM vendor_contacts WHERE id = $1;

-- name: ListVendorContacts :many
SELECT * FROM vendor_contacts WHERE vendor_id = $1 ORDER BY created_at;

-- name: CreateVendorContact :one
INSERT INTO vendor_contacts (vendor_id, name, position, email, phone, contact_type)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateVendorContact :one
UPDATE vendor_contacts SET
    name = $3,
    position = $4,
    email = $5,
    phone = $6,
    contact_type = $7
WHERE id = $1 AND vendor_id = $2
RETURNING *;

-- name: DeleteVendorContact :exec
DELETE FROM vendor_contacts WHERE id = $1;

-- name: CountVendorContacts :one
SELECT COUNT(*) FROM vendor_contacts WHERE vendor_id = $1;

-- Vendor Bank Accounts

-- name: GetVendorBankAccountByID :one
SELECT * FROM vendor_bank_accounts WHERE id = $1;

-- name: ListVendorBankAccounts :many
SELECT * FROM vendor_bank_accounts WHERE vendor_id = $1 ORDER BY created_at;

-- name: CreateVendorBankAccount :one
INSERT INTO vendor_bank_accounts (vendor_id, bank_name, account_number_encrypted, holder_name, currency, branch)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: UpdateVendorBankAccount :one
UPDATE vendor_bank_accounts SET
    bank_name = $3,
    account_number_encrypted = $4,
    holder_name = $5,
    currency = $6,
    branch = $7,
    verification_status = 'pending',
    rejection_reason = NULL,
    verified_by = NULL,
    verified_at = NULL
WHERE id = $1 AND vendor_id = $2
RETURNING *;

-- name: UpdateBankAccountVerification :exec
UPDATE vendor_bank_accounts SET
    verification_status = $2,
    rejection_reason = $3,
    verified_by = $4,
    verified_at = NOW()
WHERE id = $1;

-- name: DeleteVendorBankAccount :exec
DELETE FROM vendor_bank_accounts WHERE id = $1;

-- name: CountVendorBankAccounts :one
SELECT COUNT(*) FROM vendor_bank_accounts WHERE vendor_id = $1;

-- Vendor Documents

-- name: GetVendorDocumentByID :one
SELECT * FROM vendor_documents WHERE id = $1;

-- name: ListVendorDocuments :many
SELECT * FROM vendor_documents WHERE vendor_id = $1 ORDER BY created_at;

-- name: ListVendorDocumentDetails :many
SELECT
    vd.id,
    vd.vendor_id,
    vd.document_type,
    vd.file_id,
    vd.issue_date,
    vd.expiry_date,
    vd.verification_status,
    vd.rejection_reason,
    vd.verified_by,
    vd.verified_at,
    vd.created_at,
    f.original_name
FROM vendor_documents vd
LEFT JOIN files f ON f.id = vd.file_id
WHERE vd.vendor_id = $1
ORDER BY vd.created_at;

-- name: CreateVendorDocument :one
INSERT INTO vendor_documents (vendor_id, document_type, file_id, issue_date, expiry_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateDocumentVerification :exec
UPDATE vendor_documents SET
    verification_status = $2,
    rejection_reason = $3,
    verified_by = $4,
    verified_at = NOW()
WHERE id = $1;

-- name: DeleteVendorDocument :exec
DELETE FROM vendor_documents WHERE id = $1;

-- name: ListExpiringDocuments :many
SELECT * FROM vendor_documents
WHERE expiry_date BETWEEN NOW() AND NOW() + INTERVAL '30 days'
AND verification_status = 'verified';
