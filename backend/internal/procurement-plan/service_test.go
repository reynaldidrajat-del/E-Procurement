package procurementplan

import (
	"context"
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
	plans                map[uuid.UUID]db.ProcurementPlan
	packages             map[uuid.UUID]db.ProcurementPackage
	projects             map[uuid.UUID]db.Project
	wbs                  map[uuid.UUID]db.Wb
	costCodes            map[uuid.UUID]db.CostCode
	budgetLines          map[uuid.UUID]db.BudgetLine
	activeProjectBudgets map[uuid.UUID]float64
}

func newMockRepository() *mockRepository {
	return &mockRepository{
		plans:                make(map[uuid.UUID]db.ProcurementPlan),
		packages:             make(map[uuid.UUID]db.ProcurementPackage),
		projects:             make(map[uuid.UUID]db.Project),
		wbs:                  make(map[uuid.UUID]db.Wb),
		costCodes:            make(map[uuid.UUID]db.CostCode),
		budgetLines:          make(map[uuid.UUID]db.BudgetLine),
		activeProjectBudgets: make(map[uuid.UUID]float64),
	}
}

func (m *mockRepository) CreateProcurementPlan(ctx context.Context, arg db.CreateProcurementPlanParams) (db.ProcurementPlan, error) {
	plan := db.ProcurementPlan{
		ID:         uuid.New(),
		ProjectID:  arg.ProjectID,
		PlanName:   arg.PlanName,
		FiscalYear: arg.FiscalYear,
		Status:     arg.Status,
		CreatedBy:  arg.CreatedBy,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	m.plans[plan.ID] = plan
	return plan, nil
}

func (m *mockRepository) GetProcurementPlanByID(ctx context.Context, id uuid.UUID) (db.ProcurementPlan, error) {
	p, ok := m.plans[id]
	if !ok {
		return db.ProcurementPlan{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockRepository) ListProcurementPlans(_ context.Context, _ int32, _ int32, _ string) ([]db.ProcurementPlan, error) {
	result := make([]db.ProcurementPlan, 0, len(m.plans))
	for _, p := range m.plans {
		result = append(result, p)
	}
	return result, nil
}

func (m *mockRepository) CountProcurementPlans(_ context.Context, _ string) (int64, error) {
	return int64(len(m.plans)), nil
}

func (m *mockRepository) ListProcurementPlansByProject(ctx context.Context, arg db.ListProcurementPlansByProjectParams) ([]db.ProcurementPlan, error) {
	var result []db.ProcurementPlan
	for _, p := range m.plans {
		if p.ProjectID == arg.ProjectID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockRepository) UpdateProcurementPlan(ctx context.Context, arg db.UpdateProcurementPlanParams) (db.ProcurementPlan, error) {
	p, ok := m.plans[arg.ID]
	if !ok {
		return db.ProcurementPlan{}, pgx.ErrNoRows
	}
	p.PlanName = arg.PlanName
	p.FiscalYear = arg.FiscalYear
	p.Status = arg.Status
	p.UpdatedAt = time.Now()
	m.plans[arg.ID] = p
	return p, nil
}

func (m *mockRepository) ApproveProcurementPlan(ctx context.Context, arg db.ApproveProcurementPlanParams) error {
	p, ok := m.plans[arg.ID]
	if !ok {
		return pgx.ErrNoRows
	}
	p.Status = "approved"
	p.ApprovedBy = arg.ApprovedBy
	p.ApprovedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	p.UpdatedAt = time.Now()
	m.plans[arg.ID] = p
	return nil
}

func (m *mockRepository) LockProcurementPlan(ctx context.Context, id uuid.UUID) error {
	p, ok := m.plans[id]
	if !ok {
		return pgx.ErrNoRows
	}
	p.Status = "locked"
	p.LockedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
	p.UpdatedAt = time.Now()
	m.plans[id] = p
	return nil
}

func (m *mockRepository) CreateProcurementPackage(ctx context.Context, arg db.CreateProcurementPackageParams) (db.ProcurementPackage, error) {
	pkg := db.ProcurementPackage{
		ID:                  uuid.New(),
		PlanID:              arg.PlanID,
		PackageCode:         arg.PackageCode,
		Description:         arg.Description,
		WbsID:               arg.WbsID,
		CostCodeID:          arg.CostCodeID,
		BudgetLineID:        arg.BudgetLineID,
		EstimatedValue:      arg.EstimatedValue,
		ProcurementRoute:    arg.ProcurementRoute,
		RiskLevel:           arg.RiskLevel,
		PlannedRfqDate:      arg.PlannedRfqDate,
		PlannedPoDate:       arg.PlannedPoDate,
		PlannedDeliveryDate: arg.PlannedDeliveryDate,
		Status:              arg.Status,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
	m.packages[pkg.ID] = pkg
	return pkg, nil
}

func (m *mockRepository) GetProcurementPackageByID(ctx context.Context, id uuid.UUID) (db.ProcurementPackage, error) {
	p, ok := m.packages[id]
	if !ok {
		return db.ProcurementPackage{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockRepository) ListProcurementPackagesByPlan(ctx context.Context, planID uuid.UUID) ([]db.ProcurementPackage, error) {
	var result []db.ProcurementPackage
	for _, p := range m.packages {
		if p.PlanID == planID {
			result = append(result, p)
		}
	}
	return result, nil
}

func (m *mockRepository) UpdateProcurementPackage(ctx context.Context, arg db.UpdateProcurementPackageParams) (db.ProcurementPackage, error) {
	p, ok := m.packages[arg.ID]
	if !ok {
		return db.ProcurementPackage{}, pgx.ErrNoRows
	}
	p.Description = arg.Description
	p.EstimatedValue = arg.EstimatedValue
	p.ProcurementRoute = arg.ProcurementRoute
	p.RiskLevel = arg.RiskLevel
	p.PlannedRfqDate = arg.PlannedRfqDate
	p.PlannedPoDate = arg.PlannedPoDate
	p.PlannedDeliveryDate = arg.PlannedDeliveryDate
	p.UpdatedAt = time.Now()
	m.packages[arg.ID] = p
	return p, nil
}

func (m *mockRepository) SumPackageEstimatedValueByPlan(ctx context.Context, planID uuid.UUID) (pgtype.Numeric, error) {
	var total float64
	for _, p := range m.packages {
		if p.PlanID == planID {
			total += numericToFloat64(p.EstimatedValue)
		}
	}
	return float64ToNumeric(total), nil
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

func (m *mockRepository) GetActiveProjectBudgetTotal(ctx context.Context, projectID uuid.UUID) (float64, error) {
	total, ok := m.activeProjectBudgets[projectID]
	if !ok {
		return 0, pgx.ErrNoRows
	}
	return total, nil
}

func (m *mockRepository) GetBudgetLineByProjectWBSCostCode(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (db.BudgetLine, error) {
	for _, bl := range m.budgetLines {
		if bl.ProjectID == projectID && bl.WbsID == wbsID && bl.CostCodeID == costCodeID {
			return bl, nil
		}
	}
	return db.BudgetLine{}, pgx.ErrNoRows
}

func (m *mockRepository) GetWBSAllocatedBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error) {
	total := 0.0
	for _, bl := range m.budgetLines {
		if bl.ProjectID == projectID && bl.WbsID == wbsID {
			total += numericToFloat64(bl.ApprovedBudget)
		}
	}
	return total, nil
}

// --- Mock Budget Validator ---

type mockBudgetValidator struct{}

func (m *mockBudgetValidator) CheckBudgetAvailability(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID, amount float64) (*budget.CheckResult, error) {
	return &budget.CheckResult{Available: true, AvailableBudget: 1000000}, nil
}

func (m *mockBudgetValidator) AddCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error {
	return nil
}

func (m *mockBudgetValidator) ReleaseCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error {
	return nil
}

// --- Test Helpers ---

func setupTestService() (Service, *mockRepository) {
	repo := newMockRepository()
	svc := NewService(repo, &mockBudgetValidator{})
	return svc, repo
}

func seedActiveProject(repo *mockRepository) uuid.UUID {
	id := uuid.New()
	repo.projects[id] = db.Project{
		ID:     id,
		Status: "active",
		Name:   "Test Project",
	}
	return id
}

func seedWBS(repo *mockRepository, projectID uuid.UUID) uuid.UUID {
	id := uuid.New()
	repo.wbs[id] = db.Wb{
		ID:        id,
		ProjectID: projectID,
		Code:      "WBS-001",
		Name:      "Test WBS",
	}
	return id
}

func seedCostCode(repo *mockRepository, projectID uuid.UUID) uuid.UUID {
	id := uuid.New()
	repo.costCodes[id] = db.CostCode{
		ID:        id,
		ProjectID: projectID,
		Code:      "CC-001",
		Name:      "Test Cost Code",
		Category:  "Materials",
	}
	return id
}

func seedBudgetLine(repo *mockRepository, projectID, wbsID, costCodeID uuid.UUID, approved float64) uuid.UUID {
	id := uuid.New()
	repo.budgetLines[id] = db.BudgetLine{
		ID:             id,
		ProjectID:      projectID,
		WbsID:          wbsID,
		CostCodeID:     costCodeID,
		ApprovedBudget: float64ToNumeric(approved),
		CommittedCost:  float64ToNumeric(0),
	}
	return id
}

// --- Tests ---

func TestCreatePlan_Success(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)

	plan, err := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Annual Procurement Plan 2026",
		FiscalYear: 2026,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if plan.Status != "draft" {
		t.Errorf("expected status draft, got %s", plan.Status)
	}
	if plan.PlanName != "Annual Procurement Plan 2026" {
		t.Errorf("expected plan name, got %s", plan.PlanName)
	}
}

func TestCreatePlan_ProjectNotFound(t *testing.T) {
	svc, _ := setupTestService()

	_, err := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  uuid.New().String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestCreatePlan_ProjectNotActive(t *testing.T) {
	svc, repo := setupTestService()
	id := uuid.New()
	repo.projects[id] = db.Project{ID: id, Status: "draft", Name: "Draft Project"}

	_, err := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  id.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	if err != ErrProjectNotActive {
		t.Errorf("expected ErrProjectNotActive, got %v", err)
	}
}

func TestAddPackage_Success(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 50000)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 500000)

	// Create a plan first
	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	pkg, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-001",
		Description:         "Structural Steel",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      100000,
		ProcurementRoute:    "competitive_rfq",
		RiskLevel:           "medium",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if pkg.PackageCode != "PKG-WBS-001-CC-001-001" {
		t.Errorf("expected generated package code, got %s", pkg.PackageCode)
	}
	if pkg.ProcurementRoute != "competitive_rfq" {
		t.Errorf("expected competitive_rfq, got %s", pkg.ProcurementRoute)
	}
}

func TestAddPackage_InvalidDateOrder_RfqAfterPo(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 50000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	// RFQ date AFTER PO date - should fail
	_, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-002",
		Description:         "Invalid dates",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      50000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-08-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})

	if err != ErrInvalidDateOrder {
		t.Errorf("expected ErrInvalidDateOrder, got %v", err)
	}
}

func TestAddPackage_InvalidDateOrder_PoAfterDelivery(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 50000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	// PO date AFTER delivery date - should fail
	_, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-003",
		Description:         "Invalid dates",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      50000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-10-01",
		PlannedDeliveryDate: "2026-09-01",
	})

	if err != ErrInvalidDateOrder {
		t.Errorf("expected ErrInvalidDateOrder, got %v", err)
	}
}

func TestApprovePlan_Success(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 500000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	// Add a package
	svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-001",
		Description:         "Steel",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      100000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})

	approverID := uuid.New()
	approved, err := svc.ApprovePlan(context.Background(), plan.ID, approverID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if approved.Status != "locked" {
		t.Errorf("expected status locked, got %s", approved.Status)
	}
}

func TestApprovePlan_NoPackages(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Empty Plan",
		FiscalYear: 2026,
	})

	_, err := svc.ApprovePlan(context.Background(), plan.ID, uuid.New())
	if err != ErrNoPackages {
		t.Errorf("expected ErrNoPackages, got %v", err)
	}
}

