-- Rollback Migration 002: Projects, WBS, Cost Codes, Budget Lines

DROP TABLE IF EXISTS budget_lines;
DROP TABLE IF EXISTS cost_codes;
DROP TABLE IF EXISTS wbs;
DROP TABLE IF EXISTS projects;
