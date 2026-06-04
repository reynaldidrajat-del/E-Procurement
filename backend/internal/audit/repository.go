package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// AuditLogEntry represents an audit log entry for the service layer.
type AuditLogEntry struct {
	ID          uuid.UUID       `json:"id"`
	ActorID     uuid.UUID       `json:"actor_id"`
	ActorType   string          `json:"actor_type"`
	Action      string          `json:"action"`
	ObjectType  string          `json:"object_type"`
	ObjectID    uuid.UUID       `json:"object_id"`
	BeforeState json.RawMessage `json:"before_state"`
	AfterState  json.RawMessage `json:"after_state"`
	IPAddress   string          `json:"ip_address"`
	UserAgent   string          `json:"user_agent"`
	CreatedAt   time.Time       `json:"created_at"`
}

// SearchFilters holds the filter parameters for searching audit logs.
type SearchFilters struct {
	ActorID    *uuid.UUID
	Action     *string
	ObjectType *string
	ObjectID   *uuid.UUID
	DateFrom   *time.Time
	DateTo     *time.Time
}

// Repository defines the data access interface for the audit service.
type Repository interface {
	CreateAuditLog(ctx context.Context, params CreateAuditLogParams) error
	SearchAuditLogs(ctx context.Context, filters SearchFilters, limit, offset int32) ([]AuditLogEntry, error)
	CountAuditLogs(ctx context.Context, filters SearchFilters) (int64, error)
	SearchAuditLogsForExport(ctx context.Context, filters SearchFilters, limit int32) ([]AuditLogEntry, error)
	EnsurePartitionExists(ctx context.Context, t time.Time) error
}

// CreateAuditLogParams holds parameters for creating an audit log entry.
type CreateAuditLogParams struct {
	ActorID     uuid.UUID
	ActorType   string
	Action      string
	ObjectType  string
	ObjectID    uuid.UUID
	BeforeState json.RawMessage
	AfterState  json.RawMessage
	IPAddress   string
	UserAgent   string
}

// repository implements Repository using sqlc queries.
type repository struct {
	queries *db.Queries
	pool    db.DBTX
}

// NewRepository creates a new audit repository.
func NewRepository(queries *db.Queries, pool db.DBTX) Repository {
	return &repository{
		queries: queries,
		pool:    pool,
	}
}

func (r *repository) CreateAuditLog(ctx context.Context, params CreateAuditLogParams) error {
	var ipAddr *netip.Addr
	if params.IPAddress != "" {
		parsed, err := netip.ParseAddr(params.IPAddress)
		if err == nil {
			ipAddr = &parsed
		}
	}

	userAgent := pgtype.Text{}
	if params.UserAgent != "" {
		userAgent = pgtype.Text{String: params.UserAgent, Valid: true}
	}

	return r.queries.CreateAuditLog(ctx, db.CreateAuditLogParams{
		ActorID:     params.ActorID,
		ActorType:   params.ActorType,
		Action:      params.Action,
		ObjectType:  params.ObjectType,
		ObjectID:    params.ObjectID,
		BeforeState: params.BeforeState,
		AfterState:  params.AfterState,
		IpAddress:   ipAddr,
		UserAgent:   userAgent,
	})
}

func (r *repository) SearchAuditLogs(ctx context.Context, filters SearchFilters, limit, offset int32) ([]AuditLogEntry, error) {
	query, args := r.buildSearchQuery(filters, limit, offset, false)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("search audit logs: %w", err)
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *repository) CountAuditLogs(ctx context.Context, filters SearchFilters) (int64, error) {
	query, args := r.buildCountQuery(filters)

	var count int64
	err := r.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count audit logs: %w", err)
	}
	return count, nil
}

func (r *repository) SearchAuditLogsForExport(ctx context.Context, filters SearchFilters, limit int32) ([]AuditLogEntry, error) {
	query, args := r.buildSearchQuery(filters, limit, 0, true)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("export audit logs: %w", err)
	}
	defer rows.Close()

	return r.scanAuditLogs(rows)
}

