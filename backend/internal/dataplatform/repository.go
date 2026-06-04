package dataplatform

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
	ListCacheEntries(ctx context.Context) ([]CacheEntryResponse, error)
	UpsertCacheEntry(ctx context.Context, actorID uuid.UUID, input CacheEntryInput, expiresAt time.Time) (*CacheEntryResponse, error)
	ListSubscriptions(ctx context.Context) ([]ReportSubscriptionResponse, error)
	UpsertSubscription(ctx context.Context, actorID uuid.UUID, input ReportSubscriptionInput) (*ReportSubscriptionResponse, error)
	ListQualityFindings(ctx context.Context) ([]QualityFindingResponse, error)
	CreateQualityFinding(ctx context.Context, entityID *uuid.UUID, input QualityFindingInput) (*QualityFindingResponse, error)
	ListPerformanceSamples(ctx context.Context) ([]QueryPerformanceResponse, error)
	CreatePerformanceSample(ctx context.Context, input QueryPerformanceInput) (*QueryPerformanceResponse, error)
	ListBenchmarks(ctx context.Context) ([]BenchmarkResponse, error)
	UpsertBenchmark(ctx context.Context, effectiveFrom time.Time, input BenchmarkInput) (*BenchmarkResponse, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	row := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM report_cache_entries WHERE expires_at > NOW()),
			(SELECT COUNT(*) FROM report_subscriptions WHERE is_active = true),
			(SELECT COUNT(*) FROM data_quality_findings WHERE status = 'open'),
			(SELECT COUNT(*) FROM data_quality_findings WHERE status = 'open' AND severity = 'critical'),
			(SELECT COUNT(*) FROM analytics_query_performance_samples),
			(SELECT COUNT(*) FROM analytics_benchmark_metrics)
	`)
	var result DashboardResponse
	if err := row.Scan(&result.CacheEntries, &result.ActiveSubscriptions, &result.OpenFindings, &result.CriticalFindings, &result.PerformanceSamples, &result.BenchmarkMetrics); err != nil {
		return nil, fmt.Errorf("scan data platform dashboard: %w", err)
	}
	return &result, nil
}

func (r *repository) ListCacheEntries(ctx context.Context) ([]CacheEntryResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, cache_key, report_type, filter_hash, payload, expires_at, generated_at, generated_by
		FROM report_cache_entries
		ORDER BY generated_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("list cache entries: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanCacheEntry)
}

func (r *repository) UpsertCacheEntry(ctx context.Context, actorID uuid.UUID, input CacheEntryInput, expiresAt time.Time) (*CacheEntryResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO report_cache_entries (cache_key, report_type, filter_hash, payload, expires_at, generated_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (cache_key)
		DO UPDATE SET payload = EXCLUDED.payload,
			expires_at = EXCLUDED.expires_at,
			generated_by = EXCLUDED.generated_by,
			generated_at = NOW()
		RETURNING id, cache_key, report_type, filter_hash, payload, expires_at, generated_at, generated_by
	`, input.CacheKey, input.ReportType, input.FilterHash, input.Payload, expiresAt, actorID)
	result, err := scanCacheEntry(row)
	if err != nil {
		return nil, fmt.Errorf("upsert cache entry: %w", err)
	}
	return &result, nil
}

