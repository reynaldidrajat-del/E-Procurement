package budgets

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// mockRepository implements Repository for testing.
type mockRepository struct {
	projects     map[uuid.UUID]db.Project
	wbs          map[uuid.UUID]db.Wb
	costCodes    map[uuid.UUID]db.CostCode
	budgetLines  map[uuid.UUID]db.BudgetLine
	wbsByProject map[uuid.UUID][]db.Wb
	ccByProject  map[uuid.UUID][]db.CostCode
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		projects:     make(map[uuid.UUID]db.Project),
		wbs:          make(map[uuid.UUID]db.Wb),
		costCodes:    make(map[uuid.UUID]db.CostCode),
		budgetLines:  make(map[uuid.UUID]db.BudgetLine),
		wbsByProject: make(map[uuid.UUID][]db.Wb),
		ccByProject:  make(map[uuid.UUID][]db.CostCode),
	}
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
	cc, ok := m.costCodes[id]
	if !ok {
		return db.CostCode{}, pgx.ErrNoRows
	}
	return cc, nil
}

func (m *mockRepository) ListWBSByProject(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error) {
	return m.wbsByProject[projectID], nil
}

func (m *mockRepository) ListCostCodesByProject(ctx context.Context, projectID uuid.UUID) ([]db.CostCode, error) {
	return m.ccByProject[projectID], nil
}

func (m *mockRepository) GetBudgetLineByKeys(ctx context.Context, arg db.GetBudgetLineByKeysParams) (db.BudgetLine, error) {
	for _, bl := range m.budgetLines {
		if bl.ProjectID == arg.ProjectID && bl.WbsID == arg.WbsID && bl.CostCodeID == arg.CostCodeID {
			return bl, nil
		}
	}
	return db.BudgetLine{}, pgx.ErrNoRows
}

func (m *mockRepository) GetBudgetLineByKeysForUpdate(ctx context.Context, arg db.GetBudgetLineByKeysForUpdateParams) (db.BudgetLine, error) {
	for _, bl := range m.budgetLines {
		if bl.ProjectID == arg.ProjectID && bl.WbsID == arg.WbsID && bl.CostCodeID == arg.CostCodeID {
			return bl, nil
		}
	}
	return db.BudgetLine{}, pgx.ErrNoRows
}

func (m *mockRepository) CreateBudgetLine(ctx context.Context, arg db.CreateBudgetLineParams) (db.BudgetLine, error) {
	id := uuid.New()
	bl := db.BudgetLine{
		ID:                id,
		ProjectID:         arg.ProjectID,
		WbsID:             arg.WbsID,
		CostCodeID:        arg.CostCodeID,
		OriginalBudget:    arg.OriginalBudget,
		ApprovedBudget:    arg.ApprovedBudget,
		RevisedBudget:     arg.RevisedBudget,
		CommittedCost:     arg.CommittedCost,
		ActualCost:        arg.ActualCost,
		ForecastFinalCost: arg.ForecastFinalCost,
		IsLocked:          false,
	}
	m.budgetLines[id] = bl
	return bl, nil
}

func (m *mockRepository) CreateBudgetLineWithFlags(ctx context.Context, arg db.CreateBudgetLineWithFlagsParams) (db.BudgetLine, error) {
	id := uuid.New()
	bl := db.BudgetLine{
		ID:                id,
		ProjectID:         arg.ProjectID,
		WbsID:             arg.WbsID,
		CostCodeID:        arg.CostCodeID,
		OriginalBudget:    arg.OriginalBudget,
		ApprovedBudget:    arg.ApprovedBudget,
		RevisedBudget:     arg.RevisedBudget,
		CommittedCost:     arg.CommittedCost,
		ActualCost:        arg.ActualCost,
		ForecastFinalCost: arg.ForecastFinalCost,
		IsContingency:     arg.IsContingency,
		IsUnbudgeted:      arg.IsUnbudgeted,
		Notes:             arg.Notes,
	}
	m.budgetLines[id] = bl
	return bl, nil
}

