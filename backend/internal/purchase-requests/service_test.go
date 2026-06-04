package purchaserequests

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

// --- Mock Budget Validator ---

type mockBudgetValidator struct {
	available bool
	shortfall float64
	err       error
}

func (m *mockBudgetValidator) CheckBudgetAvailability(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID, amount float64) (*budget.CheckResult, error) {
	if m.err != nil {
		return nil, m.err
	}
	result := &budget.CheckResult{
		Available:       m.available,
		BudgetLineID:    uuid.New(),
		ApprovedBudget:  1000000,
		CommittedCost:   500000,
		AvailableBudget: 500000,
		RequestedAmount: amount,
		Shortfall:       m.shortfall,
	}
	if !m.available {
		result.AvailableBudget = amount - m.shortfall
	}
	return result, nil
}

func (m *mockBudgetValidator) AddCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error {
	return nil
}

func (m *mockBudgetValidator) ReleaseCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error {
	return nil
}

// --- Mock Repository ---

type mockRepository struct {
	purchaseRequests map[uuid.UUID]db.PurchaseRequest
	lineItems        map[uuid.UUID][]db.PrLineItem
	projects         map[uuid.UUID]db.Project
	wbs              map[uuid.UUID]db.Wb
	costCodes        map[uuid.UUID]db.CostCode
	budgetLines      map[string]db.BudgetLine
	planLinked       bool
	prSequence       int64
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		purchaseRequests: make(map[uuid.UUID]db.PurchaseRequest),
		lineItems:        make(map[uuid.UUID][]db.PrLineItem),
		projects:         make(map[uuid.UUID]db.Project),
		wbs:              make(map[uuid.UUID]db.Wb),
		costCodes:        make(map[uuid.UUID]db.CostCode),
		budgetLines:      make(map[string]db.BudgetLine),
		planLinked:       false,
		prSequence:       1,
	}
}

func (m *mockRepository) CreatePurchaseRequest(ctx context.Context, arg db.CreatePurchaseRequestParams) (db.PurchaseRequest, error) {
	pr := db.PurchaseRequest{
		ID:             uuid.New(),
		PrNumber:       arg.PrNumber,
		ProjectID:      arg.ProjectID,
		WbsID:          arg.WbsID,
		CostCodeID:     arg.CostCodeID,
		BudgetLineID:   arg.BudgetLineID,
		Title:          arg.Title,
		Description:    arg.Description,
		Priority:       arg.Priority,
		RequiredDate:   arg.RequiredDate,
		EstimatedValue: arg.EstimatedValue,
		Status:         arg.Status,
		CreatedBy:      arg.CreatedBy,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}
	m.purchaseRequests[pr.ID] = pr
	return pr, nil
}

func (m *mockRepository) GetPurchaseRequestByID(ctx context.Context, id uuid.UUID) (db.PurchaseRequest, error) {
	pr, ok := m.purchaseRequests[id]
	if !ok {
		return db.PurchaseRequest{}, errors.New("no rows in result set")
	}
	return pr, nil
}

func (m *mockRepository) ListPurchaseRequests(ctx context.Context, _ db.ListPurchaseRequestsParams) ([]db.PurchaseRequest, error) {
	result := make([]db.PurchaseRequest, 0, len(m.purchaseRequests))
	for _, pr := range m.purchaseRequests {
		result = append(result, pr)
	}
	return result, nil
}

func (m *mockRepository) ListPurchaseRequestsByProject(ctx context.Context, arg db.ListPurchaseRequestsByProjectParams) ([]db.PurchaseRequest, error) {
	var result []db.PurchaseRequest
	for _, pr := range m.purchaseRequests {
		if pr.ProjectID == arg.ProjectID {
			result = append(result, pr)
		}
	}
	return result, nil
}

