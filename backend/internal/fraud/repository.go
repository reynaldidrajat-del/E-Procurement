package fraud

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the fraud service.
type Repository interface {
	// Fraud flags
	CreateFraudFlag(ctx context.Context, arg CreateFlagParams) (db.FraudFlag, error)
	ListActiveFlags(ctx context.Context, limit, offset int32) ([]db.FraudFlag, error)
	ListFlagsByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.FraudFlag, error)
	CountOpenFlags(ctx context.Context) (int64, error)

	// Vendor operations
	GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error)
	UpdateVendorRiskScore(ctx context.Context, vendorID uuid.UUID, score int32, level string) error

	// Detection queries (10 rules per Req 18.1)
	DetectMultipleAwards(ctx context.Context, months int) ([]MultiAwardResult, error)
	DetectConcentrationRisk(ctx context.Context, threshold float64) ([]ConcentrationResult, error)
	DetectBidPriceCollusion(ctx context.Context, varianceThreshold float64) ([]CollusionResult, error)
	DetectSharedBankAccounts(ctx context.Context) ([]SharedInfoResult, error)
	DetectSharedContactInfo(ctx context.Context) ([]SharedInfoResult, error)
	DetectLateRegistration(ctx context.Context, days int) ([]LateRegResult, error)
	DetectThresholdManipulation(ctx context.Context, pct float64) ([]ThresholdResult, error)
	DetectSplitOrders(ctx context.Context, days int) ([]SplitOrderResult, error)
	DetectFrequentDirectAppoint(ctx context.Context, months int, minCount int) ([]DirectAppointResult, error)
	DetectPostDeadlineScopeChange(ctx context.Context) ([]ScopeChangeResult, error)

	// Risk score parameters
	GetVendorRiskParams(ctx context.Context, vendorID uuid.UUID) (*RiskParams, error)
}

// CreateFlagParams holds parameters for creating a fraud flag.
type CreateFlagParams struct {
	FlagType    string
	Severity    string
	ObjectType  string
	ObjectID    uuid.UUID
	VendorID    uuid.UUID
	Description string
	Evidence    map[string]interface{}
}

// Detection result types

type MultiAwardResult struct {
	VendorID   uuid.UUID
	ProjectID  uuid.UUID
	AwardCount int
}

type ConcentrationResult struct {
	VendorID   uuid.UUID
	ProjectID  uuid.UUID
	Percentage float64
}

type CollusionResult struct {
	RfqID       uuid.UUID
	VendorIDs   []uuid.UUID
	MaxVariance float64
}

type SharedInfoResult struct {
	VendorIDs []uuid.UUID
	InfoType  string
	InfoValue string
}

type LateRegResult struct {
	VendorID   uuid.UUID
	RfqID      uuid.UUID
	RegDate    time.Time
	Deadline   time.Time
	DaysBefore int
}

type ThresholdResult struct {
	VendorID   uuid.UUID
	ObjectType string
	ObjectID   uuid.UUID
	Price      float64
	Threshold  float64
	Percentage float64
}

type SplitOrderResult struct {
	RequesterID uuid.UUID
	VendorID    uuid.UUID
	ProjectID   uuid.UUID
	CostCode    string
	TotalValue  float64
	OrderCount  int
	WindowDays  int
}

type DirectAppointResult struct {
	VendorID     uuid.UUID
	AppointCount int
	PeriodMonths int
}

type ScopeChangeResult struct {
	RfqID      uuid.UUID
	VendorID   uuid.UUID
	ChangeDate time.Time
	Deadline   time.Time
}

// RiskParams holds the raw data needed to calculate vendor risk score.
type RiskParams struct {
	LegalDocsComplete   float64 `json:"legal_docs_complete"`
	TaxCompliance       float64 `json:"tax_compliance"`
	FinancialStability  float64 `json:"financial_stability"`
	TechnicalCapability float64 `json:"technical_capability"`
	DeliveryPerformance float64 `json:"delivery_performance"`
	QualityPerformance  float64 `json:"quality_performance"`
	ClaimHistory        float64 `json:"claim_history"`
	DocumentExpiry      float64 `json:"document_expiry"`
	ConcentrationRisk   float64 `json:"concentration_risk"`
}

// --- Repository Implementation ---

type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new fraud repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

