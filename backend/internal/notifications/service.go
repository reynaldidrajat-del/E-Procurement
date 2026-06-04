package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrUnauthorized         = errors.New("unauthorized access to notification")
	ErrInvalidInput         = errors.New("invalid input")
	ErrInvalidEventType     = errors.New("invalid event type")
)

// Configuration constants
const (
	MaxNotificationsPerUser = 500
	MaxEmailRetries         = 3
	DefaultPageSize         = 25
	MaxPageSize             = 100
)

// Supported event types for notification triggers (Req 20.1-20.5)
var SupportedEventTypes = []string{
	EventApprovalPending,
	EventApprovalApproved,
	EventApprovalRejected,
	EventApprovalRevision,
	EventApprovalEscalated,
	EventRFQInvitation,
	EventBidDeadlineReminder,
	EventDocumentExpiry,
	EventPaymentStatusChanged,
	EventVendorStatusChanged,
	EventPOAcknowledgment,
	EventContractMilestone,
}

// Event type constants
const (
	EventApprovalPending      = "approval_pending"
	EventApprovalApproved     = "approval_approved"
	EventApprovalRejected     = "approval_rejected"
	EventApprovalRevision     = "approval_revision"
	EventApprovalEscalated    = "approval_escalated"
	EventRFQInvitation        = "rfq_invitation"
	EventBidDeadlineReminder  = "bid_deadline_reminder"
	EventDocumentExpiry       = "document_expiry"
	EventPaymentStatusChanged = "payment_status_changed"
	EventVendorStatusChanged  = "vendor_status_changed"
	EventPOAcknowledgment     = "po_acknowledgment"
	EventContractMilestone    = "contract_milestone"
)

// --- Input Types ---

