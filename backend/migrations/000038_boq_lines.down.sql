-- Rollback: drop boq_lines table and its indexes

DROP INDEX IF EXISTS idx_boq_lines_project;
DROP INDEX IF EXISTS idx_boq_lines_wbs;
DROP TABLE IF EXISTS boq_lines;
