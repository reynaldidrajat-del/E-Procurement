package delivery

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the delivery service.
type Repository interface {
	// GRNs
	CreateGRN(ctx context.Context, arg db.CreateGRNParams) (db.Grn, error)
	GetGRNByID(ctx context.Context, id uuid.UUID) (db.Grn, error)
	GetGRNByNumber(ctx context.Context, arg db.GetGRNByNumberParams) (db.Grn, error)
	ListGRNs(ctx context.Context, limit, offset int32) ([]db.Grn, error)
	ListGRNsByPO(ctx context.Context, poID uuid.UUID) ([]db.Grn, error)
	ListGRNsByProject(ctx context.Context, arg db.ListGRNsByProjectParams) ([]db.Grn, error)
	ListGRNsByVendor(ctx context.Context, arg db.ListGRNsByVendorParams) ([]db.Grn, error)

	// GRN Line Items
	CreateGRNLineItem(ctx context.Context, arg db.CreateGRNLineItemParams) (db.GrnLineItem, error)
	ListGRNLineItems(ctx context.Context, grnID uuid.UUID) ([]db.GrnLineItem, error)
	GetGRNLineItemByID(ctx context.Context, id uuid.UUID) (db.GrnLineItem, error)

	// Progress Claims
	CreateProgressClaim(ctx context.Context, arg db.CreateProgressClaimParams) (db.ProgressClaim, error)
	GetProgressClaimByID(ctx context.Context, id uuid.UUID) (db.ProgressClaim, error)
	GetProgressClaimByNumber(ctx context.Context, arg db.GetProgressClaimByNumberParams) (db.ProgressClaim, error)
	ListProgressClaims(ctx context.Context, limit, offset int32) ([]db.ProgressClaim, error)
	ListProgressClaimsByContract(ctx context.Context, contractID uuid.UUID) ([]db.ProgressClaim, error)
	ListProgressClaimsByStatus(ctx context.Context, arg db.ListProgressClaimsByStatusParams) ([]db.ProgressClaim, error)
	VerifyProgressClaim(ctx context.Context, arg db.VerifyProgressClaimParams) error
	ApproveProgressClaim(ctx context.Context, arg db.ApproveProgressClaimParams) error
	RejectProgressClaim(ctx context.Context, id uuid.UUID) error

	// PO Line Items (for cumulative quantity validation)
	GetPOLineItemByID(ctx context.Context, id uuid.UUID) (db.PoLineItem, error)
	ListPOLineItems(ctx context.Context, poID uuid.UUID) ([]db.PoLineItem, error)

	// Cumulative received quantity for a PO line item across all GRNs
	GetCumulativeReceivedQuantity(ctx context.Context, poLineItemID uuid.UUID) (float64, error)

	// Cumulative progress for a contract across all claims
	GetCumulativeProgress(ctx context.Context, contractID uuid.UUID) (float64, error)

	// GRN sequence number
	GetNextGRNSequence(ctx context.Context, projectID uuid.UUID) (int64, error)

	// Progress claim sequence number
	GetNextClaimSequence(ctx context.Context, contractID uuid.UUID) (int64, error)

	// PO lookup
	GetPurchaseOrderByID(ctx context.Context, id uuid.UUID) (db.PurchaseOrder, error)

	// Contract lookup
	GetContractByID(ctx context.Context, id uuid.UUID) (db.Contract, error)
}

// repository implements Repository using sqlc queries and raw queries.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new delivery repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) CreateGRN(ctx context.Context, arg db.CreateGRNParams) (db.Grn, error) {
	return r.queries.CreateGRN(ctx, arg)
}

func (r *repository) GetGRNByID(ctx context.Context, id uuid.UUID) (db.Grn, error) {
	return r.queries.GetGRNByID(ctx, id)
}

func (r *repository) GetGRNByNumber(ctx context.Context, arg db.GetGRNByNumberParams) (db.Grn, error) {
	return r.queries.GetGRNByNumber(ctx, arg)
}

