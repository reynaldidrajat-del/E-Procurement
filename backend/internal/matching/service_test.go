package matching

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// mockRepo implements Repository for testing.
type mockRepo struct {
	grns           []db.Grn
	grnLineItems   map[uuid.UUID][]db.GrnLineItem
	poLineItems    []db.PoLineItem
	progressClaims []db.ProgressClaim
	contract       db.Contract
	invoices       []db.Invoice
}

func (m *mockRepo) ListGRNsByPO(_ context.Context, _ uuid.UUID) ([]db.Grn, error) {
	return m.grns, nil
}

func (m *mockRepo) ListGRNLineItems(_ context.Context, grnID uuid.UUID) ([]db.GrnLineItem, error) {
	return m.grnLineItems[grnID], nil
}

func (m *mockRepo) ListPOLineItems(_ context.Context, _ uuid.UUID) ([]db.PoLineItem, error) {
	return m.poLineItems, nil
}

func (m *mockRepo) GetPOLineItemByID(_ context.Context, id uuid.UUID) (db.PoLineItem, error) {
	for _, item := range m.poLineItems {
		if item.ID == id {
			return item, nil
		}
	}
	return db.PoLineItem{}, nil
}

func (m *mockRepo) ListProgressClaimsByContract(_ context.Context, _ uuid.UUID) ([]db.ProgressClaim, error) {
	return m.progressClaims, nil
}

func (m *mockRepo) GetContractByID(_ context.Context, _ uuid.UUID) (db.Contract, error) {
	return m.contract, nil
}

func (m *mockRepo) ListInvoicesByContract(_ context.Context, _ pgtype.UUID) ([]db.Invoice, error) {
	return m.invoices, nil
}

func makeNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func TestMatchMaterialInvoice_Passes(t *testing.T) {
	poLineID := uuid.New()
	grnID := uuid.New()

	repo := &mockRepo{
		poLineItems: []db.PoLineItem{
			{ID: poLineID, UnitPrice: makeNumeric(100.00), Quantity: makeNumeric(10)},
		},
		grnLineItems: map[uuid.UUID][]db.GrnLineItem{
			grnID: {
				{ID: uuid.New(), GrnID: grnID, PoLineItemID: poLineID, AcceptedQuantity: makeNumeric(10)},
			},
		},
	}

	svc := NewService(repo, DefaultConfig())
	result, err := svc.MatchMaterialInvoice(context.Background(), uuid.New(), 1000.00, uuid.New(), []uuid.UUID{grnID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Matched {
		t.Errorf("expected match to pass, got discrepancies: %+v", result.Discrepancies)
	}
}

func TestMatchMaterialInvoice_FailsOverValue(t *testing.T) {
	poLineID := uuid.New()
	grnID := uuid.New()

	repo := &mockRepo{
		poLineItems: []db.PoLineItem{
			{ID: poLineID, UnitPrice: makeNumeric(100.00), Quantity: makeNumeric(10)},
		},
		grnLineItems: map[uuid.UUID][]db.GrnLineItem{
			grnID: {
				{ID: uuid.New(), GrnID: grnID, PoLineItemID: poLineID, AcceptedQuantity: makeNumeric(5)},
			},
		},
	}

	svc := NewService(repo, DefaultConfig())
	// Invoice value 600 exceeds 5 * 100 = 500
	result, err := svc.MatchMaterialInvoice(context.Background(), uuid.New(), 600.00, uuid.New(), []uuid.UUID{grnID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Matched {
		t.Error("expected match to fail due to over-invoicing")
	}
	if len(result.Discrepancies) == 0 {
		t.Error("expected at least one discrepancy")
	}
}

func TestMatchMaterialInvoice_WithTolerance(t *testing.T) {
	poLineID := uuid.New()
	grnID := uuid.New()

	repo := &mockRepo{
		poLineItems: []db.PoLineItem{
			{ID: poLineID, UnitPrice: makeNumeric(100.00), Quantity: makeNumeric(10)},
		},
		grnLineItems: map[uuid.UUID][]db.GrnLineItem{
			grnID: {
				{ID: uuid.New(), GrnID: grnID, PoLineItemID: poLineID, AcceptedQuantity: makeNumeric(5)},
			},
		},
	}

	// 5% price tolerance: max allowed = 500 * 1.05 = 525
	cfg := Config{QuantityTolerancePct: 0, PriceTolerancePct: 5}
	svc := NewService(repo, cfg)

	// Invoice value 520 is within tolerance
	result, err := svc.MatchMaterialInvoice(context.Background(), uuid.New(), 520.00, uuid.New(), []uuid.UUID{grnID})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Matched {
		t.Errorf("expected match to pass with tolerance, got discrepancies: %+v", result.Discrepancies)
	}
}

func TestMatchServiceInvoice_Passes(t *testing.T) {
	contractID := uuid.New()
	invoiceID := uuid.New()

	repo := &mockRepo{
		contract: db.Contract{
			ID:           contractID,
			CurrentValue: makeNumeric(1000000.00),
		},
		progressClaims: []db.ProgressClaim{
			{ID: uuid.New(), ContractID: contractID, CumulativeProgress: makeNumeric(50.00), Status: "approved"},
		},
		invoices: []db.Invoice{
			// Previously invoiced 200,000
			{ID: uuid.New(), Value: makeNumeric(200000.00), Status: "verified"},
		},
	}

	svc := NewService(repo, DefaultConfig())
	// Max allowed = 50% of 1,000,000 - 200,000 = 300,000
	result, err := svc.MatchServiceInvoice(context.Background(), invoiceID, 250000.00, contractID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Matched {
		t.Errorf("expected match to pass, got discrepancies: %+v", result.Discrepancies)
	}
}

func TestMatchServiceInvoice_FailsOverProgress(t *testing.T) {
	contractID := uuid.New()
	invoiceID := uuid.New()

	repo := &mockRepo{
		contract: db.Contract{
			ID:           contractID,
			CurrentValue: makeNumeric(1000000.00),
		},
		progressClaims: []db.ProgressClaim{
			{ID: uuid.New(), ContractID: contractID, CumulativeProgress: makeNumeric(30.00), Status: "approved"},
		},
		invoices: []db.Invoice{
			{ID: uuid.New(), Value: makeNumeric(200000.00), Status: "verified"},
		},
	}

	svc := NewService(repo, DefaultConfig())
	// Max allowed = 30% of 1,000,000 - 200,000 = 100,000
	// Invoicing 150,000 should fail
	result, err := svc.MatchServiceInvoice(context.Background(), invoiceID, 150000.00, contractID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Matched {
		t.Error("expected match to fail due to over-invoicing against progress")
	}
	if len(result.Discrepancies) == 0 {
		t.Error("expected at least one discrepancy")
	}
}


