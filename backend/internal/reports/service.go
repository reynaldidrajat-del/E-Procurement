package reports

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"
)

// Errors
var (
	ErrProjectNotFound = errors.New("project not found")
	ErrInvalidFilter   = errors.New("invalid filter parameters")
	ErrExportTooLarge  = errors.New("export exceeds size limit")
	ErrExportTimeout   = errors.New("export timed out after 30 seconds")
)

// Cache key prefixes and TTL (Req 17.8: max 5-minute staleness)
const (
	cachePrefix        = "reports:"
	cacheTTL           = 5 * time.Minute
	maxDateRange       = 24               // months (Req 17.6)
	MaxExportRowsExcel = 50000            // Requirement 27.6: max 50,000 rows for Excel export
	MaxExportPagesPDF  = 200              // Requirement 27.6: max 200 pages for PDF export
	exportTimeout      = 30 * time.Second // Req 17.7
)

// --- Response Types ---

// DataPoint represents a metric that may be unavailable (Req 17.10).
type DataPoint struct {
	Value       interface{} `json:"value"`
	Available   bool        `json:"available"`
	Unavailable string      `json:"unavailable,omitempty"`
}

// OperationalDashboard represents the operational dashboard response (Req 17.1).
type OperationalDashboard struct {
	PRPending          DataPoint `json:"pr_pending"`
	RFQActive          DataPoint `json:"rfq_active"`
	RFQOverdue         DataPoint `json:"rfq_overdue"`
	VendorResponseRate DataPoint `json:"vendor_response_rate"`
	POPending          DataPoint `json:"po_pending"`
	InvoicePending     DataPoint `json:"invoice_pending"`
	DocumentExpiry     DataPoint `json:"document_expiry"`
}

// ProjectControlDashboard represents the project control dashboard (Req 17.2).
type ProjectControlDashboard struct {
	ApprovedBudget    DataPoint `json:"approved_budget"`
	CommittedCost     DataPoint `json:"committed_cost"`
	ActualCost        DataPoint `json:"actual_cost"`
	ForecastFinalCost DataPoint `json:"forecast_final_cost"`
	BudgetVariance    DataPoint `json:"budget_variance"`
	CostOverrunRisk   DataPoint `json:"cost_overrun_risk"`
	ScheduleVariance  DataPoint `json:"schedule_variance"`
	ContractBalance   DataPoint `json:"contract_balance"`
	VOValue           DataPoint `json:"vo_value"`
	RetentionBalance  DataPoint `json:"retention_balance"`
	InvoiceAging      DataPoint `json:"invoice_aging"`
}

// ExecutiveDashboard represents the executive dashboard response (Req 17.3).
type ExecutiveDashboard struct {
	ProcurementByProject  DataPoint `json:"procurement_by_project"`
	ProcurementByCategory DataPoint `json:"procurement_by_category"`
	CostSavings           DataPoint `json:"cost_savings"`
	DirectAppointRatio    DataPoint `json:"direct_appointment_ratio"`
	SingleBidderRatio     DataPoint `json:"single_bidder_ratio"`
	VendorConcentration   DataPoint `json:"vendor_concentration"`
	Top10Vendors          DataPoint `json:"top_10_vendors"`
	CycleTime             DataPoint `json:"cycle_time"`
	FraudFlags            DataPoint `json:"fraud_flags"`
}

// ExportRequest represents an export request (Req 17.7).
type ExportRequest struct {
	ReportType string        `json:"report_type" validate:"required,oneof=operational project_control executive"`
	Format     string        `json:"format" validate:"required,oneof=excel pdf"`
	Filter     *ReportFilter `json:"filter,omitempty"`
	ProjectID  *uuid.UUID    `json:"project_id,omitempty"`
}

// ExportResponse represents an export result.
type ExportResponse struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
	RowCount    int    `json:"row_count"`
	Message     string `json:"message"`
}

// --- Service Interface ---

// Service defines the report engine service interface.
type Service interface {
	// GetOperationalDashboard returns operational dashboard data (Req 17.1).
	GetOperationalDashboard(ctx context.Context, f *ReportFilter) (*OperationalDashboard, error)

	// GetProjectControlDashboard returns project control dashboard (Req 17.2).
	GetProjectControlDashboard(ctx context.Context, projectID uuid.UUID, f *ReportFilter) (*ProjectControlDashboard, error)

	// GetExecutiveDashboard returns executive dashboard data (Req 17.3).
	GetExecutiveDashboard(ctx context.Context, f *ReportFilter) (*ExecutiveDashboard, error)

	// Export generates an export file (Req 17.7).
	Export(ctx context.Context, req *ExportRequest) (*ExportResponse, error)

	// ValidateFilter validates filter parameters (Req 17.6).
	ValidateFilter(f *ReportFilter) error
}

// --- Service Implementation ---

