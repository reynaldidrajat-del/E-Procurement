package delivery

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
	grns               map[uuid.UUID]db.Grn
	grnLineItems       map[uuid.UUID][]db.GrnLineItem
	progressClaims     map[uuid.UUID]db.ProgressClaim
	poLineItems        map[uuid.UUID]db.PoLineItem
	purchaseOrders     map[uuid.UUID]db.PurchaseOrder
	contracts          map[uuid.UUID]db.Contract
	cumulativeQty      map[uuid.UUID]float64
	cumulativeProgress map[uuid.UUID]float64
	grnSeq             int64
	claimSeq           int64
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		grns:               make(map[uuid.UUID]db.Grn),
		grnLineItems:       make(map[uuid.UUID][]db.GrnLineItem),
		progressClaims:     make(map[uuid.UUID]db.ProgressClaim),
		poLineItems:        make(map[uuid.UUID]db.PoLineItem),
		purchaseOrders:     make(map[uuid.UUID]db.PurchaseOrder),
		contracts:          make(map[uuid.UUID]db.Contract),
		cumulativeQty:      make(map[uuid.UUID]float64),
		cumulativeProgress: make(map[uuid.UUID]float64),
		grnSeq:             0,
		claimSeq:           0,
	}
}

func (m *mockRepository) CreateGRN(_ context.Context, arg db.CreateGRNParams) (db.Grn, error) {
	id := uuid.New()
	grn := db.Grn{
		ID:           id,
		GrnNumber:    arg.GrnNumber,
		PoID:         arg.PoID,
		VendorID:     arg.VendorID,
		ProjectID:    arg.ProjectID,
		ReceivedDate: arg.ReceivedDate,
		ReceiverID:   arg.ReceiverID,
		Notes:        arg.Notes,
		CreatedAt:    time.Now(),
	}
	m.grns[id] = grn
	return grn, nil
}

func (m *mockRepository) GetGRNByID(_ context.Context, id uuid.UUID) (db.Grn, error) {
	grn, ok := m.grns[id]
	if !ok {
		return db.Grn{}, pgx.ErrNoRows
	}
	return grn, nil
}

func (m *mockRepository) GetGRNByNumber(_ context.Context, arg db.GetGRNByNumberParams) (db.Grn, error) {
	for _, grn := range m.grns {
		if grn.ProjectID == arg.ProjectID && grn.GrnNumber == arg.GrnNumber {
			return grn, nil
		}
	}
	return db.Grn{}, pgx.ErrNoRows
}

func (m *mockRepository) ListGRNs(_ context.Context, _ int32, _ int32) ([]db.Grn, error) {
	result := make([]db.Grn, 0, len(m.grns))
	for _, grn := range m.grns {
		result = append(result, grn)
	}
	return result, nil
}

func (m *mockRepository) ListGRNsByPO(_ context.Context, poID uuid.UUID) ([]db.Grn, error) {
	var result []db.Grn
	for _, grn := range m.grns {
		if grn.PoID == poID {
			result = append(result, grn)
		}
	}
	return result, nil
}

func (m *mockRepository) ListGRNsByProject(_ context.Context, arg db.ListGRNsByProjectParams) ([]db.Grn, error) {
	return nil, nil
}

func (m *mockRepository) ListGRNsByVendor(_ context.Context, arg db.ListGRNsByVendorParams) ([]db.Grn, error) {
	return nil, nil
}

func (m *mockRepository) CreateGRNLineItem(_ context.Context, arg db.CreateGRNLineItemParams) (db.GrnLineItem, error) {
	id := uuid.New()
	item := db.GrnLineItem{
		ID:               id,
		GrnID:            arg.GrnID,
		PoLineItemID:     arg.PoLineItemID,
		OrderedQuantity:  arg.OrderedQuantity,
		ReceivedQuantity: arg.ReceivedQuantity,
		AcceptedQuantity: arg.AcceptedQuantity,
		RejectedQuantity: arg.RejectedQuantity,
		QualityStatus:    arg.QualityStatus,
		RejectionNote:    arg.RejectionNote,
		CreatedAt:        time.Now(),
	}
	m.grnLineItems[arg.GrnID] = append(m.grnLineItems[arg.GrnID], item)
	return item, nil
}

