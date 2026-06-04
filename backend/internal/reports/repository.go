package reports

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the report engine.
type Repository interface {
	// Operational dashboard (Req 17.1)
	GetPRPendingCount(ctx context.Context) (int64, error)
	GetRFQActiveCount(ctx context.Context) (int64, error)
	GetRFQOverdueCount(ctx context.Context) (int64, error)
	GetVendorResponseRate(ctx context.Context) (float64, error)
	GetPOPendingCount(ctx context.Context) (int64, error)
	GetInvoicePendingCount(ctx context.Context) (int64, error)
	GetDocumentExpiryCount(ctx context.Context, withinDays int) (int64, error)

	// Project control dashboard (Req 17.2)
	GetProjectBudgetSummary(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetSummary, error)
	GetInvoiceAging(ctx context.Context, projectID uuid.UUID) (*InvoiceAging, error)
	GetContractBalance(ctx context.Context, projectID uuid.UUID) (float64, error)
	GetVOValue(ctx context.Context, projectID uuid.UUID) (float64, error)
	GetRetentionBalance(ctx context.Context, projectID uuid.UUID) (float64, error)
	GetScheduleVariance(ctx context.Context, projectID uuid.UUID) (int, error)

	// Executive dashboard (Req 17.3)
	GetProcurementValueByProject(ctx context.Context, f *ReportFilter) ([]ProjectValue, error)
	GetProcurementValueByCategory(ctx context.Context, f *ReportFilter) ([]CategoryValue, error)
	GetCostSavings(ctx context.Context, f *ReportFilter) (float64, error)
	GetDirectAppointmentRatio(ctx context.Context, f *ReportFilter) (float64, error)
	GetSingleBidderRatio(ctx context.Context, f *ReportFilter) (float64, error)
	GetVendorConcentration(ctx context.Context, f *ReportFilter) ([]VendorConcentration, error)
	GetTop10Vendors(ctx context.Context, f *ReportFilter) ([]TopVendor, error)
	GetProcurementCycleTime(ctx context.Context, f *ReportFilter) (float64, error)
	GetFraudFlagCount(ctx context.Context, f *ReportFilter) (int64, error)
}

// ReportFilter holds common filter parameters for report queries (Req 17.6).
type ReportFilter struct {
	ProjectID *uuid.UUID
	Category  string
	VendorID  *uuid.UUID
	DateFrom  *time.Time
	DateTo    *time.Time
	Status    string
}

// ProjectBudgetSummary holds budget aggregates for a project (Req 17.2).
type ProjectBudgetSummary struct {
	ApprovedBudget    float64 `json:"approved_budget"`
	CommittedCost     float64 `json:"committed_cost"`
	ActualCost        float64 `json:"actual_cost"`
	ForecastFinalCost float64 `json:"forecast_final_cost"`
	BudgetVariance    float64 `json:"budget_variance"`
	CostOverrunRisk   float64 `json:"cost_overrun_risk"`
}

// InvoiceAging holds invoice aging brackets (Req 17.2).
type InvoiceAging struct {
	Bracket0to30  float64 `json:"bracket_0_to_30"`
	Bracket31to60 float64 `json:"bracket_31_to_60"`
	Bracket61to90 float64 `json:"bracket_61_to_90"`
	BracketOver90 float64 `json:"bracket_over_90"`
}

// ProjectValue holds procurement value per project.
type ProjectValue struct {
	ProjectID   uuid.UUID `json:"project_id"`
	ProjectName string    `json:"project_name"`
	TotalValue  float64   `json:"total_value"`
}

// CategoryValue holds procurement value per category.
type CategoryValue struct {
	Category   string  `json:"category"`
	TotalValue float64 `json:"total_value"`
}

// VendorConcentration holds vendor concentration data.
type VendorConcentration struct {
	VendorID    uuid.UUID `json:"vendor_id"`
	VendorName  string    `json:"vendor_name"`
	ProjectID   uuid.UUID `json:"project_id"`
	ProjectName string    `json:"project_name"`
	Percentage  float64   `json:"percentage"`
	Flagged     bool      `json:"flagged"`
}

