-- Approvals queries
-- Approval matrix, requests, steps

-- name: GetApprovalMatrixByID :one
SELECT * FROM approval_matrix WHERE id = $1;

-- name: ListApprovalMatrices :many
SELECT * FROM approval_matrix
WHERE is_active = true
ORDER BY object_type, min_value;

-- name: ListApprovalMatricesByType :many
SELECT * FROM approval_matrix
WHERE object_type = $1 AND is_active = true
ORDER BY min_value;

-- name: FindApprovalMatrix :one
SELECT * FROM approval_matrix
WHERE object_type = $1
  AND is_active = true
  AND (min_value IS NULL OR min_value <= $2)
  AND (max_value IS NULL OR max_value >= $2)
  AND (risk_level IS NULL OR risk_level = $3)
  AND (procurement_route IS NULL OR procurement_route = $4)
ORDER BY
  CASE WHEN risk_level IS NULL THEN 1 ELSE 0 END,
  CASE WHEN procurement_route IS NULL THEN 1 ELSE 0 END,
  min_value DESC NULLS LAST,
  max_value ASC NULLS LAST,
  created_at DESC
LIMIT 1;

-- name: CreateApprovalMatrix :one
INSERT INTO approval_matrix (object_type, min_value, max_value, risk_level, procurement_route, project_id, is_active)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateApprovalMatrix :exec
UPDATE approval_matrix SET
    min_value = $2,
    max_value = $3,
    risk_level = $4,
    procurement_route = $5,
    is_active = $6
WHERE id = $1;

-- name: DeleteApprovalMatrix :exec
DELETE FROM approval_matrix WHERE id = $1;

-- Approval Matrix Steps

-- name: ListApprovalMatrixSteps :many
SELECT * FROM approval_matrix_steps WHERE matrix_id = $1 ORDER BY step_order;

-- name: CreateApprovalMatrixStep :one
INSERT INTO approval_matrix_steps (matrix_id, step_order, approver_role_id, sla_hours)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateApprovalMatrixStep :exec
UPDATE approval_matrix_steps SET approver_role_id = $2, sla_hours = $3
WHERE id = $1;

-- name: DeleteApprovalMatrixStepsByMatrix :exec
DELETE FROM approval_matrix_steps WHERE matrix_id = $1;

-- Approval Requests

-- name: GetApprovalRequestByID :one
SELECT * FROM approval_requests WHERE id = $1;

-- name: GetApprovalRequestByObject :one
SELECT * FROM approval_requests
WHERE object_type = $1 AND object_id = $2
ORDER BY created_at DESC
LIMIT 1;

-- name: ListApprovalRequestsByStatus :many
SELECT * FROM approval_requests
WHERE status = $1
ORDER BY submitted_at DESC
LIMIT $2 OFFSET $3;

-- name: ListApprovalRequestsBySubmitter :many
SELECT * FROM approval_requests
WHERE submitted_by = $1
ORDER BY submitted_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateApprovalRequest :one
INSERT INTO approval_requests (object_type, object_id, matrix_id, status, submitted_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateApprovalRequestStatus :exec
UPDATE approval_requests SET status = $2 WHERE id = $1;

-- name: CompleteApprovalRequest :exec
UPDATE approval_requests SET status = $2, completed_at = NOW() WHERE id = $1;

-- name: DeleteApprovalRequest :exec
DELETE FROM approval_requests WHERE id = $1;

-- Approval Steps

-- name: GetApprovalStepByID :one
SELECT * FROM approval_steps WHERE id = $1;

-- name: ListApprovalSteps :many
SELECT * FROM approval_steps WHERE request_id = $1 ORDER BY step_order;

-- name: GetCurrentApprovalStep :one
SELECT * FROM approval_steps
WHERE request_id = $1 AND decision IS NULL
ORDER BY step_order
LIMIT 1;

-- name: CreateApprovalStep :one
INSERT INTO approval_steps (request_id, step_order, approver_role_id, approver_id, sla_deadline)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: DecideApprovalStep :exec
UPDATE approval_steps SET
    decision = $2,
    remarks = $3,
    approver_id = $4,
    delegate_id = $5,
    decided_at = NOW()
WHERE id = $1;

-- name: ListOverdueApprovalSteps :many
SELECT * FROM approval_steps
WHERE decision IS NULL AND sla_deadline < NOW()
ORDER BY sla_deadline;

-- name: ListPendingApprovalStepsByRole :many
SELECT * FROM approval_steps
WHERE approver_role_id = $1 AND decision IS NULL
ORDER BY sla_deadline;
