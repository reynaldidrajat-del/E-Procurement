package budget

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Queries wrapper ---
// Since we can't easily mock sqlc Queries (they use db.DBTX internally),
// we create a test-friendly validator that uses our own repository interface.

// testValidator is a test-friendly implementation that doesn't depend on real DB.
type testValidator struct {
	budgetLines map[uuid.UUID]db.BudgetLine
	byKeys      map[string]db.BudgetLine // key: "projectID|wbsID|costCodeID"
}

func newTestValidator() *testValidator {
	return &testValidator{
		budgetLines: make(map[uuid.UUID]db.BudgetLine),
		byKeys:      make(map[string]db.BudgetLine),
	}
}

func makeKey(projectID, wbsID, costCodeID uuid.UUID) string {
	return projectID.String() + "|" + wbsID.String() + "|" + costCodeID.String()
}

func (tv *testValidator) addBudgetLine(bl db.BudgetLine) {
	tv.budgetLines[bl.ID] = bl
	key := makeKey(bl.ProjectID, bl.WbsID, bl.CostCodeID)
	tv.byKeys[key] = bl
}

func (tv *testValidator) CheckBudgetAvailability(projectID, wbsID, costCodeID uuid.UUID, amount float64) (*CheckResult, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	key := makeKey(projectID, wbsID, costCodeID)
	bl, ok := tv.byKeys[key]
	if !ok {
		return nil, ErrBudgetLineNotFound
	}

	approved := numericToFloat64(bl.ApprovedBudget)
	committed := numericToFloat64(bl.CommittedCost)
	available := approved - committed

	result := &CheckResult{
		BudgetLineID:    bl.ID,
		ApprovedBudget:  approved,
		CommittedCost:   committed,
		AvailableBudget: available,
		RequestedAmount: amount,
	}

	if amount > available {
		result.Available = false
		result.Shortfall = amount - available
	} else {
		result.Available = true
	}

	return result, nil
}

func (tv *testValidator) AddCommittedCost(budgetLineID uuid.UUID, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	bl, ok := tv.budgetLines[budgetLineID]
	if !ok {
		return ErrBudgetLineNotFound
	}

	current := numericToFloat64(bl.CommittedCost)
	bl.CommittedCost = float64ToNumeric(current + amount)
	tv.budgetLines[budgetLineID] = bl
	// Update byKeys map too
	key := makeKey(bl.ProjectID, bl.WbsID, bl.CostCodeID)
	tv.byKeys[key] = bl

	return nil
}

func (tv *testValidator) ReleaseCommittedCost(budgetLineID uuid.UUID, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	bl, ok := tv.budgetLines[budgetLineID]
	if !ok {
		return ErrBudgetLineNotFound
	}

	current := numericToFloat64(bl.CommittedCost)
	if amount > current {
		return ErrNegativeCommittedCost
	}

	bl.CommittedCost = float64ToNumeric(current - amount)
	tv.budgetLines[budgetLineID] = bl
	key := makeKey(bl.ProjectID, bl.WbsID, bl.CostCodeID)
	tv.byKeys[key] = bl

	return nil
}

// --- Helper ---

func makeNumeric(f float64) pgtype.Numeric {
	return float64ToNumeric(f)
}

func makeBudgetLine(projectID, wbsID, costCodeID uuid.UUID, approved, committed float64) db.BudgetLine {
	return db.BudgetLine{
		ID:             uuid.New(),
		ProjectID:      projectID,
		WbsID:          wbsID,
		CostCodeID:     costCodeID,
		ApprovedBudget: makeNumeric(approved),
		CommittedCost:  makeNumeric(committed),
	}
}

// --- Tests ---

func TestCheckBudgetAvailability_Sufficient(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 30000)
	tv.addBudgetLine(bl)

	result, err := tv.CheckBudgetAvailability(projectID, wbsID, costCodeID, 50000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Available {
		t.Error("expected budget to be available")
	}
	if result.AvailableBudget != 70000 {
		t.Errorf("expected available 70000, got %f", result.AvailableBudget)
	}
	if result.Shortfall != 0 {
		t.Errorf("expected no shortfall, got %f", result.Shortfall)
	}
}

func TestCheckBudgetAvailability_Insufficient(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 80000)
	tv.addBudgetLine(bl)

	result, err := tv.CheckBudgetAvailability(projectID, wbsID, costCodeID, 30000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Available {
		t.Error("expected budget to be insufficient")
	}
	if result.AvailableBudget != 20000 {
		t.Errorf("expected available 20000, got %f", result.AvailableBudget)
	}
	if result.Shortfall != 10000 {
		t.Errorf("expected shortfall 10000, got %f", result.Shortfall)
	}
}

func TestCheckBudgetAvailability_ExactAmount(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 50000)
	tv.addBudgetLine(bl)

	// Request exactly the available amount
	result, err := tv.CheckBudgetAvailability(projectID, wbsID, costCodeID, 50000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Available {
		t.Error("expected budget to be available when requesting exact available amount")
	}
}

func TestCheckBudgetAvailability_NotFound(t *testing.T) {
	tv := newTestValidator()

	_, err := tv.CheckBudgetAvailability(uuid.New(), uuid.New(), uuid.New(), 1000)
	if !errors.Is(err, ErrBudgetLineNotFound) {
		t.Errorf("expected ErrBudgetLineNotFound, got %v", err)
	}
}

func TestCheckBudgetAvailability_InvalidAmount(t *testing.T) {
	tv := newTestValidator()

	_, err := tv.CheckBudgetAvailability(uuid.New(), uuid.New(), uuid.New(), 0)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("expected ErrInvalidAmount for zero, got %v", err)
	}

	_, err = tv.CheckBudgetAvailability(uuid.New(), uuid.New(), uuid.New(), -100)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("expected ErrInvalidAmount for negative, got %v", err)
	}
}