// CreateFraudFlag inserts a new fraud flag record.
func (r *repository) CreateFraudFlag(ctx context.Context, arg CreateFlagParams) (db.FraudFlag, error) {
	evidenceJSON, err := json.Marshal(arg.Evidence)
	if err != nil {
		return db.FraudFlag{}, fmt.Errorf("marshaling evidence: %w", err)
	}
	vendorID := pgtype.UUID{}
	if arg.VendorID != uuid.Nil {
		vendorID = pgtype.UUID{Bytes: arg.VendorID, Valid: true}
	}
	return r.queries.CreateFraudFlag(ctx, db.CreateFraudFlagParams{
		FlagType:    arg.FlagType,
		Severity:    arg.Severity,
		ObjectType:  arg.ObjectType,
		ObjectID:    arg.ObjectID,
		VendorID:    vendorID,
		Description: arg.Description,
		Evidence:    evidenceJSON,
		Status:      "open",
	})
}

// ListActiveFlags returns fraud flags with open/investigating status.
func (r *repository) ListActiveFlags(ctx context.Context, limit, offset int32) ([]db.FraudFlag, error) {
	return r.queries.ListFraudFlagsByStatus(ctx, db.ListFraudFlagsByStatusParams{
		Status: "open",
		Limit:  limit,
		Offset: offset,
	})
}

// ListFlagsByVendor returns fraud flags for a specific vendor.
func (r *repository) ListFlagsByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.FraudFlag, error) {
	return r.queries.ListFraudFlagsByVendor(ctx, db.ListFraudFlagsByVendorParams{
		VendorID: pgtype.UUID{Bytes: vendorID, Valid: true},
		Limit:    limit,
		Offset:   offset,
	})
}

// CountOpenFlags returns the count of open fraud flags.
func (r *repository) CountOpenFlags(ctx context.Context) (int64, error) {
	return r.queries.CountOpenFraudFlags(ctx)
}

// GetVendorByID retrieves a vendor by ID.
func (r *repository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	query := `
		SELECT id, vendor_name, entity_type, nib, npwp, registered_address,
			operational_address, website, company_email, company_phone,
			year_established, employee_count, service_coverage_area, status,
			email_verified, email_verification_token, email_verification_expires_at,
			cumulative_performance_score, risk_score, risk_level, created_at, updated_at
		FROM vendors WHERE id = $1
	`
	row := r.dbtx.QueryRow(ctx, query, id)
	var v db.Vendor
	err := row.Scan(
		&v.ID, &v.VendorName, &v.EntityType, &v.Nib, &v.Npwp, &v.RegisteredAddress,
		&v.OperationalAddress, &v.Website, &v.CompanyEmail, &v.CompanyPhone,
		&v.YearEstablished, &v.EmployeeCount, &v.ServiceCoverageArea, &v.Status,
		&v.EmailVerified, &v.EmailVerificationToken, &v.EmailVerificationExpiresAt,
		&v.CumulativePerformanceScore, &v.RiskScore, &v.RiskLevel, &v.CreatedAt, &v.UpdatedAt,
	)
	return v, err
}

// UpdateVendorRiskScore updates the vendor's risk score and level.
func (r *repository) UpdateVendorRiskScore(ctx context.Context, vendorID uuid.UUID, score int32, level string) error {
	query := `UPDATE vendors SET risk_score = $2, risk_level = $3, updated_at = NOW() WHERE id = $1`
	_, err := r.dbtx.Exec(ctx, query, vendorID, score, level)
	return err
}

