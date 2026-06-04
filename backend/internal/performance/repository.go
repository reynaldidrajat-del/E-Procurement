package performance

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// CreateReviewParams holds parameters for creating a performance review.
type CreateReviewParams struct {
	VendorID             uuid.UUID
	PoID                 pgtype.UUID
	ContractID           pgtype.UUID
	ReviewerID           uuid.UUID
	DeliveryTimeliness   int32
	QualityCompliance    int32
	DocumentCompleteness int32
	Communication        int32
	HseCompliance        int32
	ClaimDisputeHistory  int32
	OverallScore         pgtype.Numeric
	Remarks              pgtype.Text
	Status               string
	TriggeredAt          time.Time
	SubmittedAt          pgtype.Timestamptz
}

// Repository defines the data access interface for the performance service.
type Repository interface {
	// Performance Reviews
	CreatePerformanceReview(ctx context.Context, arg CreateReviewParams) (db.PerformanceReview, error)
	GetReviewByID(ctx context.Context, id uuid.UUID) (db.PerformanceReview, error)
	ListReviewsByVendor(ctx context.Context, vendorID uuid.UUID) ([]db.PerformanceReview, error)
	CountSubmittedReviews(ctx context.Context, vendorID uuid.UUID) (int64, error)
	CountPendingReviews(ctx context.Context, vendorID uuid.UUID) (int64, error)
	GetMostRecentReview(ctx context.Context, vendorID uuid.UUID) (*float64, *string, error)

	// Cumulative score calculation (Req 16.5)
	CalculateCumulativeScore(ctx context.Context, vendorID uuid.UUID) (float64, error)

	// Vendor operations
	GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error)
	UpdateVendorCumulativeScore(ctx context.Context, vendorID uuid.UUID, score pgtype.Numeric) error
	UpdateVendorStatus(ctx context.Context, vendorID uuid.UUID, status string) error

	// Overdue review detection (for background worker - Req 16.2)
	ListOverdueReviews(ctx context.Context, reminderDays int, escalationDays int) ([]db.PerformanceReview, error)
	MarkReviewOverdue(ctx context.Context, reviewID uuid.UUID) error

	// Trigger review (for background worker - Req 16.1)
	CreatePendingReview(ctx context.Context, arg CreateReviewParams) (db.PerformanceReview, error)
}

// repository implements Repository using raw queries against the database.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new performance repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

// CreatePerformanceReview inserts a new performance review record.
func (r *repository) CreatePerformanceReview(ctx context.Context, arg CreateReviewParams) (db.PerformanceReview, error) {
	query := `
		INSERT INTO performance_reviews (
			vendor_id, po_id, contract_id, reviewer_id,
			delivery_timeliness, quality_compliance, document_completeness,
			communication, hse_compliance, claim_dispute_history,
			overall_score, remarks, status, triggered_at, submitted_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, vendor_id, po_id, contract_id, reviewer_id,
			delivery_timeliness, quality_compliance, document_completeness,
			communication, hse_compliance, claim_dispute_history,
			overall_score, remarks, status, triggered_at, submitted_at, created_at
	`

	row := r.dbtx.QueryRow(ctx, query,
		arg.VendorID, arg.PoID, arg.ContractID, arg.ReviewerID,
		arg.DeliveryTimeliness, arg.QualityCompliance, arg.DocumentCompleteness,
		arg.Communication, arg.HseCompliance, arg.ClaimDisputeHistory,
		arg.OverallScore, arg.Remarks, arg.Status, arg.TriggeredAt, arg.SubmittedAt,
	)

	var review db.PerformanceReview
	err := row.Scan(
		&review.ID, &review.VendorID, &review.PoID, &review.ContractID, &review.ReviewerID,
		&review.DeliveryTimeliness, &review.QualityCompliance, &review.DocumentCompleteness,
		&review.Communication, &review.HseCompliance, &review.ClaimDisputeHistory,
		&review.OverallScore, &review.Remarks, &review.Status, &review.TriggeredAt,
		&review.SubmittedAt, &review.CreatedAt,
	)
	if err != nil {
		return db.PerformanceReview{}, fmt.Errorf("inserting performance review: %w", err)
	}

	return review, nil
}