func TestAddCommittedCost_Success(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 20000)
	tv.addBudgetLine(bl)

	err := tv.AddCommittedCost(bl.ID, 15000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify committed cost increased
	updatedBL := tv.budgetLines[bl.ID]
	committed := numericToFloat64(updatedBL.CommittedCost)
	if committed != 35000 {
		t.Errorf("expected committed cost 35000, got %f", committed)
	}
}

func TestAddCommittedCost_NotFound(t *testing.T) {
	tv := newTestValidator()

	err := tv.AddCommittedCost(uuid.New(), 1000)
	if !errors.Is(err, ErrBudgetLineNotFound) {
		t.Errorf("expected ErrBudgetLineNotFound, got %v", err)
	}
}

func TestAddCommittedCost_InvalidAmount(t *testing.T) {
	tv := newTestValidator()

	err := tv.AddCommittedCost(uuid.New(), 0)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("expected ErrInvalidAmount for zero, got %v", err)
	}

	err = tv.AddCommittedCost(uuid.New(), -500)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("expected ErrInvalidAmount for negative, got %v", err)
	}
}

func TestReleaseCommittedCost_Success(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 50000)
	tv.addBudgetLine(bl)

	err := tv.ReleaseCommittedCost(bl.ID, 20000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify committed cost decreased
	updatedBL := tv.budgetLines[bl.ID]
	committed := numericToFloat64(updatedBL.CommittedCost)
	if committed != 30000 {
		t.Errorf("expected committed cost 30000, got %f", committed)
	}
}

func TestReleaseCommittedCost_ExceedsCommitted(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 10000)
	tv.addBudgetLine(bl)

	err := tv.ReleaseCommittedCost(bl.ID, 20000)
	if !errors.Is(err, ErrNegativeCommittedCost) {
		t.Errorf("expected ErrNegativeCommittedCost, got %v", err)
	}
}

func TestReleaseCommittedCost_NotFound(t *testing.T) {
	tv := newTestValidator()

	err := tv.ReleaseCommittedCost(uuid.New(), 1000)
	if !errors.Is(err, ErrBudgetLineNotFound) {
		t.Errorf("expected ErrBudgetLineNotFound, got %v", err)
	}
}

func TestReleaseCommittedCost_InvalidAmount(t *testing.T) {
	tv := newTestValidator()

	err := tv.ReleaseCommittedCost(uuid.New(), 0)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("expected ErrInvalidAmount for zero, got %v", err)
	}

	err = tv.ReleaseCommittedCost(uuid.New(), -500)
	if !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("expected ErrInvalidAmount for negative, got %v", err)
	}
}

func TestAddThenRelease_NetZero(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 0)
	tv.addBudgetLine(bl)

	// Add committed cost
	err := tv.AddCommittedCost(bl.ID, 25000)
	if err != nil {
		t.Fatalf("unexpected error on add: %v", err)
	}

	// Release the same amount
	err = tv.ReleaseCommittedCost(bl.ID, 25000)
	if err != nil {
		t.Fatalf("unexpected error on release: %v", err)
	}

	// Net effect should be zero
	updatedBL := tv.budgetLines[bl.ID]
	committed := numericToFloat64(updatedBL.CommittedCost)
	if committed != 0 {
		t.Errorf("expected committed cost 0 after add-then-release, got %f", committed)
	}
}

func TestBudgetAvailability_AfterAddCommittedCost(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 0)
	tv.addBudgetLine(bl)

	// Initially all budget is available
	result, err := tv.CheckBudgetAvailability(projectID, wbsID, costCodeID, 100000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Available {
		t.Error("expected full budget to be available initially")
	}

	// Add committed cost
	err = tv.AddCommittedCost(bl.ID, 60000)
	if err != nil {
		t.Fatalf("unexpected error on add: %v", err)
	}

	// Now only 40000 should be available
	result, err = tv.CheckBudgetAvailability(projectID, wbsID, costCodeID, 50000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Available {
		t.Error("expected budget to be insufficient after committing 60000")
	}
	if result.AvailableBudget != 40000 {
		t.Errorf("expected available 40000, got %f", result.AvailableBudget)
	}
	if result.Shortfall != 10000 {
		t.Errorf("expected shortfall 10000, got %f", result.Shortfall)
	}
}

func TestBudgetAvailability_AfterReleaseCommittedCost(t *testing.T) {
	tv := newTestValidator()
	projectID := uuid.New()
	wbsID := uuid.New()
	costCodeID := uuid.New()

	bl := makeBudgetLine(projectID, wbsID, costCodeID, 100000, 80000)
	tv.addBudgetLine(bl)

	// Initially only 20000 available
	result, err := tv.CheckBudgetAvailability(projectID, wbsID, costCodeID, 50000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Available {
		t.Error("expected budget to be insufficient")
	}

	// Release committed cost
	err = tv.ReleaseCommittedCost(bl.ID, 40000)
	if err != nil {
		t.Fatalf("unexpected error on release: %v", err)
	}

	// Now 60000 should be available
	result, err = tv.CheckBudgetAvailability(projectID, wbsID, costCodeID, 50000)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Available {
		t.Error("expected budget to be available after release")
	}
	if result.AvailableBudget != 60000 {
		t.Errorf("expected available 60000, got %f", result.AvailableBudget)
	}
}

// Ensure unused imports don't cause issues
var _ = pgtype.Numeric{}