func (m *mockRepository) ListGRNLineItems(_ context.Context, grnID uuid.UUID) ([]db.GrnLineItem, error) {
	return m.grnLineItems[grnID], nil
}

func (m *mockRepository) GetGRNLineItemByID(_ context.Context, id uuid.UUID) (db.GrnLineItem, error) {
	return db.GrnLineItem{}, pgx.ErrNoRows
}

func (m *mockRepository) CreateProgressClaim(_ context.Context, arg db.CreateProgressClaimParams) (db.ProgressClaim, error) {
	id := uuid.New()
	claim := db.ProgressClaim{
		ID:                  id,
		ClaimNumber:         arg.ClaimNumber,
		ContractID:          arg.ContractID,
		PeriodStart:         arg.PeriodStart,
		PeriodEnd:           arg.PeriodEnd,
		ClaimedProgress:     arg.ClaimedProgress,
		PreviousCumulative:  arg.PreviousCumulative,
		CurrentProgress:     arg.CurrentProgress,
		CumulativeProgress:  arg.CumulativeProgress,
		RetentionPercentage: arg.RetentionPercentage,
		Deductions:          arg.Deductions,
		Status:              arg.Status,
		CreatedAt:           time.Now(),
	}
	m.progressClaims[id] = claim
	return claim, nil
}

func (m *mockRepository) GetProgressClaimByID(_ context.Context, id uuid.UUID) (db.ProgressClaim, error) {
	claim, ok := m.progressClaims[id]
	if !ok {
		return db.ProgressClaim{}, pgx.ErrNoRows
	}
	return claim, nil
}

func (m *mockRepository) GetProgressClaimByNumber(_ context.Context, arg db.GetProgressClaimByNumberParams) (db.ProgressClaim, error) {
	return db.ProgressClaim{}, pgx.ErrNoRows
}

func (m *mockRepository) ListProgressClaims(_ context.Context, _ int32, _ int32) ([]db.ProgressClaim, error) {
	result := make([]db.ProgressClaim, 0, len(m.progressClaims))
	for _, claim := range m.progressClaims {
		result = append(result, claim)
	}
	return result, nil
}

func (m *mockRepository) ListProgressClaimsByContract(_ context.Context, contractID uuid.UUID) ([]db.ProgressClaim, error) {
	var result []db.ProgressClaim
	for _, claim := range m.progressClaims {
		if claim.ContractID == contractID {
			result = append(result, claim)
		}
	}
	return result, nil
}

func (m *mockRepository) ListProgressClaimsByStatus(_ context.Context, arg db.ListProgressClaimsByStatusParams) ([]db.ProgressClaim, error) {
	return nil, nil
}