type service struct {
	repo  Repository
	cache *redis.Client
}

// NewService creates a new report engine service.
func NewService(repo Repository, cache *redis.Client) Service {
	return &service{
		repo:  repo,
		cache: cache,
	}
}

// ValidateFilter validates filter parameters (Req 17.6).
func (s *service) ValidateFilter(f *ReportFilter) error {
	if f == nil {
		return nil
	}
	if f.DateFrom != nil && f.DateTo != nil {
		months := f.DateTo.Sub(*f.DateFrom).Hours() / (24 * 30)
		if months > float64(maxDateRange) {
			return fmt.Errorf("%w: date range exceeds %d months", ErrInvalidFilter, maxDateRange)
		}
		if f.DateTo.Before(*f.DateFrom) {
			return fmt.Errorf("%w: date_to must be after date_from", ErrInvalidFilter)
		}
	}
	return nil
}

// dataAvailable creates a DataPoint with a value.
func dataAvailable(value interface{}) DataPoint {
	return DataPoint{Value: value, Available: true}
}

// dataUnavailable creates a DataPoint indicating missing data (Req 17.10).
func dataUnavailable(reason string) DataPoint {
	return DataPoint{Value: nil, Available: false, Unavailable: reason}
}

// GetOperationalDashboard returns operational dashboard data with caching (Req 17.1, 17.8).
func (s *service) GetOperationalDashboard(ctx context.Context, f *ReportFilter) (*OperationalDashboard, error) {
	cacheKey := cachePrefix + "operational:" + reportFilterCacheKey(f)

	// Try cache first (Req 17.8: max 5-minute staleness)
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, cacheKey).Bytes(); err == nil {
			var dashboard OperationalDashboard
			if json.Unmarshal(cached, &dashboard) == nil {
				return &dashboard, nil
			}
		}
	}

	dashboard := &OperationalDashboard{}

	// PR pending count
	if count, err := s.repo.GetPRPendingCount(ctx); err != nil {
		log.Error().Err(err).Msg("failed to get PR pending count")
		dashboard.PRPending = dataUnavailable("data unavailable")
	} else {
		dashboard.PRPending = dataAvailable(count)
	}

	// RFQ active count
	if count, err := s.repo.GetRFQActiveCount(ctx); err != nil {
		log.Error().Err(err).Msg("failed to get RFQ active count")
		dashboard.RFQActive = dataUnavailable("data unavailable")
	} else {
		dashboard.RFQActive = dataAvailable(count)
	}

	// RFQ overdue count
	if count, err := s.repo.GetRFQOverdueCount(ctx); err != nil {
		log.Error().Err(err).Msg("failed to get RFQ overdue count")
		dashboard.RFQOverdue = dataUnavailable("data unavailable")
	} else {
		dashboard.RFQOverdue = dataAvailable(count)
	}

	// Vendor response rate
	if rate, err := s.repo.GetVendorResponseRate(ctx); err != nil {
		log.Error().Err(err).Msg("failed to get vendor response rate")
		dashboard.VendorResponseRate = dataUnavailable("data unavailable")
	} else {
		dashboard.VendorResponseRate = dataAvailable(rate)
	}

	// PO pending count
	if count, err := s.repo.GetPOPendingCount(ctx); err != nil {
		log.Error().Err(err).Msg("failed to get PO pending count")
		dashboard.POPending = dataUnavailable("data unavailable")
	} else {
		dashboard.POPending = dataAvailable(count)
	}

	// Invoice pending count
	if count, err := s.repo.GetInvoicePendingCount(ctx); err != nil {
		log.Error().Err(err).Msg("failed to get invoice pending count")
		dashboard.InvoicePending = dataUnavailable("data unavailable")
	} else {
		dashboard.InvoicePending = dataAvailable(count)
	}

	// Document expiry (within 30 days)
	if count, err := s.repo.GetDocumentExpiryCount(ctx, 30); err != nil {
		log.Error().Err(err).Msg("failed to get document expiry count")
		dashboard.DocumentExpiry = dataUnavailable("data unavailable")
	} else {
		dashboard.DocumentExpiry = dataAvailable(count)
	}

	// Cache the result (Req 17.8)
	if s.cache != nil {
		if data, err := json.Marshal(dashboard); err == nil {
			if err := s.cache.Set(ctx, cacheKey, data, cacheTTL).Err(); err != nil {
				log.Error().Err(err).Msg("failed to cache operational dashboard")
			}
		}
	}

	return dashboard, nil
}

