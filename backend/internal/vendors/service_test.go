package vendors

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepository struct {
	vendors      map[uuid.UUID]db.Vendor
	contacts     map[uuid.UUID][]db.VendorContact
	bankAccounts map[uuid.UUID][]db.VendorBankAccount
	documents    map[uuid.UUID][]db.VendorDocument
	emailIndex   map[string]uuid.UUID
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		vendors:      make(map[uuid.UUID]db.Vendor),
		contacts:     make(map[uuid.UUID][]db.VendorContact),
		bankAccounts: make(map[uuid.UUID][]db.VendorBankAccount),
		documents:    make(map[uuid.UUID][]db.VendorDocument),
		emailIndex:   make(map[string]uuid.UUID),
	}
}

func (m *mockRepository) CreateVendor(ctx context.Context, arg db.CreateVendorParams) (db.Vendor, error) {
	id := uuid.New()
	vendor := db.Vendor{
		ID:                         id,
		VendorName:                 arg.VendorName,
		EntityType:                 arg.EntityType,
		Nib:                        arg.Nib,
		Npwp:                       arg.Npwp,
		RegisteredAddress:          arg.RegisteredAddress,
		OperationalAddress:         arg.OperationalAddress,
		Website:                    arg.Website,
		CompanyEmail:               arg.CompanyEmail,
		CompanyPhone:               arg.CompanyPhone,
		YearEstablished:            arg.YearEstablished,
		EmployeeCount:              arg.EmployeeCount,
		ServiceCoverageArea:        arg.ServiceCoverageArea,
		Status:                     arg.Status,
		EmailVerified:              false,
		EmailVerificationToken:     arg.EmailVerificationToken,
		EmailVerificationExpiresAt: arg.EmailVerificationExpiresAt,
		CreatedAt:                  time.Now(),
		UpdatedAt:                  time.Now(),
	}
	m.vendors[id] = vendor
	m.emailIndex[arg.CompanyEmail] = id
	return vendor, nil
}

func (m *mockRepository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	v, ok := m.vendors[id]
	if !ok {
		return db.Vendor{}, pgx.ErrNoRows
	}
	return v, nil
}

func (m *mockRepository) GetVendorByEmail(ctx context.Context, email string) (db.Vendor, error) {
	id, ok := m.emailIndex[email]
	if !ok {
		return db.Vendor{}, pgx.ErrNoRows
	}
	return m.vendors[id], nil
}

func (m *mockRepository) GetVendorByVerificationToken(ctx context.Context, token pgtype.Text) (db.Vendor, error) {
	for _, v := range m.vendors {
		if v.EmailVerificationToken.Valid && v.EmailVerificationToken.String == token.String {
			return v, nil
		}
	}
	return db.Vendor{}, pgx.ErrNoRows
}

func (m *mockRepository) ListVendors(ctx context.Context, _ db.ListVendorsParams) ([]db.Vendor, error) {
	result := make([]db.Vendor, 0, len(m.vendors))
	for _, vendor := range m.vendors {
		result = append(result, vendor)
	}
	return result, nil
}

func (m *mockRepository) ListVendorsByStatus(ctx context.Context, arg db.ListVendorsByStatusParams) ([]db.Vendor, error) {
	var result []db.Vendor
	for _, vendor := range m.vendors {
		if vendor.Status == arg.Status {
			result = append(result, vendor)
		}
	}
	return result, nil
}

func (m *mockRepository) SearchVendors(ctx context.Context, arg db.SearchVendorsParams) ([]db.Vendor, error) {
	var result []db.Vendor
	for _, vendor := range m.vendors {
		if arg.Column1.Valid && vendor.VendorName == arg.Column1.String {
			result = append(result, vendor)
		}
	}
	return result, nil
}

func (m *mockRepository) CountVendors(ctx context.Context) (int64, error) {
	return int64(len(m.vendors)), nil
}

