package integrationhub

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUpsertConnectorRejectsInvalidConfig(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.UpsertConnector(context.Background(), uuid.New(), ConnectorInput{
		ConnectorKey:  "erp",
		ConnectorType: "erp",
		DisplayName:   "ERP",
		Status:        "active",
		Config:        json.RawMessage(`{"broken"`),
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateJobParsesConnectorAndObjectIDs(t *testing.T) {
	connectorID := uuid.New()
	objectID := uuid.New()
	svc := NewService(&mockRepository{})

	result, err := svc.CreateJob(context.Background(), JobInput{
		JobKey:         "job-1",
		ConnectorID:    connectorID.String(),
		JobType:        "ap_posting",
		ObjectType:     "invoice",
		ObjectID:       objectID.String(),
		IdempotencyKey: "idem-1",
		Payload:        json.RawMessage(`{"ok":true}`),
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.ConnectorID != connectorID || result.ObjectID == nil || *result.ObjectID != objectID {
		t.Fatalf("expected IDs to be preserved")
	}
}

type mockRepository struct{}

func (m *mockRepository) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	return &DashboardResponse{}, nil
}
func (m *mockRepository) ListConnectors(ctx context.Context) ([]ConnectorResponse, error) {
	return []ConnectorResponse{}, nil
}
func (m *mockRepository) UpsertConnector(ctx context.Context, actorID uuid.UUID, input ConnectorInput) (*ConnectorResponse, error) {
	return &ConnectorResponse{ID: uuid.New(), ConnectorKey: input.ConnectorKey, Config: input.Config}, nil
}
func (m *mockRepository) ListJobs(ctx context.Context) ([]JobResponse, error) {
	return []JobResponse{}, nil
}
func (m *mockRepository) CreateJob(ctx context.Context, connectorID uuid.UUID, objectID *uuid.UUID, input JobInput) (*JobResponse, error) {
	return &JobResponse{ID: uuid.New(), ConnectorID: connectorID, ObjectID: objectID, JobKey: input.JobKey, Payload: input.Payload, CreatedAt: time.Now()}, nil
}
func (m *mockRepository) ListWebhooks(ctx context.Context) ([]WebhookResponse, error) {
	return []WebhookResponse{}, nil
}
func (m *mockRepository) UpsertWebhook(ctx context.Context, actorID uuid.UUID, connectorID *uuid.UUID, input WebhookInput) (*WebhookResponse, error) {
	return &WebhookResponse{ID: uuid.New(), ConnectorID: connectorID, WebhookKey: input.WebhookKey}, nil
}
func (m *mockRepository) ListSyncRuns(ctx context.Context) ([]SyncRunResponse, error) {
	return []SyncRunResponse{}, nil
}
func (m *mockRepository) CreateSyncRun(ctx context.Context, connectorID uuid.UUID, input SyncRunInput) (*SyncRunResponse, error) {
	return &SyncRunResponse{ID: uuid.New(), ConnectorID: connectorID, SyncType: input.SyncType}, nil
}
func (m *mockRepository) ListSupplierMessages(ctx context.Context) ([]SupplierMessageResponse, error) {
	return []SupplierMessageResponse{}, nil
}
func (m *mockRepository) CreateSupplierMessage(ctx context.Context, connectorID *uuid.UUID, objectID *uuid.UUID, input SupplierMessageInput) (*SupplierMessageResponse, error) {
	return &SupplierMessageResponse{ID: uuid.New(), ConnectorID: connectorID, ObjectID: objectID, MessageType: input.MessageType}, nil
}
