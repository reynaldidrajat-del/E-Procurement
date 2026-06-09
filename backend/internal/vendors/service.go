package vendors

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

const (
	emailVerificationExpiry = 24 * time.Hour
	maxContacts             = 20
	maxBankAccounts         = 5
	maxDocumentSize         = 10 * 1024 * 1024 // 10MB
)

// Errors
var (
	ErrVendorNotFound          = errors.New("vendor not found")
	ErrEmailAlreadyRegistered  = errors.New("email already registered")
	ErrEmailNotVerified        = errors.New("email not verified")
	ErrInvalidToken            = errors.New("invalid or expired verification token")
	ErrMaxContactsReached      = errors.New("maximum number of contacts reached (20)")
	ErrMaxBankAccountsReached  = errors.New("maximum number of bank accounts reached (5)")
	ErrInvalidDocumentType     = errors.New("invalid document file type, must be PDF, JPG, or PNG")
	ErrDocumentTooLarge        = errors.New("document exceeds maximum size of 10MB")
	ErrDocumentExpiryRequired  = errors.New("document expiry date is required for this document type")
	ErrInvalidFileReference    = errors.New("invalid file reference")
	ErrIncompleteSubmission    = errors.New("incomplete registration data")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
	ErrProfileNotEditable      = errors.New("profile can only be edited in Draft or Submitted status")
	ErrAccessDenied            = errors.New("access denied: vendor data isolation violation")
	ErrBankEvidenceMissing     = errors.New("verified bank statement document is required before bank account verification")
)

// Valid vendor statuses and transitions
var validStatusTransitions = map[string][]string{
	"draft":        {"submitted"},
	"submitted":    {"under_review", "draft"},
	"under_review": {"registered", "submitted"},
	"registered":   {"qualified", "restricted", "suspended", "blacklisted"},
	"qualified":    {"preferred", "restricted", "suspended", "blacklisted"},
	"preferred":    {"restricted", "suspended", "blacklisted"},
	"restricted":   {"registered", "suspended", "blacklisted"},
	"suspended":    {"registered", "blacklisted"},
	"blacklisted":  {},
}

type documentEvidenceRule struct {
	DocumentType     string
	Label            string
	Required         bool
	RequiresExpiry   bool
	AllowedMimeTypes []string
	MaxSizeBytes     int64
}

