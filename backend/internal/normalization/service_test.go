package normalization

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepository struct {
	rfqs        map[uuid.UUID]db.Rfq
	bids        map[uuid.UUID]db.Bid
	vendors     map[uuid.UUID]db.Vendor
	adjustments []db.NormalizationAdjustment
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		rfqs:    make(map[uuid.UUID]db.Rfq),
		bids:    make(map[uuid.UUID]db.Bid),
		vendors: make(map[uuid.UUID]db.Vendor),
	}
}

func (m *mockRepository) GetRFQByID(_ context.Context, id uuid.UUID) (db.Rfq, error) {
	rfq, ok := m.rfqs[id]
	if !ok {
		return db.Rfq{}, pgx.ErrNoRows
	}
	return rfq, nil
}

func (m *mockRepository) GetBidByID(_ context.Context, id uuid.UUID) (db.Bid, error) {
	bid, ok := m.bids[id]
	if !ok {
		return db.Bid{}, pgx.ErrNoRows
	}
	return bid, nil
}

func (m *mockRepository) ListSubmittedBidsByRFQ(_ context.Context, rfqID uuid.UUID) ([]db.Bid, error) {
	var result []db.Bid
	for _, bid := range m.bids {
		if bid.RfqID == rfqID && bid.Status == "submitted" {
			result = append(result, bid)
		}
	}
	return result, nil
}

func (m *mockRepository) GetVendorByID(_ context.Context, id uuid.UUID) (db.Vendor, error) {
	vendor, ok := m.vendors[id]
	if !ok {
		return db.Vendor{}, pgx.ErrNoRows
	}
	return vendor, nil
}

func (m *mockRepository) CreateNormalizationAdjustment(_ context.Context, arg db.CreateNormalizationAdjustmentParams) (db.NormalizationAdjustment, error) {
	adj := db.NormalizationAdjustment{
		ID:            uuid.New(),
		RfqID:         arg.RfqID,
		BidID:         arg.BidID,
		Category:      arg.Category,
		Description:   arg.Description,
		Amount:        arg.Amount,
		Justification: arg.Justification,
		CreatedBy:     arg.CreatedBy,
		CreatedAt:     time.Now(),
	}
	m.adjustments = append(m.adjustments, adj)
	return adj, nil
}

func (m *mockRepository) ListNormalizationAdjustmentsByBid(_ context.Context, rfqID, bidID uuid.UUID) ([]db.NormalizationAdjustment, error) {
	var result []db.NormalizationAdjustment
	for _, adj := range m.adjustments {
		if adj.RfqID == rfqID && adj.BidID == bidID {
			result = append(result, adj)
		}
	}
	return result, nil
}

func (m *mockRepository) ListNormalizationAdjustmentsByRFQ(_ context.Context, rfqID uuid.UUID) ([]db.NormalizationAdjustment, error) {
	var result []db.NormalizationAdjustment
	for _, adj := range m.adjustments {
		if adj.RfqID == rfqID {
			result = append(result, adj)
		}
	}
	return result, nil
}

func (m *mockRepository) GetNormalizationAdjustmentByID(_ context.Context, id uuid.UUID) (db.NormalizationAdjustment, error) {
	for _, adj := range m.adjustments {
		if adj.ID == id {
			return adj, nil
		}
	}
	return db.NormalizationAdjustment{}, pgx.ErrNoRows
}

func (m *mockRepository) DeleteNormalizationAdjustment(_ context.Context, id uuid.UUID) error {
	for i, adj := range m.adjustments {
		if adj.ID == id {
			m.adjustments = append(m.adjustments[:i], m.adjustments[i+1:]...)
			return nil
		}
	}
	return nil
}

func (m *mockRepository) SumNormalizationAdjustments(_ context.Context, rfqID, bidID uuid.UUID) (float64, error) {
	var sum float64
	for _, adj := range m.adjustments {
		if adj.RfqID == rfqID && adj.BidID == bidID {
			sum += numericToFloat64(adj.Amount)
		}
	}
	return sum, nil
}

// --- Helper to create pgtype.Numeric from float ---

func makeNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%f", f))
	return n
}

// --- Tests ---

