package notifications

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the notification service.
type Repository interface {
	// Notifications
	CreateNotification(ctx context.Context, arg CreateNotificationParams) (db.Notification, error)
	GetNotificationByID(ctx context.Context, id uuid.UUID) (db.Notification, error)
	ListNotificationsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]db.Notification, error)
	CountUnreadByUser(ctx context.Context, userID uuid.UUID) (int64, error)
	CountByUser(ctx context.Context, userID uuid.UUID) (int64, error)
	MarkAsRead(ctx context.Context, id uuid.UUID, userID uuid.UUID) error
	MarkAllAsRead(ctx context.Context, userID uuid.UUID) error
	DeleteOldestReadNotifications(ctx context.Context, userID uuid.UUID, maxKeep int) error

	// Email retry tracking
	IncrementEmailRetry(ctx context.Context, id uuid.UUID) error
	MarkEmailSent(ctx context.Context, id uuid.UUID) error
	ListPendingEmailNotifications(ctx context.Context, maxRetries int) ([]db.Notification, error)

	// Notification Preferences
	GetPreferencesByUser(ctx context.Context, userID uuid.UUID) ([]db.NotificationPreference, error)
	GetPreference(ctx context.Context, userID uuid.UUID, eventType string) (*db.NotificationPreference, error)
	UpsertPreference(ctx context.Context, arg UpsertPreferenceParams) (db.NotificationPreference, error)
}

// CreateNotificationParams holds parameters for creating a notification.
type CreateNotificationParams struct {
	UserID    uuid.UUID
	EventType string
	Title     string
	Body      string
	Payload   json.RawMessage
}

// UpsertPreferenceParams holds parameters for upserting a notification preference.
type UpsertPreferenceParams struct {
	UserID       uuid.UUID
	EventType    string
	InAppEnabled bool
	EmailEnabled bool
}

// repository implements Repository using raw queries against the database.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new notifications repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

// CreateNotification inserts a new notification record.
func (r *repository) CreateNotification(ctx context.Context, arg CreateNotificationParams) (db.Notification, error) {
	query := `
		INSERT INTO notifications (user_id, event_type, title, body, payload)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, user_id, event_type, title, body, payload, is_read, read_at,
			email_sent, email_retry_count, created_at
	`

	row := r.dbtx.QueryRow(ctx, query,
		arg.UserID, arg.EventType, arg.Title, arg.Body, arg.Payload,
	)

	var n db.Notification
	err := row.Scan(
		&n.ID, &n.UserID, &n.EventType, &n.Title, &n.Body, &n.Payload,
		&n.IsRead, &n.ReadAt, &n.EmailSent, &n.EmailRetryCount, &n.CreatedAt,
	)
	if err != nil {
		return db.Notification{}, fmt.Errorf("inserting notification: %w", err)
	}

	return n, nil
}

// GetNotificationByID retrieves a notification by ID.
func (r *repository) GetNotificationByID(ctx context.Context, id uuid.UUID) (db.Notification, error) {
	query := `
		SELECT id, user_id, event_type, title, body, payload, is_read, read_at,
			email_sent, email_retry_count, created_at
		FROM notifications
		WHERE id = $1
	`

	row := r.dbtx.QueryRow(ctx, query, id)
	var n db.Notification
	err := row.Scan(
		&n.ID, &n.UserID, &n.EventType, &n.Title, &n.Body, &n.Payload,
		&n.IsRead, &n.ReadAt, &n.EmailSent, &n.EmailRetryCount, &n.CreatedAt,
	)
	if err != nil {
		return db.Notification{}, err
	}

	return n, nil
}

