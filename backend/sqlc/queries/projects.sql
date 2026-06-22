-- Projects queries
-- CRUD for projects, WBS, cost codes

-- name: GetProjectByID :one
SELECT * FROM projects WHERE id = $1;

-- name: GetProjectByCode :one
SELECT * FROM projects WHERE project_code = $1;

-- name: ListProjects :many
SELECT * FROM projects
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListProjectsByStatus :many
SELECT * FROM projects
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateProject :one
INSERT INTO projects (project_code, name, location, start_date, end_date, status, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateProject :one
UPDATE projects SET
    name = $2,
    location = $3,
    start_date = $4,
    end_date = $5,
    status = $6,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateProjectStatus :one
UPDATE projects SET
    status = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteProject :exec
DELETE FROM projects WHERE id = $1;

-- name: CountProjects :one
SELECT COUNT(*) FROM projects;

-- name: ListProjectBudgetOverviews :many
SELECT
    p.id AS project_id,
    p.project_code,
    p.name,
    p.location,
    p.start_date,
    p.end_date,
    p.status,
    p.currency,
    COALESCE(SUM(bl.original_budget) FILTER (WHERE bl.id IS NOT NULL), 0::numeric)::numeric(15,2) AS total_original_budget,
    COALESCE(SUM(bl.approved_budget) FILTER (WHERE bl.id IS NOT NULL), 0::numeric)::numeric(15,2) AS total_approved_budget,
    COALESCE(SUM(bl.revised_budget) FILTER (WHERE bl.id IS NOT NULL), 0::numeric)::numeric(15,2) AS total_revised_budget,
    COALESCE(SUM(bl.committed_cost) FILTER (WHERE bl.id IS NOT NULL), 0::numeric)::numeric(15,2) AS total_committed_cost,
    COALESCE(SUM(bl.actual_cost) FILTER (WHERE bl.id IS NOT NULL), 0::numeric)::numeric(15,2) AS total_actual_cost,
    COALESCE(SUM(bl.forecast_final_cost) FILTER (WHERE bl.id IS NOT NULL), 0::numeric)::numeric(15,2) AS total_forecast_final_cost,
    COALESCE(SUM(GREATEST(bl.approved_budget - bl.committed_cost, 0::numeric)) FILTER (WHERE bl.id IS NOT NULL), 0::numeric)::numeric(15,2) AS total_available_budget,
    COALESCE(SUM(bl.approved_budget) FILTER (WHERE bl.is_contingency), 0::numeric)::numeric(15,2) AS total_contingency_budget,
    COALESCE(SUM(bl.forecast_final_cost) FILTER (WHERE bl.is_unbudgeted), 0::numeric)::numeric(15,2) AS total_unbudgeted_exposure,
    COUNT(bl.id) AS budget_line_count,
    COUNT(bl.id) FILTER (WHERE bl.is_unbudgeted) AS unbudgeted_line_count
FROM projects p
LEFT JOIN budget_lines bl ON bl.project_id = p.id
GROUP BY
    p.id,
    p.project_code,
    p.name,
    p.location,
    p.start_date,
    p.end_date,
    p.status,
    p.currency,
    p.created_at
ORDER BY p.created_at DESC;

-- WBS queries

-- name: GetWBSByID :one
SELECT * FROM wbs WHERE id = $1;

-- name: ListWBSByProject :many
SELECT * FROM wbs WHERE project_id = $1 ORDER BY level, code;

-- name: ListWBSByParent :many
SELECT * FROM wbs WHERE project_id = $1 AND parent_id = $2 ORDER BY code;

-- name: ListWBSRoots :many
SELECT * FROM wbs WHERE project_id = $1 AND parent_id IS NULL ORDER BY code;

-- name: CreateWBS :one
INSERT INTO wbs (project_id, parent_id, code, name, level)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateWBS :one
UPDATE wbs SET name = $2 WHERE id = $1 RETURNING *;

-- name: DeleteWBS :exec
DELETE FROM wbs WHERE id = $1;

-- Cost Code queries

-- name: GetCostCodeByID :one
SELECT * FROM cost_codes WHERE id = $1;

-- name: ListCostCodesByProject :many
SELECT * FROM cost_codes WHERE project_id = $1 ORDER BY code;

-- name: ListCostCodesByCategory :many
SELECT * FROM cost_codes WHERE project_id = $1 AND category = $2 ORDER BY code;

-- name: CreateCostCode :one
INSERT INTO cost_codes (project_id, code, name, category)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateCostCode :one
UPDATE cost_codes SET name = $2, category = $3 WHERE id = $1 RETURNING *;

-- name: DeleteCostCode :exec
DELETE FROM cost_codes WHERE id = $1;