// TopVendor holds top vendor by awarded value.
type TopVendor struct {
	VendorID     uuid.UUID `json:"vendor_id"`
	VendorName   string    `json:"vendor_name"`
	AwardedValue float64   `json:"awarded_value"`
}

// --- Repository Implementation ---

type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new reports repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

// GetPRPendingCount returns count of PRs in submitted/in_review status.
func (r *repository) GetPRPendingCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM purchase_requests WHERE status IN ('submitted', 'in_review')`
	var count int64
	err := r.dbtx.QueryRow(ctx, query).Scan(&count)
	return count, err
}

// GetRFQActiveCount returns count of active RFQs.
func (r *repository) GetRFQActiveCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM rfqs WHERE status IN ('published', 'open', 'evaluation')`
	var count int64
	err := r.dbtx.QueryRow(ctx, query).Scan(&count)
	return count, err
}

// GetRFQOverdueCount returns count of RFQs past submission deadline.
func (r *repository) GetRFQOverdueCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM rfqs WHERE status IN ('published', 'open') AND submission_deadline < NOW()`
	var count int64
	err := r.dbtx.QueryRow(ctx, query).Scan(&count)
	return count, err
}

// GetVendorResponseRate returns percentage of invited vendors who submitted bids.
func (r *repository) GetVendorResponseRate(ctx context.Context) (float64, error) {
	query := `
		SELECT COALESCE(
			(COUNT(DISTINCT b.vendor_id)::FLOAT /
			NULLIF(COUNT(DISTINCT rv.vendor_id), 0)::FLOAT) * 100, 0
		)
		FROM rfq_vendors rv
		JOIN rfqs rfq ON rfq.id = rv.rfq_id AND rfq.status IN ('published', 'open', 'evaluation', 'awarded')
		LEFT JOIN bids b ON b.rfq_id = rv.rfq_id AND b.vendor_id = rv.vendor_id AND b.status = 'submitted'
	`
	var rate float64
	err := r.dbtx.QueryRow(ctx, query).Scan(&rate)
	return rate, err
}

// GetPOPendingCount returns count of POs pending issuance.
func (r *repository) GetPOPendingCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM purchase_orders WHERE status IN ('draft', 'approved')`
	var count int64
	err := r.dbtx.QueryRow(ctx, query).Scan(&count)
	return count, err
}

// GetInvoicePendingCount returns count of invoices pending verification.
func (r *repository) GetInvoicePendingCount(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM invoices WHERE status IN ('submitted', 'pending_verification')`
	var count int64
	err := r.dbtx.QueryRow(ctx, query).Scan(&count)
	return count, err
}

// GetDocumentExpiryCount returns count of vendor documents expiring within N days.
func (r *repository) GetDocumentExpiryCount(ctx context.Context, withinDays int) (int64, error) {
	query := `
		SELECT COUNT(*) FROM vendor_documents
		WHERE expiry_date IS NOT NULL
			AND expiry_date > NOW()
			AND expiry_date <= NOW() + INTERVAL '1 day' * $1
	`
	var count int64
	err := r.dbtx.QueryRow(ctx, query, withinDays).Scan(&count)
	return count, err
}

// GetProjectBudgetSummary returns budget aggregates for a project (Req 17.2, 17.4, 17.5).
func (r *repository) GetProjectBudgetSummary(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetSummary, error) {
	query := `
		SELECT
			COALESCE(SUM(approved_budget), 0),
			COALESCE(SUM(committed_cost), 0),
			COALESCE(SUM(actual_cost), 0),
			COALESCE(SUM(forecast_final_cost), 0)
		FROM budget_lines WHERE project_id = $1
	`
	var s ProjectBudgetSummary
	err := r.dbtx.QueryRow(ctx, query, projectID).Scan(
		&s.ApprovedBudget, &s.CommittedCost, &s.ActualCost, &s.ForecastFinalCost,
	)
	if err != nil {
		return nil, err
	}
	// Req 17.4: Budget variance = Approved Budget - Committed Cost
	s.BudgetVariance = s.ApprovedBudget - s.CommittedCost
	// Req 17.5: Cost overrun risk = Forecast Final Cost - Approved Budget
	s.CostOverrunRisk = s.ForecastFinalCost - s.ApprovedBudget
	return &s, nil
}

// GetInvoiceAging returns invoice aging brackets for a project (Req 17.2).
func (r *repository) GetInvoiceAging(ctx context.Context, projectID uuid.UUID) (*InvoiceAging, error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN NOW() - i.invoice_date::timestamp <= INTERVAL '30 days' THEN i.value ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN NOW() - i.invoice_date::timestamp > INTERVAL '30 days' AND NOW() - i.invoice_date::timestamp <= INTERVAL '60 days' THEN i.value ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN NOW() - i.invoice_date::timestamp > INTERVAL '60 days' AND NOW() - i.invoice_date::timestamp <= INTERVAL '90 days' THEN i.value ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN NOW() - i.invoice_date::timestamp > INTERVAL '90 days' THEN i.value ELSE 0 END), 0)
		FROM invoices i
		JOIN purchase_orders po ON po.id = i.po_id
		WHERE po.project_id = $1 AND i.status NOT IN ('paid', 'cancelled')
	`
	var a InvoiceAging
	err := r.dbtx.QueryRow(ctx, query, projectID).Scan(
		&a.Bracket0to30, &a.Bracket31to60, &a.Bracket61to90, &a.BracketOver90,
	)
	return &a, err
}