// GetReviewByID retrieves a performance review by ID.
func (r *repository) GetReviewByID(ctx context.Context, id uuid.UUID) (db.PerformanceReview, error) {
	query := `
		SELECT id, vendor_id, po_id, contract_id, reviewer_id,
			delivery_timeliness, quality_compliance, document_completeness,
			communication, hse_compliance, claim_dispute_history,
			overall_score, remarks, status, triggered_at, submitted_at, created_at
		FROM performance_reviews
		WHERE id = $1
	`

	row := r.dbtx.QueryRow(ctx, query, id)
	var review db.PerformanceReview
	err := row.Scan(
		&review.ID, &review.VendorID, &review.PoID, &review.ContractID, &review.ReviewerID,
		&review.DeliveryTimeliness, &review.QualityCompliance, &review.DocumentCompleteness,
		&review.Communication, &review.HseCompliance, &review.ClaimDisputeHistory,
		&review.OverallScore, &review.Remarks, &review.Status, &review.TriggeredAt,
		&review.SubmittedAt, &review.CreatedAt,
	)
	if err != nil {
		return db.PerformanceReview{}, err
	}

	return review, nil
}

// ListReviewsByVendor returns all performance reviews for a vendor, ordered by triggered_at desc.
func (r *repository) ListReviewsByVendor(ctx context.Context, vendorID uuid.UUID) ([]db.PerformanceReview, error) {
	query := `
		SELECT id, vendor_id, po_id, contract_id, reviewer_id,
			delivery_timeliness, quality_compliance, document_completeness,
			communication, hse_compliance, claim_dispute_history,
			overall_score, remarks, status, triggered_at, submitted_at, created_at
		FROM performance_reviews
		WHERE vendor_id = $1
		ORDER BY triggered_at DESC
	`

	rows, err := r.dbtx.Query(ctx, query, vendorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []db.PerformanceReview
	for rows.Next() {
		var review db.PerformanceReview
		err := rows.Scan(
			&review.ID, &review.VendorID, &review.PoID, &review.ContractID, &review.ReviewerID,
			&review.DeliveryTimeliness, &review.QualityCompliance, &review.DocumentCompleteness,
			&review.Communication, &review.HseCompliance, &review.ClaimDisputeHistory,
			&review.OverallScore, &review.Remarks, &review.Status, &review.TriggeredAt,
			&review.SubmittedAt, &review.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, review)
	}

	return reviews, rows.Err()
}

// CountSubmittedReviews returns the count of submitted reviews for a vendor.
func (r *repository) CountSubmittedReviews(ctx context.Context, vendorID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM performance_reviews WHERE vendor_id = $1 AND status = 'submitted'`
	row := r.dbtx.QueryRow(ctx, query, vendorID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

// CountPendingReviews returns the count of pending/overdue reviews for a vendor.
func (r *repository) CountPendingReviews(ctx context.Context, vendorID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) FROM performance_reviews WHERE vendor_id = $1 AND status IN ('pending', 'overdue')`
	row := r.dbtx.QueryRow(ctx, query, vendorID)
	var count int64
	err := row.Scan(&count)
	return count, err
}

// GetMostRecentReview returns the most recent submitted review score and date for a vendor.
func (r *repository) GetMostRecentReview(ctx context.Context, vendorID uuid.UUID) (*float64, *string, error) {
	query := `
		SELECT overall_score, submitted_at
		FROM performance_reviews
		WHERE vendor_id = $1 AND status = 'submitted'
		ORDER BY submitted_at DESC
		LIMIT 1
	`

	row := r.dbtx.QueryRow(ctx, query, vendorID)
	var score pgtype.Numeric
	var submittedAt pgtype.Timestamptz
	err := row.Scan(&score, &submittedAt)
	if err != nil {
		return nil, nil, err
	}

	scoreFloat := numericToFloat64(score)
	var dateStr *string
	if submittedAt.Valid {
		d := submittedAt.Time.Format("2006-01-02")
		dateStr = &d
	}

	return &scoreFloat, dateStr, nil
}

// CalculateCumulativeScore calculates the arithmetic mean of all submitted engagement scores
// for a vendor (Req 16.5).
func (r *repository) CalculateCumulativeScore(ctx context.Context, vendorID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(AVG(overall_score), 0)::NUMERIC
		FROM performance_reviews
		WHERE vendor_id = $1 AND status = 'submitted'
	`
	row := r.dbtx.QueryRow(ctx, query, vendorID)
	var avg pgtype.Numeric
	if err := row.Scan(&avg); err != nil {
		return 0, err
	}
	return numericToFloat64(avg), nil
}

// GetVendorByID retrieves a vendor by ID.
func (r *repository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	query := `
		SELECT id, vendor_name, entity_type, nib, npwp, registered_address,
			operational_address, website, company_email, company_phone,
			year_established, employee_count, service_coverage_area, status,
			email_verified, email_verification_token, email_verification_expires_at,
			cumulative_performance_score, risk_score, risk_level, created_at, updated_at
		FROM vendors
		WHERE id = $1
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

// UpdateVendorCumulativeScore updates the vendor's cumulative performance score.
func (r *repository) UpdateVendorCumulativeScore(ctx context.Context, vendorID uuid.UUID, score pgtype.Numeric) error {
	query := `UPDATE vendors SET cumulative_performance_score = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.dbtx.Exec(ctx, query, vendorID, score)
	return err
}

// UpdateVendorStatus updates the vendor's status (used for auto-restriction - Req 16.6).
func (r *repository) UpdateVendorStatus(ctx context.Context, vendorID uuid.UUID, status string) error {
	query := `UPDATE vendors SET status = $2, updated_at = NOW() WHERE id = $1`
	_, err := r.dbtx.Exec(ctx, query, vendorID, status)
	return err
}

// ListOverdueReviews returns reviews that are past the reminder or escalation threshold (Req 16.2).
// Used by background worker for sending reminders (14 days) and escalations (21 days).
func (r *repository) ListOverdueReviews(ctx context.Context, reminderDays int, escalationDays int) ([]db.PerformanceReview, error) {
	query := `
		SELECT id, vendor_id, po_id, contract_id, reviewer_id,
			delivery_timeliness, quality_compliance, document_completeness,
			communication, hse_compliance, claim_dispute_history,
			overall_score, remarks, status, triggered_at, submitted_at, created_at
		FROM performance_reviews
		WHERE status = 'pending'
			AND triggered_at < NOW() - INTERVAL '1 day' * $1
		ORDER BY triggered_at ASC
	`

	rows, err := r.dbtx.Query(ctx, query, reminderDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []db.PerformanceReview
	for rows.Next() {
		var review db.PerformanceReview
		err := rows.Scan(
			&review.ID, &review.VendorID, &review.PoID, &review.ContractID, &review.ReviewerID,
			&review.DeliveryTimeliness, &review.QualityCompliance, &review.DocumentCompleteness,
			&review.Communication, &review.HseCompliance, &review.ClaimDisputeHistory,
			&review.OverallScore, &review.Remarks, &review.Status, &review.TriggeredAt,
			&review.SubmittedAt, &review.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		reviews = append(reviews, review)
	}

	return reviews, rows.Err()
}

// MarkReviewOverdue marks a pending review as overdue.
func (r *repository) MarkReviewOverdue(ctx context.Context, reviewID uuid.UUID) error {
	query := `UPDATE performance_reviews SET status = 'overdue' WHERE id = $1 AND status = 'pending'`
	_, err := r.dbtx.Exec(ctx, query, reviewID)
	return err
}

// CreatePendingReview creates a pending performance review triggered by PO goods received
// or contract work completed (Req 16.1). Used by background worker.
func (r *repository) CreatePendingReview(ctx context.Context, arg CreateReviewParams) (db.PerformanceReview, error) {
	query := `
		INSERT INTO performance_reviews (
			vendor_id, po_id, contract_id, reviewer_id,
			delivery_timeliness, quality_compliance, document_completeness,
			communication, hse_compliance, claim_dispute_history,
			overall_score, remarks, status, triggered_at, submitted_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, vendor_id, po_id, contract_id, reviewer_id,
			delivery_timeliness, quality_compliance, document_completeness,
			communication, hse_compliance, claim_dispute_history,
			overall_score, remarks, status, triggered_at, submitted_at, created_at
	`

	row := r.dbtx.QueryRow(ctx, query,
		arg.VendorID, arg.PoID, arg.ContractID, arg.ReviewerID,
		arg.DeliveryTimeliness, arg.QualityCompliance, arg.DocumentCompleteness,
		arg.Communication, arg.HseCompliance, arg.ClaimDisputeHistory,
		arg.OverallScore, arg.Remarks, arg.Status, arg.TriggeredAt, arg.SubmittedAt,
	)

	var review db.PerformanceReview
	err := row.Scan(
		&review.ID, &review.VendorID, &review.PoID, &review.ContractID, &review.ReviewerID,
		&review.DeliveryTimeliness, &review.QualityCompliance, &review.DocumentCompleteness,
		&review.Communication, &review.HseCompliance, &review.ClaimDisputeHistory,
		&review.OverallScore, &review.Remarks, &review.Status, &review.TriggeredAt,
		&review.SubmittedAt, &review.CreatedAt,
	)
	if err != nil {
		return db.PerformanceReview{}, fmt.Errorf("inserting pending performance review: %w", err)
	}

	return review, nil
}