// SendInput represents the input for sending a notification.
type SendInput struct {
	UserID    uuid.UUID       `json:"user_id" validate:"required"`
	EventType string          `json:"event_type" validate:"required"`
	Title     string          `json:"title" validate:"required,max=200"`
	Body      string          `json:"body" validate:"required"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

// UpdatePreferenceInput represents the input for updating notification preferences.
type UpdatePreferenceInput struct {
	Preferences []PreferenceItem `json:"preferences" validate:"required,min=1,dive"`
}

// PreferenceItem represents a single preference setting.
type PreferenceItem struct {
	EventType    string `json:"event_type" validate:"required"`
	InAppEnabled bool   `json:"in_app_enabled"`
	EmailEnabled bool   `json:"email_enabled"`
}

// --- Response Types ---

// NotificationResponse represents a notification in API responses.
type NotificationResponse struct {
	ID        uuid.UUID       `json:"id"`
	EventType string          `json:"event_type"`
	Title     string          `json:"title"`
	Body      string          `json:"body"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	IsRead    bool            `json:"is_read"`
	ReadAt    *time.Time      `json:"read_at,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// NotificationListResponse represents the notification list with unread count.
type NotificationListResponse struct {
	Notifications []NotificationResponse `json:"notifications"`
	UnreadCount   int64                  `json:"unread_count"`
	Total         int64                  `json:"total"`
}

// PreferenceResponse represents a notification preference in API responses.
type PreferenceResponse struct {
	EventType    string `json:"event_type"`
	InAppEnabled bool   `json:"in_app_enabled"`
	EmailEnabled bool   `json:"email_enabled"`
}

// PreferencesListResponse represents the full preferences list.
type PreferencesListResponse struct {
	Preferences    []PreferenceResponse `json:"preferences"`
	SupportedTypes []string             `json:"supported_types"`
}

// --- Service Interface ---

// Service defines the notification service interface.
type Service interface {
	// Send creates and persists a notification for a user (Req 20.6, 20.8, 20.10).
	// Always persists in-app even if channels are disabled (fallback - Req 20.10).
	// Flags for email delivery by background worker if email is enabled (Req 20.8).
	Send(ctx context.Context, input SendInput) (*NotificationResponse, error)

	// ListNotifications returns notifications for a user in reverse chronological order (Req 20.9).
	ListNotifications(ctx context.Context, userID uuid.UUID, page, pageSize int) (*NotificationListResponse, error)

	// MarkAsRead marks a notification as read (Req 20.6).
	MarkAsRead(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error
	MarkAllAsRead(ctx context.Context, userID uuid.UUID) error

	// GetPreferences returns notification preferences for a user (Req 20.7).
	GetPreferences(ctx context.Context, userID uuid.UUID) (*PreferencesListResponse, error)

	// UpdatePreferences updates notification preferences per event type (Req 20.7).
	UpdatePreferences(ctx context.Context, userID uuid.UUID, input UpdatePreferenceInput) (*PreferencesListResponse, error)

	// GetPendingEmails returns notifications pending email delivery (for background worker).
	GetPendingEmails(ctx context.Context) ([]db.Notification, error)

	// RecordEmailAttempt records an email delivery attempt (for background worker - Req 20.8).
	RecordEmailAttempt(ctx context.Context, notificationID uuid.UUID, success bool) error
}

// --- Service Implementation ---

type service struct {
	repo Repository
}

// NewService creates a new notification service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// Send creates and persists a notification (Req 20.1-20.5, 20.6, 20.8, 20.10).
// Always persists in-app as fallback even if all channels are disabled.
// If email is enabled for this event type, the notification is flagged for the email worker.
func (s *service) Send(ctx context.Context, input SendInput) (*NotificationResponse, error) {
	if input.UserID == uuid.Nil {
		return nil, ErrInvalidInput
	}
	if input.EventType == "" || input.Title == "" || input.Body == "" {
		return nil, ErrInvalidInput
	}

	// Validate event type
	if !isValidEventType(input.EventType) {
		return nil, ErrInvalidEventType
	}

	// Check user preferences for email channel
	emailEnabled := true // default: email enabled
	pref, err := s.repo.GetPreference(ctx, input.UserID, input.EventType)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		log.Error().Err(err).Str("user_id", input.UserID.String()).Msg("failed to get notification preference")
	}
	if pref != nil {
		emailEnabled = pref.EmailEnabled
	}

	// Always persist in-app notification (Req 20.10 - fallback)
	notification, err := s.repo.CreateNotification(ctx, CreateNotificationParams{
		UserID:    input.UserID,
		EventType: input.EventType,
		Title:     input.Title,
		Body:      input.Body,
		Payload:   input.Payload,
	})
	if err != nil {
		return nil, err
	}

	// If email is enabled, the notification stays with email_sent=false for the worker to pick up.
	// If email is disabled, mark as sent so the worker skips it.
	if !emailEnabled {
		_ = s.repo.MarkEmailSent(ctx, notification.ID)
	}

	// Enforce max 500 notifications per user (Req 20.9)
	s.enforceMaxNotifications(ctx, input.UserID)

	log.Info().
		Str("notification_id", notification.ID.String()).
		Str("user_id", input.UserID.String()).
		Str("event_type", input.EventType).
		Bool("email_enabled", emailEnabled).
		Msg("notification sent")

	return toNotificationResponse(notification), nil
}

// ListNotifications returns notifications for a user in reverse chronological order (Req 20.9).
func (s *service) ListNotifications(ctx context.Context, userID uuid.UUID, page, pageSize int) (*NotificationListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		pageSize = DefaultPageSize
	}

	offset := (page - 1) * pageSize

	notifications, err := s.repo.ListNotificationsByUser(ctx, userID, pageSize, offset)
	if err != nil {
		return nil, err
	}

	unreadCount, err := s.repo.CountUnreadByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	total, err := s.repo.CountByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	items := make([]NotificationResponse, 0, len(notifications))
	for _, n := range notifications {
		items = append(items, *toNotificationResponse(n))
	}

	return &NotificationListResponse{
		Notifications: items,
		UnreadCount:   unreadCount,
		Total:         total,
	}, nil
}

func (s *service) MarkAllAsRead(ctx context.Context, userID uuid.UUID) error {
	return s.repo.MarkAllAsRead(ctx, userID)
}

// MarkAsRead marks a notification as read (Req 20.6).
func (s *service) MarkAsRead(ctx context.Context, notificationID uuid.UUID, userID uuid.UUID) error {
	// Verify the notification exists and belongs to the user
	notification, err := s.repo.GetNotificationByID(ctx, notificationID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotificationNotFound
		}
		return err
	}

	if notification.UserID != userID {
		return ErrUnauthorized
	}

	return s.repo.MarkAsRead(ctx, notificationID, userID)
}

// GetPreferences returns notification preferences for a user (Req 20.7).
func (s *service) GetPreferences(ctx context.Context, userID uuid.UUID) (*PreferencesListResponse, error) {
	prefs, err := s.repo.GetPreferencesByUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Build a map of existing preferences
	prefMap := make(map[string]db.NotificationPreference)
	for _, p := range prefs {
		prefMap[p.EventType] = p
	}

	// Return preferences for all supported event types, defaulting to enabled
	items := make([]PreferenceResponse, 0, len(SupportedEventTypes))
	for _, eventType := range SupportedEventTypes {
		if p, ok := prefMap[eventType]; ok {
			items = append(items, PreferenceResponse{
				EventType:    p.EventType,
				InAppEnabled: p.InAppEnabled,
				EmailEnabled: p.EmailEnabled,
			})
		} else {
			// Default: both channels enabled
			items = append(items, PreferenceResponse{
				EventType:    eventType,
				InAppEnabled: true,
				EmailEnabled: true,
			})
		}
	}

	return &PreferencesListResponse{
		Preferences:    items,
		SupportedTypes: SupportedEventTypes,
	}, nil
}

// UpdatePreferences updates notification preferences per event type (Req 20.7).
func (s *service) UpdatePreferences(ctx context.Context, userID uuid.UUID, input UpdatePreferenceInput) (*PreferencesListResponse, error) {
	for _, item := range input.Preferences {
		if !isValidEventType(item.EventType) {
			return nil, ErrInvalidEventType
		}

		_, err := s.repo.UpsertPreference(ctx, UpsertPreferenceParams{
			UserID:       userID,
			EventType:    item.EventType,
			InAppEnabled: item.InAppEnabled,
			EmailEnabled: item.EmailEnabled,
		})
		if err != nil {
			return nil, err
		}
	}

	// Return updated preferences
	return s.GetPreferences(ctx, userID)
}

// GetPendingEmails returns notifications pending email delivery (for background worker).
func (s *service) GetPendingEmails(ctx context.Context) ([]db.Notification, error) {
	return s.repo.ListPendingEmailNotifications(ctx, MaxEmailRetries)
}

// RecordEmailAttempt records an email delivery attempt (Req 20.8).
// On success, marks email as sent. On failure, increments retry count.
// Exponential backoff is handled by the worker scheduling.
func (s *service) RecordEmailAttempt(ctx context.Context, notificationID uuid.UUID, success bool) error {
	if success {
		return s.repo.MarkEmailSent(ctx, notificationID)
	}
	return s.repo.IncrementEmailRetry(ctx, notificationID)
}

// --- Internal Helpers ---

// enforceMaxNotifications ensures a user doesn't exceed MaxNotificationsPerUser (Req 20.9).
// Removes oldest read notifications when the limit is exceeded.
func (s *service) enforceMaxNotifications(ctx context.Context, userID uuid.UUID) {
	err := s.repo.DeleteOldestReadNotifications(ctx, userID, MaxNotificationsPerUser)
	if err != nil {
		log.Error().Err(err).Str("user_id", userID.String()).Msg("failed to enforce max notifications limit")
	}
}

// isValidEventType checks if the event type is supported.
func isValidEventType(eventType string) bool {
	for _, t := range SupportedEventTypes {
		if t == eventType {
			return true
		}
	}
	return false
}

// toNotificationResponse converts a db.Notification to a NotificationResponse.
func toNotificationResponse(n db.Notification) *NotificationResponse {
	resp := &NotificationResponse{
		ID:        n.ID,
		EventType: n.EventType,
		Title:     n.Title,
		Body:      n.Body,
		Payload:   n.Payload,
		IsRead:    n.IsRead,
		CreatedAt: n.CreatedAt,
	}

	if n.ReadAt.Valid {
		resp.ReadAt = &n.ReadAt.Time
	}

	return resp
}
