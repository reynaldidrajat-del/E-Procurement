-- Orders queries
-- PO CRUD, line items

-- name: GetPurchaseOrderByID :one
SELECT * FROM purchase_orders WHERE id = $1;

-- name: GetPurchaseOrderByNumber :one
SELECT * FROM purchase_orders WHERE po_number = $1;

-- name: ListPurchaseOrders :many
SELECT * FROM purchase_orders
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListPurchaseOrdersByProject :many
SELECT * FROM purchase_orders
WHERE project_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPurchaseOrdersByVendor :many
SELECT * FROM purchase_orders
WHERE vendor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPurchaseOrdersByStatus :many
SELECT * FROM purchase_orders
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreatePurchaseOrder :one
INSERT INTO purchase_orders (
    po_number, project_id, vendor_id, rfq_id, award_reference,
    total_value, tax_amount, payment_terms, warranty_months,
    retention_percentage, status, budget_line_id, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: UpdatePurchaseOrderStatus :exec
UPDATE purchase_orders SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: IssuePurchaseOrder :exec
UPDATE purchase_orders SET status = 'issued', issued_at = NOW(), updated_at = NOW() WHERE id = $1;

-- name: AcknowledgePurchaseOrder :exec
UPDATE purchase_orders SET status = 'acknowledged', acknowledged_at = NOW(), updated_at = NOW() WHERE id = $1;

-- name: CancelPurchaseOrder :exec
UPDATE purchase_orders SET
    status = 'cancelled',
    cancellation_reason = $2,
    updated_at = NOW()
WHERE id = $1;

-- name: DeletePurchaseOrder :exec
DELETE FROM purchase_orders WHERE id = $1;

-- name: CountPurchaseOrdersByStatus :one
SELECT COUNT(*) FROM purchase_orders WHERE status = $1;

-- PO Line Items

-- name: GetPOLineItemByID :one
SELECT * FROM po_line_items WHERE id = $1;

-- name: ListPOLineItems :many
SELECT * FROM po_line_items WHERE po_id = $1 ORDER BY sort_order;

-- name: CreatePOLineItem :one
INSERT INTO po_line_items (
    po_id, description, quantity, unit, unit_price,
    tax_rate, total_price, delivery_date, delivery_location, sort_order
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdatePOLineItem :one
UPDATE po_line_items SET
    description = $2,
    quantity = $3,
    unit = $4,
    unit_price = $5,
    tax_rate = $6,
    total_price = $7,
    delivery_date = $8,
    delivery_location = $9
WHERE id = $1
RETURNING *;

-- name: DeletePOLineItem :exec
DELETE FROM po_line_items WHERE id = $1;

-- name: DeletePOLineItemsByPO :exec
DELETE FROM po_line_items WHERE po_id = $1;

-- name: GetNextPOSequence :one
SELECT COALESCE(MAX(CAST(SUBSTRING(po_number FROM '^PO-[0-9]{4}-([0-9]+)$') AS INTEGER)), 0) + 1
FROM purchase_orders
WHERE po_number LIKE 'PO-' || $1 || '-%';