func TestCheckBudgetOverrun_ReturnsSummaryWithinBudget(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 500000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	_, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-001",
		Description:         "Steel",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      100000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})
	if err != nil {
		t.Fatalf("expected no package error, got %v", err)
	}

	check, err := svc.CheckBudgetOverrun(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if check == nil {
		t.Fatal("expected budget check result, got nil")
	}
	if check.Status != "within_budget" {
		t.Errorf("expected within_budget status, got %s", check.Status)
	}
	if check.TotalEstimatedBudget != 500000 {
		t.Errorf("expected total estimated 500000, got %f", check.TotalEstimatedBudget)
	}
	if check.AvailableBudget != 500000 {
		t.Errorf("expected available budget 500000, got %f", check.AvailableBudget)
	}
	if check.IsOverrun || check.OverrunAmount != 0 {
		t.Errorf("expected no overrun, got isOverrun=%v amount=%f", check.IsOverrun, check.OverrunAmount)
	}
}

func TestCheckBudgetOverrun_UsesActiveProjectBudgetTotal(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	repo.activeProjectBudgets[projectID] = 1000000000
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 300000000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	_, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-001",
		Description:         "Steel",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      300000000,
		ProcurementRoute:    "competitive_rfq",
		RiskLevel:           "medium",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})
	if err != nil {
		t.Fatalf("expected no package error, got %v", err)
	}

	check, err := svc.CheckBudgetOverrun(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if check.AvailableBudget != 1000000000 {
		t.Errorf("expected available budget 1000000000, got %f", check.AvailableBudget)
	}
	if check.OverrunAmount != 0 || check.IsOverrun {
		t.Errorf("expected no overrun, got isOverrun=%v amount=%f", check.IsOverrun, check.OverrunAmount)
	}
}

