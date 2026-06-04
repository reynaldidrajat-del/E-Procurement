-- Notifications queries
-- Notification CRUD, preferences

-- name: GetNotificationByID :one
SELECT * FROM notifications WHERE id = $1;

-- name: ListNotificationsByUser :many
SELECT * FROM notifications
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListUnreadNotificationsByUser :many
SELECT * FROM notifications
WHERE user_id = $1 AND is_read = false
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateNotification :one
INSERT INTO notifications (user_id, event_type, title, body, payload)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: MarkNotificationRead :exec
UPDATE notifications SET is_read = true, read_at = NOW() WHERE id = $1;

-- name: MarkAllNotificationsRead :exec
UPDATE notifications SET is_read = true, read_at = NOW()
WHERE user_id = $1 AND is_read = false;

-- name: MarkNotificationEmailSent :exec
UPDATE notifications SET email_sent = true WHERE id = $1;

-- name: IncrementEmailRetryCount :exec
UPDATE notifications SET email_retry_count = email_retry_count + 1 WHERE id = $1;

-- name: DeleteNotification :exec
DELETE FROM notifications WHERE id = $1;

-- name: CountUnreadNotifications :one
SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false;

-- name: ListPendingEmailNotifications :many
SELECT * FROM notifications
WHERE email_sent = false AND email_retry_count < 3
ORDER BY created_at
LIMIT $1;

-- Notification Preferences

-- name: GetNotificationPreference :one
SELECT * FROM notification_preferences
WHERE user_id = $1 AND event_type = $2;

-- name: ListNotificationPreferences :many
SELECT * FROM notification_preferences
WHERE user_id = $1
ORDER BY event_type;

-- name: UpsertNotificationPreference :one
INSERT INTO notification_preferences (user_id, event_type, in_app_enabled, email_enabled)
VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, event_type)
DO UPDATE SET in_app_enabled = $3, email_enabled = $4
RETURNING *;

-- name: DeleteNotificationPreference :exec
DELETE FROM notification_preferences WHERE user_id = $1 AND event_type = $2;
