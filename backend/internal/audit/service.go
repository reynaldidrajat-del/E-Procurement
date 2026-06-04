package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

const (
	// MaxExportRecords is the maximum number of records allowed per export.
	MaxExportRecords int32 = 50000

	// ExportTimeout is the maximum duration for an export operation.
	ExportTimeout = 60 * time.Second

	// MaxPageSize is the maximum number of entries per page.
	MaxPageSize int32 = 100

	// RetentionYears is the minimum retention period for audit logs.
	RetentionYears = 7
)

// ExportFormat represents the format for audit log export.
type ExportFormat string

const (
	ExportFormatExcel ExportFormat = "excel"
	ExportFormatPDF   ExportFormat = "pdf"
)

// LogInput represents the input for creating an audit log entry.
type LogInput struct {
	ActorID     uuid.UUID
	ActorType   string
	Action      string
	ObjectType  string
	ObjectID    uuid.UUID
	BeforeState interface{}
	AfterState  interface{}
	IPAddress   string
	UserAgent   string
}

// SearchInput represents the input for searching audit logs.
type SearchInput struct {
	ActorID    *uuid.UUID
	Action     *string
	ObjectType *string
	ObjectID   *uuid.UUID
	DateFrom   *time.Time
	DateTo     *time.Time
	Page       int
	PerPage    int
}

// SearchResult represents the result of an audit log search.
type SearchResult struct {
	Entries    []AuditLogEntry
	Total      int64
	Page       int
	PerPage    int
	TotalPages int
}

// ExportInput represents the input for exporting audit logs.
type ExportInput struct {
	Filters SearchFilters
	Format  ExportFormat
}

// ExportResult represents the result of an audit log export.
type ExportResult struct {
	Data        []byte
	ContentType string
	Filename    string
	RecordCount int
}

// Service defines the business logic interface for audit logging.
type Service interface {
	// Log records an audit log entry. This is the primary method called by other services.
	Log(ctx context.Context, input LogInput) error

	// Search searches audit logs with filters and pagination.
	Search(ctx context.Context, input SearchInput) (*SearchResult, error)

	// Export exports audit logs to the specified format.
	Export(ctx context.Context, input ExportInput) (*ExportResult, error)

	// LogUnauthorizedAccess records an unauthorized modify/delete attempt on audit logs.
	LogUnauthorizedAccess(ctx context.Context, actorID uuid.UUID, actorType, attemptedAction, ipAddress, userAgent string) error

	// EnsurePartitions ensures partitions exist for the current and next months.
	EnsurePartitions(ctx context.Context) error
}

// service implements the Service interface.
type service struct {
	repo Repository
}

// NewService creates a new audit service.
func NewService(repo Repository) Service {
	return &service{
		repo: repo,
	}
}

func (s *service) Log(ctx context.Context, input LogInput) error {
	var beforeState json.RawMessage
	var afterState json.RawMessage

	if input.BeforeState != nil {
		data, err := json.Marshal(input.BeforeState)
		if err != nil {
			log.Error().Err(err).Msg("failed to marshal before_state")
			beforeState = nil
		} else {
			beforeState = data
		}
	}

	if input.AfterState != nil {
		data, err := json.Marshal(input.AfterState)
		if err != nil {
			log.Error().Err(err).Msg("failed to marshal after_state")
			afterState = nil
		} else {
			afterState = data
		}
	}

	params := CreateAuditLogParams{
		ActorID:     input.ActorID,
		ActorType:   input.ActorType,
		Action:      input.Action,
		ObjectType:  input.ObjectType,
		ObjectID:    input.ObjectID,
		BeforeState: beforeState,
		AfterState:  afterState,
		IPAddress:   input.IPAddress,
		UserAgent:   input.UserAgent,
	}

	if err := s.repo.CreateAuditLog(ctx, params); err != nil {
		log.Error().
			Err(err).
			Str("actor_id", input.ActorID.String()).
			Str("action", input.Action).
			Str("object_type", input.ObjectType).
			Msg("failed to create audit log")
		return fmt.Errorf("create audit log: %w", err)
	}

	return nil
}

func (s *service) Search(ctx context.Context, input SearchInput) (*SearchResult, error) {
	// Enforce max page size
	perPage := int32(input.PerPage)
	if perPage <= 0 || perPage > MaxPageSize {
		perPage = MaxPageSize
	}

	page := input.Page
	if page < 1 {
		page = 1
	}

	offset := int32((page - 1)) * perPage

	filters := SearchFilters{
		ActorID:    input.ActorID,
		Action:     input.Action,
		ObjectType: input.ObjectType,
		ObjectID:   input.ObjectID,
		DateFrom:   input.DateFrom,
		DateTo:     input.DateTo,
	}

	// Get total count
	total, err := s.repo.CountAuditLogs(ctx, filters)
	if err != nil {
		return nil, fmt.Errorf("count audit logs: %w", err)
	}

	// Get entries
	entries, err := s.repo.SearchAuditLogs(ctx, filters, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("search audit logs: %w", err)
	}

	totalPages := int(total) / int(perPage)
	if int(total)%int(perPage) > 0 {
		totalPages++
	}

	return &SearchResult{
		Entries:    entries,
		Total:      total,
		Page:       page,
		PerPage:    int(perPage),
		TotalPages: totalPages,
	}, nil
}

