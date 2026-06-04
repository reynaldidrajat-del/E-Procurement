-- Files queries
-- File metadata CRUD

-- name: GetFileByID :one
SELECT * FROM files WHERE id = $1;

-- name: ListFilesByUploader :many
SELECT * FROM files
WHERE uploaded_by = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListFileVersions :many
SELECT * FROM files
WHERE id = $1 OR parent_file_id = $1
ORDER BY version;

-- name: CreateFile :one
INSERT INTO files (
    original_name, stored_name, storage_path,
    mime_type, size_bytes, checksum, version,
    parent_file_id, scan_status, uploaded_by
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
RETURNING *;

-- name: UpdateFileScanStatus :exec
UPDATE files SET scan_status = $2 WHERE id = $1;

-- name: DeleteFile :exec
DELETE FROM files WHERE id = $1;

-- name: CountFilesByUploader :one
SELECT COUNT(*) FROM files WHERE uploaded_by = $1;

-- name: ListFilesPendingScan :many
SELECT * FROM files
WHERE scan_status = 'pending_scan'
ORDER BY created_at
LIMIT $1;
