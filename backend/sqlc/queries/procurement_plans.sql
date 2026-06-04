-- Procurement Plans queries
-- Plan and package CRUD

-- name: GetProcurementPlanByID :one
SELECT * FROM procurement_plans WHERE id = $1;

-- name: ListProcurementPlansByProject :many
SELECT * FROM procurement_plans
WHERE project_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListProcurementPlansByStatus :many
SELECT * FROM procurement_plans
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateProcurementPlan :one
INSERT INTO procurement_plans (project_id, plan_name, fiscal_year, status, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateProcurementPlan :one
UPDATE procurement_plans SET
    plan_name = $2,
    fiscal_year = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: ApproveProcurementPlan :exec
UPDATE procurement_plans SET
    status = 'approved',
    approved_by = $2,
    approved_at = NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: LockProcurementPlan :exec
UPDATE procurement_plans SET
    status = 'locked',
    locked_at = NOW(),
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteProcurementPlan :exec
DELETE FROM procurement_plans WHERE id = $1;

-- Procurement Packages

-- name: GetProcurementPackageByID :one
SELECT * FROM procurement_packages WHERE id = $1;

-- name: ListProcurementPackagesByPlan :many
SELECT * FROM procurement_packages
WHERE plan_id = $1
ORDER BY package_code;

-- name: ListProcurementPackagesByStatus :many
SELECT * FROM procurement_packages
WHERE plan_id = $1 AND status = $2
ORDER BY package_code;

-- name: CreateProcurementPackage :one
INSERT INTO procurement_packages (
    plan_id, package_code, description, wbs_id, cost_code_id,
    budget_line_id, estimated_value, procurement_route, risk_level,
    planned_rfq_date, planned_po_date, planned_delivery_date, status
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: UpdateProcurementPackage :one
UPDATE procurement_packages SET
    description = $2,
    wbs_id = $3,
    cost_code_id = $4,
    budget_line_id = $5,
    estimated_value = $6,
    procurement_route = $7,
    risk_level = $8,
    planned_rfq_date = $9,
    planned_po_date = $10,
    planned_delivery_date = $11,
    status = $12,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateProcurementPackageStatus :exec
UPDATE procurement_packages SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: DeleteProcurementPackage :exec
DELETE FROM procurement_packages WHERE id = $1;

-- name: SumPackageEstimatedValueByPlan :one
SELECT COALESCE(SUM(estimated_value), 0)::NUMERIC(15,2) AS total
FROM procurement_packages WHERE plan_id = $1;
