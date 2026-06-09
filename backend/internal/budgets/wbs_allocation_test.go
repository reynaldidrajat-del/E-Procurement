package budgets

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	budgetversion "github.com/nicofx/e-procurement/backend/internal/budget-version"
)

// mockWBSAllocationRepo implements WBSAllocationRepository for testing.
type mockWBSAllocationRepo struct {
	allocations map[string]*WBSAllocation // key: "projectID:wbsID"
}

func newMockWBSAllocationRepo() *mockWBSAllocationRepo {
	return &mockWBSAllocationRepo{
		allocations: make(map[string]*WBSAllocation),
	}
}

func allocKey(projectID, wbsID uuid.UUID) string {
	return projectID.String() + ":" + wbsID.String()
}

func (m *mockWBSAllocationRepo) GetWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID) (*WBSAllocation, error) {
	a, ok := m.allocations[allocKey(projectID, wbsID)]
	if !ok {
		return nil, ErrWBSAllocationNotFound
	}
	return a, nil
}

func (m *mockWBSAllocationRepo) UpsertWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID, allocatedBudget float64) (*WBSAllocation, error) {
	key := allocKey(projectID, wbsID)
	if existing, ok := m.allocations[key]; ok {
		existing.AllocatedBudget = allocatedBudget
		return existing, nil
	}
	a := &WBSAllocation{
		ID:              uuid.New(),
		ProjectID:       projectID,
		WbsID:           wbsID,
		AllocatedBudget: allocatedBudget,
	}
	m.allocations[key] = a
	return a, nil
}

func (m *mockWBSAllocationRepo) ListWBSAllocations(ctx context.Context, projectID uuid.UUID) ([]WBSAllocation, error) {
	var result []WBSAllocation
	for _, a := range m.allocations {
		if a.ProjectID == projectID {
			result = append(result, *a)
		}
	}
	return result, nil
}

func (m *mockWBSAllocationRepo) GetTotalWBSAllocations(ctx context.Context, projectID uuid.UUID, forUpdate bool) (float64, error) {
	var total float64
	for _, a := range m.allocations {
		if a.ProjectID == projectID {
			total += a.AllocatedBudget
		}
	}
	return total, nil
}

// mockBudgetVersionRepo implements budgetversion.Repository for testing.
type mockBudgetVersionRepo struct {
	budget *budgetversion.ProjectBudget
}

func (m *mockBudgetVersionRepo) GetProjectBudget(ctx context.Context, projectID uuid.UUID, forUpdate bool) (*budgetversion.ProjectBudget, error) {
	if m.budget == nil || m.budget.ProjectID != projectID {
		return nil, budgetversion.ErrProjectBudgetNotFound
	}
	return m.budget, nil
}

func (m *mockBudgetVersionRepo) GetProjectBudgetByVersion(ctx context.Context, projectID uuid.UUID, version int) (*budgetversion.ProjectBudget, error) {
	return m.budget, nil
}

func (m *mockBudgetVersionRepo) CreateProjectBudget(ctx context.Context, budget *budgetversion.ProjectBudget) (*budgetversion.ProjectBudget, error) {
	m.budget = budget
	return budget, nil
}

func (m *mockBudgetVersionRepo) UpdateBudgetStatus(ctx context.Context, id uuid.UUID, status string, totalAmount float64) (*budgetversion.ProjectBudget, error) {
	if m.budget != nil {
		m.budget.Status = status
		m.budget.TotalAmount = totalAmount
	}
	return m.budget, nil
}

func (m *mockBudgetVersionRepo) CreateBudgetVersion(ctx context.Context, version *budgetversion.BudgetVersion) (*budgetversion.BudgetVersion, error) {
	return version, nil
}

func (m *mockBudgetVersionRepo) ListBudgetVersions(ctx context.Context, projectID uuid.UUID) ([]budgetversion.BudgetVersion, error) {
	return nil, nil
}

func (m *mockBudgetVersionRepo) CreateIncreaseRequest(ctx context.Context, req *budgetversion.BudgetIncreaseRequest) (*budgetversion.BudgetIncreaseRequest, error) {
	return req, nil
}

func (m *mockBudgetVersionRepo) GetIncreaseRequest(ctx context.Context, id uuid.UUID) (*budgetversion.BudgetIncreaseRequest, error) {
	return nil, budgetversion.ErrIncreaseRequestNotFound
}

func (m *mockBudgetVersionRepo) ListIncreaseRequests(ctx context.Context, projectID uuid.UUID) ([]budgetversion.BudgetIncreaseRequest, error) {
	return nil, nil
}