func TestCheckBudgetOverrun_ReturnsOverrun(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	repo.activeProjectBudgets[projectID] = 100000
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 200000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	_, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-001",
		Description:         "Steel",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      300000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})
	if err != nil {
		t.Fatalf("expected no package error, got %v", err)
	}

	check, err := svc.CheckBudgetOverrun(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if check == nil {
		t.Fatal("expected budget check result, got nil")
	}
	if check.Status != "overrun" {
		t.Errorf("expected overrun status, got %s", check.Status)
	}
	if !check.IsOverrun {
		t.Error("expected overrun flag to be true")
	}
	if check.OverrunAmount != 100000 {
		t.Errorf("expected overrun amount 100000, got %f", check.OverrunAmount)
	}
}

func TestCheckBudgetOverrun_CountsDistinctBudgetLinesWithSameCostCode(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	firstWBSID := seedWBS(repo, projectID)
	secondWBSID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, firstWBSID, costCodeID, 200000)
	seedBudgetLine(repo, projectID, secondWBSID, costCodeID, 200000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	packageCodes := []string{"PKG-A", "PKG-B"}
	for index, wbsID := range []uuid.UUID{firstWBSID, secondWBSID} {
		_, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
			PackageCode:         packageCodes[index],
			Description:         "Package",
			WbsID:               wbsID.String(),
			CostCodeID:          costCodeID.String(),
			EstimatedValue:      150000,
			ProcurementRoute:    "simple_rfq",
			RiskLevel:           "low",
			PlannedRfqDate:      "2026-06-01",
			PlannedPoDate:       "2026-07-01",
			PlannedDeliveryDate: "2026-09-01",
		})
		if err != nil {
			t.Fatalf("expected no package error, got %v", err)
		}
	}

	check, err := svc.CheckBudgetOverrun(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if check == nil {
		t.Fatal("expected budget check result, got nil")
	}
	if check.TotalEstimatedBudget != 400000 {
		t.Errorf("expected total estimated 400000, got %f", check.TotalEstimatedBudget)
	}
	if check.AvailableBudget != 400000 {
		t.Errorf("expected available budget 400000, got %f", check.AvailableBudget)
	}
	if check.IsOverrun {
		t.Errorf("expected no overrun, got amount %f", check.OverrunAmount)
	}
}

