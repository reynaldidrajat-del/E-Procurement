-- Drop budget_increase_requests table and its indexes

DROP INDEX IF EXISTS idx_budget_increase_requests_requested_by;
DROP INDEX IF EXISTS idx_budget_increase_requests_status;
DROP INDEX IF EXISTS idx_budget_increase_requests_project_id;
DROP TABLE IF EXISTS budget_increase_requests;