func (m *mockRepository) ListPurchaseRequestsByStatus(ctx context.Context, arg db.ListPurchaseRequestsByStatusParams) ([]db.PurchaseRequest, error) {
	var result []db.PurchaseRequest
	for _, pr := range m.purchaseRequests {
		if pr.Status == arg.Status {
			result = append(result, pr)
		}
	}
	return result, nil
}

func (m *mockRepository) UpdatePurchaseRequestStatus(ctx context.Context, id uuid.UUID, status string) error {
	pr, ok := m.purchaseRequests[id]
	if !ok {
		return errors.New("not found")
	}
	pr.Status = status
	m.purchaseRequests[id] = pr
	return nil
}

func (m *mockRepository) SubmitPurchaseRequest(ctx context.Context, id uuid.UUID, submittedBy pgtype.UUID) error {
	pr, ok := m.purchaseRequests[id]
	if !ok {
		return errors.New("not found")
	}
	pr.Status = "submitted"
	pr.SubmittedBy = submittedBy
	pr.SubmittedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	m.purchaseRequests[id] = pr
	return nil
}

func (m *mockRepository) UpdateBudgetCheckResult(ctx context.Context, id uuid.UUID, passed pgtype.Bool) error {
	pr, ok := m.purchaseRequests[id]
	if !ok {
		return errors.New("not found")
	}
	pr.BudgetCheckPassed = passed
	pr.BudgetCheckAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	m.purchaseRequests[id] = pr
	return nil
}

func (m *mockRepository) UpdatePurchaseRequestEstimatedValue(ctx context.Context, id uuid.UUID, value pgtype.Numeric) error {
	pr, ok := m.purchaseRequests[id]
	if !ok {
		return errors.New("not found")
	}
	pr.EstimatedValue = value
	m.purchaseRequests[id] = pr
	return nil
}

func (m *mockRepository) ListApprovedPurchaseRequests(ctx context.Context, limit, offset int32) ([]db.PurchaseRequest, error) {
	var result []db.PurchaseRequest
	for _, pr := range m.purchaseRequests {
		if pr.Status == "approved" {
			result = append(result, pr)
		}
	}
	return result, nil
}

func (m *mockRepository) CountApprovedPurchaseRequests(ctx context.Context) (int64, error) {
	var count int64
	for _, pr := range m.purchaseRequests {
		if pr.Status == "approved" {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) GetNextPRSequence(ctx context.Context, year string) (int64, error) {
	seq := m.prSequence
	m.prSequence++
	return seq, nil
}

func (m *mockRepository) CreatePRLineItem(ctx context.Context, arg db.CreatePRLineItemParams) (db.PrLineItem, error) {
	item := db.PrLineItem{
		ID:                 uuid.New(),
		PrID:               arg.PrID,
		ItemCode:           arg.ItemCode,
		Description:        arg.Description,
		Specification:      arg.Specification,
		Quantity:           arg.Quantity,
		Unit:               arg.Unit,
		EstimatedUnitPrice: arg.EstimatedUnitPrice,
		EstimatedTotal:     arg.EstimatedTotal,
		SortOrder:          arg.SortOrder,
		CreatedAt:          time.Now(),
	}
	m.lineItems[arg.PrID] = append(m.lineItems[arg.PrID], item)
	return item, nil
}

func (m *mockRepository) ListPRLineItems(ctx context.Context, prID uuid.UUID) ([]db.PrLineItem, error) {
	return m.lineItems[prID], nil
}

func (m *mockRepository) CountPRLineItems(ctx context.Context, prID uuid.UUID) (int64, error) {
	return int64(len(m.lineItems[prID])), nil
}

func (m *mockRepository) GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return db.Project{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockRepository) GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error) {
	w, ok := m.wbs[id]
	if !ok {
		return db.Wb{}, pgx.ErrNoRows
	}
	return w, nil
}

func (m *mockRepository) GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error) {
	c, ok := m.costCodes[id]
	if !ok {
		return db.CostCode{}, pgx.ErrNoRows
	}
	return c, nil
}

