package orders

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the orders service.
type Repository interface {
	// Purchase Orders
	CreatePurchaseOrder(ctx context.Context, arg db.CreatePurchaseOrderParams) (db.PurchaseOrder, error)
	GetPurchaseOrderByID(ctx context.Context, id uuid.UUID) (db.PurchaseOrder, error)
	GetPurchaseOrderByNumber(ctx context.Context, poNumber string) (db.PurchaseOrder, error)
	IssuePurchaseOrder(ctx context.Context, id uuid.UUID) error
	AcknowledgePurchaseOrder(ctx context.Context, id uuid.UUID) error
	CancelPurchaseOrder(ctx context.Context, arg db.CancelPurchaseOrderParams) error
	UpdatePurchaseOrderStatus(ctx context.Context, id uuid.UUID, status string) error
	ListPurchaseOrders(ctx context.Context, limit, offset int32) ([]db.PurchaseOrder, error)
	ListPurchaseOrdersByProject(ctx context.Context, projectID uuid.UUID, limit, offset int32) ([]db.PurchaseOrder, error)
	ListPurchaseOrdersByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.PurchaseOrder, error)
	ListPurchaseOrdersByStatus(ctx context.Context, status string, limit, offset int32) ([]db.PurchaseOrder, error)
	CountPurchaseOrders(ctx context.Context) (int64, error)
	GetNextPOSequence(ctx context.Context, year string) (int64, error)

	// PO Line Items
	CreatePOLineItem(ctx context.Context, arg db.CreatePOLineItemParams) (db.PoLineItem, error)
	ListPOLineItems(ctx context.Context, poID uuid.UUID) ([]db.PoLineItem, error)
	GetPOLineItemByID(ctx context.Context, id uuid.UUID) (db.PoLineItem, error)

	// Acknowledgment reminder check (for background worker)
	ListIssuedPOsPendingAcknowledgment(ctx context.Context) ([]db.PurchaseOrder, error)
}

// repository implements Repository using sqlc queries.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new orders repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) CreatePurchaseOrder(ctx context.Context, arg db.CreatePurchaseOrderParams) (db.PurchaseOrder, error) {
	return r.queries.CreatePurchaseOrder(ctx, arg)
}

func (r *repository) GetPurchaseOrderByID(ctx context.Context, id uuid.UUID) (db.PurchaseOrder, error) {
	return r.queries.GetPurchaseOrderByID(ctx, id)
}

func (r *repository) GetPurchaseOrderByNumber(ctx context.Context, poNumber string) (db.PurchaseOrder, error) {
	return r.queries.GetPurchaseOrderByNumber(ctx, poNumber)
}

func (r *repository) IssuePurchaseOrder(ctx context.Context, id uuid.UUID) error {
	return r.queries.IssuePurchaseOrder(ctx, id)
}

func (r *repository) AcknowledgePurchaseOrder(ctx context.Context, id uuid.UUID) error {
	return r.queries.AcknowledgePurchaseOrder(ctx, id)
}

func (r *repository) CancelPurchaseOrder(ctx context.Context, arg db.CancelPurchaseOrderParams) error {
	return r.queries.CancelPurchaseOrder(ctx, arg)
}

func (r *repository) UpdatePurchaseOrderStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.queries.UpdatePurchaseOrderStatus(ctx, db.UpdatePurchaseOrderStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *repository) ListPurchaseOrders(ctx context.Context, limit, offset int32) ([]db.PurchaseOrder, error) {
	return r.queries.ListPurchaseOrders(ctx, db.ListPurchaseOrdersParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *repository) ListPurchaseOrdersByProject(ctx context.Context, projectID uuid.UUID, limit, offset int32) ([]db.PurchaseOrder, error) {
	return r.queries.ListPurchaseOrdersByProject(ctx, db.ListPurchaseOrdersByProjectParams{
		ProjectID: projectID,
		Limit:     limit,
		Offset:    offset,
	})
}

func (r *repository) ListPurchaseOrdersByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.PurchaseOrder, error) {
	return r.queries.ListPurchaseOrdersByVendor(ctx, db.ListPurchaseOrdersByVendorParams{
		VendorID: vendorID,
		Limit:    limit,
		Offset:   offset,
	})
}

func (r *repository) ListPurchaseOrdersByStatus(ctx context.Context, status string, limit, offset int32) ([]db.PurchaseOrder, error) {
	return r.queries.ListPurchaseOrdersByStatus(ctx, db.ListPurchaseOrdersByStatusParams{
		Status: status,
		Limit:  limit,
		Offset: offset,
	})
}

func (r *repository) CountPurchaseOrders(ctx context.Context) (int64, error) {
	// Count all purchase orders
	query := `SELECT COUNT(*) FROM purchase_orders`
	row := r.dbtx.QueryRow(ctx, query)
	var count int64
	err := row.Scan(&count)
	return count, err
}

func (r *repository) GetNextPOSequence(ctx context.Context, year string) (int64, error) {
	seq, err := r.queries.GetNextPOSequence(ctx, pgtype.Text{String: year, Valid: true})
	return int64(seq), err
}

func (r *repository) CreatePOLineItem(ctx context.Context, arg db.CreatePOLineItemParams) (db.PoLineItem, error) {
	return r.queries.CreatePOLineItem(ctx, arg)
}

func (r *repository) ListPOLineItems(ctx context.Context, poID uuid.UUID) ([]db.PoLineItem, error) {
	return r.queries.ListPOLineItems(ctx, poID)
}

func (r *repository) GetPOLineItemByID(ctx context.Context, id uuid.UUID) (db.PoLineItem, error) {
	return r.queries.GetPOLineItemByID(ctx, id)
}

// ListIssuedPOsPendingAcknowledgment returns POs that are in 'issued' status
// and have been issued for more than 5 business days without acknowledgment.
// This is used by the background worker for the 5-business-day reminder (Req 12.5).
func (r *repository) ListIssuedPOsPendingAcknowledgment(ctx context.Context) ([]db.PurchaseOrder, error) {
	query := `
		SELECT id, po_number, project_id, vendor_id, rfq_id, award_reference,
			total_value, tax_amount, payment_terms, warranty_months,
			retention_percentage, status, issued_at, acknowledged_at,
			cancellation_reason, budget_line_id, created_by, created_at, updated_at
		FROM purchase_orders
		WHERE status = 'issued'
		AND issued_at IS NOT NULL
		AND issued_at < NOW() - INTERVAL '5 days'
		ORDER BY issued_at ASC
	`
	rows, err := r.dbtx.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []db.PurchaseOrder
	for rows.Next() {
		var i db.PurchaseOrder
		if err := rows.Scan(
			&i.ID,
			&i.PoNumber,
			&i.ProjectID,
			&i.VendorID,
			&i.RfqID,
			&i.AwardReference,
			&i.TotalValue,
			&i.TaxAmount,
			&i.PaymentTerms,
			&i.WarrantyMonths,
			&i.RetentionPercentage,
			&i.Status,
			&i.IssuedAt,
			&i.AcknowledgedAt,
			&i.CancellationReason,
			&i.BudgetLineID,
			&i.CreatedBy,
			&i.CreatedAt,
			&i.UpdatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}