func TestUpdatePackage_BaselineReadOnly(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 500000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	pkg, _ := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-001",
		Description:         "Steel",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      100000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})

	// Approve the plan (locks baseline)
	svc.ApprovePlan(context.Background(), plan.ID, uuid.New())

	// Try to modify a baselined field - should fail
	newDesc := "Modified Description"
	_, err := svc.UpdatePackage(context.Background(), plan.ID, pkg.ID, UpdatePackageInput{
		Description: &newDesc,
	})

	if err != ErrBaselineFieldReadOnly {
		t.Errorf("expected ErrBaselineFieldReadOnly, got %v", err)
	}
}

func TestGetRoadmap_LongLeadItems(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	wbsID := seedWBS(repo, projectID)
	costCodeID := seedCostCode(repo, projectID)
	seedBudgetLine(repo, projectID, wbsID, costCodeID, 1000000)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	// Short-lead item (30 days between PO and delivery)
	svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-SHORT",
		Description:         "Short lead item",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      50000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-07-31",
	})

	// Long-lead item (120 days between PO and delivery > 84 days threshold)
	svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-LONG",
		Description:         "Long lead item - imported equipment",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      200000,
		ProcurementRoute:    "formal_tender",
		RiskLevel:           "high",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-10-29",
	})

	roadmap, err := svc.GetRoadmap(context.Background(), plan.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if roadmap.TotalPackages != 2 {
		t.Errorf("expected 2 packages, got %d", roadmap.TotalPackages)
	}
	if len(roadmap.LongLeadItems) != 1 {
		t.Errorf("expected 1 long-lead item, got %d", len(roadmap.LongLeadItems))
	}
	if len(roadmap.LongLeadItems) > 0 && roadmap.LongLeadItems[0].Description != "Long lead item - imported equipment" {
		t.Errorf("expected long-lead package, got %s", roadmap.LongLeadItems[0].Description)
	}
}

