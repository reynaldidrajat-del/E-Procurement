-- Budget queries
-- Budget line CRUD, lock, update committed cost

-- name: GetBudgetLineByID :one
SELECT * FROM budget_lines WHERE id = $1;

-- name: GetBudgetLineForUpdate :one
SELECT * FROM budget_lines WHERE id = $1 FOR UPDATE;

-- name: GetBudgetLineByKeys :one
SELECT * FROM budget_lines
WHERE project_id = $1 AND wbs_id = $2 AND cost_code_id = $3;

-- name: GetBudgetLineByKeysForUpdate :one
SELECT * FROM budget_lines
WHERE project_id = $1 AND wbs_id = $2 AND cost_code_id = $3
FOR UPDATE;

-- name: ListBudgetLinesByProject :many
SELECT * FROM budget_lines WHERE project_id = $1 ORDER BY created_at;

-- name: CreateBudgetLine :one
INSERT INTO budget_lines (
    project_id, wbs_id, cost_code_id,
    original_budget, approved_budget, revised_budget,
    committed_cost, actual_cost, forecast_final_cost
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: CreateBudgetLineWithFlags :one
INSERT INTO budget_lines (
    project_id, wbs_id, cost_code_id,
    original_budget, approved_budget, revised_budget,
    committed_cost, actual_cost, forecast_final_cost,
    is_contingency, is_unbudgeted, notes
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
RETURNING *;

-- name: UpdateBudgetLine :one
UPDATE budget_lines SET
    original_budget = $2,
    approved_budget = $3,
    revised_budget = $4,
    forecast_final_cost = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: LockBudgetLine :exec
UPDATE budget_lines SET is_locked = true, locked_at = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: UnlockBudgetLine :exec
UPDATE budget_lines SET is_locked = false, locked_at = NULL, updated_at = NOW()
WHERE id = $1;

-- name: AddCommittedCost :exec
UPDATE budget_lines SET
    committed_cost = committed_cost + $2,
    updated_at = NOW()
WHERE id = $1;

-- name: ReleaseCommittedCost :exec
UPDATE budget_lines SET
    committed_cost = committed_cost - $2,
    updated_at = NOW()
WHERE id = $1;

-- name: AddActualCost :exec
UPDATE budget_lines SET
    actual_cost = actual_cost + $2,
    updated_at = NOW()
WHERE id = $1;

-- name: DeleteBudgetLine :exec
DELETE FROM budget_lines WHERE id = $1;

-- name: CountBudgetLinesByProject :one
SELECT COUNT(*) FROM budget_lines WHERE project_id = $1;

-- name: ListBudgetTransfersByProject :many
SELECT * FROM budget_transfers
WHERE project_id = $1
ORDER BY created_at DESC;

-- name: GetBudgetTransferByID :one
SELECT * FROM budget_transfers WHERE id = $1;

-- name: CreateBudgetTransfer :one
INSERT INTO budget_transfers (
    project_id, transfer_number, description, reason, status, total_amount, requested_by
) VALUES ($1, $2, $3, $4, 'submitted', $5, $6)
RETURNING *;

-- name: CreateBudgetTransferItem :one
INSERT INTO budget_transfer_items (
    transfer_id, from_budget_line_id, to_budget_line_id, amount, notes
) VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: ListBudgetTransferItemsByTransfer :many
SELECT * FROM budget_transfer_items
WHERE transfer_id = $1
ORDER BY created_at;

-- name: ApproveBudgetTransfer :one
UPDATE budget_transfers SET
    status = 'approved',
    approved_by = $2,
    approved_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND status = 'submitted'
RETURNING *;

-- name: RejectBudgetTransfer :one
UPDATE budget_transfers SET
    status = 'rejected',
    approved_by = $2,
    approved_at = NOW(),
    rejected_reason = $3,
    updated_at = NOW()
WHERE id = $1 AND status = 'submitted'
RETURNING *;

-- name: DecreaseBudgetLineAllocation :exec
UPDATE budget_lines SET
    approved_budget = approved_budget - $2,
    updated_at = NOW()
WHERE id = $1;

-- name: IncreaseBudgetLineAllocation :exec
UPDATE budget_lines SET
    approved_budget = approved_budget + $2,
    updated_at = NOW()
WHERE id = $1;