func (m *mockRepository) GetBudgetLineByID(ctx context.Context, id uuid.UUID) (db.BudgetLine, error) {
	bl, ok := m.budgetLines[id]
	if !ok {
		return db.BudgetLine{}, pgx.ErrNoRows
	}
	return bl, nil
}

func (m *mockRepository) ListBudgetLinesByProject(ctx context.Context, projectID uuid.UUID) ([]db.BudgetLine, error) {
	var result []db.BudgetLine
	for _, bl := range m.budgetLines {
		if bl.ProjectID == projectID {
			result = append(result, bl)
		}
	}
	return result, nil
}

func (m *mockRepository) CountBudgetLinesByProject(ctx context.Context, projectID uuid.UUID) (int64, error) {
	var count int64
	for _, bl := range m.budgetLines {
		if bl.ProjectID == projectID {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) UpdateBudgetLine(ctx context.Context, arg db.UpdateBudgetLineParams) (db.BudgetLine, error) {
	bl, ok := m.budgetLines[arg.ID]
	if !ok {
		return db.BudgetLine{}, pgx.ErrNoRows
	}
	bl.OriginalBudget = arg.OriginalBudget
	bl.ApprovedBudget = arg.ApprovedBudget
	bl.RevisedBudget = arg.RevisedBudget
	bl.ForecastFinalCost = arg.ForecastFinalCost
	m.budgetLines[arg.ID] = bl
	return bl, nil
}

func (m *mockRepository) DeleteBudgetLine(ctx context.Context, id uuid.UUID) error {
	delete(m.budgetLines, id)
	return nil
}

func (m *mockRepository) LockBudgetLine(ctx context.Context, id uuid.UUID) error {
	bl, ok := m.budgetLines[id]
	if !ok {
		return pgx.ErrNoRows
	}
	bl.IsLocked = true
	m.budgetLines[id] = bl
	return nil
}

func (m *mockRepository) UnlockBudgetLine(ctx context.Context, id uuid.UUID) error {
	bl, ok := m.budgetLines[id]
	if !ok {
		return pgx.ErrNoRows
	}
	bl.IsLocked = false
	m.budgetLines[id] = bl
	return nil
}

func (m *mockRepository) AddCommittedCost(ctx context.Context, arg db.AddCommittedCostParams) error {
	return nil
}

func (m *mockRepository) ReleaseCommittedCost(ctx context.Context, arg db.ReleaseCommittedCostParams) error {
	return nil
}

func (m *mockRepository) AddActualCost(ctx context.Context, arg db.AddActualCostParams) error {
	return nil
}

func (m *mockRepository) FindApprovalMatrix(ctx context.Context, arg db.FindApprovalMatrixParams) (db.ApprovalMatrix, error) {
	return db.ApprovalMatrix{ID: uuid.New()}, nil
}

func (m *mockRepository) CreateApprovalRequest(ctx context.Context, arg db.CreateApprovalRequestParams) (db.ApprovalRequest, error) {
	return db.ApprovalRequest{ID: uuid.New(), Status: "submitted"}, nil
}

func (m *mockRepository) ListApprovalMatrixSteps(ctx context.Context, matrixID uuid.UUID) ([]db.ApprovalMatrixStep, error) {
	return []db.ApprovalMatrixStep{}, nil
}

func (m *mockRepository) CreateApprovalStep(ctx context.Context, arg db.CreateApprovalStepParams) (db.ApprovalStep, error) {
	return db.ApprovalStep{ID: uuid.New()}, nil
}

func (m *mockRepository) GetBudgetTransferByID(ctx context.Context, id uuid.UUID) (db.BudgetTransfer, error) {
	return db.BudgetTransfer{}, pgx.ErrNoRows
}

func (m *mockRepository) ListBudgetTransfersByProject(ctx context.Context, projectID uuid.UUID) ([]db.BudgetTransfer, error) {
	return []db.BudgetTransfer{}, nil
}

func (m *mockRepository) ListBudgetTransferItemsByTransfer(ctx context.Context, transferID uuid.UUID) ([]db.BudgetTransferItem, error) {
	return []db.BudgetTransferItem{}, nil
}

func (m *mockRepository) CreateBudgetTransferWithItems(ctx context.Context, arg db.CreateBudgetTransferParams, items []BudgetTransferItemDraft) (db.BudgetTransfer, []db.BudgetTransferItem, error) {
	return db.BudgetTransfer{}, []db.BudgetTransferItem{}, nil
}

func (m *mockRepository) ApproveBudgetTransferAndApply(ctx context.Context, transferID, approvedBy uuid.UUID) (db.BudgetTransfer, error) {
	return db.BudgetTransfer{}, pgx.ErrNoRows
}

func (m *mockRepository) RejectBudgetTransfer(ctx context.Context, arg db.RejectBudgetTransferParams) (db.BudgetTransfer, error) {
	return db.BudgetTransfer{}, pgx.ErrNoRows
}

// Helper to set up a mock repo with a project, WBS, and cost codes.
func setupTestData() (*mockRepository, uuid.UUID, db.Wb, db.CostCode) {
	repo := newMockRepo()
	projectID := uuid.New()
	repo.projects[projectID] = db.Project{ID: projectID, ProjectCode: "PRJ001", Name: "Test Project"}

	wbsID := uuid.New()
	wbs := db.Wb{ID: wbsID, ProjectID: projectID, Code: "WBS001", Name: "Foundation", Level: 1}
	repo.wbs[wbsID] = wbs
	repo.wbsByProject[projectID] = []db.Wb{wbs}

	ccID := uuid.New()
	cc := db.CostCode{ID: ccID, ProjectID: projectID, Code: "CC001", Name: "Materials", Category: "material"}
	repo.costCodes[ccID] = cc
	repo.ccByProject[projectID] = []db.CostCode{cc}

	return repo, projectID, wbs, cc
}

func TestUploadBudget_Success(t *testing.T) {
	repo, projectID, _, _ := setupTestData()
	svc := NewService(repo)

	input := BudgetUploadRequest{
		Lines: []BudgetUploadLine{
			{WBSCode: "WBS001", CostCodeCode: "CC001", OriginalBudget: 100000, ApprovedBudget: 100000},
		},
	}

	result, err := svc.UploadBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SuccessCount != 1 {
		t.Errorf("expected 1 success, got %d", result.SuccessCount)
	}
	if result.ErrorCount != 0 {
		t.Errorf("expected 0 errors, got %d", result.ErrorCount)
	}
	if len(result.CreatedLines) != 1 {
		t.Errorf("expected 1 created line, got %d", len(result.CreatedLines))
	}
}

func TestUploadBudget_InvalidWBS(t *testing.T) {
	repo, projectID, _, _ := setupTestData()
	svc := NewService(repo)

	input := BudgetUploadRequest{
		Lines: []BudgetUploadLine{
			{WBSCode: "INVALID_WBS", CostCodeCode: "CC001", OriginalBudget: 50000, ApprovedBudget: 50000},
		},
	}

	result, err := svc.UploadBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SuccessCount != 0 {
		t.Errorf("expected 0 success, got %d", result.SuccessCount)
	}
	if result.ErrorCount != 1 {
		t.Errorf("expected 1 error, got %d", result.ErrorCount)
	}
	if len(result.Errors) != 1 {
		t.Fatalf("expected 1 error detail, got %d", len(result.Errors))
	}
	if result.Errors[0].LineNumber != 1 {
		t.Errorf("expected error on line 1, got %d", result.Errors[0].LineNumber)
	}
}

func TestUploadBudget_InvalidCostCode(t *testing.T) {
	repo, projectID, _, _ := setupTestData()
	svc := NewService(repo)

	input := BudgetUploadRequest{
		Lines: []BudgetUploadLine{
			{WBSCode: "WBS001", CostCodeCode: "INVALID_CC", OriginalBudget: 50000, ApprovedBudget: 50000},
		},
	}

	result, err := svc.UploadBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.SuccessCount != 0 {
		t.Errorf("expected 0 success, got %d", result.SuccessCount)
	}
	if result.ErrorCount != 1 {
		t.Errorf("expected 1 error, got %d", result.ErrorCount)
	}
}

func TestUploadBudget_ProjectNotFound(t *testing.T) {
	repo, _, _, _ := setupTestData()
	svc := NewService(repo)

	input := BudgetUploadRequest{
		Lines: []BudgetUploadLine{
			{WBSCode: "WBS001", CostCodeCode: "CC001", OriginalBudget: 50000, ApprovedBudget: 50000},
		},
	}

	_, err := svc.UploadBudget(context.Background(), uuid.New(), input)
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestUploadBudget_DuplicateLine(t *testing.T) {
	repo, projectID, wbs, cc := setupTestData()
	svc := NewService(repo)

	// Pre-create a budget line
	blID := uuid.New()
	repo.budgetLines[blID] = db.BudgetLine{
		ID: blID, ProjectID: projectID, WbsID: wbs.ID, CostCodeID: cc.ID,
		OriginalBudget: float64ToNumeric(100000), ApprovedBudget: float64ToNumeric(100000),
	}

	input := BudgetUploadRequest{
		Lines: []BudgetUploadLine{
			{WBSCode: "WBS001", CostCodeCode: "CC001", OriginalBudget: 50000, ApprovedBudget: 50000},
		},
	}

	result, err := svc.UploadBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ErrorCount != 1 {
		t.Errorf("expected 1 error for duplicate, got %d", result.ErrorCount)
	}
}

func TestUploadBudget_MixedValidInvalid(t *testing.T) {
	repo, projectID, _, _ := setupTestData()
	// Add a second WBS
	wbs2ID := uuid.New()
	wbs2 := db.Wb{ID: wbs2ID, ProjectID: projectID, Code: "WBS002", Name: "Structure", Level: 1}
	repo.wbs[wbs2ID] = wbs2
	repo.wbsByProject[projectID] = append(repo.wbsByProject[projectID], wbs2)

	svc := NewService(repo)

	input := BudgetUploadRequest{
		Lines: []BudgetUploadLine{
			{WBSCode: "WBS001", CostCodeCode: "CC001", OriginalBudget: 100000, ApprovedBudget: 100000},
			{WBSCode: "INVALID", CostCodeCode: "CC001", OriginalBudget: 50000, ApprovedBudget: 50000},
			{WBSCode: "WBS002", CostCodeCode: "CC001", OriginalBudget: 75000, ApprovedBudget: 75000},
		},
	}

	result, err := svc.UploadBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.TotalLines != 3 {
		t.Errorf("expected 3 total lines, got %d", result.TotalLines)
	}
	if result.SuccessCount != 2 {
		t.Errorf("expected 2 successes, got %d", result.SuccessCount)
	}
	if result.ErrorCount != 1 {
		t.Errorf("expected 1 error, got %d", result.ErrorCount)
	}
}

func TestLockBudget_LockAll(t *testing.T) {
	repo, projectID, wbs, cc := setupTestData()
	svc := NewService(repo)

	// Create budget lines
	bl1ID := uuid.New()
	repo.budgetLines[bl1ID] = db.BudgetLine{
		ID: bl1ID, ProjectID: projectID, WbsID: wbs.ID, CostCodeID: cc.ID, IsLocked: false,
	}

	input := BudgetLockRequest{LockAll: true}
	count, err := svc.LockBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 1 {
		t.Errorf("expected 1 locked, got %d", count)
	}
	if !repo.budgetLines[bl1ID].IsLocked {
		t.Error("expected budget line to be locked")
	}
}

func TestLockBudget_AlreadyLocked(t *testing.T) {
	repo, projectID, wbs, cc := setupTestData()
	svc := NewService(repo)

	bl1ID := uuid.New()
	repo.budgetLines[bl1ID] = db.BudgetLine{
		ID: bl1ID, ProjectID: projectID, WbsID: wbs.ID, CostCodeID: cc.ID, IsLocked: true,
	}

	input := BudgetLockRequest{LockAll: true}
	count, err := svc.LockBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if count != 0 {
		t.Errorf("expected 0 locked (already locked), got %d", count)
	}
}

func TestLockBudget_NoBudgetLines(t *testing.T) {
	repo, projectID, _, _ := setupTestData()
	svc := NewService(repo)

	input := BudgetLockRequest{LockAll: true}
	_, err := svc.LockBudget(context.Background(), projectID, input)
	if err != ErrNoBudgetLines {
		t.Errorf("expected ErrNoBudgetLines, got %v", err)
	}
}

func TestGetBudgetSummary_Success(t *testing.T) {
	repo, projectID, wbs, cc := setupTestData()
	svc := NewService(repo)

	bl1ID := uuid.New()
	repo.budgetLines[bl1ID] = db.BudgetLine{
		ID: bl1ID, ProjectID: projectID, WbsID: wbs.ID, CostCodeID: cc.ID,
		OriginalBudget:    float64ToNumeric(100000),
		ApprovedBudget:    float64ToNumeric(100000),
		RevisedBudget:     float64ToNumeric(0),
		CommittedCost:     float64ToNumeric(30000),
		ActualCost:        float64ToNumeric(10000),
		ForecastFinalCost: float64ToNumeric(95000),
		IsLocked:          true,
	}

	summary, err := svc.GetBudgetSummary(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if summary.LineCount != 1 {
		t.Errorf("expected 1 line, got %d", summary.LineCount)
	}
	if summary.LockedCount != 1 {
		t.Errorf("expected 1 locked, got %d", summary.LockedCount)
	}
	if summary.TotalApprovedBudget != 100000 {
		t.Errorf("expected total approved 100000, got %f", summary.TotalApprovedBudget)
	}
	if summary.TotalCommittedCost != 30000 {
		t.Errorf("expected total committed 30000, got %f", summary.TotalCommittedCost)
	}
	// Available = Approved - Committed = 100000 - 30000 = 70000
	if summary.TotalAvailableBudget != 70000 {
		t.Errorf("expected total available 70000, got %f", summary.TotalAvailableBudget)
	}
}

func TestGetBudgetSummary_ProjectNotFound(t *testing.T) {
	repo, _, _, _ := setupTestData()
	svc := NewService(repo)

	_, err := svc.GetBudgetSummary(context.Background(), uuid.New())
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestGetBudgetSummary_AvailableBudgetCalculation(t *testing.T) {
	repo, projectID, wbs, cc := setupTestData()
	svc := NewService(repo)

	// Add second WBS and cost code
	wbs2ID := uuid.New()
	wbs2 := db.Wb{ID: wbs2ID, ProjectID: projectID, Code: "WBS002", Name: "Structure", Level: 1}
	repo.wbs[wbs2ID] = wbs2
	repo.wbsByProject[projectID] = append(repo.wbsByProject[projectID], wbs2)

	cc2ID := uuid.New()
	cc2 := db.CostCode{ID: cc2ID, ProjectID: projectID, Code: "CC002", Name: "Labor", Category: "labor"}
	repo.costCodes[cc2ID] = cc2
	repo.ccByProject[projectID] = append(repo.ccByProject[projectID], cc2)

	bl1ID := uuid.New()
	repo.budgetLines[bl1ID] = db.BudgetLine{
		ID: bl1ID, ProjectID: projectID, WbsID: wbs.ID, CostCodeID: cc.ID,
		ApprovedBudget: float64ToNumeric(200000),
		CommittedCost:  float64ToNumeric(50000),
	}
	bl2ID := uuid.New()
	repo.budgetLines[bl2ID] = db.BudgetLine{
		ID: bl2ID, ProjectID: projectID, WbsID: wbs2ID, CostCodeID: cc2ID,
		ApprovedBudget: float64ToNumeric(300000),
		CommittedCost:  float64ToNumeric(100000),
	}

	summary, err := svc.GetBudgetSummary(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Total available = (200000-50000) + (300000-100000) = 150000 + 200000 = 350000
	if summary.TotalAvailableBudget != 350000 {
		t.Errorf("expected total available 350000, got %f", summary.TotalAvailableBudget)
	}
}

// Ensure unused imports don't cause issues
var _ = pgtype.Numeric{}
