-- Delivery queries
-- GRN, progress claims

-- name: GetGRNByID :one
SELECT * FROM grns WHERE id = $1;

-- name: GetGRNByNumber :one
SELECT * FROM grns WHERE project_id = $1 AND grn_number = $2;

-- name: ListGRNsByPO :many
SELECT * FROM grns WHERE po_id = $1 ORDER BY received_date DESC;

-- name: ListGRNsByProject :many
SELECT * FROM grns
WHERE project_id = $1
ORDER BY received_date DESC
LIMIT $2 OFFSET $3;

-- name: ListGRNsByVendor :many
SELECT * FROM grns
WHERE vendor_id = $1
ORDER BY received_date DESC
LIMIT $2 OFFSET $3;

-- name: CreateGRN :one
INSERT INTO grns (grn_number, po_id, vendor_id, project_id, received_date, receiver_id, notes)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: DeleteGRN :exec
DELETE FROM grns WHERE id = $1;

-- GRN Line Items

-- name: GetGRNLineItemByID :one
SELECT * FROM grn_line_items WHERE id = $1;

-- name: ListGRNLineItems :many
SELECT * FROM grn_line_items WHERE grn_id = $1 ORDER BY created_at;

-- name: CreateGRNLineItem :one
INSERT INTO grn_line_items (
    grn_id, po_line_item_id, ordered_quantity,
    received_quantity, accepted_quantity, rejected_quantity,
    quality_status, rejection_note
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: DeleteGRNLineItemsByGRN :exec
DELETE FROM grn_line_items WHERE grn_id = $1;

-- Progress Claims

-- name: GetProgressClaimByID :one
SELECT * FROM progress_claims WHERE id = $1;

-- name: GetProgressClaimByNumber :one
SELECT * FROM progress_claims WHERE contract_id = $1 AND claim_number = $2;

-- name: ListProgressClaimsByContract :many
SELECT * FROM progress_claims
WHERE contract_id = $1
ORDER BY period_end DESC;

-- name: ListProgressClaimsByStatus :many
SELECT * FROM progress_claims
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateProgressClaim :one
INSERT INTO progress_claims (
    claim_number, contract_id, period_start, period_end,
    claimed_progress, previous_cumulative, current_progress,
    cumulative_progress, retention_percentage, deductions, status
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
RETURNING *;

-- name: VerifyProgressClaim :exec
UPDATE progress_claims SET status = 'qs_verified', qs_verified_by = $2 WHERE id = $1;

-- name: ApproveProgressClaim :exec
UPDATE progress_claims SET status = 'approved', approved_by = $2 WHERE id = $1;

-- name: RejectProgressClaim :exec
UPDATE progress_claims SET status = 'rejected' WHERE id = $1;

-- name: DeleteProgressClaim :exec
DELETE FROM progress_claims WHERE id = $1;