func (r *repository) ListSubscriptions(ctx context.Context) ([]ReportSubscriptionResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, subscription_key, report_type, delivery_channel, recipients, filter_json, schedule_cron,
			is_active, next_run_at, created_by, created_at
		FROM report_subscriptions
		ORDER BY created_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("list report subscriptions: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanSubscription)
}

func (r *repository) UpsertSubscription(ctx context.Context, actorID uuid.UUID, input ReportSubscriptionInput) (*ReportSubscriptionResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO report_subscriptions (subscription_key, report_type, delivery_channel, recipients, filter_json, schedule_cron, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (subscription_key)
		DO UPDATE SET report_type = EXCLUDED.report_type,
			delivery_channel = EXCLUDED.delivery_channel,
			recipients = EXCLUDED.recipients,
			filter_json = EXCLUDED.filter_json,
			schedule_cron = EXCLUDED.schedule_cron
		RETURNING id, subscription_key, report_type, delivery_channel, recipients, filter_json, schedule_cron,
			is_active, next_run_at, created_by, created_at
	`, input.SubscriptionKey, input.ReportType, input.DeliveryChannel, input.Recipients, input.FilterJSON, input.ScheduleCron, actorID)
	result, err := scanSubscription(row)
	if err != nil {
		return nil, fmt.Errorf("upsert report subscription: %w", err)
	}
	return &result, nil
}

func (r *repository) ListQualityFindings(ctx context.Context) ([]QualityFindingResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, finding_key, entity_type, entity_id, rule_name, severity, status, description,
			recommended_action, detected_at, resolved_at, resolved_by
		FROM data_quality_findings
		ORDER BY detected_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("list quality findings: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanQualityFinding)
}

func (r *repository) CreateQualityFinding(ctx context.Context, entityID *uuid.UUID, input QualityFindingInput) (*QualityFindingResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO data_quality_findings (finding_key, entity_type, entity_id, rule_name, severity, description, recommended_action)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (finding_key)
		DO UPDATE SET severity = EXCLUDED.severity,
			description = EXCLUDED.description,
			recommended_action = EXCLUDED.recommended_action,
			status = 'open',
			detected_at = NOW()
		RETURNING id, finding_key, entity_type, entity_id, rule_name, severity, status, description,
			recommended_action, detected_at, resolved_at, resolved_by
	`, input.FindingKey, input.EntityType, entityID, input.RuleName, input.Severity, input.Description, optionalString(input.RecommendedAction))
	result, err := scanQualityFinding(row)
	if err != nil {
		return nil, fmt.Errorf("create quality finding: %w", err)
	}
	return &result, nil
}

func (r *repository) ListPerformanceSamples(ctx context.Context) ([]QueryPerformanceResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, query_key, route_path, duration_ms, row_count, cache_hit, sampled_at
		FROM analytics_query_performance_samples
		ORDER BY sampled_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("list query performance samples: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanPerformanceSample)
}

func (r *repository) CreatePerformanceSample(ctx context.Context, input QueryPerformanceInput) (*QueryPerformanceResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO analytics_query_performance_samples (query_key, route_path, duration_ms, row_count, cache_hit)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, query_key, route_path, duration_ms, row_count, cache_hit, sampled_at
	`, input.QueryKey, input.RoutePath, input.DurationMS, input.RowCount, input.CacheHit)
	result, err := scanPerformanceSample(row)
	if err != nil {
		return nil, fmt.Errorf("create query performance sample: %w", err)
	}
	return &result, nil
}

func (r *repository) ListBenchmarks(ctx context.Context) ([]BenchmarkResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, benchmark_key, metric_name, category, benchmark_value::float8, source,
			effective_from::text, effective_to::text, created_at
		FROM analytics_benchmark_metrics
		ORDER BY metric_name, category
	`)
	if err != nil {
		return nil, fmt.Errorf("list benchmarks: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanBenchmark)
}

func (r *repository) UpsertBenchmark(ctx context.Context, effectiveFrom time.Time, input BenchmarkInput) (*BenchmarkResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO analytics_benchmark_metrics (benchmark_key, metric_name, category, benchmark_value, source, effective_from)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (benchmark_key)
		DO UPDATE SET metric_name = EXCLUDED.metric_name,
			category = EXCLUDED.category,
			benchmark_value = EXCLUDED.benchmark_value,
			source = EXCLUDED.source,
			effective_from = EXCLUDED.effective_from
		RETURNING id, benchmark_key, metric_name, category, benchmark_value::float8, source,
			effective_from::text, effective_to::text, created_at
	`, input.BenchmarkKey, input.MetricName, optionalString(input.Category), input.BenchmarkValue, input.Source, effectiveFrom)
	result, err := scanBenchmark(row)
	if err != nil {
		return nil, fmt.Errorf("upsert benchmark: %w", err)
	}
	return &result, nil
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanRows[T interface{}](rows pgx.Rows, scan func(rowScanner) (T, error)) ([]T, error) {
	items := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanCacheEntry(row rowScanner) (CacheEntryResponse, error) {
	var item CacheEntryResponse
	err := row.Scan(&item.ID, &item.CacheKey, &item.ReportType, &item.FilterHash, &item.Payload, &item.ExpiresAt, &item.GeneratedAt, &item.GeneratedBy)
	return item, err
}

func scanSubscription(row rowScanner) (ReportSubscriptionResponse, error) {
	var item ReportSubscriptionResponse
	err := row.Scan(&item.ID, &item.SubscriptionKey, &item.ReportType, &item.DeliveryChannel, &item.Recipients, &item.FilterJSON, &item.ScheduleCron, &item.IsActive, &item.NextRunAt, &item.CreatedBy, &item.CreatedAt)
	return item, err
}

func scanQualityFinding(row rowScanner) (QualityFindingResponse, error) {
	var item QualityFindingResponse
	err := row.Scan(&item.ID, &item.FindingKey, &item.EntityType, &item.EntityID, &item.RuleName, &item.Severity, &item.Status, &item.Description, &item.RecommendedAction, &item.DetectedAt, &item.ResolvedAt, &item.ResolvedBy)
	return item, err
}

func scanPerformanceSample(row rowScanner) (QueryPerformanceResponse, error) {
	var item QueryPerformanceResponse
	err := row.Scan(&item.ID, &item.QueryKey, &item.RoutePath, &item.DurationMS, &item.RowCount, &item.CacheHit, &item.SampledAt)
	return item, err
}

func scanBenchmark(row rowScanner) (BenchmarkResponse, error) {
	var item BenchmarkResponse
	err := row.Scan(&item.ID, &item.BenchmarkKey, &item.MetricName, &item.Category, &item.BenchmarkValue, &item.Source, &item.EffectiveFrom, &item.EffectiveTo, &item.CreatedAt)
	return item, err
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
