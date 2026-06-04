-- RFQ queries
-- RFQ CRUD, items, vendors

-- name: GetRFQByID :one
SELECT * FROM rfqs WHERE id = $1;

-- name: GetRFQByNumber :one
SELECT * FROM rfqs WHERE rfq_number = $1;

-- name: ListRFQs :many
SELECT * FROM rfqs
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListRFQsByProject :many
SELECT * FROM rfqs
WHERE project_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListRFQsByStatus :many
SELECT * FROM rfqs
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateRFQ :one
INSERT INTO rfqs (
    rfq_number, project_id, wbs_id, cost_code_id, package_id, pr_id,
    title, level, procurement_route, scope_of_work,
    submission_deadline, bid_validity_days, payment_terms,
    evaluation_method, technical_weight, commercial_weight,
    clarification_deadline, sealed_bidding, bid_opening_time,
    min_vendors_required, direct_appointment_justification,
    status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23)
RETURNING *;

-- name: UpdateRFQ :one
UPDATE rfqs SET
    title = $2,
    scope_of_work = $3,
    submission_deadline = $4,
    bid_validity_days = $5,
    payment_terms = $6,
    evaluation_method = $7,
    technical_weight = $8,
    commercial_weight = $9,
    clarification_deadline = $10,
    sealed_bidding = $11,
    bid_opening_time = $12,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateRFQStatus :exec
UPDATE rfqs SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: DeleteRFQ :exec
DELETE FROM rfqs WHERE id = $1;

-- name: CountRFQsByStatus :one
SELECT COUNT(*) FROM rfqs WHERE status = $1;

-- RFQ Items

-- name: GetRFQItemByID :one
SELECT * FROM rfq_items WHERE id = $1;

-- name: ListRFQItems :many
SELECT * FROM rfq_items WHERE rfq_id = $1 ORDER BY sort_order;

-- name: CreateRFQItem :one
INSERT INTO rfq_items (
    rfq_id, item_code, description, category, specification,
    drawing_reference, quantity, unit, required_delivery_date,
    location, inclusions, exclusions, sort_order
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: UpdateRFQItem :one
UPDATE rfq_items SET
    item_code = $2,
    description = $3,
    category = $4,
    specification = $5,
    drawing_reference = $6,
    quantity = $7,
    unit = $8,
    required_delivery_date = $9,
    location = $10,
    inclusions = $11,
    exclusions = $12
WHERE id = $1
RETURNING *;

-- name: DeleteRFQItem :exec
DELETE FROM rfq_items WHERE id = $1;

-- RFQ Vendors

-- name: GetRFQVendor :one
SELECT * FROM rfq_vendors WHERE rfq_id = $1 AND vendor_id = $2;

-- name: ListRFQVendors :many
SELECT * FROM rfq_vendors WHERE rfq_id = $1 ORDER BY invited_at;

-- name: InviteVendorToRFQ :one
INSERT INTO rfq_vendors (rfq_id, vendor_id, status)
VALUES ($1, $2, 'invited')
RETURNING *;

-- name: AcknowledgeRFQInvitation :exec
UPDATE rfq_vendors SET
    status = 'acknowledged',
    acknowledged_at = NOW()
WHERE rfq_id = $1 AND vendor_id = $2;

-- name: UpdateRFQVendorStatus :exec
UPDATE rfq_vendors SET status = $3 WHERE rfq_id = $1 AND vendor_id = $2;

-- name: RemoveVendorFromRFQ :exec
DELETE FROM rfq_vendors WHERE rfq_id = $1 AND vendor_id = $2;

-- name: CountRFQVendors :one
SELECT COUNT(*) FROM rfq_vendors WHERE rfq_id = $1;
