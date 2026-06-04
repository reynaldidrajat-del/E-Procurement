-- Contracts queries
-- Contract, milestones, VOs

-- name: GetContractByID :one
SELECT * FROM contracts WHERE id = $1;

-- name: GetContractByNumber :one
SELECT * FROM contracts WHERE contract_number = $1;

-- name: ListContracts :many
SELECT * FROM contracts
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListContractsByProject :many
SELECT * FROM contracts
WHERE project_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListContractsByVendor :many
SELECT * FROM contracts
WHERE vendor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListContractsByStatus :many
SELECT * FROM contracts
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateContract :one
INSERT INTO contracts (
    contract_number, title, vendor_id, project_id, scope,
    original_value, current_value, contract_type,
    start_date, end_date, payment_terms,
    retention_percentage, liquidated_damages_rate,
    defect_liability_days, insurance_requirements,
    performance_bond_percentage, advance_payment_bond_percentage,
    change_order_rules, termination_clause, status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21)
RETURNING *;

-- name: UpdateContractStatus :exec
UPDATE contracts SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: UpdateContractValue :exec
UPDATE contracts SET current_value = $2, updated_at = NOW() WHERE id = $1;

-- name: UpdateContractEndDate :exec
UPDATE contracts SET revised_end_date = $2, updated_at = NOW() WHERE id = $1;

-- name: DeleteContract :exec
DELETE FROM contracts WHERE id = $1;

-- Contract Milestones

-- name: GetContractMilestoneByID :one
SELECT * FROM contract_milestones WHERE id = $1;

-- name: ListContractMilestones :many
SELECT * FROM contract_milestones WHERE contract_id = $1 ORDER BY due_date;

-- name: ListOverdueMilestones :many
SELECT * FROM contract_milestones
WHERE status = 'pending' AND due_date < NOW()
ORDER BY due_date;

-- name: CreateContractMilestone :one
INSERT INTO contract_milestones (contract_id, description, due_date, deliverable, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateMilestoneStatus :exec
UPDATE contract_milestones SET status = $2, completed_at = NOW() WHERE id = $1;

-- name: DeleteContractMilestone :exec
DELETE FROM contract_milestones WHERE id = $1;

-- Variation Orders

-- name: GetVariationOrderByID :one
SELECT * FROM variation_orders WHERE id = $1;

-- name: GetVariationOrderByNumber :one
SELECT * FROM variation_orders WHERE vo_number = $1;

-- name: ListVariationOrdersByContract :many
SELECT * FROM variation_orders WHERE contract_id = $1 ORDER BY created_at;

-- name: ListVariationOrdersByStatus :many
SELECT * FROM variation_orders
WHERE contract_id = $1 AND status = $2
ORDER BY created_at;

-- name: CreateVariationOrder :one
INSERT INTO variation_orders (
    vo_number, contract_id, reason, scope_change,
    quantity_change, price_change, schedule_impact_days,
    status, created_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpdateVariationOrderStatus :exec
UPDATE variation_orders SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: RejectVariationOrder :exec
UPDATE variation_orders SET
    status = 'rejected',
    rejection_reason = $2,
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteVariationOrder :exec
DELETE FROM variation_orders WHERE id = $1;

-- name: SumApprovedVOPriceChanges :one
SELECT COALESCE(SUM(price_change), 0)::NUMERIC(15,2) AS total
FROM variation_orders WHERE contract_id = $1 AND status = 'approved';