func (m *mockRepository) GetBudgetLineByKeys(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (db.BudgetLine, error) {
	key := projectID.String() + wbsID.String() + costCodeID.String()
	bl, ok := m.budgetLines[key]
	if !ok {
		return db.BudgetLine{}, pgx.ErrNoRows
	}
	return bl, nil
}

func (m *mockRepository) CheckProcurementPlanLinkage(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (bool, error) {
	return m.planLinked, nil
}

// --- Test Helpers ---

func setupTestService() (*service, *mockRepository, *mockBudgetValidator) {
	repo := newMockRepository()
	budgetVal := &mockBudgetValidator{available: true}
	svc := &service{repo: repo, budgetValidator: budgetVal}
	return svc, repo, budgetVal
}

func setupTestData(repo *mockRepository) (projectID, wbsID, costCodeID, budgetLineID uuid.UUID) {
	projectID = uuid.New()
	wbsID = uuid.New()
	costCodeID = uuid.New()
	budgetLineID = uuid.New()

	repo.projects[projectID] = db.Project{
		ID:     projectID,
		Status: "active",
	}
	repo.wbs[wbsID] = db.Wb{
		ID:        wbsID,
		ProjectID: projectID,
	}
	repo.costCodes[costCodeID] = db.CostCode{
		ID:        costCodeID,
		ProjectID: projectID,
	}
	key := projectID.String() + wbsID.String() + costCodeID.String()
	repo.budgetLines[key] = db.BudgetLine{
		ID:         budgetLineID,
		ProjectID:  projectID,
		WbsID:      wbsID,
		CostCodeID: costCodeID,
	}
	return
}

// --- Tests ---

func TestCreatePR_Success(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	input := CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test Purchase Request",
		Priority:   "high",
	}

	pr, err := svc.CreatePR(context.Background(), userID, input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if pr == nil {
		t.Fatal("expected PR response, got nil")
	}
	if pr.Title != "Test Purchase Request" {
		t.Errorf("expected title 'Test Purchase Request', got '%s'", pr.Title)
	}
	if pr.Priority != "high" {
		t.Errorf("expected priority 'high', got '%s'", pr.Priority)
	}
	if pr.Status != "draft" {
		t.Errorf("expected status 'draft', got '%s'", pr.Status)
	}
	if pr.PRNumber == "" {
		t.Error("expected PR number to be generated")
	}
}

func TestCreatePR_ProjectNotFound(t *testing.T) {
	svc, repo, _ := setupTestService()
	setupTestData(repo)
	userID := uuid.New()

	input := CreatePRInput{
		ProjectID:  uuid.New().String(), // non-existent project
		WbsID:      uuid.New().String(),
		CostCodeID: uuid.New().String(),
		Title:      "Test",
	}

	_, err := svc.CreatePR(context.Background(), userID, input)
	if !errors.Is(err, ErrProjectNotFound) {
		t.Errorf("expected ErrProjectNotFound, got: %v", err)
	}
}

func TestCreatePR_ProjectNotActive(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	// Set project to inactive
	p := repo.projects[projectID]
	p.Status = "completed"
	repo.projects[projectID] = p
	userID := uuid.New()

	input := CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test",
	}

	_, err := svc.CreatePR(context.Background(), userID, input)
	if !errors.Is(err, ErrProjectNotActive) {
		t.Errorf("expected ErrProjectNotActive, got: %v", err)
	}
}

func TestAddLineItems_Success(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	// Create a PR first
	pr, err := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})
	if err != nil {
		t.Fatalf("failed to create PR: %v", err)
	}

	// Add line items
	input := AddLineItemsInput{
		Items: []LineItemInput{
			{
				Description:        "Cement Portland 50kg",
				Quantity:           100,
				Unit:               "bag",
				EstimatedUnitPrice: 75000,
			},
			{
				Description:        "Steel Rebar 12mm",
				Quantity:           500,
				Unit:               "kg",
				EstimatedUnitPrice: 15000,
			},
		},
	}

	items, err := svc.AddLineItems(context.Background(), pr.ID, input)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if len(items) != 2 {
		t.Errorf("expected 2 items, got %d", len(items))
	}
	if items[0].Description != "Cement Portland 50kg" {
		t.Errorf("expected description 'Cement Portland 50kg', got '%s'", items[0].Description)
	}
	// Check estimated total = quantity * unit price
	expectedTotal := 100.0 * 75000.0
	if items[0].EstimatedTotal != expectedTotal {
		t.Errorf("expected estimated total %.2f, got %.2f", expectedTotal, items[0].EstimatedTotal)
	}
}

