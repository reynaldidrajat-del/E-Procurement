-- Revert Migration 021

DROP INDEX IF EXISTS idx_budget_transfer_items_to;
DROP INDEX IF EXISTS idx_budget_transfer_items_from;
DROP INDEX IF EXISTS idx_budget_transfer_items_transfer_id;
DROP INDEX IF EXISTS idx_budget_transfers_status;
DROP INDEX IF EXISTS idx_budget_transfers_project_id;

DROP TABLE IF EXISTS budget_transfer_items;
DROP TABLE IF EXISTS budget_transfers;

ALTER TABLE budget_lines DROP COLUMN IF EXISTS is_contingency;
ALTER TABLE budget_lines DROP COLUMN IF EXISTS is_unbudgeted;
ALTER TABLE budget_lines DROP COLUMN IF EXISTS notes;

ALTER TABLE projects DROP COLUMN IF EXISTS total_budget;
ALTER TABLE projects DROP COLUMN IF EXISTS contingency_percentage;
ALTER TABLE projects DROP COLUMN IF EXISTS currency;
