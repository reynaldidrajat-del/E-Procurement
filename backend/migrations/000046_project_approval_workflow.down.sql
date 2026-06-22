-- Rollback Migration 046.

DELETE FROM approval_matrix_steps
WHERE matrix_id = '20260000-0000-0000-0046-000000000001'::uuid;

DELETE FROM approval_matrix
WHERE id = '20260000-0000-0000-0046-000000000001'::uuid;

ALTER TABLE projects
    DROP CONSTRAINT IF EXISTS projects_status_check;

UPDATE projects
SET status = 'draft'
WHERE status IN ('submitted', 'in_review', 'need_revision', 'rejected');

ALTER TABLE projects
    ADD CONSTRAINT projects_status_check
    CHECK (status IN ('draft', 'active', 'on_hold', 'completed', 'cancelled'));
