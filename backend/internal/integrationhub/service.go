package integrationhub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid integration input")

type ConnectorInput struct {
	ConnectorKey  string          `json:"connector_key" validate:"required,max=120"`
	ConnectorType string          `json:"connector_type" validate:"required,oneof=erp tax bank email chat esignature identity file_scan supplier_network webhook"`
	DisplayName   string          `json:"display_name" validate:"required,max=180"`
	Status        string          `json:"status" validate:"required,oneof=draft active disabled error"`
	BaseURL       string          `json:"base_url,omitempty" validate:"omitempty,url"`
	Config        json.RawMessage `json:"config" validate:"required"`
}

type JobInput struct {
	JobKey         string          `json:"job_key" validate:"required,max=160"`
	ConnectorID    string          `json:"connector_id" validate:"required,uuid"`
	JobType        string          `json:"job_type" validate:"required,max=80"`
	ObjectType     string          `json:"object_type" validate:"required,max=80"`
	ObjectID       string          `json:"object_id,omitempty" validate:"omitempty,uuid"`
	IdempotencyKey string          `json:"idempotency_key" validate:"required,max=160"`
	Payload        json.RawMessage `json:"payload" validate:"required"`
}

type WebhookInput struct {
	WebhookKey  string `json:"webhook_key" validate:"required,max=120"`
	ConnectorID string `json:"connector_id,omitempty" validate:"omitempty,uuid"`
	EventType   string `json:"event_type" validate:"required,max=120"`
	TargetURL   string `json:"target_url" validate:"required,url"`
	SecretRef   string `json:"secret_ref,omitempty" validate:"omitempty,max=160"`
}

type SyncRunInput struct {
	ConnectorID string `json:"connector_id" validate:"required,uuid"`
	SyncType    string `json:"sync_type" validate:"required,oneof=vendors gl_accounts cost_centers tax_codes projects users"`
	Direction   string `json:"direction" validate:"required,oneof=inbound outbound bidirectional"`
}

type SupplierMessageInput struct {
	ConnectorID       string          `json:"connector_id,omitempty" validate:"omitempty,uuid"`
	MessageType       string          `json:"message_type" validate:"required,oneof=purchase_order order_confirmation service_entry invoice remittance catalog"`
	Direction         string          `json:"direction" validate:"required,oneof=inbound outbound"`
	ObjectType        string          `json:"object_type" validate:"required,max=80"`
	ObjectID          string          `json:"object_id,omitempty" validate:"omitempty,uuid"`
	ExternalReference string          `json:"external_reference,omitempty" validate:"omitempty,max=160"`
	Payload           json.RawMessage `json:"payload" validate:"required"`
}

type DashboardResponse struct {
	ActiveConnectors       int64 `json:"active_connectors"`
	QueuedJobs             int64 `json:"queued_jobs"`
	FailedJobs             int64 `json:"failed_jobs"`
	ActiveWebhooks         int64 `json:"active_webhooks"`
	RecentSyncRuns         int64 `json:"recent_sync_runs"`
	QueuedSupplierMessages int64 `json:"queued_supplier_messages"`
}

type ConnectorResponse struct {
	ID                  uuid.UUID       `json:"id"`
	ConnectorKey        string          `json:"connector_key"`
	ConnectorType       string          `json:"connector_type"`
	DisplayName         string          `json:"display_name"`
	Status              string          `json:"status"`
	BaseURL             *string         `json:"base_url,omitempty"`
	Config              json.RawMessage `json:"config"`
	LastHealthStatus    string          `json:"last_health_status"`
	LastHealthCheckedAt *time.Time      `json:"last_health_checked_at,omitempty"`
	CreatedBy           *uuid.UUID      `json:"created_by,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

type JobResponse struct {
	ID             uuid.UUID       `json:"id"`
	JobKey         string          `json:"job_key"`
	ConnectorID    uuid.UUID       `json:"connector_id"`
	JobType        string          `json:"job_type"`
	ObjectType     string          `json:"object_type"`
	ObjectID       *uuid.UUID      `json:"object_id,omitempty"`
	IdempotencyKey string          `json:"idempotency_key"`
	Payload        json.RawMessage `json:"payload"`
	Status         string          `json:"status"`
	Attempts       int32           `json:"attempts"`
	NextAttemptAt  time.Time       `json:"next_attempt_at"`
	LastError      *string         `json:"last_error,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type WebhookResponse struct {
	ID          uuid.UUID  `json:"id"`
	WebhookKey  string     `json:"webhook_key"`
	ConnectorID *uuid.UUID `json:"connector_id,omitempty"`
	EventType   string     `json:"event_type"`
	TargetURL   string     `json:"target_url"`
	SecretRef   *string    `json:"secret_ref,omitempty"`
	IsActive    bool       `json:"is_active"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

type SyncRunResponse struct {
	ID               uuid.UUID  `json:"id"`
	ConnectorID      uuid.UUID  `json:"connector_id"`
	SyncType         string     `json:"sync_type"`
	Direction        string     `json:"direction"`
	Status           string     `json:"status"`
	RecordsProcessed int32      `json:"records_processed"`
	RecordsFailed    int32      `json:"records_failed"`
	StartedAt        *time.Time `json:"started_at,omitempty"`
	FinishedAt       *time.Time `json:"finished_at,omitempty"`
	ErrorSummary     *string    `json:"error_summary,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type SupplierMessageResponse struct {
	ID                uuid.UUID       `json:"id"`
	ConnectorID       *uuid.UUID      `json:"connector_id,omitempty"`
	MessageType       string          `json:"message_type"`
	Direction         string          `json:"direction"`
	ObjectType        string          `json:"object_type"`
	ObjectID          *uuid.UUID      `json:"object_id,omitempty"`
	ExternalReference *string         `json:"external_reference,omitempty"`
	Payload           json.RawMessage `json:"payload"`
	Status            string          `json:"status"`
	CreatedAt         time.Time       `json:"created_at"`
}