func (m *mockBudgetVersionRepo) UpdateIncreaseRequest(ctx context.Context, req *budgetversion.BudgetIncreaseRequest) (*budgetversion.BudgetIncreaseRequest, error) {
	return req, nil
}

func (m *mockBudgetVersionRepo) GetTotalWBSAllocations(ctx context.Context, projectID uuid.UUID) (float64, error) {
	return 0, nil
}

func (m *mockBudgetVersionRepo) GetWBSUsageSummary(ctx context.Context, projectID uuid.UUID) (float64, float64, error) {
	return 0, 0, nil
}

func (m *mockBudgetVersionRepo) GetPendingPRTotal(ctx context.Context, projectID uuid.UUID) (float64, error) {
	return 0, nil
}

func TestListWBSAllocations_Success(t *testing.T) {
	projectID := uuid.New()
	wbsID1 := uuid.New()
	wbsID2 := uuid.New()

	allocRepo := newMockWBSAllocationRepo()
	allocRepo.allocations[allocKey(projectID, wbsID1)] = &WBSAllocation{
		ID: uuid.New(), ProjectID: projectID, WbsID: wbsID1,
		AllocatedBudget: 500000, CommittedAmount: 100000, SpentAmount: 50000,
	}
	allocRepo.allocations[allocKey(projectID, wbsID2)] = &WBSAllocation{
		ID: uuid.New(), ProjectID: projectID, WbsID: wbsID2,
		AllocatedBudget: 300000, CommittedAmount: 50000, SpentAmount: 20000,
	}

	budgetRepo := &mockBudgetVersionRepo{
		budget: &budgetversion.ProjectBudget{
			ID: uuid.New(), ProjectID: projectID, TotalAmount: 1000000,
			Currency: "IDR", Version: 1, Status: "active",
		},
	}

	svc := NewWBSAllocationService(allocRepo, budgetRepo, nil)

	result, err := svc.ListWBSAllocations(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.ProjectBudgetTotal != 1000000 {
		t.Errorf("expected project budget total 1000000, got %f", result.ProjectBudgetTotal)
	}
	if result.TotalAllocated != 800000 {
		t.Errorf("expected total allocated 800000, got %f", result.TotalAllocated)
	}
	if result.RemainingToAllocate != 200000 {
		t.Errorf("expected remaining 200000, got %f", result.RemainingToAllocate)
	}
	if len(result.Allocations) != 2 {
		t.Errorf("expected 2 allocations, got %d", len(result.Allocations))
	}

	// Verify remaining budget calculation for each WBS
	for _, a := range result.Allocations {
		expected := a.AllocatedBudget - a.CommittedAmount - a.SpentAmount
		if a.RemainingBudget != expected {
			t.Errorf("WBS %s: expected remaining %f, got %f", a.WbsID, expected, a.RemainingBudget)
		}
	}
}

func TestListWBSAllocations_BudgetNotFound(t *testing.T) {
	allocRepo := newMockWBSAllocationRepo()
	budgetRepo := &mockBudgetVersionRepo{budget: nil}

	svc := NewWBSAllocationService(allocRepo, budgetRepo, nil)

	_, err := svc.ListWBSAllocations(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("expected error when project budget not found")
	}
}

func TestWBSAllocationResponse_RemainingBudgetCalculation(t *testing.T) {
	tests := []struct {
		name      string
		allocated float64
		committed float64
		spent     float64
		expected  float64
	}{
		{"all zero", 0, 0, 0, 0},
		{"no spending", 1000000, 0, 0, 1000000},
		{"only committed", 1000000, 300000, 0, 700000},
		{"only spent", 1000000, 0, 200000, 800000},
		{"both committed and spent", 1000000, 300000, 200000, 500000},
		{"fully used", 500000, 300000, 200000, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resp := toWBSAllocationResponse(WBSAllocation{
				ID:              uuid.New(),
				ProjectID:       uuid.New(),
				WbsID:           uuid.New(),
				AllocatedBudget: tt.allocated,
				CommittedAmount: tt.committed,
				SpentAmount:     tt.spent,
			}, "WBS001", "Foundation")

			if resp.RemainingBudget != tt.expected {
				t.Errorf("expected remaining %f, got %f", tt.expected, resp.RemainingBudget)
			}
		})
	}
}

func TestAllocationExceedsBudgetError(t *testing.T) {
	// Verify that the error wrapping works as expected
	err := errors.Unwrap(ErrAllocationExceedsBudget)
	if err != nil {
		t.Errorf("ErrAllocationExceedsBudget should be a base error, got unwrapped: %v", err)
	}
}