func (r *repository) EnsurePartitionExists(ctx context.Context, t time.Time) error {
	year := t.Year()
	month := int(t.Month())

	partitionName := fmt.Sprintf("audit_logs_y%04dm%02d", year, month)
	startDate := fmt.Sprintf("%04d-%02d-01", year, month)

	// Calculate next month
	nextMonth := t.AddDate(0, 1, 0)
	endDate := fmt.Sprintf("%04d-%02d-01", nextMonth.Year(), int(nextMonth.Month()))

	query := fmt.Sprintf(
		`CREATE TABLE IF NOT EXISTS %s PARTITION OF audit_logs FOR VALUES FROM ('%s') TO ('%s')`,
		partitionName, startDate, endDate,
	)

	_, err := r.pool.Exec(ctx, query)
	if err != nil {
		return fmt.Errorf("ensure partition exists: %w", err)
	}
	return nil
}

func (r *repository) buildSearchQuery(filters SearchFilters, limit, offset int32, forExport bool) (string, []interface{}) {
	query := `SELECT id, actor_id, actor_type, action, object_type, object_id, before_state, after_state, ip_address, user_agent, created_at FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if filters.ActorID != nil {
		query += fmt.Sprintf(" AND actor_id = $%d", argIdx)
		args = append(args, *filters.ActorID)
		argIdx++
	}
	if filters.Action != nil {
		query += fmt.Sprintf(" AND action = $%d", argIdx)
		args = append(args, *filters.Action)
		argIdx++
	}
	if filters.ObjectType != nil {
		query += fmt.Sprintf(" AND object_type = $%d", argIdx)
		args = append(args, *filters.ObjectType)
		argIdx++
	}
	if filters.ObjectID != nil {
		query += fmt.Sprintf(" AND object_id = $%d", argIdx)
		args = append(args, *filters.ObjectID)
		argIdx++
	}
	if filters.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *filters.DateFrom)
		argIdx++
	}
	if filters.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *filters.DateTo)
		argIdx++
	}

	query += " ORDER BY created_at DESC"
	query += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++

	if !forExport {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, offset)
	}

	return query, args
}

func (r *repository) buildCountQuery(filters SearchFilters) (string, []interface{}) {
	query := `SELECT COUNT(*) FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if filters.ActorID != nil {
		query += fmt.Sprintf(" AND actor_id = $%d", argIdx)
		args = append(args, *filters.ActorID)
		argIdx++
	}
	if filters.Action != nil {
		query += fmt.Sprintf(" AND action = $%d", argIdx)
		args = append(args, *filters.Action)
		argIdx++
	}
	if filters.ObjectType != nil {
		query += fmt.Sprintf(" AND object_type = $%d", argIdx)
		args = append(args, *filters.ObjectType)
		argIdx++
	}
	if filters.ObjectID != nil {
		query += fmt.Sprintf(" AND object_id = $%d", argIdx)
		args = append(args, *filters.ObjectID)
		argIdx++
	}
	if filters.DateFrom != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIdx)
		args = append(args, *filters.DateFrom)
		argIdx++
	}
	if filters.DateTo != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIdx)
		args = append(args, *filters.DateTo)
		argIdx++
	}

	return query, args
}

func (r *repository) scanAuditLogs(rows pgx.Rows) ([]AuditLogEntry, error) {
	entries := []AuditLogEntry{}
	for rows.Next() {
		var entry AuditLogEntry
		var ipAddr *netip.Addr
		var userAgent pgtype.Text

		if err := rows.Scan(
			&entry.ID,
			&entry.ActorID,
			&entry.ActorType,
			&entry.Action,
			&entry.ObjectType,
			&entry.ObjectID,
			&entry.BeforeState,
			&entry.AfterState,
			&ipAddr,
			&userAgent,
			&entry.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan audit log: %w", err)
		}

		if ipAddr != nil {
			entry.IPAddress = ipAddr.String()
		}
		if userAgent.Valid {
			entry.UserAgent = userAgent.String
		}

		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate audit logs: %w", err)
	}

	return entries, nil
}
