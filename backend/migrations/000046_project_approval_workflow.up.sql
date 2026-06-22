-- Migration 046: Project approval workflow status and default DoA matrix.

ALTER TABLE projects
    DROP CONSTRAINT IF EXISTS projects_status_check;

ALTER TABLE projects
    ADD CONSTRAINT projects_status_check
    CHECK (status IN (
        'draft',
        'submitted',
        'in_review',
        'need_revision',
        'rejected',
        'active',
        'on_hold',
        'completed',
        'cancelled'
    ));

INSERT INTO approval_matrix (id, object_type, min_value, max_value, risk_level, procurement_route, project_id, is_active)
SELECT
    '20260000-0000-0000-0046-000000000001'::uuid,
    'project',
    0,
    NULL,
    NULL,
    NULL,
    NULL,
    TRUE
WHERE EXISTS (
    SELECT 1 FROM roles WHERE name IN ('director', 'project_manager', 'super_admin')
)
AND NOT EXISTS (
    SELECT 1 FROM approval_matrix WHERE object_type = 'project' AND is_active = TRUE
);

WITH candidate_roles AS (
    SELECT
        roles.id,
        roles.name,
        EXISTS (
            SELECT 1
            FROM user_roles
            JOIN users ON users.id = user_roles.user_id
            WHERE user_roles.role_id = roles.id
              AND users.status = 'active'
        ) AS has_active_user
    FROM roles
    WHERE roles.name IN ('director', 'project_manager', 'super_admin')
)
INSERT INTO approval_matrix_steps (id, matrix_id, step_order, approver_role_id, sla_hours)
SELECT
    '20260000-0000-0000-0046-000000000101'::uuid,
    '20260000-0000-0000-0046-000000000001'::uuid,
    1,
    candidate_roles.id,
    48
FROM candidate_roles
WHERE EXISTS (
    SELECT 1 FROM approval_matrix WHERE id = '20260000-0000-0000-0046-000000000001'::uuid
)
ORDER BY
    CASE WHEN candidate_roles.has_active_user THEN 0 ELSE 1 END,
    CASE candidate_roles.name
        WHEN 'director' THEN 1
        WHEN 'project_manager' THEN 2
        WHEN 'super_admin' THEN 3
        ELSE 4
    END
LIMIT 1
ON CONFLICT (id) DO UPDATE SET
    approver_role_id = EXCLUDED.approver_role_id,
    sla_hours = EXCLUDED.sla_hours;

UPDATE approval_steps AS steps
SET approver_role_id = matrix_steps.approver_role_id
FROM approval_requests AS requests
JOIN approval_matrix_steps AS matrix_steps
  ON matrix_steps.matrix_id = requests.matrix_id
WHERE steps.request_id = requests.id
  AND matrix_steps.step_order = steps.step_order
  AND requests.object_type = 'project'
  AND requests.status IN ('submitted', 'in_review')
  AND requests.matrix_id = '20260000-0000-0000-0046-000000000001'::uuid
  AND steps.decision IS NULL;
