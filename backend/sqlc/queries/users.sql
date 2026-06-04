-- Users queries
-- CRUD for users, find by email, list with pagination

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsers :many
SELECT * FROM users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListUsersByType :many
SELECT * FROM users
WHERE user_type = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListUsersByStatus :many
SELECT * FROM users
WHERE status = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateUser :one
INSERT INTO users (
    email, password_hash, first_name, last_name,
    user_type, vendor_id, status
) VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateUser :one
UPDATE users SET
    email = $2,
    first_name = $3,
    last_name = $4,
    status = $5,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateUserStatus :exec
UPDATE users SET status = $2, updated_at = NOW() WHERE id = $1;

-- name: UpdateUserMFA :exec
UPDATE users SET mfa_enabled = $2, mfa_secret = $3, updated_at = NOW() WHERE id = $1;

-- name: UpdateUserPassword :exec
UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1;

-- name: IncrementFailedLoginAttempts :exec
UPDATE users SET failed_login_attempts = failed_login_attempts + 1, updated_at = NOW() WHERE id = $1;

-- name: LockUserAccount :exec
UPDATE users SET locked_until = $2, updated_at = NOW() WHERE id = $1;

-- name: ResetFailedLoginAttempts :exec
UPDATE users SET failed_login_attempts = 0, locked_until = NULL, updated_at = NOW() WHERE id = $1;

-- name: UpdateLastLogin :exec
UPDATE users SET last_login_at = NOW(), updated_at = NOW() WHERE id = $1;

-- name: DeleteUser :exec
DELETE FROM users WHERE id = $1;

-- name: CountUsers :one
SELECT COUNT(*) FROM users;

-- name: CountUsersByType :one
SELECT COUNT(*) FROM users WHERE user_type = $1;

-- name: GetUserByAPIKey :one
-- Requirement 27.8: API key authentication for REST API endpoints
SELECT u.* FROM users u
INNER JOIN api_keys ak ON ak.user_id = u.id
WHERE ak.key_hash = $1
  AND ak.status = 'active'
  AND (ak.expires_at IS NULL OR ak.expires_at > NOW());