// GetContractBalance returns total contract balance for a project.
func (r *repository) GetContractBalance(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(current_value), 0)
		FROM contracts WHERE project_id = $1 AND status IN ('active', 'signed')
	`
	var balance float64
	err := r.dbtx.QueryRow(ctx, query, projectID).Scan(&balance)
	return balance, err
}

// GetVOValue returns total variation order value for a project.
func (r *repository) GetVOValue(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(vo.value), 0)
		FROM variation_orders vo
		JOIN contracts c ON c.id = vo.contract_id
		WHERE c.project_id = $1 AND vo.status = 'approved'
	`
	var value float64
	err := r.dbtx.QueryRow(ctx, query, projectID).Scan(&value)
	return value, err
}

// GetRetentionBalance returns total retention balance for a project.
func (r *repository) GetRetentionBalance(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(c.current_value * c.retention_percentage / 100), 0)
		FROM contracts c
		WHERE c.project_id = $1 AND c.status IN ('active', 'signed')
	`
	var balance float64
	err := r.dbtx.QueryRow(ctx, query, projectID).Scan(&balance)
	return balance, err
}

// GetScheduleVariance returns procurement schedule variance in calendar days.
func (r *repository) GetScheduleVariance(ctx context.Context, projectID uuid.UUID) (int, error) {
	query := `
		SELECT COALESCE(AVG(
			EXTRACT(DAY FROM po.created_at - pp.planned_po_date::timestamp)
		)::INT, 0)
		FROM purchase_orders po
		JOIN procurement_packages pp ON pp.id = po.package_id
		WHERE po.project_id = $1 AND po.status NOT IN ('cancelled')
	`
	var variance int
	err := r.dbtx.QueryRow(ctx, query, projectID).Scan(&variance)
	return variance, err
}

// GetProcurementValueByProject returns total procurement value grouped by project.
func (r *repository) GetProcurementValueByProject(ctx context.Context, f *ReportFilter) ([]ProjectValue, error) {
	query := `
		SELECT p.id, p.name, COALESCE(SUM(po.total_value), 0) as total_value
		FROM projects p
		LEFT JOIN purchase_orders po ON po.project_id = p.id AND po.status IN ('approved', 'issued')
		WHERE 1=1
	`
	args := []interface{}{}
	argIdx := 1
	query, args, argIdx = applyDateFilter(query, args, argIdx, f, "po.created_at")
	query += ` GROUP BY p.id, p.name ORDER BY total_value DESC`

	rows, err := r.dbtx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := make([]ProjectValue, 0)
	for rows.Next() {
		var pv ProjectValue
		if err := rows.Scan(&pv.ProjectID, &pv.ProjectName, &pv.TotalValue); err != nil {
			return nil, err
		}
		results = append(results, pv)
	}
	return results, rows.Err()
}

// GetProcurementValueByCategory returns total procurement value grouped by cost code category.
func (r *repository) GetProcurementValueByCategory(ctx context.Context, f *ReportFilter) ([]CategoryValue, error) {
	query := `
		SELECT cc.category, COALESCE(SUM(po.total_value), 0) as total_value
		FROM purchase_orders po
		JOIN budget_lines bl ON bl.id = po.budget_line_id
		JOIN cost_codes cc ON cc.id = bl.cost_code_id
		WHERE po.status IN ('approved', 'issued')
	`
	args := []interface{}{}
	argIdx := 1
	query, args, argIdx = applyDateFilter(query, args, argIdx, f, "po.created_at")
	if f != nil && f.ProjectID != nil {
		query += fmt.Sprintf(` AND po.project_id = $%d`, argIdx)
		args = append(args, *f.ProjectID)
		argIdx++
	}
	query += ` GROUP BY cc.category ORDER BY total_value DESC`

	rows, err := r.dbtx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := make([]CategoryValue, 0)
	for rows.Next() {
		var cv CategoryValue
		if err := rows.Scan(&cv.Category, &cv.TotalValue); err != nil {
			return nil, err
		}
		results = append(results, cv)
	}
	return results, rows.Err()
}

// GetCostSavings returns total cost savings (highest bid - awarded bid per RFQ).
func (r *repository) GetCostSavings(ctx context.Context, f *ReportFilter) (float64, error) {
	query := `
		SELECT COALESCE(SUM(savings), 0) FROM (
			SELECT (MAX(b.total_price) - MIN(CASE WHEN b.vendor_id = r.awarded_vendor_id THEN b.total_price END)) as savings
			FROM bids b
			JOIN rfqs r ON r.id = b.rfq_id
			WHERE b.status = 'submitted' AND r.status = 'awarded' AND r.awarded_vendor_id IS NOT NULL
			GROUP BY r.id
			HAVING COUNT(DISTINCT b.vendor_id) > 1
		) sub
	`
	var savings float64
	err := r.dbtx.QueryRow(ctx, query).Scan(&savings)
	return savings, err
}

// GetDirectAppointmentRatio returns percentage of POs from direct appointment.
func (r *repository) GetDirectAppointmentRatio(ctx context.Context, f *ReportFilter) (float64, error) {
	query := `
		SELECT COALESCE(
			(COUNT(*) FILTER (WHERE r.procurement_route = 'direct_appointment')::FLOAT /
			NULLIF(COUNT(*), 0)::FLOAT) * 100, 0
		)
		FROM purchase_orders po
		JOIN rfqs r ON r.id = po.rfq_id
		WHERE po.status IN ('approved', 'issued')
	`
	var ratio float64
	err := r.dbtx.QueryRow(ctx, query).Scan(&ratio)
	return ratio, err
}

// GetSingleBidderRatio returns percentage of RFQs with only one responsive bid.
func (r *repository) GetSingleBidderRatio(ctx context.Context, f *ReportFilter) (float64, error) {
	query := `
		SELECT COALESCE(
			(COUNT(*) FILTER (WHERE bid_count = 1)::FLOAT /
			NULLIF(COUNT(*), 0)::FLOAT) * 100, 0
		) FROM (
			SELECT r.id, COUNT(DISTINCT b.vendor_id) as bid_count
			FROM rfqs r
			LEFT JOIN bids b ON b.rfq_id = r.id AND b.status = 'submitted'
			WHERE r.status IN ('evaluation', 'awarded', 'completed')
			GROUP BY r.id
		) sub
	`
	var ratio float64
	err := r.dbtx.QueryRow(ctx, query).Scan(&ratio)
	return ratio, err
}

// GetVendorConcentration returns vendors with >30% of procurement value on a project.
func (r *repository) GetVendorConcentration(ctx context.Context, f *ReportFilter) ([]VendorConcentration, error) {
	query := `
		WITH project_totals AS (
			SELECT project_id, SUM(total_value) as total
			FROM purchase_orders WHERE status IN ('approved', 'issued')
			GROUP BY project_id
		),
		vendor_totals AS (
			SELECT po.vendor_id, po.project_id, SUM(po.total_value) as vendor_total
			FROM purchase_orders po WHERE po.status IN ('approved', 'issued')
			GROUP BY po.vendor_id, po.project_id
		)
		SELECT v.id, v.vendor_name, vt.project_id, p.name,
			(vt.vendor_total / NULLIF(pt.total, 0) * 100) as percentage,
			(vt.vendor_total / NULLIF(pt.total, 0) * 100) > 30 as flagged
		FROM vendor_totals vt
		JOIN project_totals pt ON pt.project_id = vt.project_id
		JOIN vendors v ON v.id = vt.vendor_id
		JOIN projects p ON p.id = vt.project_id
		WHERE (vt.vendor_total / NULLIF(pt.total, 0) * 100) > 20
		ORDER BY percentage DESC
	`
	rows, err := r.dbtx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := make([]VendorConcentration, 0)
	for rows.Next() {
		var vc VendorConcentration
		if err := rows.Scan(&vc.VendorID, &vc.VendorName, &vc.ProjectID, &vc.ProjectName, &vc.Percentage, &vc.Flagged); err != nil {
			return nil, err
		}
		results = append(results, vc)
	}
	return results, rows.Err()
}

// GetTop10Vendors returns top 10 vendors by awarded value.
func (r *repository) GetTop10Vendors(ctx context.Context, f *ReportFilter) ([]TopVendor, error) {
	query := `
		SELECT v.id, v.vendor_name, COALESCE(SUM(po.total_value), 0) as awarded_value
		FROM vendors v
		JOIN purchase_orders po ON po.vendor_id = v.id AND po.status IN ('approved', 'issued')
		GROUP BY v.id, v.vendor_name
		ORDER BY awarded_value DESC
		LIMIT 10
	`
	rows, err := r.dbtx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	results := make([]TopVendor, 0)
	for rows.Next() {
		var tv TopVendor
		if err := rows.Scan(&tv.VendorID, &tv.VendorName, &tv.AwardedValue); err != nil {
			return nil, err
		}
		results = append(results, tv)
	}
	return results, rows.Err()
}

// GetProcurementCycleTime returns avg days from PR approval to PO issuance.
func (r *repository) GetProcurementCycleTime(ctx context.Context, f *ReportFilter) (float64, error) {
	query := `
		SELECT COALESCE(AVG(
			EXTRACT(DAY FROM po.issued_at - pr.submitted_at)
		), 0)
		FROM purchase_orders po
		JOIN rfqs rfq ON rfq.id = po.rfq_id
		JOIN purchase_requests pr ON pr.id = rfq.pr_id
		WHERE po.status IN ('approved', 'issued')
			AND po.issued_at IS NOT NULL AND pr.submitted_at IS NOT NULL
	`
	var days float64
	err := r.dbtx.QueryRow(ctx, query).Scan(&days)
	return days, err
}

// GetFraudFlagCount returns count of active fraud flags.
func (r *repository) GetFraudFlagCount(ctx context.Context, f *ReportFilter) (int64, error) {
	query := `SELECT COUNT(*) FROM fraud_flags WHERE status IN ('open', 'investigating')`
	var count int64
	err := r.dbtx.QueryRow(ctx, query).Scan(&count)
	return count, err
}

// --- Helper functions ---

func applyDateFilter(query string, args []interface{}, argIdx int, f *ReportFilter, col string) (string, []interface{}, int) {
	if f == nil {
		return query, args, argIdx
	}
	if f.DateFrom != nil {
		query += fmt.Sprintf(` AND %s >= $%d`, col, argIdx)
		args = append(args, *f.DateFrom)
		argIdx++
	}
	if f.DateTo != nil {
		query += fmt.Sprintf(` AND %s <= $%d`, col, argIdx)
		args = append(args, *f.DateTo)
		argIdx++
	}
	return query, args, argIdx
}