// DetectMultipleAwards finds vendors winning ≥3 awards on same project within N months.
func (r *repository) DetectMultipleAwards(ctx context.Context, months int) ([]MultiAwardResult, error) {
	query := `
		SELECT po.vendor_id, po.project_id, COUNT(*) as award_count
		FROM purchase_orders po
		WHERE po.status IN ('approved', 'issued')
			AND po.created_at >= NOW() - INTERVAL '1 month' * $1
		GROUP BY po.vendor_id, po.project_id
		HAVING COUNT(*) >= 3
	`
	rows, err := r.dbtx.Query(ctx, query, months)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []MultiAwardResult
	for rows.Next() {
		var res MultiAwardResult
		if err := rows.Scan(&res.VendorID, &res.ProjectID, &res.AwardCount); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectConcentrationRisk finds vendors with >threshold% of procurement value on a project.
func (r *repository) DetectConcentrationRisk(ctx context.Context, threshold float64) ([]ConcentrationResult, error) {
	query := `
		WITH project_totals AS (
			SELECT project_id, SUM(total_value) as total
			FROM purchase_orders WHERE status IN ('approved', 'issued')
			GROUP BY project_id
		),
		vendor_totals AS (
			SELECT vendor_id, project_id, SUM(total_value) as vendor_total
			FROM purchase_orders WHERE status IN ('approved', 'issued')
			GROUP BY vendor_id, project_id
		)
		SELECT vt.vendor_id, vt.project_id,
			(vt.vendor_total / NULLIF(pt.total, 0) * 100) as percentage
		FROM vendor_totals vt
		JOIN project_totals pt ON pt.project_id = vt.project_id
		WHERE (vt.vendor_total / NULLIF(pt.total, 0) * 100) > $1
	`
	rows, err := r.dbtx.Query(ctx, query, threshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []ConcentrationResult
	for rows.Next() {
		var res ConcentrationResult
		if err := rows.Scan(&res.VendorID, &res.ProjectID, &res.Percentage); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectBidPriceCollusion finds RFQs where ≥3 vendor bids vary <threshold%.
func (r *repository) DetectBidPriceCollusion(ctx context.Context, varianceThreshold float64) ([]CollusionResult, error) {
	query := `
		WITH bid_stats AS (
			SELECT b.rfq_id,
				COUNT(DISTINCT b.vendor_id) as vendor_count,
				MAX(b.total_price) as max_price,
				MIN(b.total_price) as min_price,
				ARRAY_AGG(DISTINCT b.vendor_id) as vendor_ids
			FROM bids b WHERE b.status = 'submitted'
			GROUP BY b.rfq_id
			HAVING COUNT(DISTINCT b.vendor_id) >= 3
		)
		SELECT rfq_id, vendor_ids,
			((max_price - min_price) / NULLIF(min_price, 0) * 100) as max_variance
		FROM bid_stats
		WHERE ((max_price - min_price) / NULLIF(min_price, 0) * 100) < $1
			AND min_price > 0
	`
	rows, err := r.dbtx.Query(ctx, query, varianceThreshold)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []CollusionResult
	for rows.Next() {
		var res CollusionResult
		if err := rows.Scan(&res.RfqID, &res.VendorIDs, &res.MaxVariance); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectSharedBankAccounts finds different vendors sharing the same bank account.
func (r *repository) DetectSharedBankAccounts(ctx context.Context) ([]SharedInfoResult, error) {
	query := `
		SELECT ARRAY_AGG(DISTINCT vendor_id) as vendor_ids,
			'bank_account' as info_type,
			encode(account_number_encrypted, 'hex') as info_value
		FROM vendor_bank_accounts
		GROUP BY account_number_encrypted
		HAVING COUNT(DISTINCT vendor_id) > 1
	`
	rows, err := r.dbtx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []SharedInfoResult
	for rows.Next() {
		var res SharedInfoResult
		if err := rows.Scan(&res.VendorIDs, &res.InfoType, &res.InfoValue); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectSharedContactInfo finds different vendors sharing phone or email.
func (r *repository) DetectSharedContactInfo(ctx context.Context) ([]SharedInfoResult, error) {
	query := `
		SELECT ARRAY_AGG(DISTINCT id) as vendor_ids,
			'phone' as info_type, company_phone as info_value
		FROM vendors
		WHERE company_phone IS NOT NULL AND company_phone != ''
		GROUP BY company_phone
		HAVING COUNT(DISTINCT id) > 1
		UNION ALL
		SELECT ARRAY_AGG(DISTINCT id) as vendor_ids,
			'email' as info_type, company_email as info_value
		FROM vendors
		WHERE company_email IS NOT NULL AND company_email != ''
		GROUP BY company_email
		HAVING COUNT(DISTINCT id) > 1
	`
	rows, err := r.dbtx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []SharedInfoResult
	for rows.Next() {
		var res SharedInfoResult
		if err := rows.Scan(&res.VendorIDs, &res.InfoType, &res.InfoValue); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectLateRegistration finds vendors registered within N days before bid deadline.
func (r *repository) DetectLateRegistration(ctx context.Context, days int) ([]LateRegResult, error) {
	query := `
		SELECT v.id as vendor_id, r.id as rfq_id,
			v.created_at as reg_date, r.submission_deadline as deadline,
			EXTRACT(DAY FROM r.submission_deadline - v.created_at)::INT as days_before
		FROM vendors v
		JOIN bids b ON b.vendor_id = v.id
		JOIN rfqs r ON r.id = b.rfq_id
		WHERE EXTRACT(DAY FROM r.submission_deadline - v.created_at) <= $1
			AND EXTRACT(DAY FROM r.submission_deadline - v.created_at) >= 0
	`
	rows, err := r.dbtx.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []LateRegResult
	for rows.Next() {
		var res LateRegResult
		if err := rows.Scan(&res.VendorID, &res.RfqID, &res.RegDate, &res.Deadline, &res.DaysBefore); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectThresholdManipulation finds winning prices within pct% below approval threshold.
func (r *repository) DetectThresholdManipulation(ctx context.Context, pct float64) ([]ThresholdResult, error) {
	query := `
		SELECT po.vendor_id, 'purchase_order' as object_type, po.id as object_id,
			po.total_value as price,
			at.max_value as threshold,
			((at.max_value - po.total_value) / NULLIF(at.max_value, 0) * 100) as percentage
		FROM purchase_orders po
		CROSS JOIN LATERAL (
			SELECT max_value FROM approval_thresholds
			WHERE max_value > po.total_value
			ORDER BY max_value ASC LIMIT 1
		) at
		WHERE po.status IN ('approved', 'issued')
			AND ((at.max_value - po.total_value) / NULLIF(at.max_value, 0) * 100) <= $1
	`
	rows, err := r.dbtx.Query(ctx, query, pct)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []ThresholdResult
	for rows.Next() {
		var res ThresholdResult
		if err := rows.Scan(&res.VendorID, &res.ObjectType, &res.ObjectID, &res.Price, &res.Threshold, &res.Percentage); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectSplitOrders finds combined PR/PO value exceeding threshold within N days.
func (r *repository) DetectSplitOrders(ctx context.Context, days int) ([]SplitOrderResult, error) {
	query := `
		WITH po_groups AS (
			SELECT po.created_by as requester_id, po.vendor_id, po.project_id,
				po.cost_code, SUM(po.total_value) as total_value, COUNT(*) as order_count
			FROM purchase_orders po
			WHERE po.status IN ('approved', 'issued')
				AND po.created_at >= NOW() - INTERVAL '1 day' * $1
			GROUP BY po.created_by, po.vendor_id, po.project_id, po.cost_code
			HAVING COUNT(*) >= 2
		)
		SELECT pg.requester_id, pg.vendor_id, pg.project_id,
			pg.cost_code, pg.total_value, pg.order_count, $1 as window_days
		FROM po_groups pg
		CROSS JOIN LATERAL (
			SELECT min_value FROM approval_thresholds
			WHERE min_value <= pg.total_value
			ORDER BY min_value DESC LIMIT 1
		) at
		WHERE pg.total_value > at.min_value
	`
	rows, err := r.dbtx.Query(ctx, query, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []SplitOrderResult
	for rows.Next() {
		var res SplitOrderResult
		if err := rows.Scan(&res.RequesterID, &res.VendorID, &res.ProjectID, &res.CostCode, &res.TotalValue, &res.OrderCount, &res.WindowDays); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectFrequentDirectAppoint finds vendors receiving ≥minCount direct appointments within N months.
func (r *repository) DetectFrequentDirectAppoint(ctx context.Context, months int, minCount int) ([]DirectAppointResult, error) {
	query := `
		SELECT r.awarded_vendor_id as vendor_id, COUNT(*) as appoint_count,
			$1 as period_months
		FROM rfqs r
		WHERE r.procurement_route = 'direct_appointment'
			AND r.status IN ('awarded', 'completed')
			AND r.created_at >= NOW() - INTERVAL '1 month' * $1
			AND r.awarded_vendor_id IS NOT NULL
		GROUP BY r.awarded_vendor_id
		HAVING COUNT(*) >= $2
	`
	rows, err := r.dbtx.Query(ctx, query, months, minCount)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []DirectAppointResult
	for rows.Next() {
		var res DirectAppointResult
		if err := rows.Scan(&res.VendorID, &res.AppointCount, &res.PeriodMonths); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// DetectPostDeadlineScopeChange finds scope revisions after bid deadline without retender.
func (r *repository) DetectPostDeadlineScopeChange(ctx context.Context) ([]ScopeChangeResult, error) {
	query := `
		SELECT r.id as rfq_id, r.awarded_vendor_id as vendor_id,
			ra.created_at as change_date, r.submission_deadline as deadline
		FROM rfq_addendums ra
		JOIN rfqs r ON r.id = ra.rfq_id
		WHERE ra.created_at > r.submission_deadline
			AND ra.addendum_type = 'scope_revision'
			AND r.status NOT IN ('cancelled', 'retender')
			AND r.awarded_vendor_id IS NOT NULL
	`
	rows, err := r.dbtx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var results []ScopeChangeResult
	for rows.Next() {
		var res ScopeChangeResult
		if err := rows.Scan(&res.RfqID, &res.VendorID, &res.ChangeDate, &res.Deadline); err != nil {
			return nil, err
		}
		results = append(results, res)
	}
	return results, rows.Err()
}

// GetVendorRiskParams retrieves the raw data needed to calculate vendor risk score.
func (r *repository) GetVendorRiskParams(ctx context.Context, vendorID uuid.UUID) (*RiskParams, error) {
	params := &RiskParams{}

	// Legal docs completeness
	legalQuery := `
		SELECT COALESCE(
			(COUNT(*) FILTER (WHERE verification_status = 'verified')::FLOAT /
			NULLIF(COUNT(*), 0)::FLOAT) * 100, 0
		) FROM vendor_documents WHERE vendor_id = $1
	`
	if err := r.dbtx.QueryRow(ctx, legalQuery, vendorID).Scan(&params.LegalDocsComplete); err != nil {
		params.LegalDocsComplete = 0
	}

	// Tax compliance
	taxQuery := `
		SELECT CASE WHEN COUNT(*) > 0 THEN 100.0 ELSE 0.0 END
		FROM vendor_documents
		WHERE vendor_id = $1 AND document_type IN ('npwp', 'pkp')
			AND verification_status = 'verified'
			AND (expiry_date IS NULL OR expiry_date > NOW())
	`
	if err := r.dbtx.QueryRow(ctx, taxQuery, vendorID).Scan(&params.TaxCompliance); err != nil {
		params.TaxCompliance = 0
	}

	// Financial stability
	finQuery := `
		SELECT CASE WHEN COUNT(*) > 0 THEN 100.0 ELSE 0.0 END
		FROM vendor_bank_accounts
		WHERE vendor_id = $1 AND verification_status = 'verified'
	`
	if err := r.dbtx.QueryRow(ctx, finQuery, vendorID).Scan(&params.FinancialStability); err != nil {
		params.FinancialStability = 0
	}

	// Technical capability
	techQuery := `
		SELECT COALESCE(
			LEAST((COUNT(*) FILTER (WHERE status = 'approved')::FLOAT / 5.0) * 100, 100), 0
		) FROM vendor_catalog_items WHERE vendor_id = $1
	`
	if err := r.dbtx.QueryRow(ctx, techQuery, vendorID).Scan(&params.TechnicalCapability); err != nil {
		params.TechnicalCapability = 0
	}

	// Delivery & quality from performance reviews
	perfQuery := `
		SELECT COALESCE(AVG(delivery_timeliness)::FLOAT / 5.0 * 100, 50),
			COALESCE(AVG(quality_compliance)::FLOAT / 5.0 * 100, 50)
		FROM performance_reviews
		WHERE vendor_id = $1 AND status = 'submitted'
	`
	if err := r.dbtx.QueryRow(ctx, perfQuery, vendorID).Scan(
		&params.DeliveryPerformance, &params.QualityPerformance,
	); err != nil {
		params.DeliveryPerformance = 50
		params.QualityPerformance = 50
	}

	// Claim/dispute history
	claimQuery := `
		SELECT CASE
			WHEN COUNT(*) = 0 THEN 100.0
			WHEN COUNT(*) <= 2 THEN 75.0
			WHEN COUNT(*) <= 5 THEN 50.0
			ELSE 25.0
		END
		FROM fraud_flags
		WHERE vendor_id = $1 AND status IN ('open', 'investigating')
	`
	if err := r.dbtx.QueryRow(ctx, claimQuery, pgtype.UUID{Bytes: vendorID, Valid: true}).Scan(&params.ClaimHistory); err != nil {
		params.ClaimHistory = 50
	}

	// Document expiry
	expiryQuery := `
		SELECT COALESCE(
			(COUNT(*) FILTER (WHERE expiry_date IS NULL OR expiry_date > NOW())::FLOAT /
			NULLIF(COUNT(*), 0)::FLOAT) * 100, 100
		) FROM vendor_documents WHERE vendor_id = $1
	`
	if err := r.dbtx.QueryRow(ctx, expiryQuery, vendorID).Scan(&params.DocumentExpiry); err != nil {
		params.DocumentExpiry = 100
	}

	// Concentration risk (inverse: high concentration = low score)
	concQuery := `
		WITH vendor_pct AS (
			SELECT COALESCE(MAX(
				(SUM(po.total_value) OVER (PARTITION BY po.project_id)) /
				NULLIF((SUM(po.total_value) OVER ()), 0) * 100
			), 0) as max_pct
			FROM purchase_orders po
			WHERE po.vendor_id = $1 AND po.status IN ('approved', 'issued')
		)
		SELECT GREATEST(100 - COALESCE(max_pct, 0), 0) FROM vendor_pct
	`
	if err := r.dbtx.QueryRow(ctx, concQuery, vendorID).Scan(&params.ConcentrationRisk); err != nil {
		params.ConcentrationRisk = 100
	}

	return params, nil
}
