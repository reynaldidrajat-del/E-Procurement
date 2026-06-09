package vendors

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the vendors service.
type Repository interface {
	// Vendor CRUD
	CreateVendor(ctx context.Context, arg db.CreateVendorParams) (db.Vendor, error)
	GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error)
	GetVendorByEmail(ctx context.Context, email string) (db.Vendor, error)
	GetVendorByVerificationToken(ctx context.Context, token pgtype.Text) (db.Vendor, error)
	ListVendors(ctx context.Context, arg db.ListVendorsParams) ([]db.Vendor, error)
	ListVendorsByStatus(ctx context.Context, arg db.ListVendorsByStatusParams) ([]db.Vendor, error)
	SearchVendors(ctx context.Context, arg db.SearchVendorsParams) ([]db.Vendor, error)
	CountVendors(ctx context.Context) (int64, error)
	CountVendorsByStatus(ctx context.Context, status string) (int64, error)
	UpdateVendorProfile(ctx context.Context, arg db.UpdateVendorProfileParams) (db.Vendor, error)
	UpdateVendorStatus(ctx context.Context, arg db.UpdateVendorStatusParams) error
	VerifyVendorEmail(ctx context.Context, id uuid.UUID) error

	// Contacts
	CreateVendorContact(ctx context.Context, arg db.CreateVendorContactParams) (db.VendorContact, error)
	GetVendorContactByID(ctx context.Context, id uuid.UUID) (db.VendorContact, error)
	UpdateVendorContact(ctx context.Context, arg db.UpdateVendorContactParams) (db.VendorContact, error)
	DeleteVendorContact(ctx context.Context, id uuid.UUID) error
	ListVendorContacts(ctx context.Context, vendorID uuid.UUID) ([]db.VendorContact, error)
	CountVendorContacts(ctx context.Context, vendorID uuid.UUID) (int64, error)

	// Bank Accounts
	CreateVendorBankAccount(ctx context.Context, arg db.CreateVendorBankAccountParams) (db.VendorBankAccount, error)
	GetVendorBankAccountByID(ctx context.Context, id uuid.UUID) (db.VendorBankAccount, error)
	UpdateVendorBankAccount(ctx context.Context, arg db.UpdateVendorBankAccountParams) (db.VendorBankAccount, error)
	UpdateBankAccountVerification(ctx context.Context, arg db.UpdateBankAccountVerificationParams) error
	DeleteVendorBankAccount(ctx context.Context, id uuid.UUID) error
	ListVendorBankAccounts(ctx context.Context, vendorID uuid.UUID) ([]db.VendorBankAccount, error)
	CountVendorBankAccounts(ctx context.Context, vendorID uuid.UUID) (int64, error)

	// Documents
	CreateVendorDocument(ctx context.Context, arg db.CreateVendorDocumentParams) (db.VendorDocument, error)
	GetVendorDocumentByID(ctx context.Context, id uuid.UUID) (db.VendorDocument, error)
	UpdateDocumentVerification(ctx context.Context, arg db.UpdateDocumentVerificationParams) error
	DeleteVendorDocument(ctx context.Context, id uuid.UUID) error
	ListVendorDocumentDetails(ctx context.Context, vendorID uuid.UUID) ([]db.ListVendorDocumentDetailsRow, error)
	ListVendorDocuments(ctx context.Context, vendorID uuid.UUID) ([]db.VendorDocument, error)
}

// repository implements Repository using sqlc queries.
type repository struct {
	queries *db.Queries
}

// NewRepository creates a new vendors repository.
func NewRepository(queries *db.Queries) Repository {
	return &repository{queries: queries}
}

func (r *repository) CreateVendor(ctx context.Context, arg db.CreateVendorParams) (db.Vendor, error) {
	return r.queries.CreateVendor(ctx, arg)
}

func (r *repository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	return r.queries.GetVendorByID(ctx, id)
}

func (r *repository) GetVendorByEmail(ctx context.Context, email string) (db.Vendor, error) {
	return r.queries.GetVendorByEmail(ctx, email)
}

func (r *repository) GetVendorByVerificationToken(ctx context.Context, token pgtype.Text) (db.Vendor, error) {
	return r.queries.GetVendorByVerificationToken(ctx, token)
}

func (r *repository) ListVendors(ctx context.Context, arg db.ListVendorsParams) ([]db.Vendor, error) {
	return r.queries.ListVendors(ctx, arg)
}

func (r *repository) ListVendorsByStatus(ctx context.Context, arg db.ListVendorsByStatusParams) ([]db.Vendor, error) {
	return r.queries.ListVendorsByStatus(ctx, arg)
}

