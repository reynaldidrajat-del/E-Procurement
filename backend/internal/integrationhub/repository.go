package integrationhub

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository interface {
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
	ListConnectors(ctx context.Context) ([]ConnectorResponse, error)
	UpsertConnector(ctx context.Context, actorID uuid.UUID, input ConnectorInput) (*ConnectorResponse, error)
	ListJobs(ctx context.Context) ([]JobResponse, error)
	CreateJob(ctx context.Context, connectorID uuid.UUID, objectID *uuid.UUID, input JobInput) (*JobResponse, error)
	ListWebhooks(ctx context.Context) ([]WebhookResponse, error)
	UpsertWebhook(ctx context.Context, actorID uuid.UUID, connectorID *uuid.UUID, input WebhookInput) (*WebhookResponse, error)
	ListSyncRuns(ctx context.Context) ([]SyncRunResponse, error)
	CreateSyncRun(ctx context.Context, connectorID uuid.UUID, input SyncRunInput) (*SyncRunResponse, error)
	ListSupplierMessages(ctx context.Context) ([]SupplierMessageResponse, error)
	CreateSupplierMessage(ctx context.Context, connectorID *uuid.UUID, objectID *uuid.UUID, input SupplierMessageInput) (*SupplierMessageResponse, error)
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repository{db: db} }

func (r *repository) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	row := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM integration_connectors WHERE status = 'active'),
			(SELECT COUNT(*) FROM integration_jobs WHERE status = 'queued'),
			(SELECT COUNT(*) FROM integration_jobs WHERE status = 'failed'),
			(SELECT COUNT(*) FROM integration_webhook_subscriptions WHERE is_active = true),
			(SELECT COUNT(*) FROM master_data_sync_runs WHERE created_at >= NOW() - INTERVAL '7 days'),
			(SELECT COUNT(*) FROM supplier_network_messages WHERE status = 'queued')
	`)
	var result DashboardResponse
	if err := row.Scan(&result.ActiveConnectors, &result.QueuedJobs, &result.FailedJobs, &result.ActiveWebhooks, &result.RecentSyncRuns, &result.QueuedSupplierMessages); err != nil {
		return nil, fmt.Errorf("scan integration dashboard: %w", err)
	}
	return &result, nil
}

func (r *repository) ListConnectors(ctx context.Context) ([]ConnectorResponse, error) {
	rows, err := r.db.Query(ctx, `SELECT id, connector_key, connector_type, display_name, status, base_url, config, last_health_status, last_health_checked_at, created_by, created_at, updated_at FROM integration_connectors ORDER BY connector_type, display_name`)
	if err != nil {
		return nil, fmt.Errorf("list connectors: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanConnector)
}

func (r *repository) UpsertConnector(ctx context.Context, actorID uuid.UUID, input ConnectorInput) (*ConnectorResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO integration_connectors (connector_key, connector_type, display_name, status, base_url, config, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (connector_key)
		DO UPDATE SET connector_type = EXCLUDED.connector_type,
			display_name = EXCLUDED.display_name,
			status = EXCLUDED.status,
			base_url = EXCLUDED.base_url,
			config = EXCLUDED.config,
			updated_at = NOW()
		RETURNING id, connector_key, connector_type, display_name, status, base_url, config, last_health_status, last_health_checked_at, created_by, created_at, updated_at
	`, input.ConnectorKey, input.ConnectorType, input.DisplayName, input.Status, optionalString(input.BaseURL), input.Config, actorID)
	result, err := scanConnector(row)
	if err != nil {
		return nil, fmt.Errorf("upsert connector: %w", err)
	}
	return &result, nil
}

func (r *repository) ListJobs(ctx context.Context) ([]JobResponse, error) {
	rows, err := r.db.Query(ctx, `SELECT id, job_key, connector_id, job_type, object_type, object_id, idempotency_key, payload, status, attempts, next_attempt_at, last_error, created_at, updated_at FROM integration_jobs ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanJob)
}

func (r *repository) CreateJob(ctx context.Context, connectorID uuid.UUID, objectID *uuid.UUID, input JobInput) (*JobResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO integration_jobs (job_key, connector_id, job_type, object_type, object_id, idempotency_key, payload)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, job_key, connector_id, job_type, object_type, object_id, idempotency_key, payload, status, attempts, next_attempt_at, last_error, created_at, updated_at
	`, input.JobKey, connectorID, input.JobType, input.ObjectType, objectID, input.IdempotencyKey, input.Payload)
	result, err := scanJob(row)
	if err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}
	return &result, nil
}

