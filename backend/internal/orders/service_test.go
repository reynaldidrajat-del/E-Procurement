package orders

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nicofx/e-procurement/backend/internal/budget"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepository struct {
	purchaseOrders map[uuid.UUID]db.PurchaseOrder
	lineItems      map[uuid.UUID][]db.PoLineItem
	poSequence     int64
	createPOErr    error
	getPOErr       error
	issueErr       error
	ackErr         error
	cancelErr      error
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		purchaseOrders: make(map[uuid.UUID]db.PurchaseOrder),
		lineItems:      make(map[uuid.UUID][]db.PoLineItem),
		poSequence:     1,
	}
}

func (m *mockRepository) CreatePurchaseOrder(_ context.Context, arg db.CreatePurchaseOrderParams) (db.PurchaseOrder, error) {
	if m.createPOErr != nil {
		return db.PurchaseOrder{}, m.createPOErr
	}
	po := db.PurchaseOrder{
		ID:                  uuid.New(),
		PoNumber:            arg.PoNumber,
		ProjectID:           arg.ProjectID,
		VendorID:            arg.VendorID,
		RfqID:               arg.RfqID,
		AwardReference:      arg.AwardReference,
		TotalValue:          arg.TotalValue,
		TaxAmount:           arg.TaxAmount,
		PaymentTerms:        arg.PaymentTerms,
		WarrantyMonths:      arg.WarrantyMonths,
		RetentionPercentage: arg.RetentionPercentage,
		Status:              arg.Status,
		BudgetLineID:        arg.BudgetLineID,
		CreatedBy:           arg.CreatedBy,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
	m.purchaseOrders[po.ID] = po
	return po, nil
}

func (m *mockRepository) GetPurchaseOrderByID(_ context.Context, id uuid.UUID) (db.PurchaseOrder, error) {
	if m.getPOErr != nil {
		return db.PurchaseOrder{}, m.getPOErr
	}
	po, ok := m.purchaseOrders[id]
	if !ok {
		return db.PurchaseOrder{}, pgx.ErrNoRows
	}
	return po, nil
}

func (m *mockRepository) GetPurchaseOrderByNumber(_ context.Context, poNumber string) (db.PurchaseOrder, error) {
	for _, po := range m.purchaseOrders {
		if po.PoNumber == poNumber {
			return po, nil
		}
	}
	return db.PurchaseOrder{}, pgx.ErrNoRows
}

func (m *mockRepository) IssuePurchaseOrder(_ context.Context, id uuid.UUID) error {
	if m.issueErr != nil {
		return m.issueErr
	}
	po, ok := m.purchaseOrders[id]
	if !ok {
		return pgx.ErrNoRows
	}
	po.Status = StatusIssued
	po.IssuedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	po.UpdatedAt = time.Now()
	m.purchaseOrders[id] = po
	return nil
}

func (m *mockRepository) AcknowledgePurchaseOrder(_ context.Context, id uuid.UUID) error {
	if m.ackErr != nil {
		return m.ackErr
	}
	po, ok := m.purchaseOrders[id]
	if !ok {
		return pgx.ErrNoRows
	}
	po.Status = StatusAcknowledged
	po.AcknowledgedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	po.UpdatedAt = time.Now()
	m.purchaseOrders[id] = po
	return nil
}

func (m *mockRepository) CancelPurchaseOrder(_ context.Context, arg db.CancelPurchaseOrderParams) error {
	if m.cancelErr != nil {
		return m.cancelErr
	}
	po, ok := m.purchaseOrders[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	po.Status = StatusCancelled
	po.CancellationReason = arg.CancellationReason
	po.UpdatedAt = time.Now()
	m.purchaseOrders[arg.ID] = po
	return nil
}

func (m *mockRepository) UpdatePurchaseOrderStatus(_ context.Context, id uuid.UUID, status string) error {
	po, ok := m.purchaseOrders[id]
	if !ok {
		return pgx.ErrNoRows
	}
	po.Status = status
	po.UpdatedAt = time.Now()
	m.purchaseOrders[id] = po
	return nil
}

func (m *mockRepository) ListPurchaseOrders(_ context.Context, limit, offset int32) ([]db.PurchaseOrder, error) {
	var result []db.PurchaseOrder
	for _, po := range m.purchaseOrders {
		result = append(result, po)
	}
	return result, nil
}

func (m *mockRepository) ListPurchaseOrdersByProject(_ context.Context, projectID uuid.UUID, limit, offset int32) ([]db.PurchaseOrder, error) {
	var result []db.PurchaseOrder
	for _, po := range m.purchaseOrders {
		if po.ProjectID == projectID {
			result = append(result, po)
		}
	}
	return result, nil
}

func (m *mockRepository) ListPurchaseOrdersByVendor(_ context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.PurchaseOrder, error) {
	var result []db.PurchaseOrder
	for _, po := range m.purchaseOrders {
		if po.VendorID == vendorID {
			result = append(result, po)
		}
	}
	return result, nil
}

func (m *mockRepository) ListPurchaseOrdersByStatus(_ context.Context, status string, limit, offset int32) ([]db.PurchaseOrder, error) {
	var result []db.PurchaseOrder
	for _, po := range m.purchaseOrders {
		if po.Status == status {
			result = append(result, po)
		}
	}
	return result, nil
}

func (m *mockRepository) CountPurchaseOrders(_ context.Context) (int64, error) {
	return int64(len(m.purchaseOrders)), nil
}

func (m *mockRepository) GetNextPOSequence(_ context.Context, year string) (int64, error) {
	seq := m.poSequence
	m.poSequence++
	return seq, nil
}

func (m *mockRepository) CreatePOLineItem(_ context.Context, arg db.CreatePOLineItemParams) (db.PoLineItem, error) {
	item := db.PoLineItem{
		ID:               uuid.New(),
		PoID:             arg.PoID,
		Description:      arg.Description,
		Quantity:         arg.Quantity,
		Unit:             arg.Unit,
		UnitPrice:        arg.UnitPrice,
		TaxRate:          arg.TaxRate,
		TotalPrice:       arg.TotalPrice,
		DeliveryDate:     arg.DeliveryDate,
		DeliveryLocation: arg.DeliveryLocation,
		SortOrder:        arg.SortOrder,
		CreatedAt:        time.Now(),
	}
	m.lineItems[arg.PoID] = append(m.lineItems[arg.PoID], item)
	return item, nil
}

func (m *mockRepository) ListPOLineItems(_ context.Context, poID uuid.UUID) ([]db.PoLineItem, error) {
	return m.lineItems[poID], nil
}

func (m *mockRepository) GetPOLineItemByID(_ context.Context, id uuid.UUID) (db.PoLineItem, error) {
	for _, items := range m.lineItems {
		for _, item := range items {
			if item.ID == id {
				return item, nil
			}
		}
	}
	return db.PoLineItem{}, pgx.ErrNoRows
}

func (m *mockRepository) ListIssuedPOsPendingAcknowledgment(_ context.Context) ([]db.PurchaseOrder, error) {
	var result []db.PurchaseOrder
	for _, po := range m.purchaseOrders {
		if po.Status == StatusIssued && po.IssuedAt.Valid {
			result = append(result, po)
		}
	}
	return result, nil
}

// --- Mock Budget Validator ---

type mockBudgetValidator struct {
	available       bool
	shortfall       float64
	addCostErr      error
	releaseCostErr  error
	addCostCalled   bool
	releaseCalled   bool
	lastAddAmount   float64
	lastReleaseAmt  float64
}

func (m *mockBudgetValidator) CheckBudgetAvailability(_ context.Context, _, _, _ uuid.UUID, amount float64) (*budget.CheckResult, error) {
	return &budget.CheckResult{
		Available:       m.available,
		BudgetLineID:    uuid.New(),
		ApprovedBudget:  1000000,
		CommittedCost:   100000,
		AvailableBudget: 900000,
		RequestedAmount: amount,
		Shortfall:       m.shortfall,
	}, nil
}

func (m *mockBudgetValidator) AddCommittedCost(_ context.Context, _ uuid.UUID, amount float64) error {
	m.addCostCalled = true
	m.lastAddAmount = amount
	return m.addCostErr
}

func (m *mockBudgetValidator) ReleaseCommittedCost(_ context.Context, _ uuid.UUID, amount float64) error {
	m.releaseCalled = true
	m.lastReleaseAmt = amount
	return m.releaseCostErr
}

// --- Tests ---

func TestCreatePO_Success(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	input := CreatePOInput{
		ProjectID:    uuid.New().String(),
		VendorID:     uuid.New().String(),
		BudgetLineID: uuid.New().String(),
		PaymentTerms: "Net 30",
		LineItems: []POLineInput{
			{
				Description: "Steel Rebar 12mm",
				Quantity:    100,
				Unit:        "ton",
				UnitPrice:   5000,
				TaxRate:     11,
			},
			{
				Description: "Concrete Mix",
				Quantity:    50,
				Unit:        "m3",
				UnitPrice:   1200,
				TaxRate:     11,
			},
		},
	}

	po, err := svc.CreatePO(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	// Verify PO number format
	if len(po.PONumber) == 0 {
		t.Error("expected PO number to be generated")
	}
	if po.PONumber[:3] != "PO-" {
		t.Errorf("expected PO number to start with 'PO-', got: %s", po.PONumber)
	}

	// Verify status is draft
	if po.Status != StatusDraft {
		t.Errorf("expected status 'draft', got: %s", po.Status)
	}

	// Verify total value calculation (100*5000 + 50*1200 = 560000, tax 11% = 61600, total = 621600)
	expectedTotal := (100*5000 + 50*1200) * 1.11
	if po.TotalValue < expectedTotal-1 || po.TotalValue > expectedTotal+1 {
		t.Errorf("expected total value ~%.2f, got: %.2f", expectedTotal, po.TotalValue)
	}

	// Verify budget committed cost was added
	if !budgetVal.addCostCalled {
		t.Error("expected AddCommittedCost to be called")
	}
	if budgetVal.lastAddAmount < expectedTotal-1 || budgetVal.lastAddAmount > expectedTotal+1 {
		t.Errorf("expected committed cost ~%.2f, got: %.2f", expectedTotal, budgetVal.lastAddAmount)
	}

	// Verify line items
	if len(po.LineItems) != 2 {
		t.Errorf("expected 2 line items, got: %d", len(po.LineItems))
	}
}

func TestCreatePO_InvalidProjectID(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	input := CreatePOInput{
		ProjectID:    "invalid-uuid",
		VendorID:     uuid.New().String(),
		BudgetLineID: uuid.New().String(),
		LineItems: []POLineInput{
			{Description: "Item", Quantity: 1, Unit: "pcs", UnitPrice: 100},
		},
	}

	_, err := svc.CreatePO(context.Background(), uuid.New(), input)
	if !errors.Is(err, ErrInvalidInput) {
		t.Errorf("expected ErrInvalidInput, got: %v", err)
	}
}

func TestCreatePO_BudgetAddFails(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{
		available:  true,
		addCostErr: errors.New("budget line locked"),
	}
	svc := NewService(repo, budgetVal)

	input := CreatePOInput{
		ProjectID:    uuid.New().String(),
		VendorID:     uuid.New().String(),
		BudgetLineID: uuid.New().String(),
		LineItems: []POLineInput{
			{Description: "Item", Quantity: 1, Unit: "pcs", UnitPrice: 100},
		},
	}

	_, err := svc.CreatePO(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error when budget add fails")
	}
}

func TestIssuePO_Success(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	// Create a draft PO directly in the repo
	poID := uuid.New()
	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:           poID,
		PoNumber:     "PO-2026-0001",
		ProjectID:    uuid.New(),
		VendorID:     uuid.New(),
		TotalValue:   float64ToNumeric(50000),
		TaxAmount:    float64ToNumeric(5500),
		Status:       StatusDraft,
		BudgetLineID: uuid.New(),
		CreatedBy:    uuid.New(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	po, err := svc.IssuePO(context.Background(), poID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if po.Status != StatusIssued {
		t.Errorf("expected status 'issued', got: %s", po.Status)
	}
	if po.IssuedAt == nil {
		t.Error("expected issued_at to be set")
	}
}

func TestIssuePO_NotDraft(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	poID := uuid.New()
	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:           poID,
		Status:       StatusIssued, // already issued
		TotalValue:   float64ToNumeric(50000),
		BudgetLineID: uuid.New(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err := svc.IssuePO(context.Background(), poID)
	if !errors.Is(err, ErrPONotIssuable) {
		t.Errorf("expected ErrPONotIssuable, got: %v", err)
	}
}

func TestIssuePO_NotFound(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	_, err := svc.IssuePO(context.Background(), uuid.New())
	if !errors.Is(err, ErrPONotFound) {
		t.Errorf("expected ErrPONotFound, got: %v", err)
	}
}

func TestAcknowledgePO_Success(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	poID := uuid.New()
	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:           poID,
		PoNumber:     "PO-2026-0001",
		Status:       StatusIssued,
		IssuedAt:     pgtype.Timestamptz{Time: time.Now(), Valid: true},
		TotalValue:   float64ToNumeric(50000),
		BudgetLineID: uuid.New(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	po, err := svc.AcknowledgePO(context.Background(), poID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if po.Status != StatusAcknowledged {
		t.Errorf("expected status 'acknowledged', got: %s", po.Status)
	}
	if po.AcknowledgedAt == nil {
		t.Error("expected acknowledged_at to be set")
	}
}

func TestAcknowledgePO_NotIssued(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	poID := uuid.New()
	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:           poID,
		Status:       StatusDraft, // not issued
		TotalValue:   float64ToNumeric(50000),
		BudgetLineID: uuid.New(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	_, err := svc.AcknowledgePO(context.Background(), poID)
	if !errors.Is(err, ErrPONotAcknowledgable) {
		t.Errorf("expected ErrPONotAcknowledgable, got: %v", err)
	}
}

func TestCancelPO_Success(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	poID := uuid.New()
	budgetLineID := uuid.New()
	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:           poID,
		PoNumber:     "PO-2026-0001",
		Status:       StatusIssued,
		TotalValue:   float64ToNumeric(50000),
		BudgetLineID: budgetLineID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	input := CancelPOInput{Reason: "Vendor unable to deliver on time, project scope changed"}

	po, err := svc.CancelPO(context.Background(), poID, input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if po.Status != StatusCancelled {
		t.Errorf("expected status 'cancelled', got: %s", po.Status)
	}

	// Verify committed cost was released (Req 12.8)
	if !budgetVal.releaseCalled {
		t.Error("expected ReleaseCommittedCost to be called")
	}
	if budgetVal.lastReleaseAmt != 50000 {
		t.Errorf("expected release amount 50000, got: %.2f", budgetVal.lastReleaseAmt)
	}
}

func TestCancelPO_ShortReason(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	poID := uuid.New()
	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:           poID,
		Status:       StatusDraft,
		TotalValue:   float64ToNumeric(50000),
		BudgetLineID: uuid.New(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	input := CancelPOInput{Reason: "short"} // less than 10 chars

	_, err := svc.CancelPO(context.Background(), poID, input)
	if !errors.Is(err, ErrCancellationReason) {
		t.Errorf("expected ErrCancellationReason, got: %v", err)
	}
}

func TestCancelPO_NotCancellable(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	poID := uuid.New()
	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:           poID,
		Status:       StatusClosed, // cannot cancel closed PO
		TotalValue:   float64ToNumeric(50000),
		BudgetLineID: uuid.New(),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	input := CancelPOInput{Reason: "Need to cancel this order due to project changes"}

	_, err := svc.CancelPO(context.Background(), poID, input)
	if !errors.Is(err, ErrPONotCancellable) {
		t.Errorf("expected ErrPONotCancellable, got: %v", err)
	}
}

func TestPOLifecycle_DraftToIssuedToAcknowledged(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	// Create PO
	input := CreatePOInput{
		ProjectID:    uuid.New().String(),
		VendorID:     uuid.New().String(),
		BudgetLineID: uuid.New().String(),
		LineItems: []POLineInput{
			{Description: "Item 1", Quantity: 10, Unit: "pcs", UnitPrice: 1000, TaxRate: 11},
		},
	}

	po, err := svc.CreatePO(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("CreatePO failed: %v", err)
	}
	if po.Status != StatusDraft {
		t.Fatalf("expected draft, got: %s", po.Status)
	}

	// Issue PO
	po, err = svc.IssuePO(context.Background(), po.ID)
	if err != nil {
		t.Fatalf("IssuePO failed: %v", err)
	}
	if po.Status != StatusIssued {
		t.Fatalf("expected issued, got: %s", po.Status)
	}

	// Acknowledge PO
	po, err = svc.AcknowledgePO(context.Background(), po.ID)
	if err != nil {
		t.Fatalf("AcknowledgePO failed: %v", err)
	}
	if po.Status != StatusAcknowledged {
		t.Fatalf("expected acknowledged, got: %s", po.Status)
	}
}

func TestPONumberFormat(t *testing.T) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := NewService(repo, budgetVal)

	input := CreatePOInput{
		ProjectID:    uuid.New().String(),
		VendorID:     uuid.New().String(),
		BudgetLineID: uuid.New().String(),
		LineItems: []POLineInput{
			{Description: "Item", Quantity: 1, Unit: "pcs", UnitPrice: 100},
		},
	}

	// Create multiple POs to verify sequential numbering
	po1, err := svc.CreatePO(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("CreatePO 1 failed: %v", err)
	}

	po2, err := svc.CreatePO(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("CreatePO 2 failed: %v", err)
	}

	year := time.Now().Format("2006")
	expected1 := "PO-" + year + "-0001"
	expected2 := "PO-" + year + "-0002"

	if po1.PONumber != expected1 {
		t.Errorf("expected PO number %s, got: %s", expected1, po1.PONumber)
	}
	if po2.PONumber != expected2 {
		t.Errorf("expected PO number %s, got: %s", expected2, po2.PONumber)
	}
}
