package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepository struct {
	notifications []db.Notification
	preferences   []db.NotificationPreference
	emailSentIDs  []uuid.UUID
	retryIDs      []uuid.UUID
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		notifications: make([]db.Notification, 0),
		preferences:   make([]db.NotificationPreference, 0),
	}
}

func (m *mockRepository) CreateNotification(_ context.Context, arg CreateNotificationParams) (db.Notification, error) {
	n := db.Notification{
		ID:              uuid.New(),
		UserID:          arg.UserID,
		EventType:       arg.EventType,
		Title:           arg.Title,
		Body:            arg.Body,
		Payload:         arg.Payload,
		IsRead:          false,
		EmailSent:       false,
		EmailRetryCount: 0,
		CreatedAt:       time.Now(),
	}
	m.notifications = append(m.notifications, n)
	return n, nil
}

func (m *mockRepository) GetNotificationByID(_ context.Context, id uuid.UUID) (db.Notification, error) {
	for _, n := range m.notifications {
		if n.ID == id {
			return n, nil
		}
	}
	return db.Notification{}, pgx.ErrNoRows
}

func (m *mockRepository) ListNotificationsByUser(_ context.Context, userID uuid.UUID, limit, offset int) ([]db.Notification, error) {
	var result []db.Notification
	for _, n := range m.notifications {
		if n.UserID == userID {
			result = append(result, n)
		}
	}
	// Apply offset and limit
	if offset >= len(result) {
		return nil, nil
	}
	end := offset + limit
	if end > len(result) {
		end = len(result)
	}
	return result[offset:end], nil
}