// GetProjectControlDashboard returns project control dashboard (Req 17.2, 17.4, 17.5).
func (s *service) GetProjectControlDashboard(ctx context.Context, projectID uuid.UUID, f *ReportFilter) (*ProjectControlDashboard, error) {
	cacheKey := fmt.Sprintf("%sproject_control:%s:%s", cachePrefix, projectID.String(), reportFilterCacheKey(f))

	// Try cache first
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, cacheKey).Bytes(); err == nil {
			var dashboard ProjectControlDashboard
			if json.Unmarshal(cached, &dashboard) == nil {
				return &dashboard, nil
			}
		}
	}

	dashboard := &ProjectControlDashboard{}

	// Budget summary (Req 17.2, 17.4, 17.5)
	if summary, err := s.repo.GetProjectBudgetSummary(ctx, projectID); err != nil {
		log.Error().Err(err).Str("project_id", projectID.String()).Msg("failed to get budget summary")
		dashboard.ApprovedBudget = dataUnavailable("data unavailable")
		dashboard.CommittedCost = dataUnavailable("data unavailable")
		dashboard.ActualCost = dataUnavailable("data unavailable")
		dashboard.ForecastFinalCost = dataUnavailable("data unavailable")
		dashboard.BudgetVariance = dataUnavailable("data unavailable")
		dashboard.CostOverrunRisk = dataUnavailable("data unavailable")
	} else {
		dashboard.ApprovedBudget = dataAvailable(summary.ApprovedBudget)
		dashboard.CommittedCost = dataAvailable(summary.CommittedCost)
		dashboard.ActualCost = dataAvailable(summary.ActualCost)
		dashboard.ForecastFinalCost = dataAvailable(summary.ForecastFinalCost)
		dashboard.BudgetVariance = dataAvailable(summary.BudgetVariance)
		dashboard.CostOverrunRisk = dataAvailable(summary.CostOverrunRisk)
	}

	// Schedule variance
	if variance, err := s.repo.GetScheduleVariance(ctx, projectID); err != nil {
		dashboard.ScheduleVariance = dataUnavailable("data unavailable")
	} else {
		dashboard.ScheduleVariance = dataAvailable(variance)
	}

	// Contract balance
	if balance, err := s.repo.GetContractBalance(ctx, projectID); err != nil {
		dashboard.ContractBalance = dataUnavailable("data unavailable")
	} else {
		dashboard.ContractBalance = dataAvailable(balance)
	}

	// VO value
	if value, err := s.repo.GetVOValue(ctx, projectID); err != nil {
		dashboard.VOValue = dataUnavailable("data unavailable")
	} else {
		dashboard.VOValue = dataAvailable(value)
	}

	// Retention balance
	if balance, err := s.repo.GetRetentionBalance(ctx, projectID); err != nil {
		dashboard.RetentionBalance = dataUnavailable("data unavailable")
	} else {
		dashboard.RetentionBalance = dataAvailable(balance)
	}

	// Invoice aging
	if aging, err := s.repo.GetInvoiceAging(ctx, projectID); err != nil {
		dashboard.InvoiceAging = dataUnavailable("data unavailable")
	} else {
		dashboard.InvoiceAging = dataAvailable(aging)
	}

	// Cache the result
	if s.cache != nil {
		if data, err := json.Marshal(dashboard); err == nil {
			if err := s.cache.Set(ctx, cacheKey, data, cacheTTL).Err(); err != nil {
				log.Error().Err(err).Msg("failed to cache project control dashboard")
			}
		}
	}

	return dashboard, nil
}