func TestGetChecklist_Success(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}

	svc := NewService(repo)
	result, err := svc.GetChecklist(context.Background(), rfqID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.RfqID != rfqID {
		t.Errorf("expected rfq_id %s, got %s", rfqID, result.RfqID)
	}

	if len(result.Categories) != 6 {
		t.Errorf("expected 6 categories, got %d", len(result.Categories))
	}

	// Verify all expected categories are present
	expectedCategories := map[string]bool{
		"missing_delivery_costs":     false,
		"installation":               false,
		"payment_term_differences":   false,
		"lead_time_variations":       false,
		"alternative_specifications": false,
		"missing_warranty":           false,
	}
	for _, cat := range result.Categories {
		if _, ok := expectedCategories[cat.Category]; !ok {
			t.Errorf("unexpected category: %s", cat.Category)
		}
		expectedCategories[cat.Category] = true
	}
	for cat, found := range expectedCategories {
		if !found {
			t.Errorf("missing expected category: %s", cat)
		}
	}
}

func TestGetChecklist_RFQNotFound(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	_, err := svc.GetChecklist(context.Background(), uuid.New())
	if !errors.Is(err, ErrRFQNotFound) {
		t.Errorf("expected ErrRFQNotFound, got %v", err)
	}
}

func TestAddAdjustment_Success(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID := uuid.New()
	vendorID := uuid.New()
	userID := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID, Status: "submitted"}
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, VendorName: "Test Vendor"}

	svc := NewService(repo)

	input := AddAdjustmentInput{
		BidID:         bidID.String(),
		Category:      "missing_delivery_costs",
		Description:   "Delivery to site not included",
		Amount:        5000000.50,
		Justification: "Vendor did not include delivery costs in their quotation, estimated based on market rates",
	}

	result, err := svc.AddAdjustment(context.Background(), rfqID, userID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.RfqID != rfqID {
		t.Errorf("expected rfq_id %s, got %s", rfqID, result.RfqID)
	}
	if result.BidID != bidID {
		t.Errorf("expected bid_id %s, got %s", bidID, result.BidID)
	}
	if result.Category != "missing_delivery_costs" {
		t.Errorf("expected category missing_delivery_costs, got %s", result.Category)
	}
	if result.CreatedBy != userID {
		t.Errorf("expected created_by %s, got %s", userID, result.CreatedBy)
	}
}

func TestAddAdjustment_RFQNotFound(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	input := AddAdjustmentInput{
		BidID:         uuid.New().String(),
		Category:      "installation",
		Description:   "Test",
		Amount:        1000,
		Justification: "This is a valid justification text",
	}

	_, err := svc.AddAdjustment(context.Background(), uuid.New(), uuid.New(), input)
	if !errors.Is(err, ErrRFQNotFound) {
		t.Errorf("expected ErrRFQNotFound, got %v", err)
	}
}

func TestAddAdjustment_BidNotFound(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}

	svc := NewService(repo)

	input := AddAdjustmentInput{
		BidID:         uuid.New().String(),
		Category:      "installation",
		Description:   "Test",
		Amount:        1000,
		Justification: "This is a valid justification text",
	}

	_, err := svc.AddAdjustment(context.Background(), rfqID, uuid.New(), input)
	if !errors.Is(err, ErrBidNotFound) {
		t.Errorf("expected ErrBidNotFound, got %v", err)
	}
}

func TestAddAdjustment_BidNotInRFQ(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	otherRfqID := uuid.New()
	bidID := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: otherRfqID, Status: "submitted"}

	svc := NewService(repo)

	input := AddAdjustmentInput{
		BidID:         bidID.String(),
		Category:      "installation",
		Description:   "Test",
		Amount:        1000,
		Justification: "This is a valid justification text",
	}

	_, err := svc.AddAdjustment(context.Background(), rfqID, uuid.New(), input)
	if !errors.Is(err, ErrBidNotInRFQ) {
		t.Errorf("expected ErrBidNotInRFQ, got %v", err)
	}
}

func TestAddAdjustment_InvalidCategory(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, Status: "submitted"}

	svc := NewService(repo)

	input := AddAdjustmentInput{
		BidID:         bidID.String(),
		Category:      "invalid_category",
		Description:   "Test",
		Amount:        1000,
		Justification: "This is a valid justification text",
	}

	_, err := svc.AddAdjustment(context.Background(), rfqID, uuid.New(), input)
	if !errors.Is(err, ErrInvalidCategory) {
		t.Errorf("expected ErrInvalidCategory, got %v", err)
	}
}