func (r *repository) ListGRNs(ctx context.Context, limit, offset int32) ([]db.Grn, error) {
	query := `
		SELECT id, grn_number, po_id, vendor_id, project_id, received_date, receiver_id, notes, created_at
		FROM grns
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.dbtx.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []db.Grn{}
	for rows.Next() {
		var item db.Grn
		if err := rows.Scan(
			&item.ID,
			&item.GrnNumber,
			&item.PoID,
			&item.VendorID,
			&item.ProjectID,
			&item.ReceivedDate,
			&item.ReceiverID,
			&item.Notes,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *repository) ListGRNsByPO(ctx context.Context, poID uuid.UUID) ([]db.Grn, error) {
	return r.queries.ListGRNsByPO(ctx, poID)
}

func (r *repository) ListGRNsByProject(ctx context.Context, arg db.ListGRNsByProjectParams) ([]db.Grn, error) {
	return r.queries.ListGRNsByProject(ctx, arg)
}

func (r *repository) ListGRNsByVendor(ctx context.Context, arg db.ListGRNsByVendorParams) ([]db.Grn, error) {
	return r.queries.ListGRNsByVendor(ctx, arg)
}

func (r *repository) CreateGRNLineItem(ctx context.Context, arg db.CreateGRNLineItemParams) (db.GrnLineItem, error) {
	return r.queries.CreateGRNLineItem(ctx, arg)
}

func (r *repository) ListGRNLineItems(ctx context.Context, grnID uuid.UUID) ([]db.GrnLineItem, error) {
	return r.queries.ListGRNLineItems(ctx, grnID)
}

func (r *repository) GetGRNLineItemByID(ctx context.Context, id uuid.UUID) (db.GrnLineItem, error) {
	return r.queries.GetGRNLineItemByID(ctx, id)
}

func (r *repository) CreateProgressClaim(ctx context.Context, arg db.CreateProgressClaimParams) (db.ProgressClaim, error) {
	return r.queries.CreateProgressClaim(ctx, arg)
}

func (r *repository) GetProgressClaimByID(ctx context.Context, id uuid.UUID) (db.ProgressClaim, error) {
	return r.queries.GetProgressClaimByID(ctx, id)
}

func (r *repository) GetProgressClaimByNumber(ctx context.Context, arg db.GetProgressClaimByNumberParams) (db.ProgressClaim, error) {
	return r.queries.GetProgressClaimByNumber(ctx, arg)
}

func (r *repository) ListProgressClaims(ctx context.Context, limit, offset int32) ([]db.ProgressClaim, error) {
	query := `
		SELECT id, claim_number, contract_id, period_start, period_end, claimed_progress,
		       previous_cumulative, current_progress, cumulative_progress, retention_percentage,
		       deductions, status, qs_verified_by, approved_by, created_at
		FROM progress_claims
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.dbtx.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []db.ProgressClaim{}
	for rows.Next() {
		var item db.ProgressClaim
		if err := rows.Scan(
			&item.ID,
			&item.ClaimNumber,
			&item.ContractID,
			&item.PeriodStart,
			&item.PeriodEnd,
			&item.ClaimedProgress,
			&item.PreviousCumulative,
			&item.CurrentProgress,
			&item.CumulativeProgress,
			&item.RetentionPercentage,
			&item.Deductions,
			&item.Status,
			&item.QsVerifiedBy,
			&item.ApprovedBy,
			&item.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *repository) ListProgressClaimsByContract(ctx context.Context, contractID uuid.UUID) ([]db.ProgressClaim, error) {
	return r.queries.ListProgressClaimsByContract(ctx, contractID)
}

func (r *repository) ListProgressClaimsByStatus(ctx context.Context, arg db.ListProgressClaimsByStatusParams) ([]db.ProgressClaim, error) {
	return r.queries.ListProgressClaimsByStatus(ctx, arg)
}

func (r *repository) VerifyProgressClaim(ctx context.Context, arg db.VerifyProgressClaimParams) error {
	return r.queries.VerifyProgressClaim(ctx, arg)
}

func (r *repository) ApproveProgressClaim(ctx context.Context, arg db.ApproveProgressClaimParams) error {
	return r.queries.ApproveProgressClaim(ctx, arg)
}

func (r *repository) RejectProgressClaim(ctx context.Context, id uuid.UUID) error {
	return r.queries.RejectProgressClaim(ctx, id)
}

func (r *repository) GetPOLineItemByID(ctx context.Context, id uuid.UUID) (db.PoLineItem, error) {
	return r.queries.GetPOLineItemByID(ctx, id)
}

func (r *repository) ListPOLineItems(ctx context.Context, poID uuid.UUID) ([]db.PoLineItem, error) {
	return r.queries.ListPOLineItems(ctx, poID)
}

// GetCumulativeReceivedQuantity returns the total received quantity for a PO line item
// across all existing GRNs. Used for cumulative quantity validation (Req 14.3).
func (r *repository) GetCumulativeReceivedQuantity(ctx context.Context, poLineItemID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(received_quantity), 0)::NUMERIC
		FROM grn_line_items
		WHERE po_line_item_id = $1
	`
	row := r.dbtx.QueryRow(ctx, query, poLineItemID)
	var total pgtype.Numeric
	if err := row.Scan(&total); err != nil {
		return 0, err
	}
	return numericToFloat64(total), nil
}

// GetCumulativeProgress returns the highest cumulative progress for a contract
// across all non-rejected progress claims. Used for cumulative progress validation (Req 14.6).
func (r *repository) GetCumulativeProgress(ctx context.Context, contractID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(MAX(cumulative_progress), 0)::NUMERIC
		FROM progress_claims
		WHERE contract_id = $1 AND status != 'rejected'
	`
	row := r.dbtx.QueryRow(ctx, query, contractID)
	var total pgtype.Numeric
	if err := row.Scan(&total); err != nil {
		return 0, err
	}
	return numericToFloat64(total), nil
}

// GetNextGRNSequence returns the next GRN sequence number for a project.
func (r *repository) GetNextGRNSequence(ctx context.Context, projectID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) + 1 FROM grns WHERE project_id = $1`
	row := r.dbtx.QueryRow(ctx, query, projectID)
	var seq int64
	err := row.Scan(&seq)
	return seq, err
}

// GetNextClaimSequence returns the next claim sequence number for a contract.
func (r *repository) GetNextClaimSequence(ctx context.Context, contractID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) + 1 FROM progress_claims WHERE contract_id = $1`
	row := r.dbtx.QueryRow(ctx, query, contractID)
	var seq int64
	err := row.Scan(&seq)
	return seq, err
}

// GetPurchaseOrderByID retrieves a purchase order by ID.
func (r *repository) GetPurchaseOrderByID(ctx context.Context, id uuid.UUID) (db.PurchaseOrder, error) {
	return r.queries.GetPurchaseOrderByID(ctx, id)
}

// GetContractByID retrieves a contract by ID.
func (r *repository) GetContractByID(ctx context.Context, id uuid.UUID) (db.Contract, error) {
	return r.queries.GetContractByID(ctx, id)
}

// numericToFloat64 converts a pgtype.Numeric to float64.
func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}