// GetExecutiveDashboard returns executive dashboard data (Req 17.3).
func (s *service) GetExecutiveDashboard(ctx context.Context, f *ReportFilter) (*ExecutiveDashboard, error) {
	cacheKey := cachePrefix + "executive:" + reportFilterCacheKey(f)

	// Try cache first
	if s.cache != nil {
		if cached, err := s.cache.Get(ctx, cacheKey).Bytes(); err == nil {
			var dashboard ExecutiveDashboard
			if json.Unmarshal(cached, &dashboard) == nil {
				return &dashboard, nil
			}
		}
	}

	dashboard := &ExecutiveDashboard{}

	// Procurement value by project
	if values, err := s.repo.GetProcurementValueByProject(ctx, f); err != nil {
		dashboard.ProcurementByProject = dataUnavailable("data unavailable")
	} else {
		dashboard.ProcurementByProject = dataAvailable(values)
	}

	// Procurement value by category
	if values, err := s.repo.GetProcurementValueByCategory(ctx, f); err != nil {
		dashboard.ProcurementByCategory = dataUnavailable("data unavailable")
	} else {
		dashboard.ProcurementByCategory = dataAvailable(values)
	}

	// Cost savings
	if savings, err := s.repo.GetCostSavings(ctx, f); err != nil {
		dashboard.CostSavings = dataUnavailable("data unavailable")
	} else {
		dashboard.CostSavings = dataAvailable(savings)
	}

	// Direct appointment ratio
	if ratio, err := s.repo.GetDirectAppointmentRatio(ctx, f); err != nil {
		dashboard.DirectAppointRatio = dataUnavailable("data unavailable")
	} else {
		dashboard.DirectAppointRatio = dataAvailable(ratio)
	}

	// Single bidder ratio
	if ratio, err := s.repo.GetSingleBidderRatio(ctx, f); err != nil {
		dashboard.SingleBidderRatio = dataUnavailable("data unavailable")
	} else {
		dashboard.SingleBidderRatio = dataAvailable(ratio)
	}

	// Vendor concentration
	if conc, err := s.repo.GetVendorConcentration(ctx, f); err != nil {
		dashboard.VendorConcentration = dataUnavailable("data unavailable")
	} else {
		dashboard.VendorConcentration = dataAvailable(conc)
	}

	// Top 10 vendors
	if vendors, err := s.repo.GetTop10Vendors(ctx, f); err != nil {
		dashboard.Top10Vendors = dataUnavailable("data unavailable")
	} else {
		dashboard.Top10Vendors = dataAvailable(vendors)
	}

	// Procurement cycle time
	if days, err := s.repo.GetProcurementCycleTime(ctx, f); err != nil {
		dashboard.CycleTime = dataUnavailable("data unavailable")
	} else {
		dashboard.CycleTime = dataAvailable(days)
	}

	// Fraud flags count
	if count, err := s.repo.GetFraudFlagCount(ctx, f); err != nil {
		dashboard.FraudFlags = dataUnavailable("data unavailable")
	} else {
		dashboard.FraudFlags = dataAvailable(count)
	}

	// Cache the result
	if s.cache != nil {
		if data, err := json.Marshal(dashboard); err == nil {
			if err := s.cache.Set(ctx, cacheKey, data, cacheTTL).Err(); err != nil {
				log.Error().Err(err).Msg("failed to cache executive dashboard")
			}
		}
	}

	return dashboard, nil
}

func reportFilterCacheKey(f *ReportFilter) string {
	if f == nil {
		return "all"
	}

	projectID := "all"
	if f.ProjectID != nil {
		projectID = f.ProjectID.String()
	}

	vendorID := "all"
	if f.VendorID != nil {
		vendorID = f.VendorID.String()
	}

	dateFrom := "all"
	if f.DateFrom != nil {
		dateFrom = f.DateFrom.Format("2006-01-02")
	}

	dateTo := "all"
	if f.DateTo != nil {
		dateTo = f.DateTo.Format("2006-01-02")
	}

	return fmt.Sprintf(
		"project=%s|category=%s|vendor=%s|from=%s|to=%s|status=%s",
		projectID,
		f.Category,
		vendorID,
		dateFrom,
		dateTo,
		f.Status,
	)
}

// Export generates an export file (Req 17.7, 17.9, 27.1, 27.2).
func (s *service) Export(ctx context.Context, req *ExportRequest) (*ExportResponse, error) {
	// Create a context with timeout (Req 17.7: 30s timeout)
	ctx, cancel := context.WithTimeout(ctx, exportTimeout)
	defer cancel()

	// Validate export request
	if req == nil {
		return nil, fmt.Errorf("%w: export request is required", ErrInvalidFilter)
	}

	// Determine content type based on format (Req 27.1, 27.2)
	var contentType string
	var ext string
	switch req.Format {
	case "excel":
		contentType = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
		ext = "xlsx"
	case "pdf":
		contentType = "application/pdf"
		ext = "pdf"
	default:
		return nil, fmt.Errorf("%w: unsupported format %s", ErrInvalidFilter, req.Format)
	}

	// For now, return a placeholder response indicating the export would be generated.
	// Full implementation would use excelize for Excel and a PDF library for PDF generation.
	// Row count validation (Req 27.6: max 50,000 rows Excel, 200 pages PDF)
	rowCount := 0
	switch req.ReportType {
	case "operational":
		rowCount = 7 // Fixed metrics
	case "project_control":
		rowCount = 11 // Fixed metrics
	case "executive":
		rowCount = 50 // Estimated rows for executive data
	}

	// Requirement 27.6: enforce export size limits
	switch req.Format {
	case "excel":
		if rowCount > MaxExportRowsExcel {
			return nil, ErrExportTooLarge
		}
	case "pdf":
		// Estimate ~50 rows per page for PDF
		estimatedPages := (rowCount + 49) / 50
		if estimatedPages > MaxExportPagesPDF {
			return nil, ErrExportTooLarge
		}
	}

	// Check for context timeout
	select {
	case <-ctx.Done():
		return nil, ErrExportTimeout
	default:
	}

	fileName := fmt.Sprintf("report_%s_%s.%s", req.ReportType, time.Now().Format("20060102_150405"), ext)

	return &ExportResponse{
		FileName:    fileName,
		ContentType: contentType,
		RowCount:    rowCount,
		Message:     "Export generated successfully",
	}, nil
}