func (r *repository) SearchVendors(ctx context.Context, arg db.SearchVendorsParams) ([]db.Vendor, error) {
	return r.queries.SearchVendors(ctx, arg)
}

func (r *repository) CountVendors(ctx context.Context) (int64, error) {
	return r.queries.CountVendors(ctx)
}

func (r *repository) CountVendorsByStatus(ctx context.Context, status string) (int64, error) {
	return r.queries.CountVendorsByStatus(ctx, status)
}

func (r *repository) UpdateVendorProfile(ctx context.Context, arg db.UpdateVendorProfileParams) (db.Vendor, error) {
	return r.queries.UpdateVendorProfile(ctx, arg)
}

func (r *repository) UpdateVendorStatus(ctx context.Context, arg db.UpdateVendorStatusParams) error {
	return r.queries.UpdateVendorStatus(ctx, arg)
}

func (r *repository) VerifyVendorEmail(ctx context.Context, id uuid.UUID) error {
	return r.queries.VerifyVendorEmail(ctx, id)
}

func (r *repository) CreateVendorContact(ctx context.Context, arg db.CreateVendorContactParams) (db.VendorContact, error) {
	return r.queries.CreateVendorContact(ctx, arg)
}

func (r *repository) GetVendorContactByID(ctx context.Context, id uuid.UUID) (db.VendorContact, error) {
	return r.queries.GetVendorContactByID(ctx, id)
}

func (r *repository) UpdateVendorContact(ctx context.Context, arg db.UpdateVendorContactParams) (db.VendorContact, error) {
	return r.queries.UpdateVendorContact(ctx, arg)
}

func (r *repository) DeleteVendorContact(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteVendorContact(ctx, id)
}

func (r *repository) ListVendorContacts(ctx context.Context, vendorID uuid.UUID) ([]db.VendorContact, error) {
	return r.queries.ListVendorContacts(ctx, vendorID)
}

func (r *repository) CountVendorContacts(ctx context.Context, vendorID uuid.UUID) (int64, error) {
	return r.queries.CountVendorContacts(ctx, vendorID)
}

func (r *repository) CreateVendorBankAccount(ctx context.Context, arg db.CreateVendorBankAccountParams) (db.VendorBankAccount, error) {
	return r.queries.CreateVendorBankAccount(ctx, arg)
}

func (r *repository) GetVendorBankAccountByID(ctx context.Context, id uuid.UUID) (db.VendorBankAccount, error) {
	return r.queries.GetVendorBankAccountByID(ctx, id)
}

func (r *repository) UpdateVendorBankAccount(ctx context.Context, arg db.UpdateVendorBankAccountParams) (db.VendorBankAccount, error) {
	return r.queries.UpdateVendorBankAccount(ctx, arg)
}

func (r *repository) UpdateBankAccountVerification(ctx context.Context, arg db.UpdateBankAccountVerificationParams) error {
	return r.queries.UpdateBankAccountVerification(ctx, arg)
}

func (r *repository) DeleteVendorBankAccount(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteVendorBankAccount(ctx, id)
}

func (r *repository) ListVendorBankAccounts(ctx context.Context, vendorID uuid.UUID) ([]db.VendorBankAccount, error) {
	return r.queries.ListVendorBankAccounts(ctx, vendorID)
}

func (r *repository) CountVendorBankAccounts(ctx context.Context, vendorID uuid.UUID) (int64, error) {
	return r.queries.CountVendorBankAccounts(ctx, vendorID)
}

func (r *repository) CreateVendorDocument(ctx context.Context, arg db.CreateVendorDocumentParams) (db.VendorDocument, error) {
	return r.queries.CreateVendorDocument(ctx, arg)
}

func (r *repository) GetVendorDocumentByID(ctx context.Context, id uuid.UUID) (db.VendorDocument, error) {
	return r.queries.GetVendorDocumentByID(ctx, id)
}

func (r *repository) UpdateDocumentVerification(ctx context.Context, arg db.UpdateDocumentVerificationParams) error {
	return r.queries.UpdateDocumentVerification(ctx, arg)
}

func (r *repository) DeleteVendorDocument(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteVendorDocument(ctx, id)
}

func (r *repository) ListVendorDocumentDetails(ctx context.Context, vendorID uuid.UUID) ([]db.ListVendorDocumentDetailsRow, error) {
	return r.queries.ListVendorDocumentDetails(ctx, vendorID)
}

func (r *repository) ListVendorDocuments(ctx context.Context, vendorID uuid.UUID) ([]db.VendorDocument, error) {
	return r.queries.ListVendorDocuments(ctx, vendorID)
}
