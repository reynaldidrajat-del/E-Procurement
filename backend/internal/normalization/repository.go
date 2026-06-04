package normalization

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the Normalization service.
type Repository interface {
	// RFQ access
	GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error)

	// Bid access
	GetBidByID(ctx context.Context, id uuid.UUID) (db.Bid, error)
	ListSubmittedBidsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.Bid, error)

	// Vendor access
	GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error)

	// Normalization Adjustments
	CreateNormalizationAdjustment(ctx context.Context, arg db.CreateNormalizationAdjustmentParams) (db.NormalizationAdjustment, error)
	ListNormalizationAdjustmentsByBid(ctx context.Context, rfqID, bidID uuid.UUID) ([]db.NormalizationAdjustment, error)
	ListNormalizationAdjustmentsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.NormalizationAdjustment, error)
	GetNormalizationAdjustmentByID(ctx context.Context, id uuid.UUID) (db.NormalizationAdjustment, error)
	DeleteNormalizationAdjustment(ctx context.Context, id uuid.UUID) error
	SumNormalizationAdjustments(ctx context.Context, rfqID, bidID uuid.UUID) (float64, error)
}

// repository implements Repository using sqlc queries and raw SQL.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new Normalization repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error) {
	return r.queries.GetRFQByID(ctx, id)
}

func (r *repository) GetBidByID(ctx context.Context, id uuid.UUID) (db.Bid, error) {
	return r.queries.GetBidByID(ctx, id)
}

// ListSubmittedBidsByRFQ returns all submitted bids for an RFQ.
func (r *repository) ListSubmittedBidsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.Bid, error) {
	query := `
SELECT id, rfq_id, vendor_id, submission_reference, revision_number,
       technical_response, commercial_response, total_price_encrypted, total_price,
       discount_percentage, tax_amount, delivery_days, payment_terms, warranty_months,
       validity_days, deviation_statement, status, submitted_by, submitted_at,
       locked_at, created_at, updated_at
FROM bids
WHERE rfq_id = $1 AND status = 'submitted'
ORDER BY submitted_at
`
	rows, err := r.dbtx.Query(ctx, query, rfqID)
	if err != nil {
		return nil, fmt.Errorf("querying submitted bids: %w", err)
	}
	defer rows.Close()

	var bids []db.Bid
	for rows.Next() {
		var b db.Bid
		if err := rows.Scan(
			&b.ID,
			&b.RfqID,
			&b.VendorID,
			&b.SubmissionReference,
			&b.RevisionNumber,
			&b.TechnicalResponse,
			&b.CommercialResponse,
			&b.TotalPriceEncrypted,
			&b.TotalPrice,
			&b.DiscountPercentage,
			&b.TaxAmount,
			&b.DeliveryDays,
			&b.PaymentTerms,
			&b.WarrantyMonths,
			&b.ValidityDays,
			&b.DeviationStatement,
			&b.Status,
			&b.SubmittedBy,
			&b.SubmittedAt,
			&b.LockedAt,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning bid row: %w", err)
		}
		bids = append(bids, b)
	}
	return bids, rows.Err()
}

func (r *repository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	return r.queries.GetVendorByID(ctx, id)
}

func (r *repository) CreateNormalizationAdjustment(ctx context.Context, arg db.CreateNormalizationAdjustmentParams) (db.NormalizationAdjustment, error) {
	return r.queries.CreateNormalizationAdjustment(ctx, arg)
}

func (r *repository) ListNormalizationAdjustmentsByBid(ctx context.Context, rfqID, bidID uuid.UUID) ([]db.NormalizationAdjustment, error) {
	return r.queries.ListNormalizationAdjustmentsByBid(ctx, db.ListNormalizationAdjustmentsByBidParams{
		RfqID: rfqID,
		BidID: bidID,
	})
}

func (r *repository) ListNormalizationAdjustmentsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.NormalizationAdjustment, error) {
	return r.queries.ListNormalizationAdjustmentsByRFQ(ctx, rfqID)
}

func (r *repository) GetNormalizationAdjustmentByID(ctx context.Context, id uuid.UUID) (db.NormalizationAdjustment, error) {
	return r.queries.GetNormalizationAdjustmentByID(ctx, id)
}

func (r *repository) DeleteNormalizationAdjustment(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteNormalizationAdjustment(ctx, id)
}

// SumNormalizationAdjustments returns the sum of all adjustments for a bid.
func (r *repository) SumNormalizationAdjustments(ctx context.Context, rfqID, bidID uuid.UUID) (float64, error) {
	query := `SELECT COALESCE(SUM(amount), 0)::NUMERIC(15,2) AS total FROM normalization_adjustments WHERE rfq_id = $1 AND bid_id = $2`
	var total float64
	err := r.dbtx.QueryRow(ctx, query, rfqID, bidID).Scan(&total)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, nil
		}
		return 0, fmt.Errorf("summing adjustments: %w", err)
	}
	return total, nil
}