func TestAddAdjustment_JustificationTooShort(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, Status: "submitted"}

	svc := NewService(repo)

	input := AddAdjustmentInput{
		BidID:         bidID.String(),
		Category:      "installation",
		Description:   "Test",
		Amount:        1000,
		Justification: "short",
	}

	_, err := svc.AddAdjustment(context.Background(), rfqID, uuid.New(), input)
	if !errors.Is(err, ErrJustificationTooShort) {
		t.Errorf("expected ErrJustificationTooShort, got %v", err)
	}
}

func TestAddAdjustment_NegativeAmount(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID := uuid.New()
	vendorID := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID, Status: "submitted"}
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, VendorName: "Test Vendor"}

	svc := NewService(repo)

	// Negative amounts are allowed (e.g., credit for alternative spec)
	input := AddAdjustmentInput{
		BidID:         bidID.String(),
		Category:      "alternative_specifications",
		Description:   "Credit for cheaper alternative material",
		Amount:        -500000,
		Justification: "Vendor offers cheaper alternative that meets spec requirements",
	}

	result, err := svc.AddAdjustment(context.Background(), rfqID, uuid.New(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Amount != -500000 {
		t.Errorf("expected amount -500000, got %f", result.Amount)
	}
}

func TestGetSummary_Success(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID1 := uuid.New()
	bidID2 := uuid.New()
	vendorID1 := uuid.New()
	vendorID2 := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID1] = db.Bid{
		ID:         bidID1,
		RfqID:      rfqID,
		VendorID:   vendorID1,
		Status:     "submitted",
		TotalPrice: makeNumeric(100000000),
	}
	repo.bids[bidID2] = db.Bid{
		ID:         bidID2,
		RfqID:      rfqID,
		VendorID:   vendorID2,
		Status:     "submitted",
		TotalPrice: makeNumeric(95000000),
	}
	repo.vendors[vendorID1] = db.Vendor{ID: vendorID1, VendorName: "Vendor A"}
	repo.vendors[vendorID2] = db.Vendor{ID: vendorID2, VendorName: "Vendor B"}

	// Add adjustments for bid 1
	repo.adjustments = []db.NormalizationAdjustment{
		{
			ID:            uuid.New(),
			RfqID:         rfqID,
			BidID:         bidID1,
			Category:      "missing_delivery_costs",
			Description:   "Delivery costs",
			Amount:        makeNumeric(5000000),
			Justification: "Delivery not included in quotation",
			CreatedBy:     uuid.New(),
			CreatedAt:     time.Now(),
		},
		{
			ID:            uuid.New(),
			RfqID:         rfqID,
			BidID:         bidID1,
			Category:      "missing_warranty",
			Description:   "Warranty costs",
			Amount:        makeNumeric(2000000),
			Justification: "Warranty not included in quotation",
			CreatedBy:     uuid.New(),
			CreatedAt:     time.Now(),
		},
	}

	svc := NewService(repo)
	result, err := svc.GetSummary(context.Background(), rfqID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.RfqID != rfqID {
		t.Errorf("expected rfq_id %s, got %s", rfqID, result.RfqID)
	}

	if len(result.Vendors) != 2 {
		t.Fatalf("expected 2 vendors, got %d", len(result.Vendors))
	}

	// Find vendor 1 in results
	var vendor1Found bool
	for _, v := range result.Vendors {
		if v.BidID == bidID1 {
			vendor1Found = true
			if v.OriginalPrice != 100000000 {
				t.Errorf("expected original price 100000000, got %f", v.OriginalPrice)
			}
			if v.AdjustmentsSum != 7000000 {
				t.Errorf("expected adjustments sum 7000000, got %f", v.AdjustmentsSum)
			}
			// Normalized = 100000000 + 7000000 = 107000000
			if v.NormalizedPrice != 107000000 {
				t.Errorf("expected normalized price 107000000, got %f", v.NormalizedPrice)
			}
			if v.AdjustmentCount != 2 {
				t.Errorf("expected 2 adjustments, got %d", v.AdjustmentCount)
			}
		}
	}
	if !vendor1Found {
		t.Error("vendor 1 not found in results")
	}
}

func TestGetSummary_RFQNotFound(t *testing.T) {
	repo := newMockRepository()
	svc := NewService(repo)

	_, err := svc.GetSummary(context.Background(), uuid.New())
	if !errors.Is(err, ErrRFQNotFound) {
		t.Errorf("expected ErrRFQNotFound, got %v", err)
	}
}

func TestGetSummary_NoBids(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}

	svc := NewService(repo)

	_, err := svc.GetSummary(context.Background(), rfqID)
	if !errors.Is(err, ErrNoBidsFound) {
		t.Errorf("expected ErrNoBidsFound, got %v", err)
	}
}