func TestAddPackage_WBSNotBelongToProject(t *testing.T) {
	svc, repo := setupTestService()
	projectID := seedActiveProject(repo)
	otherProjectID := uuid.New()
	repo.projects[otherProjectID] = db.Project{ID: otherProjectID, Status: "active"}

	// WBS belongs to a different project
	wbsID := uuid.New()
	repo.wbs[wbsID] = db.Wb{ID: wbsID, ProjectID: otherProjectID}
	costCodeID := seedCostCode(repo, projectID)

	plan, _ := svc.CreatePlan(context.Background(), uuid.New(), CreatePlanInput{
		ProjectID:  projectID.String(),
		PlanName:   "Test Plan",
		FiscalYear: 2026,
	})

	_, err := svc.AddPackage(context.Background(), plan.ID, AddPackageInput{
		PackageCode:         "PKG-001",
		Description:         "Test",
		WbsID:               wbsID.String(),
		CostCodeID:          costCodeID.String(),
		EstimatedValue:      50000,
		ProcurementRoute:    "simple_rfq",
		RiskLevel:           "low",
		PlannedRfqDate:      "2026-06-01",
		PlannedPoDate:       "2026-07-01",
		PlannedDeliveryDate: "2026-09-01",
	})

	if err != ErrWBSNotFound {
		t.Errorf("expected ErrWBSNotFound, got %v", err)
	}
}
