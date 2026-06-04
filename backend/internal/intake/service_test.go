package intake

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	purchaserequests "github.com/nicofx/e-procurement/backend/internal/purchase-requests"
)

type fakeRepository struct {
	seq             int64
	budget          *BudgetSnapshot
	packageMatch    *PackageMatch
	duplicates      []DuplicateMatch
	routingRule     *RoutingRule
	created         *requestRecord
	requests        []requestRecord
	counts          map[string]int64
	catalogItems    []CatalogRecommendation
	suppliers       []SupplierRecommendation
	findBudgetError bool
}

func (f *fakeRepository) GetNextRequestSequence(ctx context.Context) (int64, error) {
	_ = ctx
	if f.seq == 0 {
		f.seq = 1
	}
	return f.seq, nil
}

func (f *fakeRepository) CreateRequest(ctx context.Context, input createRecord) (*requestRecord, error) {
	_ = ctx
	var policy PolicyResult
	_ = json.Unmarshal(input.PolicyResult, &policy)
	record := &requestRecord{
		ID:               uuid.New(),
		RequestNumber:    input.RequestNumber,
		RequestType:      input.RequestType,
		ProjectID:        input.ProjectID,
		WbsID:            input.WbsID,
		CostCodeID:       input.CostCodeID,
		BudgetLineID:     input.BudgetLineID,
		Category:         stringPtr(input.Category),
		Title:            input.Title,
		Description:      stringPtr(input.Description),
		RequiredDate:     input.RequiredDate,
		EstimatedAmount:  input.EstimatedAmount,
		Urgency:          input.Urgency,
		AnswersJSON:      input.AnswersJSON,
		Status:           input.Status,
		PolicyStatus:     input.PolicyStatus,
		PolicyResult:     input.PolicyResult,
		MatchedPackageID: input.MatchedPackageID,
		DuplicateOf:      input.DuplicateOf,
		CreatedBy:        input.CreatedBy,
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	if input.SubmittedAt.Valid {
		t := input.SubmittedAt.Time
		record.SubmittedAt = &t
	}
	f.created = record
	return record, nil
}

func (f *fakeRepository) GetRequestByID(ctx context.Context, id uuid.UUID) (*requestRecord, error) {
	_ = ctx
	for _, request := range f.requests {
		if request.ID == id {
			return &request, nil
		}
	}
	if f.created != nil && f.created.ID == id {
		return f.created, nil
	}
	return nil, ErrRequestNotFound
}

func (f *fakeRepository) ListRequests(ctx context.Context, userID uuid.UUID, input ListInput) ([]requestRecord, error) {
	_, _ = ctx, userID
	if input.Limit > 0 && int(input.Limit) < len(f.requests) {
		return f.requests[:input.Limit], nil
	}
	return f.requests, nil
}

func (f *fakeRepository) MarkConvertedToPR(ctx context.Context, id uuid.UUID, prID uuid.UUID) (*requestRecord, error) {
	_ = ctx
	for i := range f.requests {
		if f.requests[i].ID == id {
			f.requests[i].Status = "converted_to_pr"
			f.requests[i].ConvertedPRID = &prID
			f.requests[i].UpdatedAt = time.Now()
			return &f.requests[i], nil
		}
	}
	return nil, ErrRequestNotFound
}

func (f *fakeRepository) ListRequestTypeDefinitions(ctx context.Context) ([]RequestTypeDefinition, error) {
	_ = ctx
	return nil, ErrRequestNotFound
}

func (f *fakeRepository) CountRequestsByStatus(ctx context.Context, userID uuid.UUID) (map[string]int64, error) {
	_, _ = ctx, userID
	if f.counts != nil {
		return f.counts, nil
	}
	return map[string]int64{"total": int64(len(f.requests))}, nil
}

func (f *fakeRepository) FindBudget(ctx context.Context, projectID uuid.UUID, wbsID uuid.UUID, costCodeID uuid.UUID) (*BudgetSnapshot, error) {
	_, _, _, _ = ctx, projectID, wbsID, costCodeID
	if f.findBudgetError || f.budget == nil {
		return nil, ErrRequestNotFound
	}
	return f.budget, nil
}

func (f *fakeRepository) FindPackageMatch(ctx context.Context, projectID uuid.UUID, wbsID uuid.UUID, costCodeID uuid.UUID) (*PackageMatch, error) {
	_, _, _, _ = ctx, projectID, wbsID, costCodeID
	if f.packageMatch == nil {
		return nil, ErrRequestNotFound
	}
	return f.packageMatch, nil
}

func (f *fakeRepository) FindDuplicateRequests(ctx context.Context, userID uuid.UUID, input PolicyCheckInput) ([]DuplicateMatch, error) {
	_, _, _ = ctx, userID, input
	return f.duplicates, nil
}

func (f *fakeRepository) FindRoutingRule(ctx context.Context, input PolicyCheckInput) (*RoutingRule, error) {
	_, _ = ctx, input
	if f.routingRule == nil {
		return nil, ErrRequestNotFound
	}
	return f.routingRule, nil
}

func (f *fakeRepository) FindCatalogRecommendations(ctx context.Context, input RecommendationInput) ([]CatalogRecommendation, error) {
	_, _ = ctx, input
	return f.catalogItems, nil
}

func (f *fakeRepository) FindSupplierRecommendations(ctx context.Context, input RecommendationInput) ([]SupplierRecommendation, error) {
	_, _ = ctx, input
	return f.suppliers, nil
}

func TestCheckPolicyBlocksInsufficientBudget(t *testing.T) {
	budgetLineID := uuid.New()
	repo := &fakeRepository{
		budget: &BudgetSnapshot{
			BudgetLineID:    &budgetLineID,
			ApprovedBudget:  1000,
			AvailableBudget: 500,
		},
	}
	svc := NewService(repo)

	result, err := svc.CheckPolicy(context.Background(), uuid.New(), PolicyCheckInput{
		RequestType:     string(RequestTypeMaterialPurchase),
		ProjectID:       uuid.NewString(),
		WbsID:           uuid.NewString(),
		CostCodeID:      uuid.NewString(),
		Title:           "Concrete supply",
		RequiredDate:    "2026-07-01",
		EstimatedAmount: 750,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != PolicyStatusBlocked {
		t.Fatalf("expected blocked policy, got %s", result.Status)
	}
	if result.Budget == nil || result.Budget.Shortfall != 250 {
		t.Fatalf("expected shortfall 250, got %#v", result.Budget)
	}
}

func TestCreateRequestSavesDraftWhenPolicyBlocked(t *testing.T) {
	budgetLineID := uuid.New()
	repo := &fakeRepository{
		seq: 7,
		budget: &BudgetSnapshot{
			BudgetLineID:    &budgetLineID,
			ApprovedBudget:  1000,
			AvailableBudget: 100,
		},
	}
	svc := NewService(repo)

	request, err := svc.CreateRequest(context.Background(), uuid.New(), CreateRequestInput{
		RequestType:     string(RequestTypeMaterialPurchase),
		ProjectID:       uuid.NewString(),
		WbsID:           uuid.NewString(),
		CostCodeID:      uuid.NewString(),
		Title:           "Concrete supply",
		RequiredDate:    "2026-07-01",
		EstimatedAmount: 250,
		Urgency:         "normal",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if request.Status != "draft" {
		t.Fatalf("expected draft when blocked, got %s", request.Status)
	}
	expectedNumber := fmt.Sprintf("IR-%d-000007", time.Now().Year())
	if request.RequestNumber != expectedNumber {
		t.Fatalf("unexpected request number %s", request.RequestNumber)
	}
}

func TestGetRequestTypesIncludesEmergencyQuestions(t *testing.T) {
	svc := NewService(&fakeRepository{})
	definitions := svc.GetRequestTypes(context.Background())

	found := false
	for _, definition := range definitions {
		if definition.Type != RequestTypeEmergencyProcurement {
			continue
		}
		for _, question := range definition.Questions {
			if question.Key == "emergency_justification" && question.Required {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("expected emergency justification question")
	}
}

func TestConvertToPRCreatesDraftPRAndMarksIntakeConverted(t *testing.T) {
	userID := uuid.New()
	intakeID := uuid.New()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()
	budgetLineID := uuid.New()
	repo := &fakeRepository{
		requests: []requestRecord{
			{
				ID:              intakeID,
				RequestNumber:   "IR-2026-000001",
				RequestType:     string(RequestTypeMaterialPurchase),
				ProjectID:       &projectID,
				WbsID:           &wbsID,
				CostCodeID:      &costCodeID,
				BudgetLineID:    &budgetLineID,
				Title:           "Concrete supply",
				EstimatedAmount: 500,
				Urgency:         "normal",
				AnswersJSON:     []byte(`{}`),
				Status:          "submitted",
				PolicyStatus:    string(PolicyStatusPassed),
				PolicyResult:    []byte(`{"status":"passed","warnings":[],"blockers":[],"duplicate_matches":[],"recommended_actions":[]}`),
				CreatedBy:       userID,
				CreatedAt:       time.Now(),
				UpdatedAt:       time.Now(),
			},
		},
	}
	prSvc := &fakePRService{}
	svc := NewService(repo, prSvc)

	result, err := svc.ConvertToPR(context.Background(), userID, intakeID, ConvertToPRInput{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IntakeRequest.Status != "converted_to_pr" {
		t.Fatalf("expected converted intake, got %s", result.IntakeRequest.Status)
	}
	if result.IntakeRequest.ConvertedPRID == nil || *result.IntakeRequest.ConvertedPRID != result.PurchaseRequest.ID {
		t.Fatal("expected intake to reference created PR")
	}
	if len(prSvc.addedLineItems) != 1 {
		t.Fatalf("expected default line item, got %d", len(prSvc.addedLineItems))
	}
}

func TestConvertToPRRejectsBlockedPolicy(t *testing.T) {
	userID := uuid.New()
	intakeID := uuid.New()
	repo := &fakeRepository{
		requests: []requestRecord{
			{
				ID:            intakeID,
				RequestNumber: "IR-2026-000002",
				RequestType:   string(RequestTypeMaterialPurchase),
				Title:         "Concrete supply",
				Status:        "submitted",
				PolicyStatus:  string(PolicyStatusBlocked),
				PolicyResult:  []byte(`{"status":"blocked","warnings":[],"blockers":[{"code":"BUDGET","message":"Blocked"}],"duplicate_matches":[],"recommended_actions":[]}`),
				CreatedBy:     userID,
				CreatedAt:     time.Now(),
				UpdatedAt:     time.Now(),
			},
		},
	}
	svc := NewService(repo, &fakePRService{})

	_, err := svc.ConvertToPR(context.Background(), userID, intakeID, ConvertToPRInput{})
	if err != ErrConversionBlocked {
		t.Fatalf("expected ErrConversionBlocked, got %v", err)
	}
}

type fakePRService struct {
	pr             *purchaserequests.PRResponse
	addedLineItems []purchaserequests.LineItemInput
}

func (f *fakePRService) CreatePR(ctx context.Context, userID uuid.UUID, input purchaserequests.CreatePRInput) (*purchaserequests.PRResponse, error) {
	_, _ = ctx, userID
	f.pr = &purchaserequests.PRResponse{
		ID:           uuid.New(),
		PRNumber:     "PR-2026-0001",
		ProjectID:    uuid.MustParse(input.ProjectID),
		WbsID:        uuid.MustParse(input.WbsID),
		CostCodeID:   uuid.MustParse(input.CostCodeID),
		BudgetLineID: uuid.New(),
		Title:        input.Title,
		Priority:     input.Priority,
		Status:       "draft",
		CreatedBy:    userID,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	return f.pr, nil
}

func (f *fakePRService) ListPRs(ctx context.Context, limit, offset int32, projectID, status string) ([]purchaserequests.PRResponse, error) {
	_, _, _, _, _ = ctx, limit, offset, projectID, status
	return nil, nil
}

func (f *fakePRService) GetPR(ctx context.Context, prID uuid.UUID) (*purchaserequests.PRResponse, error) {
	_, _ = ctx, prID
	return f.pr, nil
}

func (f *fakePRService) GetPRLineItems(ctx context.Context, prID uuid.UUID) ([]purchaserequests.LineItemResponse, error) {
	_, _ = ctx, prID
	return nil, nil
}

func (f *fakePRService) AddLineItems(ctx context.Context, prID uuid.UUID, input purchaserequests.AddLineItemsInput) ([]purchaserequests.LineItemResponse, error) {
	_, _ = ctx, prID
	f.addedLineItems = input.Items
	return nil, nil
}

func (f *fakePRService) SubmitPR(ctx context.Context, prID uuid.UUID, userID uuid.UUID) (*purchaserequests.SubmitResult, error) {
	_, _, _ = ctx, prID, userID
	f.pr.Status = "submitted"
	return &purchaserequests.SubmitResult{PR: f.pr}, nil
}

func (f *fakePRService) ApprovePR(ctx context.Context, prID uuid.UUID) (*purchaserequests.PRResponse, error) {
	_, _ = ctx, prID
	return nil, nil
}

func (f *fakePRService) RejectPR(ctx context.Context, prID uuid.UUID, input purchaserequests.RejectPRInput) (*purchaserequests.PRResponse, error) {
	_, _, _ = ctx, prID, input
	return nil, nil
}

func (f *fakePRService) GetQueue(ctx context.Context, limit, offset int32) (*purchaserequests.QueueResponse, error) {
	_, _, _ = ctx, limit, offset
	return nil, nil
}

func stringPtr(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