// ListNotificationsByUser returns notifications for a user in reverse chronological order.
func (r *repository) ListNotificationsByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]db.Notification, error) {
	query := `
		SELECT id, user_id, event_type, title, body, payload, is_read, read_at,
			email_sent, email_retry_count, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.dbtx.Query(ctx, query, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []db.Notification
	for rows.Next() {
		var n db.Notification
		err := rows.Scan(
			&n.ID, &n.UserID, &n.EventType, &n.Title, &n.Body, &n.Payload,
			&n.IsRead, &n.ReadAt, &n.EmailSent, &n.EmailRetryCount, &n.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}

	return notifications, rows.Err()
}

// CountUnreadByUser returns the count of unread notifications for a user.
func (r *repository) CountUnreadByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM notifications WHERE user_id = $1 AND is_read = false`
	row := r.dbtx.QueryRow(ctx, query, userID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

// CountByUser returns the total count of notifications for a user.
func (r *repository) CountByUser(ctx context.Context, userID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM notifications WHERE user_id = $1`
	row := r.dbtx.QueryRow(ctx, query, userID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

// MarkAsRead marks a notification as read for the given user.
func (r *repository) MarkAsRead(ctx context.Context, id uuid.UUID, userID uuid.UUID) error {
	query := `
		UPDATE notifications
		SET is_read = true, read_at = $3
		WHERE id = $1 AND user_id = $2 AND is_read = false
	`
	now := time.Now()
	readAt := pgtype.Timestamptz{Time: now, Valid: true}
	_, err := r.dbtx.Exec(ctx, query, id, userID, readAt)
	return err
}

func (r *repository) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE notifications
		SET is_read = true, read_at = $2
		WHERE user_id = $1 AND is_read = false
	`
	readAt := pgtype.Timestamptz{Time: time.Now(), Valid: true}
	_, err := r.dbtx.Exec(ctx, query, userID, readAt)
	return err
}

// DeleteOldestReadNotifications removes oldest read notifications when user exceeds maxKeep limit.
// Keeps the most recent maxKeep notifications, deleting oldest read ones first.
func (r *repository) DeleteOldestReadNotifications(ctx context.Context, userID uuid.UUID, maxKeep int) error {
	query := `
		DELETE FROM notifications
		WHERE id IN (
			SELECT id FROM notifications
			WHERE user_id = $1 AND is_read = true
			ORDER BY created_at ASC
			LIMIT (
				SELECT GREATEST(0, COUNT(*) - $2)
				FROM notifications
				WHERE user_id = $1
			)
		)
	`
	_, err := r.dbtx.Exec(ctx, query, userID, maxKeep)
	return err
}

// IncrementEmailRetry increments the email retry count for a notification.
func (r *repository) IncrementEmailRetry(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE notifications SET email_retry_count = email_retry_count + 1 WHERE id = $1`
	_, err := r.dbtx.Exec(ctx, query, id)
	return err
}

// MarkEmailSent marks a notification's email as sent.
func (r *repository) MarkEmailSent(ctx context.Context, id uuid.UUID) error {
	query := `UPDATE notifications SET email_sent = true WHERE id = $1`
	_, err := r.dbtx.Exec(ctx, query, id)
	return err
}

// ListPendingEmailNotifications returns notifications that need email delivery (not sent, retries < max).
func (r *repository) ListPendingEmailNotifications(ctx context.Context, maxRetries int) ([]db.Notification, error) {
	query := `
		SELECT id, user_id, event_type, title, body, payload, is_read, read_at,
			email_sent, email_retry_count, created_at
		FROM notifications
		WHERE email_sent = false AND email_retry_count < $1
		ORDER BY created_at ASC
		LIMIT 100
	`

	rows, err := r.dbtx.Query(ctx, query, maxRetries)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []db.Notification
	for rows.Next() {
		var n db.Notification
		err := rows.Scan(
			&n.ID, &n.UserID, &n.EventType, &n.Title, &n.Body, &n.Payload,
			&n.IsRead, &n.ReadAt, &n.EmailSent, &n.EmailRetryCount, &n.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		notifications = append(notifications, n)
	}

	return notifications, rows.Err()
}

// GetPreferencesByUser returns all notification preferences for a user.
func (r *repository) GetPreferencesByUser(ctx context.Context, userID uuid.UUID) ([]db.NotificationPreference, error) {
	query := `
		SELECT id, user_id, event_type, in_app_enabled, email_enabled
		FROM notification_preferences
		WHERE user_id = $1
		ORDER BY event_type ASC
	`

	rows, err := r.dbtx.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prefs []db.NotificationPreference
	for rows.Next() {
		var p db.NotificationPreference
		err := rows.Scan(&p.ID, &p.UserID, &p.EventType, &p.InAppEnabled, &p.EmailEnabled)
		if err != nil {
			return nil, err
		}
		prefs = append(prefs, p)
	}

	return prefs, rows.Err()
}

// GetPreference returns a single notification preference for a user and event type.
func (r *repository) GetPreference(ctx context.Context, userID uuid.UUID, eventType string) (*db.NotificationPreference, error) {
	query := `
		SELECT id, user_id, event_type, in_app_enabled, email_enabled
		FROM notification_preferences
		WHERE user_id = $1 AND event_type = $2
	`

	row := r.dbtx.QueryRow(ctx, query, userID, eventType)
	var p db.NotificationPreference
	err := row.Scan(&p.ID, &p.UserID, &p.EventType, &p.InAppEnabled, &p.EmailEnabled)
	if err != nil {
		return nil, err
	}

	return &p, nil
}

// UpsertPreference inserts or updates a notification preference.
func (r *repository) UpsertPreference(ctx context.Context, arg UpsertPreferenceParams) (db.NotificationPreference, error) {
	query := `
		INSERT INTO notification_preferences (user_id, event_type, in_app_enabled, email_enabled)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, event_type)
		DO UPDATE SET in_app_enabled = EXCLUDED.in_app_enabled, email_enabled = EXCLUDED.email_enabled
		RETURNING id, user_id, event_type, in_app_enabled, email_enabled
	`

	row := r.dbtx.QueryRow(ctx, query, arg.UserID, arg.EventType, arg.InAppEnabled, arg.EmailEnabled)
	var p db.NotificationPreference
	err := row.Scan(&p.ID, &p.UserID, &p.EventType, &p.InAppEnabled, &p.EmailEnabled)
	if err != nil {
		return db.NotificationPreference{}, fmt.Errorf("upserting notification preference: %w", err)
	}

	return p, nil
}
