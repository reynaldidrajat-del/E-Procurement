// Package worker defines asynq task types and payloads for background job processing.
// It provides task creation helpers and handler implementations for:
// - Notification email delivery with retry (Req 20.8)
// - Fraud detection scheduled job (Req 18.1)
// - Report export background job (Req 17.7)
// - Document expiry check (Req 20.4)
// - Approval SLA check and escalation (Req 11.5)
// - Performance review reminders (Req 16.2)
package worker

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

// Task type constants for asynq task routing.
const (
	TypeNotificationEmail       = "notification:email_deliver"
	TypeFraudDetection          = "fraud:detect_patterns"
	TypeReportExport            = "report:export"
	TypeDocumentExpiryCheck     = "document:expiry_check"
	TypeApprovalSLACheck        = "approval:sla_check"
	TypePerformanceReviewRemind = "performance:review_remind"
)

// --- Task Payloads ---

// NotificationEmailPayload contains data for email delivery tasks.
type NotificationEmailPayload struct {
	NotificationID string `json:"notification_id"`
	UserID         string `json:"user_id"`
	EventType      string `json:"event_type"`
	Title          string `json:"title"`
	Body           string `json:"body"`
	RetryCount     int    `json:"retry_count"`
}

// ReportExportPayload contains data for report export tasks.
type ReportExportPayload struct {
	RequestID   string `json:"request_id"`
	ReportType  string `json:"report_type"`
	Format      string `json:"format"`
	ProjectID   string `json:"project_id,omitempty"`
	RequestedBy string `json:"requested_by"`
}

// --- Task Creation Helpers ---

// NewNotificationEmailTask creates a new email delivery task.
// Configured with max 3 retries and exponential backoff (Req 20.8).
func NewNotificationEmailTask(notificationID, userID uuid.UUID, eventType, title, body string) (*asynq.Task, error) {
	payload := NotificationEmailPayload{
		NotificationID: notificationID.String(),
		UserID:         userID.String(),
		EventType:      eventType,
		Title:          title,
		Body:           body,
		RetryCount:     0,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshaling notification email payload: %w", err)
	}
	return asynq.NewTask(TypeNotificationEmail, data,
		asynq.MaxRetry(3),
		asynq.Queue("notifications"),
	), nil
}

// NewFraudDetectionTask creates a new fraud detection task.
// This is typically enqueued by the scheduler on a periodic basis.
func NewFraudDetectionTask() (*asynq.Task, error) {
	return asynq.NewTask(TypeFraudDetection, nil,
		asynq.MaxRetry(1),
		asynq.Queue("default"),
	), nil
}

// NewReportExportTask creates a new report export background task.
func NewReportExportTask(requestID, reportType, format, projectID, requestedBy string) (*asynq.Task, error) {
	payload := ReportExportPayload{
		RequestID:   requestID,
		ReportType:  reportType,
		Format:      format,
		ProjectID:   projectID,
		RequestedBy: requestedBy,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshaling report export payload: %w", err)
	}
	return asynq.NewTask(TypeReportExport, data,
		asynq.MaxRetry(2),
		asynq.Queue("exports"),
	), nil
}

// NewDocumentExpiryCheckTask creates a new document expiry check task.
// Runs periodically to flag documents expiring within 30 days (Req 20.4).
func NewDocumentExpiryCheckTask() (*asynq.Task, error) {
	return asynq.NewTask(TypeDocumentExpiryCheck, nil,
		asynq.MaxRetry(1),
		asynq.Queue("default"),
	), nil
}

// NewApprovalSLACheckTask creates a new approval SLA check task.
// Runs periodically to escalate overdue approvals (Req 11.5).
func NewApprovalSLACheckTask() (*asynq.Task, error) {
	return asynq.NewTask(TypeApprovalSLACheck, nil,
		asynq.MaxRetry(1),
		asynq.Queue("default"),
	), nil
}

// NewPerformanceReviewRemindTask creates a new performance review reminder task.
// Runs periodically to send reminders at 14 days and escalations at 21 days (Req 16.2).
func NewPerformanceReviewRemindTask() (*asynq.Task, error) {
	return asynq.NewTask(TypePerformanceReviewRemind, nil,
		asynq.MaxRetry(1),
		asynq.Queue("default"),
	), nil
}
