package boq

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

type stubBOQRepository struct {
	lines []BOQLine
	err   error
}

func (r stubBOQRepository) GetWBSLineTargetStatus(ctx context.Context, projectID, wbsID uuid.UUID) (wbsLineTargetStatus, error) {
	return wbsLineTargetStatus{Exists: true}, nil
}

func (r stubBOQRepository) CreateBOQLine(ctx context.Context, line *BOQLine) (*BOQLine, error) {
	return nil, errors.New("not implemented")
}

func (r stubBOQRepository) UpdateBOQLine(ctx context.Context, line *BOQLine) (*BOQLine, error) {
	return nil, errors.New("not implemented")
}

func (r stubBOQRepository) DeleteBOQLine(ctx context.Context, id uuid.UUID) error {
	return errors.New("not implemented")
}

func (r stubBOQRepository) ListBOQLines(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLine, error) {
	return r.lines, r.err
}

func (r stubBOQRepository) GetBOQLine(ctx context.Context, id uuid.UUID) (*BOQLine, error) {
	return nil, errors.New("not implemented")
}

func (r stubBOQRepository) GetBOQTotalForWBS(ctx context.Context, projectID, wbsID uuid.UUID, forUpdate bool) (float64, error) {
	return 0, errors.New("not implemented")
}

func (r stubBOQRepository) UpdateProcuredQuantity(ctx context.Context, lineID uuid.UUID, procuredQuantity float64) (*BOQLine, error) {
	return nil, errors.New("not implemented")
}

func (r stubBOQRepository) ListAvailableForPR(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLine, error) {
	return nil, errors.New("not implemented")
}

type stubWBSBudgetProvider struct {
	allocated float64
	err       error
}

func (p stubWBSBudgetProvider) GetWBSAllocatedBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error) {
	return p.allocated, p.err
}

func TestListBOQLinesComputesActiveBOQTotalAndAllocation(t *testing.T) {
	projectID := uuid.New()
	wbsID := uuid.New()
	now := time.Now()

	lines := []BOQLine{
		{
			ID:                uuid.New(),
			ProjectID:         projectID,
			WbsID:             wbsID,
			ItemDescription:   "Cement board",
			Category:          "material",
			Quantity:          1200,
			Unit:              "sheet",
			UnitPrice:         115000,
			TotalPrice:        138000000,
			RemainingQuantity: 1200,
			Status:            "active",
			CreatedAt:         now,
			UpdatedAt:         now,
		},
		{
			ID:                uuid.New(),
			ProjectID:         projectID,
			WbsID:             wbsID,
			ItemDescription:   "Metal roof sheet",
			Category:          "material",
			Quantity:          28,
			Unit:              "m2",
			UnitPrice:         195000,
			TotalPrice:        5460000,
			RemainingQuantity: 28,
			Status:            "active",
			CreatedAt:         now,
			UpdatedAt:         now,
		},
		{
			ID:                uuid.New(),
			ProjectID:         projectID,
			WbsID:             wbsID,
			ItemDescription:   "Planting tree",
			Category:          "material",
			Quantity:          11,
			Unit:              "unit",
			UnitPrice:         1250000,
			TotalPrice:        13750000,
			RemainingQuantity: 11,
			Status:            "active",
			CreatedAt:         now,
			UpdatedAt:         now,
		},
		{
			ID:                uuid.New(),
			ProjectID:         projectID,
			WbsID:             wbsID,
			ItemDescription:   "Cancelled scope",
			Category:          "other",
			Quantity:          1,
			Unit:              "lot",
			UnitPrice:         999999,
			TotalPrice:        999999,
			RemainingQuantity: 1,
			Status:            "cancelled",
			CreatedAt:         now,
			UpdatedAt:         now,
		},
	}

	service := NewService(
		stubBOQRepository{lines: lines},
		stubWBSBudgetProvider{allocated: 157210000},
		nil,
	)

	summary, err := service.ListBOQLines(context.Background(), projectID, wbsID)
	if err != nil {
		t.Fatalf("ListBOQLines returned error: %v", err)
	}

	if summary.TotalBOQValue != 157210000 {
		t.Fatalf("TotalBOQValue = %v, want 157210000", summary.TotalBOQValue)
	}
	if summary.AllocatedBudget != 157210000 {
		t.Fatalf("AllocatedBudget = %v, want 157210000", summary.AllocatedBudget)
	}
	if summary.BudgetUtilization != 100 {
		t.Fatalf("BudgetUtilization = %v, want 100", summary.BudgetUtilization)
	}
	if summary.IsOverBudget {
		t.Fatal("IsOverBudget = true, want false")
	}
}
