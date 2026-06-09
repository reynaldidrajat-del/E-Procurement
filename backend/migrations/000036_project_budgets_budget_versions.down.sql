-- Rollback Migration 036: Drop Project Budgets and Budget Versions

DROP INDEX IF EXISTS idx_budget_versions_project_id;
DROP INDEX IF EXISTS idx_project_budgets_status;
DROP INDEX IF EXISTS idx_project_budgets_project_id;

DROP TABLE IF EXISTS budget_versions;
DROP TABLE IF EXISTS project_budgets;