type Service interface {
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
	ListConnectors(ctx context.Context) ([]ConnectorResponse, error)
	UpsertConnector(ctx context.Context, actorID uuid.UUID, input ConnectorInput) (*ConnectorResponse, error)
	ListJobs(ctx context.Context) ([]JobResponse, error)
	CreateJob(ctx context.Context, input JobInput) (*JobResponse, error)
	ListWebhooks(ctx context.Context) ([]WebhookResponse, error)
	UpsertWebhook(ctx context.Context, actorID uuid.UUID, input WebhookInput) (*WebhookResponse, error)
	ListSyncRuns(ctx context.Context) ([]SyncRunResponse, error)
	CreateSyncRun(ctx context.Context, input SyncRunInput) (*SyncRunResponse, error)
	ListSupplierMessages(ctx context.Context) ([]SupplierMessageResponse, error)
	CreateSupplierMessage(ctx context.Context, input SupplierMessageInput) (*SupplierMessageResponse, error)
}

type service struct{ repo Repository }

func NewService(repo Repository) Service { return &service{repo: repo} }

func (s *service) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	return s.repo.GetDashboard(ctx)
}
func (s *service) ListConnectors(ctx context.Context) ([]ConnectorResponse, error) {
	return s.repo.ListConnectors(ctx)
}

func (s *service) UpsertConnector(ctx context.Context, actorID uuid.UUID, input ConnectorInput) (*ConnectorResponse, error) {
	if !json.Valid(input.Config) {
		return nil, fmt.Errorf("%w: config must be valid JSON", ErrInvalidInput)
	}
	return s.repo.UpsertConnector(ctx, actorID, input)
}

func (s *service) ListJobs(ctx context.Context) ([]JobResponse, error) { return s.repo.ListJobs(ctx) }

func (s *service) CreateJob(ctx context.Context, input JobInput) (*JobResponse, error) {
	connectorID, err := uuid.Parse(input.ConnectorID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid connector_id", ErrInvalidInput)
	}
	objectID, err := parseOptionalUUID(input.ObjectID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid object_id", ErrInvalidInput)
	}
	if !json.Valid(input.Payload) {
		return nil, fmt.Errorf("%w: payload must be valid JSON", ErrInvalidInput)
	}
	return s.repo.CreateJob(ctx, connectorID, objectID, input)
}

func (s *service) ListWebhooks(ctx context.Context) ([]WebhookResponse, error) {
	return s.repo.ListWebhooks(ctx)
}

func (s *service) UpsertWebhook(ctx context.Context, actorID uuid.UUID, input WebhookInput) (*WebhookResponse, error) {
	connectorID, err := parseOptionalUUID(input.ConnectorID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid connector_id", ErrInvalidInput)
	}
	return s.repo.UpsertWebhook(ctx, actorID, connectorID, input)
}

func (s *service) ListSyncRuns(ctx context.Context) ([]SyncRunResponse, error) {
	return s.repo.ListSyncRuns(ctx)
}

func (s *service) CreateSyncRun(ctx context.Context, input SyncRunInput) (*SyncRunResponse, error) {
	connectorID, err := uuid.Parse(input.ConnectorID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid connector_id", ErrInvalidInput)
	}
	return s.repo.CreateSyncRun(ctx, connectorID, input)
}

func (s *service) ListSupplierMessages(ctx context.Context) ([]SupplierMessageResponse, error) {
	return s.repo.ListSupplierMessages(ctx)
}

func (s *service) CreateSupplierMessage(ctx context.Context, input SupplierMessageInput) (*SupplierMessageResponse, error) {
	connectorID, err := parseOptionalUUID(input.ConnectorID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid connector_id", ErrInvalidInput)
	}
	objectID, err := parseOptionalUUID(input.ObjectID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid object_id", ErrInvalidInput)
	}
	if !json.Valid(input.Payload) {
		return nil, fmt.Errorf("%w: payload must be valid JSON", ErrInvalidInput)
	}
	return s.repo.CreateSupplierMessage(ctx, connectorID, objectID, input)
}

func parseOptionalUUID(value string) (*uuid.UUID, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
