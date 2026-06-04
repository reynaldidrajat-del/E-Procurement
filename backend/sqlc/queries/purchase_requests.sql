-- Purchase Requests queries
-- PR CRUD, line items

-- name: GetPurchaseRequestByID :one
SELECT * FROM purchase_requests WHERE id = $1;

-- name: GetPurchaseRequestByNumber :one
SELECT * FROM purchase_requests WHERE pr_number = $1;

-- name: ListPurchaseRequests :many
SELECT * FROM purchase_requests
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListPurchaseRequestsByProject :many
SELECT * FROM purchase_requests
WHERE project_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPurchaseRequestsByStatus :many
SELECT * FROM purchase_requests
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPurchaseRequestsByCreator :many
SELECT * FROM purchase_requests
WHERE created_by = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreatePurchaseRequest :one
INSERT INTO purchase_requests (
    pr_number, project_id, wbs_id, cost_code_id, budget_line_id,
    title, description, priority, required_date, estimated_value,
    status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: UpdatePurchaseRequest :one
UPDATE purchase_requests SET
    title = $2,
    description = $3,
    priority = $4,
    required_date = $5,
    estimated_value = $6,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdatePurchaseRequestStatus :exec
UPDATE purchase_requests SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: SubmitPurchaseRequest :exec
UPDATE purchase_requests SET
    status = 'submitted',
    submitted_by = $2,
    submitted_at = NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: UpdateBudgetCheckResult :exec
UPDATE purchase_requests SET
    budget_check_passed = $2,
    budget_check_at = NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: DeletePurchaseRequest :exec
DELETE FROM purchase_requests WHERE id = $1;

-- name: CountPurchaseRequestsByStatus :one
SELECT COUNT(*) FROM purchase_requests WHERE status = $1;

-- PR Line Items

-- name: GetPRLineItemByID :one
SELECT * FROM pr_line_items WHERE id = $1;

-- name: ListPRLineItems :many
SELECT * FROM pr_line_items WHERE pr_id = $1 ORDER BY sort_order;

-- name: CreatePRLineItem :one
INSERT INTO pr_line_items (
    pr_id, item_code, description, specification,
    quantity, unit, estimated_unit_price, estimated_total, sort_order
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdatePRLineItem :one
UPDATE pr_line_items SET
    item_code = $2,
    description = $3,
    specification = $4,
    quantity = $5,
    unit = $6,
    estimated_unit_price = $7,
    estimated_total = $8
WHERE id = $1
RETURNING *;

-- name: DeletePRLineItem :exec
DELETE FROM pr_line_items WHERE id = $1;

-- name: DeletePRLineItemsByPR :exec
DELETE FROM pr_line_items WHERE pr_id = $1;

-- name: CountPRLineItems :one
SELECT COUNT(*) FROM pr_line_items WHERE pr_id = $1;

-- name: GetNextPRSequence :one
SELECT COALESCE(MAX(CAST(SUBSTRING(pr_number FROM '^PR-[0-9]{4}-([0-9]+)$') AS INTEGER)), 0) + 1
FROM purchase_requests
WHERE pr_number LIKE 'PR-' || $1 || '-%';

-- name: ListApprovedPurchaseRequests :many
SELECT * FROM purchase_requests
WHERE status = 'approved'
ORDER BY submitted_at DESC
LIMIT $1 OFFSET $2;

-- name: CountApprovedPurchaseRequests :one
SELECT COUNT(*) FROM purchase_requests WHERE status = 'approved';

-- name: UpdatePurchaseRequestEstimatedValue :exec
UPDATE purchase_requests SET
    estimated_value = $2,
    updated_at = NOW()
WHERE id = $1;

-- name: RejectPurchaseRequest :exec
UPDATE purchase_requests SET
    status = 'rejected',
    updated_at = NOW()
WHERE id = $1;
