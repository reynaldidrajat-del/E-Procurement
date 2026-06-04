-- Audit queries
-- Audit log insert, search

-- name: CreateAuditLog :exec
INSERT INTO audit_logs (
    actor_id, actor_type, action, object_type, object_id,
    before_state, after_state, ip_address, user_agent
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9);

-- name: ListAuditLogs :many
SELECT * FROM audit_logs
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListAuditLogsByActor :many
SELECT * FROM audit_logs
WHERE actor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListAuditLogsByObject :many
SELECT * FROM audit_logs
WHERE object_type = $1 AND object_id = $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: ListAuditLogsByAction :many
SELECT * FROM audit_logs
WHERE action = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListAuditLogsByDateRange :many
SELECT * FROM audit_logs
WHERE created_at >= $1 AND created_at <= $2
ORDER BY created_at DESC
LIMIT $3 OFFSET $4;

-- name: SearchAuditLogs :many
SELECT * FROM audit_logs
WHERE (actor_id = $1 OR $1 IS NULL)
  AND (object_type = $2 OR $2 IS NULL)
  AND (action = $3 OR $3 IS NULL)
  AND created_at >= $4
  AND created_at <= $5
ORDER BY created_at DESC
LIMIT $6 OFFSET $7;

-- name: CountAuditLogs :one
SELECT COUNT(*) FROM audit_logs;

-- name: CountAuditLogsByObject :one
SELECT COUNT(*) FROM audit_logs WHERE object_type = $1 AND object_id = $2;
