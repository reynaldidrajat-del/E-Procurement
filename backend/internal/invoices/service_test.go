package invoices

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nicofx/e-procurement/backend/internal/matching"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepo struct {
	invoices       map[uuid.UUID]db.Invoice
	purchaseOrders map[uuid.UUID]db.PurchaseOrder
	contracts      map[uuid.UUID]db.Contract
	duplicateCheck bool
}

func newMockRepo() *mockRepo {
	return &mockRepo{
		invoices:       make(map[uuid.UUID]db.Invoice),
		purchaseOrders: make(map[uuid.UUID]db.PurchaseOrder),
		contracts:      make(map[uuid.UUID]db.Contract),
	}
}

func (m *mockRepo) CreateInvoice(_ context.Context, arg db.CreateInvoiceParams) (db.Invoice, error) {
	id := uuid.New()
	inv := db.Invoice{
		ID:               id,
		InvoiceNumber:    arg.InvoiceNumber,
		VendorID:         arg.VendorID,
		PoID:             arg.PoID,
		ContractID:       arg.ContractID,
		InvoiceDate:      arg.InvoiceDate,
		Value:            arg.Value,
		TaxInvoiceNumber: arg.TaxInvoiceNumber,
		Status:           arg.Status,
		MatchStatus:      arg.MatchStatus,
	}
	m.invoices[id] = inv
	return inv, nil
}

func (m *mockRepo) GetInvoiceByID(_ context.Context, id uuid.UUID) (db.Invoice, error) {
	inv, ok := m.invoices[id]
	if !ok {
		return db.Invoice{}, pgx.ErrNoRows
	}
	return inv, nil
}

func (m *mockRepo) ListInvoices(_ context.Context, _ db.ListInvoicesParams) ([]db.Invoice, error) {
	result := make([]db.Invoice, 0, len(m.invoices))
	for _, invoice := range m.invoices {
		result = append(result, invoice)
	}
	return result, nil
}

func (m *mockRepo) ListInvoicesByPO(_ context.Context, _ pgtype.UUID) ([]db.Invoice, error) {
	return nil, nil
}

func (m *mockRepo) ListInvoicesByContract(_ context.Context, _ pgtype.UUID) ([]db.Invoice, error) {
	return nil, nil
}

func (m *mockRepo) ListInvoicesByVendor(_ context.Context, _ db.ListInvoicesByVendorParams) ([]db.Invoice, error) {
	return nil, nil
}

func (m *mockRepo) ListInvoicesByStatus(_ context.Context, _ db.ListInvoicesByStatusParams) ([]db.Invoice, error) {
	return nil, nil
}