func (m *mockRepository) CountVendorsByStatus(ctx context.Context, status string) (int64, error) {
	var count int64
	for _, vendor := range m.vendors {
		if vendor.Status == status {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) UpdateVendorProfile(ctx context.Context, arg db.UpdateVendorProfileParams) (db.Vendor, error) {
	v, ok := m.vendors[arg.ID]
	if !ok {
		return db.Vendor{}, pgx.ErrNoRows
	}
	v.VendorName = arg.VendorName
	v.EntityType = arg.EntityType
	v.Nib = arg.Nib
	v.Npwp = arg.Npwp
	v.RegisteredAddress = arg.RegisteredAddress
	v.OperationalAddress = arg.OperationalAddress
	v.Website = arg.Website
	v.CompanyEmail = arg.CompanyEmail
	v.CompanyPhone = arg.CompanyPhone
	v.YearEstablished = arg.YearEstablished
	v.EmployeeCount = arg.EmployeeCount
	v.ServiceCoverageArea = arg.ServiceCoverageArea
	v.UpdatedAt = time.Now()
	m.vendors[arg.ID] = v
	return v, nil
}

func (m *mockRepository) UpdateVendorStatus(ctx context.Context, arg db.UpdateVendorStatusParams) error {
	v, ok := m.vendors[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	v.Status = arg.Status
	v.UpdatedAt = time.Now()
	m.vendors[arg.ID] = v
	return nil
}

func (m *mockRepository) VerifyVendorEmail(ctx context.Context, id uuid.UUID) error {
	v, ok := m.vendors[id]
	if !ok {
		return pgx.ErrNoRows
	}
	v.EmailVerified = true
	v.EmailVerificationToken = pgtype.Text{}
	v.EmailVerificationExpiresAt = pgtype.Timestamptz{}
	m.vendors[id] = v
	return nil
}

func (m *mockRepository) CreateVendorContact(ctx context.Context, arg db.CreateVendorContactParams) (db.VendorContact, error) {
	contact := db.VendorContact{
		ID:          uuid.New(),
		VendorID:    arg.VendorID,
		Name:        arg.Name,
		Position:    arg.Position,
		Email:       arg.Email,
		Phone:       arg.Phone,
		ContactType: arg.ContactType,
		CreatedAt:   time.Now(),
	}
	m.contacts[arg.VendorID] = append(m.contacts[arg.VendorID], contact)
	return contact, nil
}

func (m *mockRepository) GetVendorContactByID(ctx context.Context, id uuid.UUID) (db.VendorContact, error) {
	for _, contacts := range m.contacts {
		for _, contact := range contacts {
			if contact.ID == id {
				return contact, nil
			}
		}
	}
	return db.VendorContact{}, pgx.ErrNoRows
}

func (m *mockRepository) UpdateVendorContact(ctx context.Context, arg db.UpdateVendorContactParams) (db.VendorContact, error) {
	contacts := m.contacts[arg.VendorID]
	for i, contact := range contacts {
		if contact.ID == arg.ID {
			contact.Name = arg.Name
			contact.Position = arg.Position
			contact.Email = arg.Email
			contact.Phone = arg.Phone
			contact.ContactType = arg.ContactType
			m.contacts[arg.VendorID][i] = contact
			return contact, nil
		}
	}
	return db.VendorContact{}, pgx.ErrNoRows
}

func (m *mockRepository) DeleteVendorContact(ctx context.Context, id uuid.UUID) error {
	for vendorID, contacts := range m.contacts {
		for i, contact := range contacts {
			if contact.ID == id {
				m.contacts[vendorID] = append(contacts[:i], contacts[i+1:]...)
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func (m *mockRepository) ListVendorContacts(ctx context.Context, vendorID uuid.UUID) ([]db.VendorContact, error) {
	return m.contacts[vendorID], nil
}

func (m *mockRepository) CountVendorContacts(ctx context.Context, vendorID uuid.UUID) (int64, error) {
	return int64(len(m.contacts[vendorID])), nil
}

func (m *mockRepository) CreateVendorBankAccount(ctx context.Context, arg db.CreateVendorBankAccountParams) (db.VendorBankAccount, error) {
	account := db.VendorBankAccount{
		ID:                     uuid.New(),
		VendorID:               arg.VendorID,
		BankName:               arg.BankName,
		AccountNumberEncrypted: arg.AccountNumberEncrypted,
		HolderName:             arg.HolderName,
		Currency:               arg.Currency,
		Branch:                 arg.Branch,
		VerificationStatus:     "pending",
		CreatedAt:              time.Now(),
	}
	m.bankAccounts[arg.VendorID] = append(m.bankAccounts[arg.VendorID], account)
	return account, nil
}

func (m *mockRepository) GetVendorBankAccountByID(ctx context.Context, id uuid.UUID) (db.VendorBankAccount, error) {
	for _, accounts := range m.bankAccounts {
		for _, account := range accounts {
			if account.ID == id {
				return account, nil
			}
		}
	}
	return db.VendorBankAccount{}, pgx.ErrNoRows
}

func (m *mockRepository) UpdateVendorBankAccount(ctx context.Context, arg db.UpdateVendorBankAccountParams) (db.VendorBankAccount, error) {
	accounts := m.bankAccounts[arg.VendorID]
	for i, account := range accounts {
		if account.ID == arg.ID {
			account.BankName = arg.BankName
			account.AccountNumberEncrypted = arg.AccountNumberEncrypted
			account.HolderName = arg.HolderName
			account.Currency = arg.Currency
			account.Branch = arg.Branch
			account.VerificationStatus = "pending"
			account.RejectionReason = pgtype.Text{}
			account.VerifiedBy = pgtype.UUID{}
			account.VerifiedAt = pgtype.Timestamptz{}
			m.bankAccounts[arg.VendorID][i] = account
			return account, nil
		}
	}
	return db.VendorBankAccount{}, pgx.ErrNoRows
}

func (m *mockRepository) UpdateBankAccountVerification(ctx context.Context, arg db.UpdateBankAccountVerificationParams) error {
	for vendorID, accounts := range m.bankAccounts {
		for i, account := range accounts {
			if account.ID == arg.ID {
				account.VerificationStatus = arg.VerificationStatus
				account.RejectionReason = arg.RejectionReason
				account.VerifiedBy = arg.VerifiedBy
				account.VerifiedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
				m.bankAccounts[vendorID][i] = account
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func (m *mockRepository) DeleteVendorBankAccount(ctx context.Context, id uuid.UUID) error {
	for vendorID, accounts := range m.bankAccounts {
		for i, account := range accounts {
			if account.ID == id {
				m.bankAccounts[vendorID] = append(accounts[:i], accounts[i+1:]...)
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func (m *mockRepository) ListVendorBankAccounts(ctx context.Context, vendorID uuid.UUID) ([]db.VendorBankAccount, error) {
	return m.bankAccounts[vendorID], nil
}

func (m *mockRepository) CountVendorBankAccounts(ctx context.Context, vendorID uuid.UUID) (int64, error) {
	return int64(len(m.bankAccounts[vendorID])), nil
}

func (m *mockRepository) CreateVendorDocument(ctx context.Context, arg db.CreateVendorDocumentParams) (db.VendorDocument, error) {
	doc := db.VendorDocument{
		ID:                 uuid.New(),
		VendorID:           arg.VendorID,
		DocumentType:       arg.DocumentType,
		FileID:             arg.FileID,
		IssueDate:          arg.IssueDate,
		ExpiryDate:         arg.ExpiryDate,
		VerificationStatus: "pending",
		CreatedAt:          time.Now(),
	}
	m.documents[arg.VendorID] = append(m.documents[arg.VendorID], doc)
	return doc, nil
}

func (m *mockRepository) GetVendorDocumentByID(ctx context.Context, id uuid.UUID) (db.VendorDocument, error) {
	for _, documents := range m.documents {
		for _, doc := range documents {
			if doc.ID == id {
				return doc, nil
			}
		}
	}
	return db.VendorDocument{}, pgx.ErrNoRows
}

func (m *mockRepository) UpdateDocumentVerification(ctx context.Context, arg db.UpdateDocumentVerificationParams) error {
	for vendorID, documents := range m.documents {
		for i, doc := range documents {
			if doc.ID == arg.ID {
				doc.VerificationStatus = arg.VerificationStatus
				doc.RejectionReason = arg.RejectionReason
				doc.VerifiedBy = arg.VerifiedBy
				doc.VerifiedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
				m.documents[vendorID][i] = doc
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func (m *mockRepository) DeleteVendorDocument(ctx context.Context, id uuid.UUID) error {
	for vendorID, documents := range m.documents {
		for i, doc := range documents {
			if doc.ID == id {
				m.documents[vendorID] = append(documents[:i], documents[i+1:]...)
				return nil
			}
		}
	}
	return pgx.ErrNoRows
}

func (m *mockRepository) ListVendorDocumentDetails(ctx context.Context, vendorID uuid.UUID) ([]db.ListVendorDocumentDetailsRow, error) {
	docs := m.documents[vendorID]
	rows := make([]db.ListVendorDocumentDetailsRow, 0, len(docs))
	for _, doc := range docs {
		rows = append(rows, db.ListVendorDocumentDetailsRow{
			ID:                 doc.ID,
			VendorID:           doc.VendorID,
			DocumentType:       doc.DocumentType,
			FileID:             doc.FileID,
			IssueDate:          doc.IssueDate,
			ExpiryDate:         doc.ExpiryDate,
			VerificationStatus: doc.VerificationStatus,
			RejectionReason:    doc.RejectionReason,
			VerifiedBy:         doc.VerifiedBy,
			VerifiedAt:         doc.VerifiedAt,
			CreatedAt:          doc.CreatedAt,
		})
	}
	return rows, nil
}

func (m *mockRepository) ListVendorDocuments(ctx context.Context, vendorID uuid.UUID) ([]db.VendorDocument, error) {
	return m.documents[vendorID], nil
}

// --- Test Helper ---

func setupTestService() (Service, *mockRepository) {
	repo := newMockRepository()
	svc := NewService(repo, "test-encryption-key-32-bytes-long!")
	return svc, repo
}

// --- Tests ---

func TestRegister_Success(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	input := RegisterVendorInput{
		VendorName:   "PT Test Vendor",
		CompanyEmail: "vendor@test.com",
	}

	result, err := svc.Register(ctx, input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.VendorName != "PT Test Vendor" {
		t.Errorf("expected vendor name 'PT Test Vendor', got '%s'", result.VendorName)
	}
	if result.Status != "draft" {
		t.Errorf("expected status 'draft', got '%s'", result.Status)
	}
	if result.EmailVerified {
		t.Error("expected email_verified to be false")
	}
}

func TestRegister_DuplicateEmail(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	input := RegisterVendorInput{
		VendorName:   "PT Test Vendor",
		CompanyEmail: "vendor@test.com",
	}

	_, err := svc.Register(ctx, input)
	if err != nil {
		t.Fatalf("first registration failed: %v", err)
	}

	_, err = svc.Register(ctx, input)
	if !errors.Is(err, ErrEmailAlreadyRegistered) {
		t.Errorf("expected ErrEmailAlreadyRegistered, got %v", err)
	}
}

func TestVerifyEmail_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	// Register a vendor first
	input := RegisterVendorInput{
		VendorName:   "PT Test Vendor",
		CompanyEmail: "vendor@test.com",
	}
	result, _ := svc.Register(ctx, input)

	// Register auto-verifies in dev mode (clears token), so re-set the token
	// to simulate a pending verification state.
	token := "test-verification-token"
	vendor := repo.vendors[result.ID]
	vendor.EmailVerified = false
	vendor.EmailVerificationToken = pgtype.Text{String: token, Valid: true}
	vendor.EmailVerificationExpiresAt = pgtype.Timestamptz{Time: time.Now().Add(24 * time.Hour), Valid: true}
	repo.vendors[result.ID] = vendor

	err := svc.VerifyEmail(ctx, result.ID, VerifyEmailInput{Token: token})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify the vendor is now email-verified
	updated := repo.vendors[result.ID]
	if !updated.EmailVerified {
		t.Error("expected email_verified to be true")
	}
}

func TestVerifyEmail_InvalidToken(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	input := RegisterVendorInput{
		VendorName:   "PT Test Vendor",
		CompanyEmail: "vendor@test.com",
	}
	result, _ := svc.Register(ctx, input)

	err := svc.VerifyEmail(ctx, result.ID, VerifyEmailInput{Token: "wrong-token"})
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("expected ErrInvalidToken, got %v", err)
	}
}

func TestVerifyEmail_ExpiredToken(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	input := RegisterVendorInput{
		VendorName:   "PT Test Vendor",
		CompanyEmail: "vendor@test.com",
	}
	result, _ := svc.Register(ctx, input)

	// Manually expire the token
	v := repo.vendors[result.ID]
	v.EmailVerificationExpiresAt = pgtype.Timestamptz{Time: time.Now().Add(-1 * time.Hour), Valid: true}
	repo.vendors[result.ID] = v

	token := v.EmailVerificationToken.String
	err := svc.VerifyEmail(ctx, result.ID, VerifyEmailInput{Token: token})
	if !errors.Is(err, ErrInvalidToken) {
		t.Errorf("expected ErrInvalidToken, got %v", err)
	}
}

func TestAddContact_Success(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	contact, err := svc.AddContact(ctx, result.ID, result.ID, AddContactInput{
		Name:        "John Doe",
		ContactType: "sales",
		Email:       "john@test.com",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if contact.Name != "John Doe" {
		t.Errorf("expected name 'John Doe', got '%s'", contact.Name)
	}
}

func TestAddContact_MaxReached(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	// Pre-fill 20 contacts
	for i := 0; i < 20; i++ {
		repo.contacts[result.ID] = append(repo.contacts[result.ID], db.VendorContact{})
	}

	_, err := svc.AddContact(ctx, result.ID, result.ID, AddContactInput{
		Name:        "Extra Contact",
		ContactType: "sales",
	})
	if !errors.Is(err, ErrMaxContactsReached) {
		t.Errorf("expected ErrMaxContactsReached, got %v", err)
	}
}

func TestAddContact_AccessDenied(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	otherVendorID := uuid.New()
	_, err := svc.AddContact(ctx, result.ID, otherVendorID, AddContactInput{
		Name:        "John",
		ContactType: "sales",
	})
	if !errors.Is(err, ErrAccessDenied) {
		t.Errorf("expected ErrAccessDenied, got %v", err)
	}
}

func TestAddBankAccount_Success(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	account, err := svc.AddBankAccount(ctx, result.ID, result.ID, AddBankAccountInput{
		BankName:      "BCA",
		AccountNumber: "1234567890",
		HolderName:    "PT Test",
		Currency:      "IDR",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if account.BankName != "BCA" {
		t.Errorf("expected bank name 'BCA', got '%s'", account.BankName)
	}
	if account.AccountNumberMask != "****7890" {
		t.Errorf("expected masked account '****7890', got '%s'", account.AccountNumberMask)
	}
}

func TestAddBankAccount_MaxReached(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	// Pre-fill 5 bank accounts
	for i := 0; i < 5; i++ {
		repo.bankAccounts[result.ID] = append(repo.bankAccounts[result.ID], db.VendorBankAccount{})
	}

	_, err := svc.AddBankAccount(ctx, result.ID, result.ID, AddBankAccountInput{
		BankName:      "BCA",
		AccountNumber: "123",
		HolderName:    "PT Test",
		Currency:      "IDR",
	})
	if !errors.Is(err, ErrMaxBankAccountsReached) {
		t.Errorf("expected ErrMaxBankAccountsReached, got %v", err)
	}
}

func TestAddDocument_InvalidMimeType(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	_, err := svc.AddDocument(ctx, result.ID, result.ID, AddDocumentInput{
		DocumentType: "nib",
		FileID:       uuid.New().String(),
		MimeType:     "application/zip",
		FileSize:     1024,
	})
	if !errors.Is(err, ErrInvalidDocumentType) {
		t.Errorf("expected ErrInvalidDocumentType, got %v", err)
	}
}

func TestAddDocument_TooLarge(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	_, err := svc.AddDocument(ctx, result.ID, result.ID, AddDocumentInput{
		DocumentType: "nib",
		FileID:       uuid.New().String(),
		MimeType:     "application/pdf",
		FileSize:     11 * 1024 * 1024, // 11MB
	})
	if !errors.Is(err, ErrDocumentTooLarge) {
		t.Errorf("expected ErrDocumentTooLarge, got %v", err)
	}
}

func TestAddDocument_ExpiryRequired(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	_, err := svc.AddDocument(ctx, result.ID, result.ID, AddDocumentInput{
		DocumentType: "sbu",
		FileID:       uuid.New().String(),
		MimeType:     "application/pdf",
		FileSize:     1024,
	})
	if !errors.Is(err, ErrDocumentExpiryRequired) {
		t.Errorf("expected ErrDocumentExpiryRequired, got %v", err)
	}
}

func TestReviewBankAccount_RequiresVerifiedBankStatement(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	vendorID := uuid.New()
	accountID := uuid.New()

	repo.bankAccounts[vendorID] = []db.VendorBankAccount{
		{ID: accountID, VendorID: vendorID, VerificationStatus: "pending"},
	}

	_, err := svc.ReviewBankAccount(ctx, vendorID, accountID, uuid.New(), ReviewBankAccountInput{
		VerificationStatus: "verified",
	})
	if !errors.Is(err, ErrBankEvidenceMissing) {
		t.Errorf("expected ErrBankEvidenceMissing, got %v", err)
	}

	repo.documents[vendorID] = []db.VendorDocument{
		{ID: uuid.New(), VendorID: vendorID, DocumentType: "bank_statement", VerificationStatus: "verified"},
	}
	_, err = svc.ReviewBankAccount(ctx, vendorID, accountID, uuid.New(), ReviewBankAccountInput{
		VerificationStatus: "verified",
	})
	if err != nil {
		t.Fatalf("expected verified bank evidence to pass, got %v", err)
	}
}

func TestFindDuplicateCandidates(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()
	existingID := uuid.New()

	repo.vendors[existingID] = db.Vendor{
		ID:           existingID,
		VendorName:   "PT Beton Prima",
		CompanyEmail: "sales@beton.example",
		Nib:          pgtype.Text{String: "1234-5678", Valid: true},
		Npwp:         pgtype.Text{String: "09.876.543.2-123.000", Valid: true},
		Status:       "qualified",
	}

	candidates, err := svc.FindDuplicateCandidates(ctx, DuplicateCheckInput{
		VendorName:   "Beton Prima",
		CompanyEmail: "sales@beton.example",
		Nib:          "12345678",
	})
	if err != nil {
		t.Fatalf("expected duplicate detection to succeed: %v", err)
	}
	if len(candidates) != 1 {
		t.Fatalf("expected one duplicate candidate, got %d", len(candidates))
	}
	if candidates[0].Score < 80 {
		t.Fatalf("expected strong duplicate score, got %d", candidates[0].Score)
	}
}

func TestSubmit_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	// Set registered address
	v := repo.vendors[result.ID]
	v.RegisteredAddress = pgtype.Text{String: "Jl. Test 123", Valid: true}
	repo.vendors[result.ID] = v

	// Add required data
	repo.contacts[result.ID] = []db.VendorContact{{ID: uuid.New()}}
	repo.bankAccounts[result.ID] = []db.VendorBankAccount{{ID: uuid.New()}}
	repo.documents[result.ID] = []db.VendorDocument{
		{ID: uuid.New(), DocumentType: "nib", VerificationStatus: "pending"},
		{ID: uuid.New(), DocumentType: "npwp", VerificationStatus: "pending"},
		{ID: uuid.New(), DocumentType: "bank_statement", VerificationStatus: "pending"},
	}

	vendor, err := svc.Submit(ctx, result.ID, result.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if vendor.Status != "submitted" {
		t.Errorf("expected status 'submitted', got '%s'", vendor.Status)
	}
}

func TestSubmit_Incomplete_MissingRequiredDocuments(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	v := repo.vendors[result.ID]
	v.RegisteredAddress = pgtype.Text{String: "Jl. Test 123", Valid: true}
	repo.vendors[result.ID] = v

	repo.contacts[result.ID] = []db.VendorContact{{ID: uuid.New()}}
	repo.bankAccounts[result.ID] = []db.VendorBankAccount{{ID: uuid.New()}}
	repo.documents[result.ID] = []db.VendorDocument{
		{ID: uuid.New(), DocumentType: "nib", VerificationStatus: "pending"},
	}

	_, err := svc.Submit(ctx, result.ID, result.ID)
	if !errors.Is(err, ErrIncompleteSubmission) {
		t.Errorf("expected ErrIncompleteSubmission, got %v", err)
	}
}

func TestSubmit_Incomplete_NoContacts(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	v := repo.vendors[result.ID]
	v.RegisteredAddress = pgtype.Text{String: "Jl. Test 123", Valid: true}
	repo.vendors[result.ID] = v

	// No contacts, bank accounts, or documents
	_, err := svc.Submit(ctx, result.ID, result.ID)
	if !errors.Is(err, ErrIncompleteSubmission) {
		t.Errorf("expected ErrIncompleteSubmission, got %v", err)
	}
}

func TestUpdateStatus_ValidTransition(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	// Set to submitted first
	v := repo.vendors[result.ID]
	v.Status = "submitted"
	repo.vendors[result.ID] = v

	vendor, err := svc.UpdateStatus(ctx, result.ID, UpdateStatusInput{Status: "under_review"})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if vendor.Status != "under_review" {
		t.Errorf("expected status 'under_review', got '%s'", vendor.Status)
	}
}

func TestUpdateStatus_InvalidTransition(t *testing.T) {
	svc, _ := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	// Try to go from draft directly to approved (invalid)
	_, err := svc.UpdateStatus(ctx, result.ID, UpdateStatusInput{Status: "registered"})
	if !errors.Is(err, ErrInvalidStatusTransition) {
		t.Errorf("expected ErrInvalidStatusTransition, got %v", err)
	}
}

func TestUpdateProfile_NotEditable(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	result, _ := svc.Register(ctx, RegisterVendorInput{
		VendorName:   "PT Test",
		CompanyEmail: "v@test.com",
	})

	// Set status to registered (not editable)
	v := repo.vendors[result.ID]
	v.Status = "registered"
	repo.vendors[result.ID] = v

	_, err := svc.UpdateProfile(ctx, result.ID, result.ID, UpdateProfileInput{
		VendorName:   "PT Updated",
		CompanyEmail: "v@test.com",
	})
	if !errors.Is(err, ErrProfileNotEditable) {
		t.Errorf("expected ErrProfileNotEditable, got %v", err)
	}
}