func TestAddLineItems_PRNotDraft(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	// Change status to submitted
	repo.UpdatePurchaseRequestStatus(context.Background(), pr.ID, "submitted")

	input := AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Item", Quantity: 1, Unit: "pcs", EstimatedUnitPrice: 100},
		},
	}

	_, err := svc.AddLineItems(context.Background(), pr.ID, input)
	if !errors.Is(err, ErrPRNotDraft) {
		t.Errorf("expected ErrPRNotDraft, got: %v", err)
	}
}

func TestSubmitPR_BudgetInsufficient(t *testing.T) {
	svc, repo, budgetVal := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	// Set budget to insufficient
	budgetVal.available = false
	budgetVal.shortfall = 5000000

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	// Add a line item
	svc.AddLineItems(context.Background(), pr.ID, AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Expensive Item", Quantity: 100, Unit: "pcs", EstimatedUnitPrice: 100000},
		},
	})

	_, err := svc.SubmitPR(context.Background(), pr.ID, userID)
	if !errors.Is(err, ErrBudgetInsufficient) {
		t.Errorf("expected ErrBudgetInsufficient, got: %v", err)
	}
}

func TestSubmitPR_Success(t *testing.T) {
	svc, repo, budgetVal := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()
	budgetVal.available = true

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	// Add a line item
	svc.AddLineItems(context.Background(), pr.ID, AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Item", Quantity: 10, Unit: "pcs", EstimatedUnitPrice: 50000},
		},
	})

	result, err := svc.SubmitPR(context.Background(), pr.ID, userID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if !result.BudgetCheckPassed {
		t.Error("expected budget check to pass")
	}
	if result.PR.Status != "submitted" {
		t.Errorf("expected status 'submitted', got '%s'", result.PR.Status)
	}
}

func TestSubmitPR_RejectedNotSubmittable(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Rejected PR",
	})

	repo.UpdatePurchaseRequestStatus(context.Background(), pr.ID, "rejected")

	_, err := svc.SubmitPR(context.Background(), pr.ID, userID)
	if !errors.Is(err, ErrPRNotSubmittable) {
		t.Errorf("expected ErrPRNotSubmittable, got: %v", err)
	}
}

func TestSubmitPR_NoLineItems(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	_, err := svc.SubmitPR(context.Background(), pr.ID, userID)
	if !errors.Is(err, ErrNoLineItems) {
		t.Errorf("expected ErrNoLineItems, got: %v", err)
	}
}

func TestRejectPR_Success(t *testing.T) {
	svc, repo, budgetVal := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()
	budgetVal.available = true

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	// Submit the PR first
	svc.AddLineItems(context.Background(), pr.ID, AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Item", Quantity: 10, Unit: "pcs", EstimatedUnitPrice: 50000},
		},
	})
	svc.SubmitPR(context.Background(), pr.ID, userID)

	// Reject with valid remarks
	result, err := svc.RejectPR(context.Background(), pr.ID, RejectPRInput{
		Remarks: "Budget allocation needs to be revised for this quarter",
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result.Status != "rejected" {
		t.Errorf("expected status 'rejected', got '%s'", result.Status)
	}
}

func TestRejectPR_InvalidRemarks(t *testing.T) {
	svc, repo, budgetVal := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()
	budgetVal.available = true

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	svc.AddLineItems(context.Background(), pr.ID, AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Item", Quantity: 10, Unit: "pcs", EstimatedUnitPrice: 50000},
		},
	})
	svc.SubmitPR(context.Background(), pr.ID, userID)

	// Reject with too short remarks (< 10 chars)
	_, err := svc.RejectPR(context.Background(), pr.ID, RejectPRInput{
		Remarks: "short",
	})
	if !errors.Is(err, ErrInvalidRejectionRemarks) {
		t.Errorf("expected ErrInvalidRejectionRemarks, got: %v", err)
	}
}

