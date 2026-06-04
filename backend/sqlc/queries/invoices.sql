-- Invoices queries
-- Invoice CRUD

-- name: GetInvoiceByID :one
SELECT * FROM invoices WHERE id = $1;

-- name: ListInvoices :many
SELECT * FROM invoices
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListInvoicesByVendor :many
SELECT * FROM invoices
WHERE vendor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListInvoicesByPO :many
SELECT * FROM invoices WHERE po_id = $1 ORDER BY invoice_date DESC;

-- name: ListInvoicesByContract :many
SELECT * FROM invoices WHERE contract_id = $1 ORDER BY invoice_date DESC;

-- name: ListInvoicesByStatus :many
SELECT * FROM invoices
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListInvoicesByMatchStatus :many
SELECT * FROM invoices
WHERE match_status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateInvoice :one
INSERT INTO invoices (
    invoice_number, vendor_id, po_id, contract_id,
    invoice_date, value, tax_invoice_number, status, match_status
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateInvoiceStatus :exec
UPDATE invoices SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: UpdateInvoiceMatchStatus :exec
UPDATE invoices SET
    match_status = $2,
    discrepancy_details = $3,
    updated_at = NOW()
WHERE id = $1;

-- name: VerifyInvoice :exec
UPDATE invoices SET
    status = 'verified',
    verified_by = $2,
    verified_at = NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: MarkInvoicePaid :exec
UPDATE invoices SET
    status = 'paid',
    paid_at = NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteInvoice :exec
DELETE FROM invoices WHERE id = $1;

-- name: CountInvoicesByStatus :one
SELECT COUNT(*) FROM invoices WHERE status = $1;