func (m *mockRepository) CountUnreadByUser(_ context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	for _, n := range m.notifications {
		if n.UserID == userID && !n.IsRead {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) CountByUser(_ context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	for _, n := range m.notifications {
		if n.UserID == userID {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) MarkAsRead(_ context.Context, id uuid.UUID, userID uuid.UUID) error {
	for i, n := range m.notifications {
		if n.ID == id && n.UserID == userID {
			m.notifications[i].IsRead = true
			m.notifications[i].ReadAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
			return nil
		}
	}
	return nil
}

func (m *mockRepository) MarkAllAsRead(_ context.Context, userID uuid.UUID) error {
	for i, n := range m.notifications {
		if n.UserID == userID {
			m.notifications[i].IsRead = true
			m.notifications[i].ReadAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
		}
	}
	return nil
}

func (m *mockRepository) DeleteOldestReadNotifications(_ context.Context, _ uuid.UUID, _ int) error {
	return nil
}

func (m *mockRepository) IncrementEmailRetry(_ context.Context, id uuid.UUID) error {
	m.retryIDs = append(m.retryIDs, id)
	for i, n := range m.notifications {
		if n.ID == id {
			m.notifications[i].EmailRetryCount++
			return nil
		}
	}
	return nil
}

func (m *mockRepository) MarkEmailSent(_ context.Context, id uuid.UUID) error {
	m.emailSentIDs = append(m.emailSentIDs, id)
	for i, n := range m.notifications {
		if n.ID == id {
			m.notifications[i].EmailSent = true
			return nil
		}
	}
	return nil
}

func (m *mockRepository) ListPendingEmailNotifications(_ context.Context, maxRetries int) ([]db.Notification, error) {
	var result []db.Notification
	for _, n := range m.notifications {
		if !n.EmailSent && int(n.EmailRetryCount) < maxRetries {
			result = append(result, n)
		}
	}
	return result, nil
}

func (m *mockRepository) GetPreferencesByUser(_ context.Context, userID uuid.UUID) ([]db.NotificationPreference, error) {
	var result []db.NotificationPreference
	for _, p := range m.preferences {
		if p.UserID == userID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockRepository) GetPreference(_ context.Context, userID uuid.UUID, eventType string) (*db.NotificationPreference, error) {
	for _, p := range m.preferences {
		if p.UserID == userID && p.EventType == eventType {
			return &p, nil
		}
	}
	return nil, pgx.ErrNoRows
}

func (m *mockRepository) UpsertPreference(_ context.Context, arg UpsertPreferenceParams) (db.NotificationPreference, error) {
	// Check if exists, update
	for i, p := range m.preferences {
		if p.UserID == arg.UserID && p.EventType == arg.EventType {
			m.preferences[i].InAppEnabled = arg.InAppEnabled
			m.preferences[i].EmailEnabled = arg.EmailEnabled
			return m.preferences[i], nil
		}
	}
	// Create new
	pref := db.NotificationPreference{
		ID:           uuid.New(),
		UserID:       arg.UserID,
		EventType:    arg.EventType,
		InAppEnabled: arg.InAppEnabled,
		EmailEnabled: arg.EmailEnabled,
	}
	m.preferences = append(m.preferences, pref)
	return pref, nil
}

// --- Tests ---

func TestSend_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()
	input := SendInput{
		UserID:    userID,
		EventType: EventApprovalPending,
		Title:     "Approval Required",
		Body:      "You have a new approval request",
		Payload:   json.RawMessage(`{"request_id": "abc123"}`),
	}

	result, err := svc.Send(ctx, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result == nil {
		t.Fatal("expected result, got nil")
	}
	if result.EventType != EventApprovalPending {
		t.Errorf("expected event_type %s, got %s", EventApprovalPending, result.EventType)
	}
	if result.Title != "Approval Required" {
		t.Errorf("expected title 'Approval Required', got %s", result.Title)
	}
	if result.IsRead {
		t.Error("expected notification to be unread")
	}

	// Verify notification was persisted
	if len(repo.notifications) != 1 {
		t.Errorf("expected 1 notification in repo, got %d", len(repo.notifications))
	}
}

func TestSend_InvalidEventType(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	input := SendInput{
		UserID:    uuid.New(),
		EventType: "invalid_event",
		Title:     "Test",
		Body:      "Test body",
	}

	_, err := svc.Send(ctx, input)
	if !errors.Is(err, ErrInvalidEventType) {
		t.Errorf("expected ErrInvalidEventType, got %v", err)
	}
}

func TestSend_InvalidInput(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	// Empty user ID
	_, err := svc.Send(ctx, SendInput{
		UserID:    uuid.Nil,
		EventType: EventApprovalPending,
		Title:     "Test",
		Body:      "Test body",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for nil user, got %v", err)
	}

	// Empty title
	_, err = svc.Send(ctx, SendInput{
		UserID:    uuid.New(),
		EventType: EventApprovalPending,
		Title:     "",
		Body:      "Test body",
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput for empty title, got %v", err)
	}
}

func TestSend_EmailDisabled_MarksEmailSent(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()

	// Set preference: email disabled for this event type
	repo.preferences = append(repo.preferences, db.NotificationPreference{
		ID:           uuid.New(),
		UserID:       userID,
		EventType:    EventRFQInvitation,
		InAppEnabled: true,
		EmailEnabled: false,
	})

	input := SendInput{
		UserID:    userID,
		EventType: EventRFQInvitation,
		Title:     "RFQ Invitation",
		Body:      "You have been invited to an RFQ",
	}

	_, err := svc.Send(ctx, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Notification should still be persisted (fallback - Req 20.10)
	if len(repo.notifications) != 1 {
		t.Errorf("expected 1 notification (in-app fallback), got %d", len(repo.notifications))
	}

	// Email should be marked as sent (so worker skips it)
	if len(repo.emailSentIDs) != 1 {
		t.Errorf("expected email to be marked as sent when disabled, got %d marks", len(repo.emailSentIDs))
	}
}

func TestListNotifications(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()

	// Create some notifications
	for i := 0; i < 5; i++ {
		_, _ = svc.Send(ctx, SendInput{
			UserID:    userID,
			EventType: EventApprovalPending,
			Title:     "Test Notification",
			Body:      "Test body",
		})
	}

	result, err := svc.ListNotifications(ctx, userID, 1, 25)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if result.Total != 5 {
		t.Errorf("expected total 5, got %d", result.Total)
	}
	if result.UnreadCount != 5 {
		t.Errorf("expected unread count 5, got %d", result.UnreadCount)
	}
	if len(result.Notifications) != 5 {
		t.Errorf("expected 5 notifications, got %d", len(result.Notifications))
	}
}

func TestMarkAsRead(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()

	// Create a notification
	notif, _ := svc.Send(ctx, SendInput{
		UserID:    userID,
		EventType: EventApprovalPending,
		Title:     "Test",
		Body:      "Test body",
	})

	// Mark as read
	err := svc.MarkAsRead(ctx, notif.ID, userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify unread count decreased
	result, _ := svc.ListNotifications(ctx, userID, 1, 25)
	if result.UnreadCount != 0 {
		t.Errorf("expected unread count 0 after marking read, got %d", result.UnreadCount)
	}
}

func TestMarkAsRead_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	err := svc.MarkAsRead(ctx, uuid.New(), uuid.New())
	if !errors.Is(err, ErrNotificationNotFound) {
		t.Errorf("expected ErrNotificationNotFound, got %v", err)
	}
}

func TestMarkAsRead_Unauthorized(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()
	otherUserID := uuid.New()

	// Create a notification for userID
	notif, _ := svc.Send(ctx, SendInput{
		UserID:    userID,
		EventType: EventApprovalPending,
		Title:     "Test",
		Body:      "Test body",
	})

	// Try to mark as read by another user
	err := svc.MarkAsRead(ctx, notif.ID, otherUserID)
	if !errors.Is(err, ErrUnauthorized) {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

func TestGetPreferences_DefaultsToEnabled(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()

	result, err := svc.GetPreferences(ctx, userID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Should return all supported event types with defaults (both enabled)
	if len(result.Preferences) != len(SupportedEventTypes) {
		t.Errorf("expected %d preferences, got %d", len(SupportedEventTypes), len(result.Preferences))
	}

	for _, p := range result.Preferences {
		if !p.InAppEnabled {
			t.Errorf("expected in_app_enabled=true by default for %s", p.EventType)
		}
		if !p.EmailEnabled {
			t.Errorf("expected email_enabled=true by default for %s", p.EventType)
		}
	}
}

func TestUpdatePreferences(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()

	input := UpdatePreferenceInput{
		Preferences: []PreferenceItem{
			{
				EventType:    EventApprovalPending,
				InAppEnabled: true,
				EmailEnabled: false,
			},
			{
				EventType:    EventRFQInvitation,
				InAppEnabled: true,
				EmailEnabled: true,
			},
		},
	}

	result, err := svc.UpdatePreferences(ctx, userID, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Find the approval_pending preference
	found := false
	for _, p := range result.Preferences {
		if p.EventType == EventApprovalPending {
			found = true
			if p.EmailEnabled {
				t.Error("expected email_enabled=false for approval_pending")
			}
			if !p.InAppEnabled {
				t.Error("expected in_app_enabled=true for approval_pending")
			}
		}
	}
	if !found {
		t.Error("expected to find approval_pending in preferences")
	}
}

func TestUpdatePreferences_InvalidEventType(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	input := UpdatePreferenceInput{
		Preferences: []PreferenceItem{
			{
				EventType:    "invalid_type",
				InAppEnabled: true,
				EmailEnabled: false,
			},
		},
	}

	_, err := svc.UpdatePreferences(ctx, uuid.New(), input)
	if !errors.Is(err, ErrInvalidEventType) {
		t.Errorf("expected ErrInvalidEventType, got %v", err)
	}
}

func TestRecordEmailAttempt_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()
	notif, _ := svc.Send(ctx, SendInput{
		UserID:    userID,
		EventType: EventApprovalPending,
		Title:     "Test",
		Body:      "Test body",
	})

	err := svc.RecordEmailAttempt(ctx, notif.ID, true)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Should be marked as sent
	if len(repo.emailSentIDs) == 0 || repo.emailSentIDs[len(repo.emailSentIDs)-1] != notif.ID {
		t.Error("expected notification to be marked as email sent")
	}
}

func TestRecordEmailAttempt_Failure(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()
	notif, _ := svc.Send(ctx, SendInput{
		UserID:    userID,
		EventType: EventApprovalPending,
		Title:     "Test",
		Body:      "Test body",
	})

	err := svc.RecordEmailAttempt(ctx, notif.ID, false)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Should increment retry count
	if len(repo.retryIDs) != 1 || repo.retryIDs[0] != notif.ID {
		t.Error("expected retry count to be incremented")
	}
}

func TestGetPendingEmails(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	ctx := context.Background()

	userID := uuid.New()

	// Create notifications (email enabled by default)
	_, _ = svc.Send(ctx, SendInput{
		UserID:    userID,
		EventType: EventApprovalPending,
		Title:     "Test 1",
		Body:      "Body 1",
	})
	_, _ = svc.Send(ctx, SendInput{
		UserID:    userID,
		EventType: EventRFQInvitation,
		Title:     "Test 2",
		Body:      "Body 2",
	})

	pending, err := svc.GetPendingEmails(ctx)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(pending) != 2 {
		t.Errorf("expected 2 pending emails, got %d", len(pending))
	}
}

func TestIsValidEventType(t *testing.T) {
	tests := []struct {
		eventType string
		valid     bool
	}{
		{EventApprovalPending, true},
		{EventRFQInvitation, true},
		{EventBidDeadlineReminder, true},
		{EventDocumentExpiry, true},
		{EventPaymentStatusChanged, true},
		{"invalid_event", false},
		{"", false},
	}

	for _, tt := range tests {
		result := isValidEventType(tt.eventType)
		if result != tt.valid {
			t.Errorf("isValidEventType(%q) = %v, want %v", tt.eventType, result, tt.valid)
		}
	}
}
