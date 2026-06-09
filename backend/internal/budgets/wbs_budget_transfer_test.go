package budgets

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

// mockWBSBudgetTransferRepo implements WBSBudgetTransferRepository for testing.
type mockWBSBudgetTransferRepo struct {
	transfers []WBSBudgetTransfer
}

func newMockWBSBudgetTransferRepo() *mockWBSBudgetTransferRepo {
	return &mockWBSBudgetTransferRepo{
		transfers: make([]WBSBudgetTransfer, 0),
	}
}

func (m *mockWBSBudgetTransferRepo) CreateWBSBudgetTransfer(ctx context.Context, transfer *WBSBudgetTransfer) (*WBSBudgetTransfer, error) {
	m.transfers = append(m.transfers, *transfer)
	return transfer, nil
}

func (m *mockWBSBudgetTransferRepo) ListWBSBudgetTransfers(ctx context.Context, projectID uuid.UUID) ([]WBSBudgetTransfer, error) {
	var result []WBSBudgetTransfer
	for _, t := range m.transfers {
		if t.ProjectID == projectID {
			result = append(result, t)
		}
	}
	return result, nil
}

func (m *mockWBSBudgetTransferRepo) GetWBSBudgetTransfer(ctx context.Context, id uuid.UUID) (*WBSBudgetTransfer, error) {
	for _, t := range m.transfers {
		if t.ID == id {
			return &t, nil
		}
	}
	return nil, ErrWBSTransferNotFound
}

func TestWBSBudgetTransfer_SameSourceDest(t *testing.T) {
	// Validate source != destination
	wbsID := uuid.New()
	input := CreateWBSBudgetTransferRequest{
		SourceWbsID: wbsID,
		DestWbsID:   wbsID,
		Amount:      100000,
		Reason:      "test transfer",
		RequestedBy: uuid.New(),
	}

	// The service should reject this without needing a DB (validation is pre-transaction)
	svc := &wbsBudgetTransferService{
		transferRepo: newMockWBSBudgetTransferRepo(),
		pool:         nil, // will fail on pool.Begin but we check validation first
	}

	_, err := svc.CreateWBSBudgetTransfer(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error for same source and destination")
	}
	if !errors.Is(err, ErrWBSTransferSameSourceDest) {
		t.Errorf("expected ErrWBSTransferSameSourceDest, got: %v", err)
	}
}

func TestWBSBudgetTransfer_InvalidAmount(t *testing.T) {
	tests := []struct {
		name   string
		amount float64
	}{
		{"zero amount", 0},
		{"negative amount", -50000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := CreateWBSBudgetTransferRequest{
				SourceWbsID: uuid.New(),
				DestWbsID:   uuid.New(),
				Amount:      tt.amount,
				Reason:      "test transfer",
				RequestedBy: uuid.New(),
			}

			svc := &wbsBudgetTransferService{
				transferRepo: newMockWBSBudgetTransferRepo(),
				pool:         nil,
			}

			_, err := svc.CreateWBSBudgetTransfer(context.Background(), uuid.New(), input)
			if err == nil {
				t.Fatal("expected error for invalid amount")
			}
			if !errors.Is(err, ErrWBSTransferInvalidAmount) {
				t.Errorf("expected ErrWBSTransferInvalidAmount, got: %v", err)
			}
		})
	}
}

func TestWBSBudgetTransfer_TransferNumberFormat(t *testing.T) {
	number := generateWBSTransferNumber()
	if len(number) == 0 {
		t.Fatal("expected non-empty transfer number")
	}
	if number[:4] != "WBT-" {
		t.Errorf("expected transfer number to start with 'WBT-', got: %s", number)
	}
	// Format: WBT-YYYYMMDD-XXXXXXXX (total 21 chars)
	if len(number) != 21 {
		t.Errorf("expected transfer number length 21, got %d: %s", len(number), number)
	}
}

func TestWBSBudgetTransfer_TransferNumberUniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		num := generateWBSTransferNumber()
		if seen[num] {
			t.Fatalf("duplicate transfer number generated: %s", num)
		}
		seen[num] = true
	}
}

func TestWBSBudgetTransfer_InsufficientBudgetErrorMessage(t *testing.T) {
	// Test that the error wrapping works correctly for budget insufficiency
	err := fmt.Errorf("%w: requested %.2f, available %.2f",
		ErrWBSTransferInsufficientBudget, 500000.0, 300000.0)

	if !errors.Is(err, ErrWBSTransferInsufficientBudget) {
		t.Error("wrapped error should match ErrWBSTransferInsufficientBudget")
	}
}

func TestWBSBudgetTransfer_ListEmpty(t *testing.T) {
	repo := newMockWBSBudgetTransferRepo()
	transfers, err := repo.ListWBSBudgetTransfers(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if transfers != nil {
		t.Errorf("expected nil for empty list, got %d items", len(transfers))
	}
}

func TestWBSBudgetTransfer_ListFiltersProject(t *testing.T) {
	repo := newMockWBSBudgetTransferRepo()
	projectA := uuid.New()
	projectB := uuid.New()

	// Add transfers for different projects
	repo.transfers = append(repo.transfers, WBSBudgetTransfer{
		ID: uuid.New(), ProjectID: projectA, Amount: 100000,
	})
	repo.transfers = append(repo.transfers, WBSBudgetTransfer{
		ID: uuid.New(), ProjectID: projectB, Amount: 200000,
	})
	repo.transfers = append(repo.transfers, WBSBudgetTransfer{
		ID: uuid.New(), ProjectID: projectA, Amount: 300000,
	})

	transfers, err := repo.ListWBSBudgetTransfers(context.Background(), projectA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(transfers) != 2 {
		t.Errorf("expected 2 transfers for projectA, got %d", len(transfers))
	}
}

func TestWBSBudgetTransfer_GetNotFound(t *testing.T) {
	repo := newMockWBSBudgetTransferRepo()
	_, err := repo.GetWBSBudgetTransfer(context.Background(), uuid.New())
	if !errors.Is(err, ErrWBSTransferNotFound) {
		t.Errorf("expected ErrWBSTransferNotFound, got: %v", err)
	}
}