var documentEvidenceRules = map[string]documentEvidenceRule{
	"nib": {
		DocumentType:     "nib",
		Label:            "Business Identification Number",
		Required:         true,
		AllowedMimeTypes: []string{"application/pdf", "image/jpeg", "image/jpg", "image/png"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"npwp": {
		DocumentType:     "npwp",
		Label:            "Tax Registration Document",
		Required:         true,
		AllowedMimeTypes: []string{"application/pdf", "image/jpeg", "image/jpg", "image/png"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"bank_statement": {
		DocumentType:     "bank_statement",
		Label:            "Bank Statement or Account Ownership Letter",
		Required:         true,
		AllowedMimeTypes: []string{"application/pdf", "image/jpeg", "image/jpg", "image/png"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"pkp": {
		DocumentType:     "pkp",
		Label:            "Taxable Entrepreneur Confirmation",
		AllowedMimeTypes: []string{"application/pdf", "image/jpeg", "image/jpg", "image/png"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"company_deed": {
		DocumentType:     "company_deed",
		Label:            "Company Deed",
		AllowedMimeTypes: []string{"application/pdf"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"sbu": {
		DocumentType:     "sbu",
		Label:            "Business Entity Certificate",
		RequiresExpiry:   true,
		AllowedMimeTypes: []string{"application/pdf"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"iso_certificate": {
		DocumentType:     "iso_certificate",
		Label:            "ISO Certificate",
		RequiresExpiry:   true,
		AllowedMimeTypes: []string{"application/pdf", "image/jpeg", "image/jpg", "image/png"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"hse_certificate": {
		DocumentType:     "hse_certificate",
		Label:            "HSE Certificate",
		RequiresExpiry:   true,
		AllowedMimeTypes: []string{"application/pdf", "image/jpeg", "image/jpg", "image/png"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"product_certificate": {
		DocumentType:     "product_certificate",
		Label:            "Product Certificate",
		RequiresExpiry:   true,
		AllowedMimeTypes: []string{"application/pdf", "image/jpeg", "image/jpg", "image/png"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"principal_letter": {
		DocumentType:     "principal_letter",
		Label:            "Principal Letter",
		RequiresExpiry:   true,
		AllowedMimeTypes: []string{"application/pdf"},
		MaxSizeBytes:     maxDocumentSize,
	},
	"insurance_certificate": {
		DocumentType:     "insurance_certificate",
		Label:            "Insurance Certificate",
		RequiresExpiry:   true,
		AllowedMimeTypes: []string{"application/pdf"},
		MaxSizeBytes:     maxDocumentSize,
	},
}

// --- Input/Output Types ---

type RegisterVendorInput struct {
	VendorName        string `json:"vendor_name" validate:"required,max=200"`
	CompanyEmail      string `json:"company_email" validate:"required,email,max=255"`
	Password          string `json:"password" validate:"required,min=8,max=128"`
	EntityType        string `json:"entity_type,omitempty" validate:"omitempty,max=50"`
	Nib               string `json:"nib,omitempty" validate:"omitempty,max=50"`
	Npwp              string `json:"npwp,omitempty" validate:"omitempty,max=50"`
	RegisteredAddress string `json:"registered_address,omitempty"`
}

type VerifyEmailInput struct {
	Token string `json:"token" validate:"required"`
}

type UpdateProfileInput struct {
	VendorName          string `json:"vendor_name" validate:"required,max=200"`
	EntityType          string `json:"entity_type,omitempty" validate:"omitempty,max=50"`
	Nib                 string `json:"nib,omitempty" validate:"omitempty,max=50"`
	Npwp                string `json:"npwp,omitempty" validate:"omitempty,max=50"`
	RegisteredAddress   string `json:"registered_address,omitempty"`
	OperationalAddress  string `json:"operational_address,omitempty"`
	Website             string `json:"website,omitempty" validate:"omitempty,max=255"`
	CompanyEmail        string `json:"company_email" validate:"required,email,max=255"`
	CompanyPhone        string `json:"company_phone,omitempty" validate:"omitempty,max=50"`
	YearEstablished     *int32 `json:"year_established,omitempty" validate:"omitempty,min=1800,max=2100"`
	EmployeeCount       *int32 `json:"employee_count,omitempty" validate:"omitempty,min=1,max=999999"`
	ServiceCoverageArea string `json:"service_coverage_area,omitempty"`
}

type AddContactInput struct {
	Name        string `json:"name" validate:"required,max=200"`
	Position    string `json:"position,omitempty" validate:"omitempty,max=100"`
	Email       string `json:"email,omitempty" validate:"omitempty,email,max=255"`
	Phone       string `json:"phone,omitempty" validate:"omitempty,max=50"`
	ContactType string `json:"contact_type" validate:"required,oneof=sales finance technical legal"`
}

type AddBankAccountInput struct {
	BankName      string `json:"bank_name" validate:"required,max=200"`
	AccountNumber string `json:"account_number" validate:"required,max=50"`
	HolderName    string `json:"holder_name" validate:"required,max=200"`
	Currency      string `json:"currency" validate:"required,max=10"`
	Branch        string `json:"branch,omitempty" validate:"omitempty,max=200"`
}

type AddDocumentInput struct {
	DocumentType string `json:"document_type" validate:"required,max=50"`
	FileID       string `json:"file_id" validate:"required,uuid"`
	IssueDate    string `json:"issue_date,omitempty"`
	ExpiryDate   string `json:"expiry_date,omitempty"`
	FileSize     int64  `json:"file_size" validate:"required,min=1"`
	MimeType     string `json:"mime_type" validate:"required"`
}

type ReviewDocumentInput struct {
	VerificationStatus string `json:"verification_status" validate:"required,oneof=verified rejected"`
	RejectionReason    string `json:"rejection_reason,omitempty" validate:"omitempty,max=1000"`
}

type ReviewBankAccountInput struct {
	VerificationStatus string `json:"verification_status" validate:"required,oneof=verified rejected"`
	RejectionReason    string `json:"rejection_reason,omitempty" validate:"omitempty,max=1000"`
}

type UpdateStatusInput struct {
	Status string `json:"status" validate:"required,vendor_status"`
	Reason string `json:"reason,omitempty" validate:"omitempty,max=1000"`
}

// --- Response Types ---

type VendorResponse struct {
	ID                         uuid.UUID `json:"id"`
	VendorName                 string    `json:"vendor_name"`
	EntityType                 *string   `json:"entity_type,omitempty"`
	Nib                        *string   `json:"nib,omitempty"`
	Npwp                       *string   `json:"npwp,omitempty"`
	RegisteredAddress          *string   `json:"registered_address,omitempty"`
	OperationalAddress         *string   `json:"operational_address,omitempty"`
	Website                    *string   `json:"website,omitempty"`
	CompanyEmail               string    `json:"company_email"`
	CompanyPhone               *string   `json:"company_phone,omitempty"`
	YearEstablished            *int32    `json:"year_established,omitempty"`
	EmployeeCount              *int32    `json:"employee_count,omitempty"`
	ServiceCoverageArea        *string   `json:"service_coverage_area,omitempty"`
	Status                     string    `json:"status"`
	EmailVerified              bool      `json:"email_verified"`
	CumulativePerformanceScore *float64  `json:"cumulative_performance_score,omitempty"`
	RiskScore                  *int32    `json:"risk_score,omitempty"`
	RiskLevel                  *string   `json:"risk_level,omitempty"`
	CreatedAt                  time.Time `json:"created_at"`
	UpdatedAt                  time.Time `json:"updated_at"`
}

type ContactResponse struct {
	ID          uuid.UUID `json:"id"`
	VendorID    uuid.UUID `json:"vendor_id"`
	Name        string    `json:"name"`
	Position    *string   `json:"position,omitempty"`
	Email       *string   `json:"email,omitempty"`
	Phone       *string   `json:"phone,omitempty"`
	ContactType string    `json:"contact_type"`
	CreatedAt   time.Time `json:"created_at"`
}

type BankAccountResponse struct {
	ID                 uuid.UUID `json:"id"`
	VendorID           uuid.UUID `json:"vendor_id"`
	BankName           string    `json:"bank_name"`
	AccountNumberMask  string    `json:"account_number_mask"`
	HolderName         string    `json:"holder_name"`
	Currency           string    `json:"currency"`
	Branch             *string   `json:"branch,omitempty"`
	VerificationStatus string    `json:"verification_status"`
	RejectionReason    *string   `json:"rejection_reason,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type DocumentResponse struct {
	ID                 uuid.UUID `json:"id"`
	VendorID           uuid.UUID `json:"vendor_id"`
	DocumentType       string    `json:"document_type"`
	FileID             uuid.UUID `json:"file_id"`
	FileName           *string   `json:"file_name,omitempty"`
	IssueDate          *string   `json:"issue_date,omitempty"`
	ExpiryDate         *string   `json:"expiry_date,omitempty"`
	VerificationStatus string    `json:"verification_status"`
	RejectionReason    *string   `json:"rejection_reason,omitempty"`
	CreatedAt          time.Time `json:"created_at"`
}

type VendorDetailResponse struct {
	*VendorResponse
	Contacts     []ContactResponse     `json:"contacts"`
	BankAccounts []BankAccountResponse `json:"bank_accounts"`
	Documents    []DocumentResponse    `json:"documents"`
}

type DocumentRuleResponse struct {
	DocumentType     string   `json:"document_type"`
	Label            string   `json:"label"`
	Required         bool     `json:"required"`
	RequiresExpiry   bool     `json:"requires_expiry"`
	AllowedMimeTypes []string `json:"allowed_mime_types"`
	MaxSizeBytes     int64    `json:"max_size_bytes"`
}

type DuplicateCheckInput struct {
	VendorName   string `json:"vendor_name"`
	CompanyEmail string `json:"company_email"`
	Nib          string `json:"nib"`
	Npwp         string `json:"npwp"`
}

type DuplicateCandidateResponse struct {
	VendorID      uuid.UUID `json:"vendor_id"`
	VendorName    string    `json:"vendor_name"`
	CompanyEmail  string    `json:"company_email"`
	Status        string    `json:"status"`
	MatchedFields []string  `json:"matched_fields"`
	Score         int       `json:"score"`
}

// --- Service Interface ---

type Service interface {
	Register(ctx context.Context, input RegisterVendorInput) (*VendorResponse, error)
	ListVendors(ctx context.Context, limit, offset int32, status, search string) ([]VendorResponse, int64, error)
	GetVendorDetail(ctx context.Context, vendorID uuid.UUID) (*VendorDetailResponse, error)
	VerifyEmail(ctx context.Context, vendorID uuid.UUID, input VerifyEmailInput) error
	UpdateProfile(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input UpdateProfileInput) (*VendorResponse, error)
	AddContact(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddContactInput) (*ContactResponse, error)
	UpdateContact(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, contactID uuid.UUID, input AddContactInput) (*ContactResponse, error)
	DeleteContact(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, contactID uuid.UUID) error
	AddBankAccount(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddBankAccountInput) (*BankAccountResponse, error)
	UpdateBankAccount(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, accountID uuid.UUID, input AddBankAccountInput) (*BankAccountResponse, error)
	DeleteBankAccount(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, accountID uuid.UUID) error
	AddDocument(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddDocumentInput) (*DocumentResponse, error)
	DeleteDocument(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, documentID uuid.UUID) error
	ReviewDocument(ctx context.Context, vendorID uuid.UUID, documentID uuid.UUID, reviewerID uuid.UUID, input ReviewDocumentInput) (*DocumentResponse, error)
	ReviewBankAccount(ctx context.Context, vendorID uuid.UUID, accountID uuid.UUID, reviewerID uuid.UUID, input ReviewBankAccountInput) (*BankAccountResponse, error)
	Submit(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID) (*VendorResponse, error)
	UpdateStatus(ctx context.Context, vendorID uuid.UUID, input UpdateStatusInput) (*VendorResponse, error)
	GetVendor(ctx context.Context, vendorID uuid.UUID) (*VendorResponse, error)
	ListDocumentRules(ctx context.Context) ([]DocumentRuleResponse, error)
	FindDuplicateCandidates(ctx context.Context, input DuplicateCheckInput) ([]DuplicateCandidateResponse, error)
}

// UserCreator creates a user account for a newly registered vendor.
type UserCreator interface {
	CreateVendorUser(ctx context.Context, email, passwordHash, vendorID string) error
}

// --- Service Implementation ---

type service struct {
	repo          Repository
	encryptionKey string
	hashPassword  func(password string) (string, error)
	userCreator   UserCreator
}

func NewService(repo Repository, encryptionKey string, opts ...ServiceOption) Service {
	s := &service{
		repo:          repo,
		encryptionKey: encryptionKey,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// ServiceOption configures optional dependencies for the vendor service.
type ServiceOption func(*service)

// WithUserCreator sets the user creator for vendor registration.
func WithUserCreator(uc UserCreator, hashFn func(string) (string, error)) ServiceOption {
	return func(s *service) {
		s.userCreator = uc
		s.hashPassword = hashFn
	}
}

// Register creates a new vendor with email verification token.
func (s *service) Register(ctx context.Context, input RegisterVendorInput) (*VendorResponse, error) {
	// Check if email already registered
	_, err := s.repo.GetVendorByEmail(ctx, input.CompanyEmail)
	if err == nil {
		return nil, ErrEmailAlreadyRegistered
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("checking email: %w", err)
	}

	// Generate verification token
	token := generateToken()
	expiresAt := time.Now().Add(emailVerificationExpiry)

	vendor, err := s.repo.CreateVendor(ctx, db.CreateVendorParams{
		VendorName:                 input.VendorName,
		EntityType:                 toPgText(input.EntityType),
		Nib:                        toPgText(input.Nib),
		Npwp:                       toPgText(input.Npwp),
		RegisteredAddress:          toPgText(input.RegisteredAddress),
		OperationalAddress:         pgtype.Text{},
		Website:                    pgtype.Text{},
		CompanyEmail:               input.CompanyEmail,
		CompanyPhone:               pgtype.Text{},
		YearEstablished:            pgtype.Int4{},
		EmployeeCount:              pgtype.Int4{},
		ServiceCoverageArea:        pgtype.Text{},
		Status:                     "draft",
		EmailVerificationToken:     pgtype.Text{String: token, Valid: true},
		EmailVerificationExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating vendor: %w", err)
	}

	// Create vendor user account if user creator is configured
	if s.userCreator != nil && s.hashPassword != nil && input.Password != "" {
		hashedPassword, hashErr := s.hashPassword(input.Password)
		if hashErr != nil {
			return nil, fmt.Errorf("hashing password: %w", hashErr)
		}
		if ucErr := s.userCreator.CreateVendorUser(ctx, input.CompanyEmail, hashedPassword, vendor.ID.String()); ucErr != nil {
			return nil, fmt.Errorf("creating vendor user account: %w", ucErr)
		}
		log.Info().Str("vendor_id", vendor.ID.String()).Str("email", input.CompanyEmail).Msg("vendor user account created")
	}

	// Auto-verify email in development (no SMTP configured)
	if err := s.repo.VerifyVendorEmail(ctx, vendor.ID); err != nil {
		log.Warn().Err(err).Str("vendor_id", vendor.ID.String()).Msg("failed to auto-verify email")
	}

	log.Info().Str("vendor_id", vendor.ID.String()).Str("email", input.CompanyEmail).Msg("vendor registered")
	return toVendorResponse(vendor), nil
}

func (s *service) ListVendors(ctx context.Context, limit, offset int32, status, search string) ([]VendorResponse, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var rows []db.Vendor
	var err error
	var total int64

	switch {
	case search != "":
		rows, err = s.repo.SearchVendors(ctx, db.SearchVendorsParams{Column1: pgtype.Text{String: search, Valid: true}, Limit: limit, Offset: offset})
		total = int64(len(rows))
	case status != "":
		rows, err = s.repo.ListVendorsByStatus(ctx, db.ListVendorsByStatusParams{Status: status, Limit: limit, Offset: offset})
		if total, err = s.repo.CountVendorsByStatus(ctx, status); err != nil {
			return nil, 0, fmt.Errorf("counting vendors by status: %w", err)
		}
	default:
		rows, err = s.repo.ListVendors(ctx, db.ListVendorsParams{Limit: limit, Offset: offset})
		if total, err = s.repo.CountVendors(ctx); err != nil {
			return nil, 0, fmt.Errorf("counting vendors: %w", err)
		}
	}
	if err != nil {
		return nil, 0, fmt.Errorf("listing vendors: %w", err)
	}

	vendors := make([]VendorResponse, 0, len(rows))
	for _, row := range rows {
		vendors = append(vendors, *toVendorResponse(row))
	}
	return vendors, total, nil
}

func (s *service) GetVendorDetail(ctx context.Context, vendorID uuid.UUID) (*VendorDetailResponse, error) {
	vendor, err := s.GetVendor(ctx, vendorID)
	if err != nil {
		return nil, err
	}

	contacts, err := s.repo.ListVendorContacts(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("listing contacts: %w", err)
	}
	bankAccounts, err := s.repo.ListVendorBankAccounts(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("listing bank accounts: %w", err)
	}
	documents, err := s.repo.ListVendorDocumentDetails(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("listing documents: %w", err)
	}

	detail := &VendorDetailResponse{
		VendorResponse: vendor,
		Contacts:       make([]ContactResponse, 0, len(contacts)),
		BankAccounts:   make([]BankAccountResponse, 0, len(bankAccounts)),
		Documents:      make([]DocumentResponse, 0, len(documents)),
	}
	for _, contact := range contacts {
		detail.Contacts = append(detail.Contacts, *toContactResponse(contact))
	}
	for _, account := range bankAccounts {
		detail.BankAccounts = append(detail.BankAccounts, *s.toBankAccountResponse(account, ""))
	}
	for _, document := range documents {
		detail.Documents = append(detail.Documents, *toDocumentDetailResponse(document))
	}
	return detail, nil
}

// VerifyEmail verifies the vendor's email using the token.
func (s *service) VerifyEmail(ctx context.Context, vendorID uuid.UUID, input VerifyEmailInput) error {
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVendorNotFound
		}
		return fmt.Errorf("getting vendor: %w", err)
	}

	// Check token matches
	if !vendor.EmailVerificationToken.Valid || vendor.EmailVerificationToken.String != input.Token {
		return ErrInvalidToken
	}

	// Check token not expired
	if !vendor.EmailVerificationExpiresAt.Valid || time.Now().After(vendor.EmailVerificationExpiresAt.Time) {
		return ErrInvalidToken
	}

	if err := s.repo.VerifyVendorEmail(ctx, vendorID); err != nil {
		return fmt.Errorf("verifying email: %w", err)
	}

	log.Info().Str("vendor_id", vendorID.String()).Msg("vendor email verified")
	return nil
}

// UpdateProfile updates the vendor profile fields.
func (s *service) UpdateProfile(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input UpdateProfileInput) (*VendorResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	// Only allow editing in Draft or Submitted status (Req 3.12)
	if vendor.Status != "draft" && vendor.Status != "submitted" {
		return nil, ErrProfileNotEditable
	}

	var yearEst pgtype.Int4
	if input.YearEstablished != nil {
		yearEst = pgtype.Int4{Int32: *input.YearEstablished, Valid: true}
	}
	var empCount pgtype.Int4
	if input.EmployeeCount != nil {
		empCount = pgtype.Int4{Int32: *input.EmployeeCount, Valid: true}
	}

	updated, err := s.repo.UpdateVendorProfile(ctx, db.UpdateVendorProfileParams{
		ID:                  vendorID,
		VendorName:          input.VendorName,
		EntityType:          toPgText(input.EntityType),
		Nib:                 toPgText(input.Nib),
		Npwp:                toPgText(input.Npwp),
		RegisteredAddress:   toPgText(input.RegisteredAddress),
		OperationalAddress:  toPgText(input.OperationalAddress),
		Website:             toPgText(input.Website),
		CompanyEmail:        input.CompanyEmail,
		CompanyPhone:        toPgText(input.CompanyPhone),
		YearEstablished:     yearEst,
		EmployeeCount:       empCount,
		ServiceCoverageArea: toPgText(input.ServiceCoverageArea),
	})
	if err != nil {
		return nil, fmt.Errorf("updating profile: %w", err)
	}

	return toVendorResponse(updated), nil
}

// AddContact adds a contact to the vendor.
func (s *service) AddContact(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddContactInput) (*ContactResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	if vendor.Status != "draft" && vendor.Status != "submitted" {
		return nil, ErrProfileNotEditable
	}

	// Check max contacts limit
	count, err := s.repo.CountVendorContacts(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("counting contacts: %w", err)
	}
	if count >= maxContacts {
		return nil, ErrMaxContactsReached
	}

	contact, err := s.repo.CreateVendorContact(ctx, db.CreateVendorContactParams{
		VendorID:    vendorID,
		Name:        input.Name,
		Position:    toPgText(input.Position),
		Email:       toPgText(input.Email),
		Phone:       toPgText(input.Phone),
		ContactType: input.ContactType,
	})
	if err != nil {
		return nil, fmt.Errorf("creating contact: %w", err)
	}

	return toContactResponse(contact), nil
}

func (s *service) UpdateContact(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, contactID uuid.UUID, input AddContactInput) (*ContactResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}
	if err := s.ensureEditableVendor(ctx, vendorID); err != nil {
		return nil, err
	}
	current, err := s.repo.GetVendorContactByID(ctx, contactID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting contact: %w", err)
	}
	if current.VendorID != vendorID {
		return nil, ErrAccessDenied
	}
	contact, err := s.repo.UpdateVendorContact(ctx, db.UpdateVendorContactParams{
		ID:          contactID,
		VendorID:    vendorID,
		Name:        input.Name,
		Position:    toPgText(input.Position),
		Email:       toPgText(input.Email),
		Phone:       toPgText(input.Phone),
		ContactType: input.ContactType,
	})
	if err != nil {
		return nil, fmt.Errorf("updating contact: %w", err)
	}
	return toContactResponse(contact), nil
}

func (s *service) DeleteContact(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, contactID uuid.UUID) error {
	if vendorID != callerVendorID {
		return ErrAccessDenied
	}
	if err := s.ensureEditableVendor(ctx, vendorID); err != nil {
		return err
	}
	contact, err := s.repo.GetVendorContactByID(ctx, contactID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVendorNotFound
		}
		return fmt.Errorf("getting contact: %w", err)
	}
	if contact.VendorID != vendorID {
		return ErrAccessDenied
	}
	return s.repo.DeleteVendorContact(ctx, contactID)
}

// AddBankAccount adds a bank account with encrypted account number.
func (s *service) AddBankAccount(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddBankAccountInput) (*BankAccountResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	if vendor.Status != "draft" && vendor.Status != "submitted" {
		return nil, ErrProfileNotEditable
	}

	// Check max bank accounts limit
	count, err := s.repo.CountVendorBankAccounts(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("counting bank accounts: %w", err)
	}
	if count >= maxBankAccounts {
		return nil, ErrMaxBankAccountsReached
	}

	// Encrypt account number using AES-256-GCM
	encrypted, err := s.encryptData([]byte(input.AccountNumber))
	if err != nil {
		return nil, fmt.Errorf("encrypting account number: %w", err)
	}

	account, err := s.repo.CreateVendorBankAccount(ctx, db.CreateVendorBankAccountParams{
		VendorID:               vendorID,
		BankName:               input.BankName,
		AccountNumberEncrypted: encrypted,
		HolderName:             input.HolderName,
		Currency:               input.Currency,
		Branch:                 toPgText(input.Branch),
	})
	if err != nil {
		return nil, fmt.Errorf("creating bank account: %w", err)
	}

	return s.toBankAccountResponse(account, input.AccountNumber), nil
}

func (s *service) UpdateBankAccount(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, accountID uuid.UUID, input AddBankAccountInput) (*BankAccountResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}
	if err := s.ensureEditableVendor(ctx, vendorID); err != nil {
		return nil, err
	}
	current, err := s.repo.GetVendorBankAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting bank account: %w", err)
	}
	if current.VendorID != vendorID {
		return nil, ErrAccessDenied
	}
	encrypted, err := s.encryptData([]byte(input.AccountNumber))
	if err != nil {
		return nil, fmt.Errorf("encrypting account number: %w", err)
	}
	account, err := s.repo.UpdateVendorBankAccount(ctx, db.UpdateVendorBankAccountParams{
		ID:                     accountID,
		VendorID:               vendorID,
		BankName:               input.BankName,
		AccountNumberEncrypted: encrypted,
		HolderName:             input.HolderName,
		Currency:               input.Currency,
		Branch:                 toPgText(input.Branch),
	})
	if err != nil {
		return nil, fmt.Errorf("updating bank account: %w", err)
	}
	return s.toBankAccountResponse(account, input.AccountNumber), nil
}

func (s *service) DeleteBankAccount(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, accountID uuid.UUID) error {
	if vendorID != callerVendorID {
		return ErrAccessDenied
	}
	if err := s.ensureEditableVendor(ctx, vendorID); err != nil {
		return err
	}
	account, err := s.repo.GetVendorBankAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVendorNotFound
		}
		return fmt.Errorf("getting bank account: %w", err)
	}
	if account.VendorID != vendorID {
		return ErrAccessDenied
	}
	return s.repo.DeleteVendorBankAccount(ctx, accountID)
}

// AddDocument adds a document to the vendor.
func (s *service) AddDocument(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, input AddDocumentInput) (*DocumentResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	if vendor.Status != "draft" && vendor.Status != "submitted" {
		return nil, ErrProfileNotEditable
	}

	rule, ok := documentEvidenceRules[input.DocumentType]
	if !ok || !mimeAllowed(input.MimeType, rule.AllowedMimeTypes) {
		return nil, ErrInvalidDocumentType
	}
	if rule.RequiresExpiry && input.ExpiryDate == "" {
		return nil, ErrDocumentExpiryRequired
	}

	// Validate file size
	if input.FileSize > rule.MaxSizeBytes {
		return nil, ErrDocumentTooLarge
	}

	fileID, err := uuid.Parse(input.FileID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid file_id", ErrInvalidFileReference)
	}

	var issueDate pgtype.Date
	if input.IssueDate != "" {
		t, err := time.Parse("2006-01-02", input.IssueDate)
		if err == nil {
			issueDate = pgtype.Date{Time: t, Valid: true}
		}
	}
	var expiryDate pgtype.Date
	if input.ExpiryDate != "" {
		t, err := time.Parse("2006-01-02", input.ExpiryDate)
		if err == nil {
			expiryDate = pgtype.Date{Time: t, Valid: true}
		}
	}

	doc, err := s.repo.CreateVendorDocument(ctx, db.CreateVendorDocumentParams{
		VendorID:     vendorID,
		DocumentType: input.DocumentType,
		FileID:       fileID,
		IssueDate:    issueDate,
		ExpiryDate:   expiryDate,
	})
	if err != nil {
		return nil, fmt.Errorf("creating document: %w", err)
	}

	return toDocumentResponse(doc), nil
}

func (s *service) DeleteDocument(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID, documentID uuid.UUID) error {
	if vendorID != callerVendorID {
		return ErrAccessDenied
	}
	if err := s.ensureEditableVendor(ctx, vendorID); err != nil {
		return err
	}
	doc, err := s.repo.GetVendorDocumentByID(ctx, documentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVendorNotFound
		}
		return fmt.Errorf("getting document: %w", err)
	}
	if doc.VendorID != vendorID {
		return ErrAccessDenied
	}
	return s.repo.DeleteVendorDocument(ctx, documentID)
}

func (s *service) ReviewDocument(ctx context.Context, vendorID uuid.UUID, documentID uuid.UUID, reviewerID uuid.UUID, input ReviewDocumentInput) (*DocumentResponse, error) {
	doc, err := s.repo.GetVendorDocumentByID(ctx, documentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting document: %w", err)
	}
	if doc.VendorID != vendorID {
		return nil, ErrAccessDenied
	}
	if input.VerificationStatus == "rejected" && input.RejectionReason == "" {
		return nil, fmt.Errorf("%w: rejection reason is required", ErrInvalidStatusTransition)
	}
	if err := s.repo.UpdateDocumentVerification(ctx, db.UpdateDocumentVerificationParams{
		ID:                 documentID,
		VerificationStatus: input.VerificationStatus,
		RejectionReason:    toPgText(input.RejectionReason),
		VerifiedBy:         pgtype.UUID{Bytes: reviewerID, Valid: true},
	}); err != nil {
		return nil, fmt.Errorf("reviewing document: %w", err)
	}
	updated, err := s.repo.GetVendorDocumentByID(ctx, documentID)
	if err != nil {
		return nil, fmt.Errorf("getting reviewed document: %w", err)
	}
	return toDocumentResponse(updated), nil
}

func (s *service) ReviewBankAccount(ctx context.Context, vendorID uuid.UUID, accountID uuid.UUID, reviewerID uuid.UUID, input ReviewBankAccountInput) (*BankAccountResponse, error) {
	account, err := s.repo.GetVendorBankAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting bank account: %w", err)
	}
	if account.VendorID != vendorID {
		return nil, ErrAccessDenied
	}
	if input.VerificationStatus == "rejected" && input.RejectionReason == "" {
		return nil, fmt.Errorf("%w: rejection reason is required", ErrInvalidStatusTransition)
	}
	if input.VerificationStatus == "verified" {
		if err := s.ensureVerifiedBankEvidence(ctx, vendorID); err != nil {
			return nil, err
		}
	}
	if err := s.repo.UpdateBankAccountVerification(ctx, db.UpdateBankAccountVerificationParams{
		ID:                 accountID,
		VerificationStatus: input.VerificationStatus,
		RejectionReason:    toPgText(input.RejectionReason),
		VerifiedBy:         pgtype.UUID{Bytes: reviewerID, Valid: true},
	}); err != nil {
		return nil, fmt.Errorf("reviewing bank account: %w", err)
	}
	updated, err := s.repo.GetVendorBankAccountByID(ctx, accountID)
	if err != nil {
		return nil, fmt.Errorf("getting reviewed bank account: %w", err)
	}
	return s.toBankAccountResponse(updated, ""), nil
}

// Submit submits the vendor for review with completeness validation.
func (s *service) Submit(ctx context.Context, vendorID uuid.UUID, callerVendorID uuid.UUID) (*VendorResponse, error) {
	if vendorID != callerVendorID {
		return nil, ErrAccessDenied
	}

	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	if vendor.Status != "draft" {
		return nil, ErrInvalidStatusTransition
	}

	// Completeness validation (Req 3.6)
	if vendor.VendorName == "" || !vendor.RegisteredAddress.Valid || vendor.RegisteredAddress.String == "" {
		return nil, fmt.Errorf("%w: company name and registered address are required", ErrIncompleteSubmission)
	}

	contacts, err := s.repo.CountVendorContacts(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("counting contacts: %w", err)
	}
	if contacts < 1 {
		return nil, fmt.Errorf("%w: at least one contact is required", ErrIncompleteSubmission)
	}

	bankAccounts, err := s.repo.CountVendorBankAccounts(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("counting bank accounts: %w", err)
	}
	if bankAccounts < 1 {
		return nil, fmt.Errorf("%w: at least one bank account is required", ErrIncompleteSubmission)
	}

	docs, err := s.repo.ListVendorDocuments(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("listing documents: %w", err)
	}
	missingDocs := missingRequiredDocuments(docs)
	if len(missingDocs) > 0 {
		return nil, fmt.Errorf("%w: missing required documents: %s", ErrIncompleteSubmission, strings.Join(missingDocs, ", "))
	}

	// Update status to submitted
	if err := s.repo.UpdateVendorStatus(ctx, db.UpdateVendorStatusParams{
		ID:     vendorID,
		Status: "submitted",
	}); err != nil {
		return nil, fmt.Errorf("updating status: %w", err)
	}

	updated, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("getting updated vendor: %w", err)
	}

	log.Info().Str("vendor_id", vendorID.String()).Msg("vendor submitted for review")
	return toVendorResponse(updated), nil
}

// UpdateStatus changes the vendor status with transition validation.
func (s *service) UpdateStatus(ctx context.Context, vendorID uuid.UUID, input UpdateStatusInput) (*VendorResponse, error) {
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	// Validate status transition
	allowedNext, ok := validStatusTransitions[vendor.Status]
	if !ok {
		return nil, ErrInvalidStatusTransition
	}

	valid := false
	for _, s := range allowedNext {
		if s == input.Status {
			valid = true
			break
		}
	}
	if !valid {
		return nil, fmt.Errorf("%w: cannot transition from '%s' to '%s'", ErrInvalidStatusTransition, vendor.Status, input.Status)
	}

	if err := s.repo.UpdateVendorStatus(ctx, db.UpdateVendorStatusParams{
		ID:     vendorID,
		Status: input.Status,
	}); err != nil {
		return nil, fmt.Errorf("updating status: %w", err)
	}

	updated, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("getting updated vendor: %w", err)
	}

	log.Info().Str("vendor_id", vendorID.String()).Str("new_status", input.Status).Msg("vendor status updated")
	return toVendorResponse(updated), nil
}

// GetVendor retrieves a vendor by ID.
func (s *service) GetVendor(ctx context.Context, vendorID uuid.UUID) (*VendorResponse, error) {
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}
	return toVendorResponse(vendor), nil
}

func (s *service) ListDocumentRules(context.Context) ([]DocumentRuleResponse, error) {
	rules := make([]DocumentRuleResponse, 0, len(documentEvidenceRules))
	for _, rule := range documentEvidenceRules {
		rules = append(rules, DocumentRuleResponse{
			DocumentType:     rule.DocumentType,
			Label:            rule.Label,
			Required:         rule.Required,
			RequiresExpiry:   rule.RequiresExpiry,
			AllowedMimeTypes: append([]string(nil), rule.AllowedMimeTypes...),
			MaxSizeBytes:     rule.MaxSizeBytes,
		})
	}
	sort.Slice(rules, func(i, j int) bool {
		if rules[i].Required != rules[j].Required {
			return rules[i].Required
		}
		return rules[i].DocumentType < rules[j].DocumentType
	})
	return rules, nil
}

func (s *service) FindDuplicateCandidates(ctx context.Context, input DuplicateCheckInput) ([]DuplicateCandidateResponse, error) {
	rows, err := s.repo.ListVendors(ctx, db.ListVendorsParams{Limit: 1000, Offset: 0})
	if err != nil {
		return nil, fmt.Errorf("listing vendors for duplicate detection: %w", err)
	}

	candidates := make([]DuplicateCandidateResponse, 0)
	for _, vendor := range rows {
		matchedFields := duplicateMatchedFields(input, vendor)
		if len(matchedFields) == 0 {
			continue
		}
		candidates = append(candidates, DuplicateCandidateResponse{
			VendorID:      vendor.ID,
			VendorName:    vendor.VendorName,
			CompanyEmail:  vendor.CompanyEmail,
			Status:        vendor.Status,
			MatchedFields: matchedFields,
			Score:         duplicateScore(matchedFields),
		})
	}
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})
	return candidates, nil
}

func (s *service) ensureEditableVendor(ctx context.Context, vendorID uuid.UUID) error {
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrVendorNotFound
		}
		return fmt.Errorf("getting vendor: %w", err)
	}
	if vendor.Status != "draft" && vendor.Status != "submitted" {
		return ErrProfileNotEditable
	}
	return nil
}

func (s *service) ensureVerifiedBankEvidence(ctx context.Context, vendorID uuid.UUID) error {
	docs, err := s.repo.ListVendorDocuments(ctx, vendorID)
	if err != nil {
		return fmt.Errorf("listing vendor documents: %w", err)
	}
	for _, doc := range docs {
		if doc.DocumentType == "bank_statement" && doc.VerificationStatus == "verified" {
			return nil
		}
	}
	return ErrBankEvidenceMissing
}

func missingRequiredDocuments(docs []db.VendorDocument) []string {
	uploadedByType := make(map[string]bool, len(docs))
	for _, doc := range docs {
		if doc.VerificationStatus != "rejected" {
			uploadedByType[doc.DocumentType] = true
		}
	}
	missing := make([]string, 0)
	for _, rule := range documentEvidenceRules {
		if rule.Required && !uploadedByType[rule.DocumentType] {
			missing = append(missing, rule.DocumentType)
		}
	}
	sort.Strings(missing)
	return missing
}

func mimeAllowed(mimeType string, allowed []string) bool {
	for _, value := range allowed {
		if mimeType == value {
			return true
		}
	}
	return false
}

func duplicateMatchedFields(input DuplicateCheckInput, vendor db.Vendor) []string {
	matches := make([]string, 0, 4)
	if input.CompanyEmail != "" && strings.EqualFold(input.CompanyEmail, vendor.CompanyEmail) {
		matches = append(matches, "company_email")
	}
	if input.Nib != "" && vendor.Nib.Valid && normalizeIdentifier(input.Nib) == normalizeIdentifier(vendor.Nib.String) {
		matches = append(matches, "nib")
	}
	if input.Npwp != "" && vendor.Npwp.Valid && normalizeIdentifier(input.Npwp) == normalizeIdentifier(vendor.Npwp.String) {
		matches = append(matches, "npwp")
	}
	if input.VendorName != "" && namesLikelyDuplicate(input.VendorName, vendor.VendorName) {
		matches = append(matches, "vendor_name")
	}
	return matches
}

func duplicateScore(fields []string) int {
	score := 0
	for _, field := range fields {
		switch field {
		case "company_email", "nib", "npwp":
			score += 40
		case "vendor_name":
			score += 20
		}
	}
	if score > 100 {
		return 100
	}
	return score
}

func namesLikelyDuplicate(left string, right string) bool {
	normalizedLeft := normalizeCompanyName(left)
	normalizedRight := normalizeCompanyName(right)
	if normalizedLeft == "" || normalizedRight == "" {
		return false
	}
	return normalizedLeft == normalizedRight || strings.Contains(normalizedLeft, normalizedRight) || strings.Contains(normalizedRight, normalizedLeft)
}

func normalizeCompanyName(value string) string {
	normalized := strings.ToLower(value)
	replacer := strings.NewReplacer(".", " ", ",", " ", "-", " ", "_", " ", "pt ", " ", "cv ", " ")
	normalized = replacer.Replace(normalized)
	return strings.Join(strings.Fields(normalized), " ")
}

func normalizeIdentifier(value string) string {
	replacer := strings.NewReplacer(".", "", "-", "", " ", "", "/", "")
	return strings.ToUpper(replacer.Replace(value))
}

// --- Encryption Helpers ---

func (s *service) encryptData(plaintext []byte) ([]byte, error) {
	key := sha256.Sum256([]byte(s.encryptionKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return aesGCM.Seal(nonce, nonce, plaintext, nil), nil
}

func (s *service) decryptData(ciphertext []byte) ([]byte, error) {
	key := sha256.Sum256([]byte(s.encryptionKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return aesGCM.Open(nil, nonce, ciphertext, nil)
}

// --- Conversion Helpers ---

func generateToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func fromPgInt4(i pgtype.Int4) *int32 {
	if !i.Valid {
		return nil
	}
	return &i.Int32
}

func fromPgNumericFloat64(n pgtype.Numeric) *float64 {
	value, err := n.Float64Value()
	if err != nil || !value.Valid {
		return nil
	}
	return &value.Float64
}

func maskAccountNumber(acctNum string) string {
	if len(acctNum) <= 4 {
		return "****"
	}
	return "****" + acctNum[len(acctNum)-4:]
}

func isLikelyPlainAccountNumber(data []byte) bool {
	if len(data) == 0 || len(data) > 50 {
		return false
	}

	hasDigit := false
	for _, char := range data {
		if char >= '0' && char <= '9' {
			hasDigit = true
			continue
		}
		if char == ' ' || char == '-' {
			continue
		}
		return false
	}
	return hasDigit
}

func toVendorResponse(v db.Vendor) *VendorResponse {
	return &VendorResponse{
		ID:                         v.ID,
		VendorName:                 v.VendorName,
		EntityType:                 fromPgText(v.EntityType),
		Nib:                        fromPgText(v.Nib),
		Npwp:                       fromPgText(v.Npwp),
		RegisteredAddress:          fromPgText(v.RegisteredAddress),
		OperationalAddress:         fromPgText(v.OperationalAddress),
		Website:                    fromPgText(v.Website),
		CompanyEmail:               v.CompanyEmail,
		CompanyPhone:               fromPgText(v.CompanyPhone),
		YearEstablished:            fromPgInt4(v.YearEstablished),
		EmployeeCount:              fromPgInt4(v.EmployeeCount),
		ServiceCoverageArea:        fromPgText(v.ServiceCoverageArea),
		Status:                     v.Status,
		EmailVerified:              v.EmailVerified,
		CumulativePerformanceScore: fromPgNumericFloat64(v.CumulativePerformanceScore),
		RiskScore:                  fromPgInt4(v.RiskScore),
		RiskLevel:                  fromPgText(v.RiskLevel),
		CreatedAt:                  v.CreatedAt,
		UpdatedAt:                  v.UpdatedAt,
	}
}

func toContactResponse(c db.VendorContact) *ContactResponse {
	return &ContactResponse{
		ID:          c.ID,
		VendorID:    c.VendorID,
		Name:        c.Name,
		Position:    fromPgText(c.Position),
		Email:       fromPgText(c.Email),
		Phone:       fromPgText(c.Phone),
		ContactType: c.ContactType,
		CreatedAt:   c.CreatedAt,
	}
}

func (s *service) toBankAccountResponse(a db.VendorBankAccount, plainAcctNum string) *BankAccountResponse {
	accountNumber := plainAcctNum
	if accountNumber == "" {
		if decrypted, err := s.decryptData(a.AccountNumberEncrypted); err == nil {
			accountNumber = string(decrypted)
		} else if isLikelyPlainAccountNumber(a.AccountNumberEncrypted) {
			accountNumber = string(a.AccountNumberEncrypted)
		}
	}

	return &BankAccountResponse{
		ID:                 a.ID,
		VendorID:           a.VendorID,
		BankName:           a.BankName,
		AccountNumberMask:  maskAccountNumber(accountNumber),
		HolderName:         a.HolderName,
		Currency:           a.Currency,
		Branch:             fromPgText(a.Branch),
		VerificationStatus: a.VerificationStatus,
		RejectionReason:    fromPgText(a.RejectionReason),
		CreatedAt:          a.CreatedAt,
	}
}

func toDocumentResponse(d db.VendorDocument) *DocumentResponse {
	resp := &DocumentResponse{
		ID:                 d.ID,
		VendorID:           d.VendorID,
		DocumentType:       d.DocumentType,
		FileID:             d.FileID,
		VerificationStatus: d.VerificationStatus,
		RejectionReason:    fromPgText(d.RejectionReason),
		CreatedAt:          d.CreatedAt,
	}
	if d.IssueDate.Valid {
		s := d.IssueDate.Time.Format("2006-01-02")
		resp.IssueDate = &s
	}
	if d.ExpiryDate.Valid {
		s := d.ExpiryDate.Time.Format("2006-01-02")
		resp.ExpiryDate = &s
	}
	return resp
}

func toDocumentDetailResponse(d db.ListVendorDocumentDetailsRow) *DocumentResponse {
	resp := &DocumentResponse{
		ID:                 d.ID,
		VendorID:           d.VendorID,
		DocumentType:       d.DocumentType,
		FileID:             d.FileID,
		FileName:           fromPgText(d.OriginalName),
		VerificationStatus: d.VerificationStatus,
		RejectionReason:    fromPgText(d.RejectionReason),
		CreatedAt:          d.CreatedAt,
	}
	if d.IssueDate.Valid {
		s := d.IssueDate.Time.Format("2006-01-02")
		resp.IssueDate = &s
	}
	if d.ExpiryDate.Valid {
		s := d.ExpiryDate.Time.Format("2006-01-02")
		resp.ExpiryDate = &s
	}
	return resp
}
