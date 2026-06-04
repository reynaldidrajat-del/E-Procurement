-- Bids queries
-- Bid CRUD, revisions

-- name: GetBidByID :one
SELECT * FROM bids WHERE id = $1;

-- name: GetBidByReference :one
SELECT * FROM bids WHERE submission_reference = $1;

-- name: GetBidByRFQAndVendor :one
SELECT * FROM bids WHERE rfq_id = $1 AND vendor_id = $2 ORDER BY revision_number DESC LIMIT 1;

-- name: ListBidsByRFQ :many
SELECT * FROM bids WHERE rfq_id = $1 ORDER BY submitted_at;

-- name: ListBidsByVendor :many
SELECT * FROM bids
WHERE vendor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListBidsByRFQAndStatus :many
SELECT * FROM bids WHERE rfq_id = $1 AND status = $2 ORDER BY submitted_at;

-- name: CreateBid :one
INSERT INTO bids (
    rfq_id, vendor_id, submission_reference, revision_number,
    technical_response, commercial_response,
    total_price_encrypted, total_price, discount_percentage,
    tax_amount, delivery_days, payment_terms,
    warranty_months, validity_days, deviation_statement,
    status, submitted_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
RETURNING *;

-- name: UpdateBid :one
UPDATE bids SET
    technical_response = $2,
    commercial_response = $3,
    total_price_encrypted = $4,
    total_price = $5,
    discount_percentage = $6,
    tax_amount = $7,
    delivery_days = $8,
    payment_terms = $9,
    warranty_months = $10,
    validity_days = $11,
    deviation_statement = $12,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: SubmitBid :exec
UPDATE bids SET
    status = 'submitted',
    submitted_by = $2,
    submitted_at = NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: WithdrawBid :exec
UPDATE bids SET status = 'withdrawn', updated_at = NOW() WHERE id = $1;

-- name: LockBidsByRFQ :exec
UPDATE bids SET status = 'locked', locked_at = NOW(), updated_at = NOW()
WHERE rfq_id = $1 AND status = 'submitted';

-- name: DeleteBid :exec
DELETE FROM bids WHERE id = $1;

-- name: CountBidsByRFQ :one
SELECT COUNT(*) FROM bids WHERE rfq_id = $1 AND status = 'submitted';

-- Bid Items

-- name: GetBidItemByID :one
SELECT * FROM bid_items WHERE id = $1;

-- name: ListBidItems :many
SELECT * FROM bid_items WHERE bid_id = $1 ORDER BY created_at;

-- name: CreateBidItem :one
INSERT INTO bid_items (bid_id, rfq_item_id, unit_price_encrypted, unit_price, quantity, total_price, notes)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateBidItem :exec
UPDATE bid_items SET
    unit_price_encrypted = $2,
    unit_price = $3,
    quantity = $4,
    total_price = $5,
    notes = $6
WHERE id = $1;

-- name: DeleteBidItemsByBid :exec
DELETE FROM bid_items WHERE bid_id = $1;

-- Bid Revisions

-- name: CreateBidRevision :one
INSERT INTO bid_revisions (bid_id, revision_number, action, submitted_by, snapshot)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListBidRevisions :many
SELECT * FROM bid_revisions WHERE bid_id = $1 ORDER BY revision_number;