func TestRejectPR_PartiallyApproved(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Partially Approved PR",
	})
	repo.UpdatePurchaseRequestStatus(context.Background(), pr.ID, "partially_approved")

	result, err := svc.RejectPR(context.Background(), pr.ID, RejectPRInput{
		Remarks: "Rejected by one of the required approvers",
	})
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result.Status != "rejected" {
		t.Errorf("expected status 'rejected', got '%s'", result.Status)
	}
}

func TestApprovePR_Success(t *testing.T) {
	svc, repo, budgetVal := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()
	budgetVal.available = true

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	svc.AddLineItems(context.Background(), pr.ID, AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Item", Quantity: 10, Unit: "pcs", EstimatedUnitPrice: 50000},
		},
	})
	svc.SubmitPR(context.Background(), pr.ID, userID)

	result, err := svc.ApprovePR(context.Background(), pr.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result.Status != "approved" {
		t.Errorf("expected status 'approved', got '%s'", result.Status)
	}
}

func TestApprovePR_PartiallyApproved(t *testing.T) {
	svc, repo, _ := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Partially Approved PR",
	})
	repo.UpdatePurchaseRequestStatus(context.Background(), pr.ID, "partially_approved")

	result, err := svc.ApprovePR(context.Background(), pr.ID)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if result.Status != "approved" {
		t.Errorf("expected status 'approved', got '%s'", result.Status)
	}
}

func TestGetQueue_ReturnsApprovedPRs(t *testing.T) {
	svc, repo, budgetVal := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()
	budgetVal.available = true

	// Create and approve a PR
	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Approved PR",
	})
	svc.AddLineItems(context.Background(), pr.ID, AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Item", Quantity: 10, Unit: "pcs", EstimatedUnitPrice: 50000},
		},
	})
	svc.SubmitPR(context.Background(), pr.ID, userID)
	svc.ApprovePR(context.Background(), pr.ID)

	queue, err := svc.GetQueue(context.Background(), 20, 0)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if queue.Total != 1 {
		t.Errorf("expected 1 approved PR in queue, got %d", queue.Total)
	}
}

func TestSubmitPR_ProcurementPlanWarning(t *testing.T) {
	svc, repo, budgetVal := setupTestService()
	projectID, wbsID, costCodeID, _ := setupTestData(repo)
	userID := uuid.New()
	budgetVal.available = true
	repo.planLinked = false // Not linked to procurement plan

	pr, _ := svc.CreatePR(context.Background(), userID, CreatePRInput{
		ProjectID:  projectID.String(),
		WbsID:      wbsID.String(),
		CostCodeID: costCodeID.String(),
		Title:      "Test PR",
	})

	svc.AddLineItems(context.Background(), pr.ID, AddLineItemsInput{
		Items: []LineItemInput{
			{Description: "Item", Quantity: 10, Unit: "pcs", EstimatedUnitPrice: 50000},
		},
	})

	result, err := svc.SubmitPR(context.Background(), pr.ID, userID)
	if err != nil {
		t.Fatalf("expected no error (warning only), got: %v", err)
	}
	if result.ProcurementPlanLinked {
		t.Error("expected procurement plan NOT linked")
	}
	if result.PlanLinkageWarning == "" {
		t.Error("expected plan linkage warning message")
	}
}
