-- Roles queries
-- CRUD for roles, assign/remove permissions

-- name: GetRoleByID :one
SELECT * FROM roles WHERE id = $1;

-- name: GetRoleByName :one
SELECT * FROM roles WHERE name = $1;

-- name: ListRoles :many
SELECT * FROM roles ORDER BY name;

-- name: ListRolesByType :many
SELECT * FROM roles WHERE role_type = $1 ORDER BY name;

-- name: CreateRole :one
INSERT INTO roles (name, description, role_type)
VALUES ($1, $2, $3)
RETURNING *;

-- name: UpdateRole :one
UPDATE roles SET name = $2, description = $3
WHERE id = $1
RETURNING *;

-- name: DeleteRole :exec
DELETE FROM roles WHERE id = $1;

-- name: AssignRoleToUser :exec
INSERT INTO user_roles (user_id, role_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemoveRoleFromUser :exec
DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2;

-- name: ListUserRoles :many
SELECT r.* FROM roles r
JOIN user_roles ur ON ur.role_id = r.id
WHERE ur.user_id = $1;

-- name: AssignPermissionToRole :exec
INSERT INTO role_permissions (role_id, permission_id)
VALUES ($1, $2)
ON CONFLICT DO NOTHING;

-- name: RemovePermissionFromRole :exec
DELETE FROM role_permissions WHERE role_id = $1 AND permission_id = $2;

-- name: ListRolePermissions :many
SELECT p.* FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
WHERE rp.role_id = $1;

-- name: ListUserPermissions :many
SELECT DISTINCT p.* FROM permissions p
JOIN role_permissions rp ON rp.permission_id = p.id
JOIN user_roles ur ON ur.role_id = rp.role_id
WHERE ur.user_id = $1;

-- name: CreatePermission :one
INSERT INTO permissions (resource, action, description)
VALUES ($1, $2, $3)
RETURNING *;

-- name: ListPermissions :many
SELECT * FROM permissions ORDER BY resource, action;

-- name: CreateLoginHistory :exec
INSERT INTO login_history (user_id, ip_address, user_agent, outcome)
VALUES ($1, $2, $3, $4);

-- name: ListLoginHistory :many
SELECT * FROM login_history
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
