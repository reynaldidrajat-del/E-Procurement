package invoices

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the invoice service.
type Repository interface {
	// Invoice CRUD
	CreateInvoice(ctx context.Context, arg db.CreateInvoiceParams) (db.Invoice, error)
	GetInvoiceByID(ctx context.Context, id uuid.UUID) (db.Invoice, error)
	ListInvoices(ctx context.Context, arg db.ListInvoicesParams) ([]db.Invoice, error)
	ListInvoicesByPO(ctx context.Context, poID pgtype.UUID) ([]db.Invoice, error)
	ListInvoicesByContract(ctx context.Context, contractID pgtype.UUID) ([]db.Invoice, error)
	ListInvoicesByVendor(ctx context.Context, arg db.ListInvoicesByVendorParams) ([]db.Invoice, error)
	ListInvoicesByStatus(ctx context.Context, arg db.ListInvoicesByStatusParams) ([]db.Invoice, error)

	// Invoice status updates
	UpdateInvoiceStatus(ctx context.Context, arg db.UpdateInvoiceStatusParams) error
	UpdateInvoiceMatchStatus(ctx context.Context, arg db.UpdateInvoiceMatchStatusParams) error
	VerifyInvoice(ctx context.Context, arg db.VerifyInvoiceParams) error
	MarkInvoicePaid(ctx context.Context, id uuid.UUID) error

	// Duplicate check
	CheckDuplicateInvoice(ctx context.Context, invoiceNumber string, vendorID uuid.UUID, poID pgtype.UUID, contractID pgtype.UUID) (bool, error)

	// PO and Contract lookups
	GetPurchaseOrderByID(ctx context.Context, id uuid.UUID) (db.PurchaseOrder, error)
	GetContractByID(ctx context.Context, id uuid.UUID) (db.Contract, error)
}

// repository implements Repository using sqlc queries and raw queries.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new invoice repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) CreateInvoice(ctx context.Context, arg db.CreateInvoiceParams) (db.Invoice, error) {
	return r.queries.CreateInvoice(ctx, arg)
}

func (r *repository) GetInvoiceByID(ctx context.Context, id uuid.UUID) (db.Invoice, error) {
	return r.queries.GetInvoiceByID(ctx, id)
}

func (r *repository) ListInvoices(ctx context.Context, arg db.ListInvoicesParams) ([]db.Invoice, error) {
	return r.queries.ListInvoices(ctx, arg)
}

func (r *repository) ListInvoicesByPO(ctx context.Context, poID pgtype.UUID) ([]db.Invoice, error) {
	return r.queries.ListInvoicesByPO(ctx, poID)
}

func (r *repository) ListInvoicesByContract(ctx context.Context, contractID pgtype.UUID) ([]db.Invoice, error) {
	return r.queries.ListInvoicesByContract(ctx, contractID)
}

func (r *repository) ListInvoicesByVendor(ctx context.Context, arg db.ListInvoicesByVendorParams) ([]db.Invoice, error) {
	return r.queries.ListInvoicesByVendor(ctx, arg)
}

func (r *repository) ListInvoicesByStatus(ctx context.Context, arg db.ListInvoicesByStatusParams) ([]db.Invoice, error) {
	return r.queries.ListInvoicesByStatus(ctx, arg)
}

func (r *repository) UpdateInvoiceStatus(ctx context.Context, arg db.UpdateInvoiceStatusParams) error {
	return r.queries.UpdateInvoiceStatus(ctx, arg)
}

func (r *repository) UpdateInvoiceMatchStatus(ctx context.Context, arg db.UpdateInvoiceMatchStatusParams) error {
	return r.queries.UpdateInvoiceMatchStatus(ctx, arg)
}

func (r *repository) VerifyInvoice(ctx context.Context, arg db.VerifyInvoiceParams) error {
	return r.queries.VerifyInvoice(ctx, arg)
}

func (r *repository) MarkInvoicePaid(ctx context.Context, id uuid.UUID) error {
	return r.queries.MarkInvoicePaid(ctx, id)
}

// CheckDuplicateInvoice checks if an invoice with the same number, vendor, and PO/contract exists (Req 15.8).
func (r *repository) CheckDuplicateInvoice(ctx context.Context, invoiceNumber string, vendorID uuid.UUID, poID pgtype.UUID, contractID pgtype.UUID) (bool, error) {
	var query string
	var args []interface{}

	if poID.Valid {
		query = `SELECT EXISTS(SELECT 1 FROM invoices WHERE invoice_number = $1 AND vendor_id = $2 AND po_id = $3)`
		args = []interface{}{invoiceNumber, vendorID, poID}
	} else if contractID.Valid {
		query = `SELECT EXISTS(SELECT 1 FROM invoices WHERE invoice_number = $1 AND vendor_id = $2 AND contract_id = $3)`
		args = []interface{}{invoiceNumber, vendorID, contractID}
	} else {
		return false, nil
	}

	row := r.dbtx.QueryRow(ctx, query, args...)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}

func (r *repository) GetPurchaseOrderByID(ctx context.Context, id uuid.UUID) (db.PurchaseOrder, error) {
	return r.queries.GetPurchaseOrderByID(ctx, id)
}

func (r *repository) GetContractByID(ctx context.Context, id uuid.UUID) (db.Contract, error) {
	return r.queries.GetContractByID(ctx, id)
}