func (s *service) Export(ctx context.Context, input ExportInput) (*ExportResult, error) {
	// Create a context with timeout for export operations
	exportCtx, cancel := context.WithTimeout(ctx, ExportTimeout)
	defer cancel()

	// Fetch records for export (max 50,000)
	entries, err := s.repo.SearchAuditLogsForExport(exportCtx, input.Filters, MaxExportRecords)
	if err != nil {
		return nil, fmt.Errorf("fetch audit logs for export: %w", err)
	}

	var data []byte
	var contentType string
	var filename string

	timestamp := time.Now().UTC().Format("20060102_150405")

	switch input.Format {
	case ExportFormatExcel:
		data, err = s.exportToCSV(entries)
		if err != nil {
			return nil, fmt.Errorf("export to excel: %w", err)
		}
		contentType = "text/csv"
		filename = fmt.Sprintf("audit_logs_%s.csv", timestamp)
	case ExportFormatPDF:
		data, err = s.exportToCSV(entries) // PDF generation would require additional library; using CSV as fallback
		if err != nil {
			return nil, fmt.Errorf("export to pdf: %w", err)
		}
		contentType = "text/csv"
		filename = fmt.Sprintf("audit_logs_%s.csv", timestamp)
	default:
		return nil, fmt.Errorf("unsupported export format: %s", input.Format)
	}

	return &ExportResult{
		Data:        data,
		ContentType: contentType,
		Filename:    filename,
		RecordCount: len(entries),
	}, nil
}

func (s *service) LogUnauthorizedAccess(ctx context.Context, actorID uuid.UUID, actorType, attemptedAction, ipAddress, userAgent string) error {
	input := LogInput{
		ActorID:    actorID,
		ActorType:  actorType,
		Action:     "unauthorized_audit_access",
		ObjectType: "audit_log",
		ObjectID:   uuid.Nil,
		AfterState: map[string]string{
			"attempted_action": attemptedAction,
			"status":           "rejected",
		},
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}

	log.Warn().
		Str("actor_id", actorID.String()).
		Str("attempted_action", attemptedAction).
		Str("ip_address", ipAddress).
		Msg("unauthorized audit log modification attempt")

	return s.Log(ctx, input)
}

func (s *service) EnsurePartitions(ctx context.Context) error {
	now := time.Now().UTC()

	// Ensure current month and next 3 months have partitions
	for i := 0; i < 4; i++ {
		t := now.AddDate(0, i, 0)
		if err := s.repo.EnsurePartitionExists(ctx, t); err != nil {
			log.Error().Err(err).
				Int("year", t.Year()).
				Int("month", int(t.Month())).
				Msg("failed to ensure partition")
			return err
		}
	}

	return nil
}

// exportToCSV generates a CSV representation of audit log entries.
func (s *service) exportToCSV(entries []AuditLogEntry) ([]byte, error) {
	// CSV header
	csv := "ID,Actor ID,Actor Type,Action,Object Type,Object ID,Before State,After State,IP Address,User Agent,Timestamp\n"

	for _, entry := range entries {
		beforeState := ""
		if entry.BeforeState != nil {
			beforeState = escapeCSV(string(entry.BeforeState))
		}
		afterState := ""
		if entry.AfterState != nil {
			afterState = escapeCSV(string(entry.AfterState))
		}

		csv += fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s,%s,%s,%s\n",
			entry.ID.String(),
			entry.ActorID.String(),
			escapeCSV(entry.ActorType),
			escapeCSV(entry.Action),
			escapeCSV(entry.ObjectType),
			entry.ObjectID.String(),
			beforeState,
			afterState,
			escapeCSV(entry.IPAddress),
			escapeCSV(entry.UserAgent),
			entry.CreatedAt.UTC().Format(time.RFC3339Nano),
		)
	}

	return []byte(csv), nil
}

// escapeCSV escapes a string for CSV output.
func escapeCSV(s string) string {
	if s == "" {
		return ""
	}
	// If the string contains commas, quotes, or newlines, wrap in quotes
	needsQuoting := false
	for _, c := range s {
		if c == ',' || c == '"' || c == '\n' || c == '\r' {
			needsQuoting = true
			break
		}
	}
	if !needsQuoting {
		return s
	}
	// Escape quotes by doubling them
	escaped := ""
	for _, c := range s {
		if c == '"' {
			escaped += `""`
		} else {
			escaped += string(c)
		}
	}
	return `"` + escaped + `"`
}
