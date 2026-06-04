package dataplatform

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestUpsertCacheEntryRejectsInvalidPayload(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.UpsertCacheEntry(context.Background(), uuid.New(), CacheEntryInput{
		CacheKey:   "reports:test",
		ReportType: "executive",
		FilterHash: "abc",
		Payload:    json.RawMessage(`{"broken"`),
		ExpiresAt:  time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestCreateQualityFindingParsesOptionalEntity(t *testing.T) {
	entityID := uuid.New()
	svc := NewService(&mockRepository{})

	result, err := svc.CreateQualityFinding(context.Background(), QualityFindingInput{
		FindingKey:  "test-finding",
		EntityType:  "vendor",
		EntityID:    entityID.String(),
		RuleName:    "Completeness",
		Severity:    "warning",
		Description: "Missing data",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.EntityID == nil || *result.EntityID != entityID {
		t.Fatalf("expected entity ID to be preserved")
	}
}

type mockRepository struct{}

func (m *mockRepository) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	return &DashboardResponse{}, nil
}

func (m *mockRepository) ListCacheEntries(ctx context.Context) ([]CacheEntryResponse, error) {
	return []CacheEntryResponse{}, nil
}

func (m *mockRepository) UpsertCacheEntry(ctx context.Context, actorID uuid.UUID, input CacheEntryInput, expiresAt time.Time) (*CacheEntryResponse, error) {
	return &CacheEntryResponse{ID: uuid.New(), CacheKey: input.CacheKey, ExpiresAt: expiresAt}, nil
}

func (m *mockRepository) ListSubscriptions(ctx context.Context) ([]ReportSubscriptionResponse, error) {
	return []ReportSubscriptionResponse{}, nil
}

func (m *mockRepository) UpsertSubscription(ctx context.Context, actorID uuid.UUID, input ReportSubscriptionInput) (*ReportSubscriptionResponse, error) {
	return &ReportSubscriptionResponse{ID: uuid.New(), SubscriptionKey: input.SubscriptionKey}, nil
}

func (m *mockRepository) ListQualityFindings(ctx context.Context) ([]QualityFindingResponse, error) {
	return []QualityFindingResponse{}, nil
}

func (m *mockRepository) CreateQualityFinding(ctx context.Context, entityID *uuid.UUID, input QualityFindingInput) (*QualityFindingResponse, error) {
	return &QualityFindingResponse{ID: uuid.New(), FindingKey: input.FindingKey, EntityID: entityID}, nil
}

func (m *mockRepository) ListPerformanceSamples(ctx context.Context) ([]QueryPerformanceResponse, error) {
	return []QueryPerformanceResponse{}, nil
}

func (m *mockRepository) CreatePerformanceSample(ctx context.Context, input QueryPerformanceInput) (*QueryPerformanceResponse, error) {
	return &QueryPerformanceResponse{ID: uuid.New(), QueryKey: input.QueryKey}, nil
}

func (m *mockRepository) ListBenchmarks(ctx context.Context) ([]BenchmarkResponse, error) {
	return []BenchmarkResponse{}, nil
}

func (m *mockRepository) UpsertBenchmark(ctx context.Context, effectiveFrom time.Time, input BenchmarkInput) (*BenchmarkResponse, error) {
	return &BenchmarkResponse{ID: uuid.New(), BenchmarkKey: input.BenchmarkKey, EffectiveFrom: effectiveFrom.Format("2006-01-02")}, nil
}