func TestGetSummary_NoAdjustments(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID := uuid.New()
	vendorID := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{
		ID:         bidID,
		RfqID:      rfqID,
		VendorID:   vendorID,
		Status:     "submitted",
		TotalPrice: makeNumeric(50000000),
	}
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, VendorName: "Vendor X"}

	svc := NewService(repo)
	result, err := svc.GetSummary(context.Background(), rfqID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(result.Vendors) != 1 {
		t.Fatalf("expected 1 vendor, got %d", len(result.Vendors))
	}

	v := result.Vendors[0]
	// With no adjustments, normalized price should equal original
	if v.NormalizedPrice != 50000000 {
		t.Errorf("expected normalized price 50000000, got %f", v.NormalizedPrice)
	}
	if v.AdjustmentsSum != 0 {
		t.Errorf("expected adjustments sum 0, got %f", v.AdjustmentsSum)
	}
	if v.AdjustmentCount != 0 {
		t.Errorf("expected 0 adjustments, got %d", v.AdjustmentCount)
	}
}

func TestNormalizedPrice_RoundedTo2Decimals(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID := uuid.New()
	vendorID := uuid.New()

	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{
		ID:         bidID,
		RfqID:      rfqID,
		VendorID:   vendorID,
		Status:     "submitted",
		TotalPrice: makeNumeric(100.555),
	}
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, VendorName: "Vendor Y"}

	// Add adjustment that creates a value needing rounding
	repo.adjustments = []db.NormalizationAdjustment{
		{
			ID:            uuid.New(),
			RfqID:         rfqID,
			BidID:         bidID,
			Category:      "installation",
			Description:   "Installation costs",
			Amount:        makeNumeric(50.333),
			Justification: "Installation not included",
			CreatedBy:     uuid.New(),
			CreatedAt:     time.Now(),
		},
	}

	svc := NewService(repo)
	result, err := svc.GetSummary(context.Background(), rfqID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	v := result.Vendors[0]
	// 100.555 + 50.333 = 150.888, rounded to 2 decimals = 150.89
	expected := 150.89
	if v.NormalizedPrice != expected {
		t.Errorf("expected normalized price %f, got %f", expected, v.NormalizedPrice)
	}
}

func TestOriginalPriceNeverModified(t *testing.T) {
	repo := newMockRepository()
	rfqID := uuid.New()
	bidID := uuid.New()
	vendorID := uuid.New()

	originalPrice := 100000000.00
	repo.rfqs[rfqID] = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{
		ID:         bidID,
		RfqID:      rfqID,
		VendorID:   vendorID,
		Status:     "submitted",
		TotalPrice: makeNumeric(originalPrice),
	}
	repo.vendors[vendorID] = db.Vendor{ID: vendorID, VendorName: "Vendor Z"}

	svc := NewService(repo)

	// Add an adjustment
	input := AddAdjustmentInput{
		BidID:         bidID.String(),
		Category:      "missing_delivery_costs",
		Description:   "Delivery costs",
		Amount:        5000000,
		Justification: "Delivery not included in vendor quotation",
	}
	_, err := svc.AddAdjustment(context.Background(), rfqID, uuid.New(), input)
	if err != nil {
		t.Fatalf("unexpected error adding adjustment: %v", err)
	}

	// Get summary and verify original price is unchanged (Req 10.4)
	result, err := svc.GetSummary(context.Background(), rfqID)
	if err != nil {
		t.Fatalf("unexpected error getting summary: %v", err)
	}

	v := result.Vendors[0]
	if v.OriginalPrice != originalPrice {
		t.Errorf("original price was modified! expected %f, got %f", originalPrice, v.OriginalPrice)
	}

	// Verify the bid in the repository still has the original price
	bid, _ := repo.GetBidByID(context.Background(), bidID)
	bidPrice := numericToFloat64(bid.TotalPrice)
	if bidPrice != originalPrice {
		t.Errorf("bid total_price was modified in repository! expected %f, got %f", originalPrice, bidPrice)
	}
}