func (m *mockRepository) VerifyProgressClaim(_ context.Context, arg db.VerifyProgressClaimParams) error {
	claim, ok := m.progressClaims[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	claim.Status = ClaimStatusVerified
	claim.QsVerifiedBy = arg.QsVerifiedBy
	m.progressClaims[arg.ID] = claim
	return nil
}

func (m *mockRepository) ApproveProgressClaim(_ context.Context, arg db.ApproveProgressClaimParams) error {
	claim, ok := m.progressClaims[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	claim.Status = ClaimStatusApproved
	claim.ApprovedBy = arg.ApprovedBy
	m.progressClaims[arg.ID] = claim
	return nil
}

func (m *mockRepository) RejectProgressClaim(_ context.Context, id uuid.UUID) error {
	claim, ok := m.progressClaims[id]
	if !ok {
		return pgx.ErrNoRows
	}
	claim.Status = ClaimStatusRejected
	m.progressClaims[id] = claim
	return nil
}

func (m *mockRepository) GetPOLineItemByID(_ context.Context, id uuid.UUID) (db.PoLineItem, error) {
	item, ok := m.poLineItems[id]
	if !ok {
		return db.PoLineItem{}, pgx.ErrNoRows
	}
	return item, nil
}

func (m *mockRepository) ListPOLineItems(_ context.Context, poID uuid.UUID) ([]db.PoLineItem, error) {
	var result []db.PoLineItem
	for _, item := range m.poLineItems {
		if item.PoID == poID {
			result = append(result, item)
		}
	}
	return result, nil
}

func (m *mockRepository) GetCumulativeReceivedQuantity(_ context.Context, poLineItemID uuid.UUID) (float64, error) {
	return m.cumulativeQty[poLineItemID], nil
}

func (m *mockRepository) GetCumulativeProgress(_ context.Context, contractID uuid.UUID) (float64, error) {
	return m.cumulativeProgress[contractID], nil
}

func (m *mockRepository) GetNextGRNSequence(_ context.Context, _ uuid.UUID) (int64, error) {
	m.grnSeq++
	return m.grnSeq, nil
}

func (m *mockRepository) GetNextClaimSequence(_ context.Context, _ uuid.UUID) (int64, error) {
	m.claimSeq++
	return m.claimSeq, nil
}

func (m *mockRepository) GetPurchaseOrderByID(_ context.Context, id uuid.UUID) (db.PurchaseOrder, error) {
	po, ok := m.purchaseOrders[id]
	if !ok {
		return db.PurchaseOrder{}, pgx.ErrNoRows
	}
	return po, nil
}

func (m *mockRepository) GetContractByID(_ context.Context, id uuid.UUID) (db.Contract, error) {
	c, ok := m.contracts[id]
	if !ok {
		return db.Contract{}, pgx.ErrNoRows
	}
	return c, nil
}

// --- Test Helper ---

func setupTestService() (Service, *mockRepository) {
	repo := newMockRepo()
	svc := NewService(repo)
	return svc, repo
}

func makeNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

// --- Tests ---

func TestCreateGRN_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	poID := uuid.New()
	projectID := uuid.New()
	vendorID := uuid.New()
	poLineItemID := uuid.New()

	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:        poID,
		ProjectID: projectID,
		VendorID:  vendorID,
		Status:    "issued",
	}
	repo.poLineItems[poLineItemID] = db.PoLineItem{
		ID:       poLineItemID,
		PoID:     poID,
		Quantity: makeNumeric(100),
	}

	input := CreateGRNInput{
		POID:         poID.String(),
		ReceivedDate: "2025-06-01",
		LineItems: []GRNLineInput{
			{
				POLineItemID:     poLineItemID.String(),
				ReceivedQuantity: 50,
				AcceptedQuantity: 50,
				RejectedQuantity: 0,
				QualityStatus:    QualityAccepted,
			},
		},
	}

	grn, err := svc.CreateGRN(ctx, uuid.New(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if grn == nil {
		t.Fatal("expected GRN response, got nil")
	}
	if len(grn.LineItems) != 1 {
		t.Fatalf("expected 1 line item, got %d", len(grn.LineItems))
	}
}

func TestCreateGRN_CumulativeQtyExceeded(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	poID := uuid.New()
	projectID := uuid.New()
	vendorID := uuid.New()
	poLineItemID := uuid.New()

	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:        poID,
		ProjectID: projectID,
		VendorID:  vendorID,
		Status:    "issued",
	}
	repo.poLineItems[poLineItemID] = db.PoLineItem{
		ID:       poLineItemID,
		PoID:     poID,
		Quantity: makeNumeric(100),
	}
	// Already received 80 units
	repo.cumulativeQty[poLineItemID] = 80

	input := CreateGRNInput{
		POID:         poID.String(),
		ReceivedDate: "2025-06-01",
		LineItems: []GRNLineInput{
			{
				POLineItemID:     poLineItemID.String(),
				ReceivedQuantity: 30, // 80 + 30 = 110 > 100
				AcceptedQuantity: 30,
				RejectedQuantity: 0,
				QualityStatus:    QualityAccepted,
			},
		},
	}

	_, err := svc.CreateGRN(ctx, uuid.New(), input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrCumulativeQtyExceeded) {
		t.Fatalf("expected ErrCumulativeQtyExceeded, got %v", err)
	}
}

func TestCreateGRN_RejectionNoteRequired(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	poID := uuid.New()
	projectID := uuid.New()
	vendorID := uuid.New()
	poLineItemID := uuid.New()

	repo.purchaseOrders[poID] = db.PurchaseOrder{
		ID:        poID,
		ProjectID: projectID,
		VendorID:  vendorID,
	}
	repo.poLineItems[poLineItemID] = db.PoLineItem{
		ID:       poLineItemID,
		PoID:     poID,
		Quantity: makeNumeric(100),
	}

	input := CreateGRNInput{
		POID:         poID.String(),
		ReceivedDate: "2025-06-01",
		LineItems: []GRNLineInput{
			{
				POLineItemID:     poLineItemID.String(),
				ReceivedQuantity: 50,
				AcceptedQuantity: 40,
				RejectedQuantity: 10,
				QualityStatus:    QualityRejected,
				RejectionNote:    "short", // less than 10 chars
			},
		},
	}

	_, err := svc.CreateGRN(ctx, uuid.New(), input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrRejectionNoteRequired) {
		t.Fatalf("expected ErrRejectionNoteRequired, got %v", err)
	}
}

func TestCreateProgressClaim_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	contractID := uuid.New()
	repo.contracts[contractID] = db.Contract{
		ID:                  contractID,
		RetentionPercentage: makeNumeric(5),
		Status:              "active",
	}

	input := CreateProgressClaimInput{
		ContractID:          contractID.String(),
		PeriodStart:         "2025-06-01",
		PeriodEnd:           "2025-06-30",
		ClaimedProgress:     25.0,
		RetentionPercentage: 5.0,
	}

	claim, err := svc.CreateProgressClaim(ctx, uuid.New(), input)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if claim == nil {
		t.Fatal("expected claim response, got nil")
	}
	if claim.CumulativeProgress != 25.0 {
		t.Fatalf("expected cumulative 25.0, got %.2f", claim.CumulativeProgress)
	}
}

