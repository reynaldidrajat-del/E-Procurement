package dataplatform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid data platform input")

type CacheEntryInput struct {
	CacheKey   string          `json:"cache_key" validate:"required,max=180"`
	ReportType string          `json:"report_type" validate:"required,max=80"`
	FilterHash string          `json:"filter_hash" validate:"required,max=128"`
	Payload    json.RawMessage `json:"payload" validate:"required"`
	ExpiresAt  string          `json:"expires_at" validate:"required"`
}

type ReportSubscriptionInput struct {
	SubscriptionKey string          `json:"subscription_key" validate:"required,max=120"`
	ReportType      string          `json:"report_type" validate:"required,max=80"`
	DeliveryChannel string          `json:"delivery_channel" validate:"required,oneof=email in_app webhook"`
	Recipients      json.RawMessage `json:"recipients" validate:"required"`
	FilterJSON      json.RawMessage `json:"filter_json" validate:"required"`
	ScheduleCron    string          `json:"schedule_cron" validate:"required,max=80"`
}

type QualityFindingInput struct {
	FindingKey        string `json:"finding_key" validate:"required,max=160"`
	EntityType        string `json:"entity_type" validate:"required,max=80"`
	EntityID          string `json:"entity_id,omitempty" validate:"omitempty,uuid"`
	RuleName          string `json:"rule_name" validate:"required,max=160"`
	Severity          string `json:"severity" validate:"required,oneof=info warning critical"`
	Description       string `json:"description" validate:"required,max=4000"`
	RecommendedAction string `json:"recommended_action,omitempty" validate:"omitempty,max=4000"`
}

type QueryPerformanceInput struct {
	QueryKey   string `json:"query_key" validate:"required,max=160"`
	RoutePath  string `json:"route_path" validate:"required,max=180"`
	DurationMS int32  `json:"duration_ms" validate:"gte=0"`
	RowCount   int32  `json:"row_count" validate:"gte=0"`
	CacheHit   bool   `json:"cache_hit"`
}

type BenchmarkInput struct {
	BenchmarkKey   string  `json:"benchmark_key" validate:"required,max=120"`
	MetricName     string  `json:"metric_name" validate:"required,max=120"`
	Category       string  `json:"category,omitempty" validate:"omitempty,max=120"`
	BenchmarkValue float64 `json:"benchmark_value" validate:"required"`
	Source         string  `json:"source" validate:"required,max=160"`
	EffectiveFrom  string  `json:"effective_from" validate:"required"`
}

type DashboardResponse struct {
	CacheEntries        int64 `json:"cache_entries"`
	ActiveSubscriptions int64 `json:"active_subscriptions"`
	OpenFindings        int64 `json:"open_findings"`
	CriticalFindings    int64 `json:"critical_findings"`
	PerformanceSamples  int64 `json:"performance_samples"`
	BenchmarkMetrics    int64 `json:"benchmark_metrics"`
}

type CacheEntryResponse struct {
	ID          uuid.UUID       `json:"id"`
	CacheKey    string          `json:"cache_key"`
	ReportType  string          `json:"report_type"`
	FilterHash  string          `json:"filter_hash"`
	Payload     json.RawMessage `json:"payload"`
	ExpiresAt   time.Time       `json:"expires_at"`
	GeneratedAt time.Time       `json:"generated_at"`
	GeneratedBy *uuid.UUID      `json:"generated_by,omitempty"`
}