func (m *mockRepo) UpdateInvoiceStatus(_ context.Context, arg db.UpdateInvoiceStatusParams) error {
	inv, ok := m.invoices[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	inv.Status = arg.Status
	m.invoices[arg.ID] = inv
	return nil
}

func (m *mockRepo) UpdateInvoiceMatchStatus(_ context.Context, arg db.UpdateInvoiceMatchStatusParams) error {
	inv, ok := m.invoices[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	inv.MatchStatus = arg.MatchStatus
	inv.DiscrepancyDetails = arg.DiscrepancyDetails
	m.invoices[arg.ID] = inv
	return nil
}

func (m *mockRepo) VerifyInvoice(_ context.Context, arg db.VerifyInvoiceParams) error {
	inv, ok := m.invoices[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	inv.Status = "verified"
	inv.VerifiedBy = arg.VerifiedBy
	m.invoices[arg.ID] = inv
	return nil
}

func (m *mockRepo) MarkInvoicePaid(_ context.Context, id uuid.UUID) error {
	inv, ok := m.invoices[id]
	if !ok {
		return pgx.ErrNoRows
	}
	inv.Status = "paid"
	m.invoices[id] = inv
	return nil
}

func (m *mockRepo) CheckDuplicateInvoice(_ context.Context, _ string, _ uuid.UUID, _ pgtype.UUID, _ pgtype.UUID) (bool, error) {
	return m.duplicateCheck, nil
}

func (m *mockRepo) GetPurchaseOrderByID(_ context.Context, id uuid.UUID) (db.PurchaseOrder, error) {
	po, ok := m.purchaseOrders[id]
	if !ok {
		return db.PurchaseOrder{}, pgx.ErrNoRows
	}
	return po, nil
}

func (m *mockRepo) GetContractByID(_ context.Context, id uuid.UUID) (db.Contract, error) {
	c, ok := m.contracts[id]
	if !ok {
		return db.Contract{}, pgx.ErrNoRows
	}
	return c, nil
}

// --- Mock Matching Service ---

type mockMatchingSvc struct {
	materialResult *matching.MatchResult
	serviceResult  *matching.MatchResult
	materialErr    error
	serviceErr     error
}

func (m *mockMatchingSvc) MatchMaterialInvoice(_ context.Context, _ uuid.UUID, _ float64, _ uuid.UUID, _ []uuid.UUID) (*matching.MatchResult, error) {
	if m.materialErr != nil {
		return nil, m.materialErr
	}
	return m.materialResult, nil
}

func (m *mockMatchingSvc) MatchServiceInvoice(_ context.Context, _ uuid.UUID, _ float64, _ uuid.UUID) (*matching.MatchResult, error) {
	if m.serviceErr != nil {
		return nil, m.serviceErr
	}
	return m.serviceResult, nil
}

// --- Helper ---

func makeNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

// --- Tests ---

func TestCreateInvoice_Success(t *testing.T) {
	poID := uuid.New()
	vendorID := uuid.New()

	repo := newMockRepo()
	repo.purchaseOrders[poID] = db.PurchaseOrder{ID: poID, VendorID: vendorID}

	svc := NewService(repo, &mockMatchingSvc{})

	input := CreateInvoiceInput{
		InvoiceNumber: "INV-001",
		VendorID:      vendorID.String(),
		POID:          poID.String(),
		InvoiceDate:   "2026-01-15",
		Value:         50000.00,
	}

	result, err := svc.CreateInvoice(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.InvoiceNumber != "INV-001" {
		t.Errorf("expected invoice number INV-001, got %s", result.InvoiceNumber)
	}
	if result.Status != StatusSubmitted {
		t.Errorf("expected status %s, got %s", StatusSubmitted, result.Status)
	}
	if result.MatchStatus != MatchStatusPending {
		t.Errorf("expected match status %s, got %s", MatchStatusPending, result.MatchStatus)
	}
}

func TestCreateInvoice_DuplicateRejected(t *testing.T) {
	poID := uuid.New()
	vendorID := uuid.New()

	repo := newMockRepo()
	repo.purchaseOrders[poID] = db.PurchaseOrder{ID: poID, VendorID: vendorID}
	repo.duplicateCheck = true // Simulate duplicate exists

	svc := NewService(repo, &mockMatchingSvc{})

	input := CreateInvoiceInput{
		InvoiceNumber: "INV-001",
		VendorID:      vendorID.String(),
		POID:          poID.String(),
		InvoiceDate:   "2026-01-15",
		Value:         50000.00,
	}

	_, err := svc.CreateInvoice(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error for duplicate invoice")
	}
	if err != ErrDuplicateInvoice {
		t.Errorf("expected ErrDuplicateInvoice, got %v", err)
	}
}

func TestCreateInvoice_MissingReference(t *testing.T) {
	vendorID := uuid.New()
	repo := newMockRepo()
	svc := NewService(repo, &mockMatchingSvc{})

	input := CreateInvoiceInput{
		InvoiceNumber: "INV-001",
		VendorID:      vendorID.String(),
		InvoiceDate:   "2026-01-15",
		Value:         50000.00,
	}

	_, err := svc.CreateInvoice(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error for missing reference")
	}
	if err != ErrMissingReference {
		t.Errorf("expected ErrMissingReference, got %v", err)
	}
}

func TestCreateInvoice_PONotFound(t *testing.T) {
	vendorID := uuid.New()
	repo := newMockRepo()
	svc := NewService(repo, &mockMatchingSvc{})

	input := CreateInvoiceInput{
		InvoiceNumber: "INV-001",
		VendorID:      vendorID.String(),
		POID:          uuid.New().String(), // Non-existent PO
		InvoiceDate:   "2026-01-15",
		Value:         50000.00,
	}

	_, err := svc.CreateInvoice(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error for PO not found")
	}
	if err != ErrPONotFound {
		t.Errorf("expected ErrPONotFound, got %v", err)
	}
}

func TestTriggerMatch_MaterialPasses(t *testing.T) {
	poID := uuid.New()
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:          invoiceID,
		PoID:        pgtype.UUID{Bytes: poID, Valid: true},
		Value:       makeNumeric(1000.00),
		Status:      StatusSubmitted,
		MatchStatus: pgtype.Text{String: MatchStatusPending, Valid: true},
	}

	matchSvc := &mockMatchingSvc{
		materialResult: &matching.MatchResult{Matched: true},
	}

	svc := NewService(repo, matchSvc)

	result, err := svc.TriggerMatch(context.Background(), invoiceID, TriggerMatchInput{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Matched {
		t.Error("expected match to pass")
	}
	if result.MatchStatus != MatchStatusMatched {
		t.Errorf("expected match status %s, got %s", MatchStatusMatched, result.MatchStatus)
	}
	if result.InvoiceStatus != StatusPendingVerification {
		t.Errorf("expected invoice status %s, got %s", StatusPendingVerification, result.InvoiceStatus)
	}
}

func TestTriggerMatch_MaterialFails(t *testing.T) {
	poID := uuid.New()
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:          invoiceID,
		PoID:        pgtype.UUID{Bytes: poID, Valid: true},
		Value:       makeNumeric(5000.00),
		Status:      StatusSubmitted,
		MatchStatus: pgtype.Text{String: MatchStatusPending, Valid: true},
	}

	matchSvc := &mockMatchingSvc{
		materialResult: &matching.MatchResult{
			Matched: false,
			Discrepancies: []matching.Discrepancy{
				{Field: "invoice_value", ExpectedValue: 1000.00, InvoicedValue: 5000.00},
			},
		},
	}

	svc := NewService(repo, matchSvc)

	result, err := svc.TriggerMatch(context.Background(), invoiceID, TriggerMatchInput{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Matched {
		t.Error("expected match to fail")
	}
	if result.MatchStatus != MatchStatusDiscrepancy {
		t.Errorf("expected match status %s, got %s", MatchStatusDiscrepancy, result.MatchStatus)
	}
	if result.InvoiceStatus != StatusOnHold {
		t.Errorf("expected invoice status %s, got %s", StatusOnHold, result.InvoiceStatus)
	}
	if len(result.Discrepancies) == 0 {
		t.Error("expected discrepancies to be reported")
	}
}

func TestTriggerMatch_ServicePasses(t *testing.T) {
	contractID := uuid.New()
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:          invoiceID,
		ContractID:  pgtype.UUID{Bytes: contractID, Valid: true},
		Value:       makeNumeric(100000.00),
		Status:      StatusSubmitted,
		MatchStatus: pgtype.Text{String: MatchStatusPending, Valid: true},
	}

	matchSvc := &mockMatchingSvc{
		serviceResult: &matching.MatchResult{Matched: true},
	}

	svc := NewService(repo, matchSvc)

	result, err := svc.TriggerMatch(context.Background(), invoiceID, TriggerMatchInput{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Matched {
		t.Error("expected match to pass")
	}
	if result.InvoiceStatus != StatusPendingVerification {
		t.Errorf("expected invoice status %s, got %s", StatusPendingVerification, result.InvoiceStatus)
	}
}

func TestVerifyInvoice_Success(t *testing.T) {
	invoiceID := uuid.New()
	verifierID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:          invoiceID,
		Status:      StatusPendingVerification,
		MatchStatus: pgtype.Text{String: MatchStatusMatched, Valid: true},
	}

	svc := NewService(repo, &mockMatchingSvc{})

	result, err := svc.VerifyInvoice(context.Background(), invoiceID, verifierID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != StatusVerified {
		t.Errorf("expected status %s, got %s", StatusVerified, result.Status)
	}
}

func TestVerifyInvoice_WrongStatus(t *testing.T) {
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:     invoiceID,
		Status: StatusSubmitted, // Not pending_verification
	}

	svc := NewService(repo, &mockMatchingSvc{})

	_, err := svc.VerifyInvoice(context.Background(), invoiceID, uuid.New())
	if err == nil {
		t.Fatal("expected error for wrong status")
	}
	if err != ErrNotPendingVerify {
		t.Errorf("expected ErrNotPendingVerify, got %v", err)
	}
}

func TestUpdatePaymentStatus_VerifiedToApproved(t *testing.T) {
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:     invoiceID,
		Status: StatusVerified,
	}

	svc := NewService(repo, &mockMatchingSvc{})

	result, err := svc.UpdatePaymentStatus(context.Background(), invoiceID, UpdatePaymentStatusInput{
		Status: StatusApprovedForPayment,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != StatusApprovedForPayment {
		t.Errorf("expected status %s, got %s", StatusApprovedForPayment, result.Status)
	}
}

func TestUpdatePaymentStatus_ApprovedToPaid(t *testing.T) {
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:     invoiceID,
		Status: StatusApprovedForPayment,
	}

	svc := NewService(repo, &mockMatchingSvc{})

	result, err := svc.UpdatePaymentStatus(context.Background(), invoiceID, UpdatePaymentStatusInput{
		Status: StatusPaid,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != StatusPaid {
		t.Errorf("expected status %s, got %s", StatusPaid, result.Status)
	}
}

func TestUpdatePaymentStatus_InvalidTransition(t *testing.T) {
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:     invoiceID,
		Status: StatusSubmitted, // Cannot go directly to paid
	}

	svc := NewService(repo, &mockMatchingSvc{})

	_, err := svc.UpdatePaymentStatus(context.Background(), invoiceID, UpdatePaymentStatusInput{
		Status: StatusPaid,
	})
	if err == nil {
		t.Fatal("expected error for invalid transition")
	}
}

func TestUpdatePaymentStatus_RejectFromVerified(t *testing.T) {
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:     invoiceID,
		Status: StatusVerified,
	}

	svc := NewService(repo, &mockMatchingSvc{})

	result, err := svc.UpdatePaymentStatus(context.Background(), invoiceID, UpdatePaymentStatusInput{
		Status: StatusRejected,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != StatusRejected {
		t.Errorf("expected status %s, got %s", StatusRejected, result.Status)
	}
}

func TestUpdatePaymentStatus_CannotRejectPaid(t *testing.T) {
	invoiceID := uuid.New()

	repo := newMockRepo()
	repo.invoices[invoiceID] = db.Invoice{
		ID:     invoiceID,
		Status: StatusPaid,
	}

	svc := NewService(repo, &mockMatchingSvc{})

	_, err := svc.UpdatePaymentStatus(context.Background(), invoiceID, UpdatePaymentStatusInput{
		Status: StatusRejected,
	})
	if err == nil {
		t.Fatal("expected error: cannot reject a paid invoice")
	}
}
