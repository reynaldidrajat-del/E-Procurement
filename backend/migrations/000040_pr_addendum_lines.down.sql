-- Rollback migration 000040: PR Addendum Lines

DROP INDEX IF EXISTS idx_pr_addendum_pr;
DROP TABLE IF EXISTS pr_addendum_lines;