type ReportSubscriptionResponse struct {
	ID              uuid.UUID       `json:"id"`
	SubscriptionKey string          `json:"subscription_key"`
	ReportType      string          `json:"report_type"`
	DeliveryChannel string          `json:"delivery_channel"`
	Recipients      json.RawMessage `json:"recipients"`
	FilterJSON      json.RawMessage `json:"filter_json"`
	ScheduleCron    string          `json:"schedule_cron"`
	IsActive        bool            `json:"is_active"`
	NextRunAt       *time.Time      `json:"next_run_at,omitempty"`
	CreatedBy       *uuid.UUID      `json:"created_by,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
}

type QualityFindingResponse struct {
	ID                uuid.UUID  `json:"id"`
	FindingKey        string     `json:"finding_key"`
	EntityType        string     `json:"entity_type"`
	EntityID          *uuid.UUID `json:"entity_id,omitempty"`
	RuleName          string     `json:"rule_name"`
	Severity          string     `json:"severity"`
	Status            string     `json:"status"`
	Description       string     `json:"description"`
	RecommendedAction *string    `json:"recommended_action,omitempty"`
	DetectedAt        time.Time  `json:"detected_at"`
	ResolvedAt        *time.Time `json:"resolved_at,omitempty"`
	ResolvedBy        *uuid.UUID `json:"resolved_by,omitempty"`
}

type QueryPerformanceResponse struct {
	ID         uuid.UUID `json:"id"`
	QueryKey   string    `json:"query_key"`
	RoutePath  string    `json:"route_path"`
	DurationMS int32     `json:"duration_ms"`
	RowCount   int32     `json:"row_count"`
	CacheHit   bool      `json:"cache_hit"`
	SampledAt  time.Time `json:"sampled_at"`
}

type BenchmarkResponse struct {
	ID             uuid.UUID `json:"id"`
	BenchmarkKey   string    `json:"benchmark_key"`
	MetricName     string    `json:"metric_name"`
	Category       *string   `json:"category,omitempty"`
	BenchmarkValue float64   `json:"benchmark_value"`
	Source         string    `json:"source"`
	EffectiveFrom  string    `json:"effective_from"`
	EffectiveTo    *string   `json:"effective_to,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

type Service interface {
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
	ListCacheEntries(ctx context.Context) ([]CacheEntryResponse, error)
	UpsertCacheEntry(ctx context.Context, actorID uuid.UUID, input CacheEntryInput) (*CacheEntryResponse, error)
	ListSubscriptions(ctx context.Context) ([]ReportSubscriptionResponse, error)
	UpsertSubscription(ctx context.Context, actorID uuid.UUID, input ReportSubscriptionInput) (*ReportSubscriptionResponse, error)
	ListQualityFindings(ctx context.Context) ([]QualityFindingResponse, error)
	CreateQualityFinding(ctx context.Context, input QualityFindingInput) (*QualityFindingResponse, error)
	ListPerformanceSamples(ctx context.Context) ([]QueryPerformanceResponse, error)
	CreatePerformanceSample(ctx context.Context, input QueryPerformanceInput) (*QueryPerformanceResponse, error)
	ListBenchmarks(ctx context.Context) ([]BenchmarkResponse, error)
	UpsertBenchmark(ctx context.Context, input BenchmarkInput) (*BenchmarkResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	return s.repo.GetDashboard(ctx)
}

func (s *service) ListCacheEntries(ctx context.Context) ([]CacheEntryResponse, error) {
	return s.repo.ListCacheEntries(ctx)
}

func (s *service) UpsertCacheEntry(ctx context.Context, actorID uuid.UUID, input CacheEntryInput) (*CacheEntryResponse, error) {
	if !json.Valid(input.Payload) {
		return nil, fmt.Errorf("%w: payload must be valid JSON", ErrInvalidInput)
	}
	expiresAt, err := time.Parse(time.RFC3339, input.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("%w: expires_at must be RFC3339", ErrInvalidInput)
	}
	return s.repo.UpsertCacheEntry(ctx, actorID, input, expiresAt)
}

func (s *service) ListSubscriptions(ctx context.Context) ([]ReportSubscriptionResponse, error) {
	return s.repo.ListSubscriptions(ctx)
}

func (s *service) UpsertSubscription(ctx context.Context, actorID uuid.UUID, input ReportSubscriptionInput) (*ReportSubscriptionResponse, error) {
	if !json.Valid(input.Recipients) || !json.Valid(input.FilterJSON) {
		return nil, fmt.Errorf("%w: subscription JSON must be valid", ErrInvalidInput)
	}
	return s.repo.UpsertSubscription(ctx, actorID, input)
}

func (s *service) ListQualityFindings(ctx context.Context) ([]QualityFindingResponse, error) {
	return s.repo.ListQualityFindings(ctx)
}

func (s *service) CreateQualityFinding(ctx context.Context, input QualityFindingInput) (*QualityFindingResponse, error) {
	entityID, err := parseOptionalUUID(input.EntityID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid entity_id", ErrInvalidInput)
	}
	return s.repo.CreateQualityFinding(ctx, entityID, input)
}

func (s *service) ListPerformanceSamples(ctx context.Context) ([]QueryPerformanceResponse, error) {
	return s.repo.ListPerformanceSamples(ctx)
}

func (s *service) CreatePerformanceSample(ctx context.Context, input QueryPerformanceInput) (*QueryPerformanceResponse, error) {
	return s.repo.CreatePerformanceSample(ctx, input)
}

func (s *service) ListBenchmarks(ctx context.Context) ([]BenchmarkResponse, error) {
	return s.repo.ListBenchmarks(ctx)
}

func (s *service) UpsertBenchmark(ctx context.Context, input BenchmarkInput) (*BenchmarkResponse, error) {
	effectiveFrom, err := time.Parse("2006-01-02", input.EffectiveFrom)
	if err != nil {
		return nil, fmt.Errorf("%w: effective_from must be YYYY-MM-DD", ErrInvalidInput)
	}
	return s.repo.UpsertBenchmark(ctx, effectiveFrom, input)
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