func (r *repository) ListWebhooks(ctx context.Context) ([]WebhookResponse, error) {
	rows, err := r.db.Query(ctx, `SELECT id, webhook_key, connector_id, event_type, target_url, secret_ref, is_active, created_by, created_at FROM integration_webhook_subscriptions ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, fmt.Errorf("list webhooks: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanWebhook)
}

func (r *repository) UpsertWebhook(ctx context.Context, actorID uuid.UUID, connectorID *uuid.UUID, input WebhookInput) (*WebhookResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO integration_webhook_subscriptions (webhook_key, connector_id, event_type, target_url, secret_ref, created_by)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (webhook_key)
		DO UPDATE SET connector_id = EXCLUDED.connector_id,
			event_type = EXCLUDED.event_type,
			target_url = EXCLUDED.target_url,
			secret_ref = EXCLUDED.secret_ref
		RETURNING id, webhook_key, connector_id, event_type, target_url, secret_ref, is_active, created_by, created_at
	`, input.WebhookKey, connectorID, input.EventType, input.TargetURL, optionalString(input.SecretRef), actorID)
	result, err := scanWebhook(row)
	if err != nil {
		return nil, fmt.Errorf("upsert webhook: %w", err)
	}
	return &result, nil
}

func (r *repository) ListSyncRuns(ctx context.Context) ([]SyncRunResponse, error) {
	rows, err := r.db.Query(ctx, `SELECT id, connector_id, sync_type, direction, status, records_processed, records_failed, started_at, finished_at, error_summary, created_at FROM master_data_sync_runs ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, fmt.Errorf("list sync runs: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanSyncRun)
}

func (r *repository) CreateSyncRun(ctx context.Context, connectorID uuid.UUID, input SyncRunInput) (*SyncRunResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO master_data_sync_runs (connector_id, sync_type, direction)
		VALUES ($1, $2, $3)
		RETURNING id, connector_id, sync_type, direction, status, records_processed, records_failed, started_at, finished_at, error_summary, created_at
	`, connectorID, input.SyncType, input.Direction)
	result, err := scanSyncRun(row)
	if err != nil {
		return nil, fmt.Errorf("create sync run: %w", err)
	}
	return &result, nil
}

func (r *repository) ListSupplierMessages(ctx context.Context) ([]SupplierMessageResponse, error) {
	rows, err := r.db.Query(ctx, `SELECT id, connector_id, message_type, direction, object_type, object_id, external_reference, payload, status, created_at FROM supplier_network_messages ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, fmt.Errorf("list supplier messages: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanSupplierMessage)
}

func (r *repository) CreateSupplierMessage(ctx context.Context, connectorID *uuid.UUID, objectID *uuid.UUID, input SupplierMessageInput) (*SupplierMessageResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO supplier_network_messages (connector_id, message_type, direction, object_type, object_id, external_reference, payload)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, connector_id, message_type, direction, object_type, object_id, external_reference, payload, status, created_at
	`, connectorID, input.MessageType, input.Direction, input.ObjectType, objectID, optionalString(input.ExternalReference), input.Payload)
	result, err := scanSupplierMessage(row)
	if err != nil {
		return nil, fmt.Errorf("create supplier message: %w", err)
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

func scanConnector(row rowScanner) (ConnectorResponse, error) {
	var item ConnectorResponse
	err := row.Scan(&item.ID, &item.ConnectorKey, &item.ConnectorType, &item.DisplayName, &item.Status, &item.BaseURL, &item.Config, &item.LastHealthStatus, &item.LastHealthCheckedAt, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanJob(row rowScanner) (JobResponse, error) {
	var item JobResponse
	err := row.Scan(&item.ID, &item.JobKey, &item.ConnectorID, &item.JobType, &item.ObjectType, &item.ObjectID, &item.IdempotencyKey, &item.Payload, &item.Status, &item.Attempts, &item.NextAttemptAt, &item.LastError, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanWebhook(row rowScanner) (WebhookResponse, error) {
	var item WebhookResponse
	err := row.Scan(&item.ID, &item.WebhookKey, &item.ConnectorID, &item.EventType, &item.TargetURL, &item.SecretRef, &item.IsActive, &item.CreatedBy, &item.CreatedAt)
	return item, err
}

func scanSyncRun(row rowScanner) (SyncRunResponse, error) {
	var item SyncRunResponse
	err := row.Scan(&item.ID, &item.ConnectorID, &item.SyncType, &item.Direction, &item.Status, &item.RecordsProcessed, &item.RecordsFailed, &item.StartedAt, &item.FinishedAt, &item.ErrorSummary, &item.CreatedAt)
	return item, err
}

func scanSupplierMessage(row rowScanner) (SupplierMessageResponse, error) {
	var item SupplierMessageResponse
	err := row.Scan(&item.ID, &item.ConnectorID, &item.MessageType, &item.Direction, &item.ObjectType, &item.ObjectID, &item.ExternalReference, &item.Payload, &item.Status, &item.CreatedAt)
	return item, err
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