func TestCreateProgressClaim_CumulativeExceeds100(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	contractID := uuid.New()
	repo.contracts[contractID] = db.Contract{
		ID:                  contractID,
		RetentionPercentage: makeNumeric(5),
		Status:              "active",
	}
	// Already at 90% progress
	repo.cumulativeProgress[contractID] = 90.0

	input := CreateProgressClaimInput{
		ContractID:      contractID.String(),
		PeriodStart:     "2025-07-01",
		PeriodEnd:       "2025-07-31",
		ClaimedProgress: 15.0, // 90 + 15 = 105 > 100
	}

	_, err := svc.CreateProgressClaim(ctx, uuid.New(), input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrCumulativeProgressExceed) {
		t.Fatalf("expected ErrCumulativeProgressExceed, got %v", err)
	}
}

func TestVerifyProgressClaim_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	claimID := uuid.New()
	contractID := uuid.New()
	repo.progressClaims[claimID] = db.ProgressClaim{
		ID:         claimID,
		ContractID: contractID,
		Status:     ClaimStatusSubmitted,
	}

	verifierID := uuid.New()
	claim, err := svc.VerifyProgressClaim(ctx, claimID, verifierID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if claim.Status != ClaimStatusVerified {
		t.Fatalf("expected status %s, got %s", ClaimStatusVerified, claim.Status)
	}
}

func TestVerifyProgressClaim_WrongStatus(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	claimID := uuid.New()
	repo.progressClaims[claimID] = db.ProgressClaim{
		ID:     claimID,
		Status: ClaimStatusApproved, // already approved
	}

	_, err := svc.VerifyProgressClaim(ctx, claimID, uuid.New())
	if !errors.Is(err, ErrClaimNotSubmitted) {
		t.Fatalf("expected ErrClaimNotSubmitted, got %v", err)
	}
}

func TestApproveProgressClaim_Success(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	claimID := uuid.New()
	contractID := uuid.New()
	repo.progressClaims[claimID] = db.ProgressClaim{
		ID:         claimID,
		ContractID: contractID,
		Status:     ClaimStatusVerified,
	}

	approverID := uuid.New()
	claim, err := svc.ApproveProgressClaim(ctx, claimID, approverID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if claim.Status != ClaimStatusApproved {
		t.Fatalf("expected status %s, got %s", ClaimStatusApproved, claim.Status)
	}
}

func TestApproveProgressClaim_WrongStatus(t *testing.T) {
	svc, repo := setupTestService()
	ctx := context.Background()

	claimID := uuid.New()
	repo.progressClaims[claimID] = db.ProgressClaim{
		ID:     claimID,
		Status: ClaimStatusSubmitted, // not yet verified
	}

	_, err := svc.ApproveProgressClaim(ctx, claimID, uuid.New())
	if !errors.Is(err, ErrClaimNotVerified) {
		t.Fatalf("expected ErrClaimNotVerified, got %v", err)
	}
}
