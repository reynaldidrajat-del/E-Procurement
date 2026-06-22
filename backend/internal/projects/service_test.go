package projects

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nicofx/e-procurement/backend/internal/approval"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// mockRepository implements Repository for testing.
type mockRepository struct {
	projects     map[uuid.UUID]db.Project
	projectCode  map[string]db.Project
	wbs          map[uuid.UUID]db.Wb
	wbsByProject map[uuid.UUID][]db.Wb
	costCodes    map[uuid.UUID]db.CostCode
	ccByProject  map[uuid.UUID][]db.CostCode
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		projects:     make(map[uuid.UUID]db.Project),
		projectCode:  make(map[string]db.Project),
		wbs:          make(map[uuid.UUID]db.Wb),
		wbsByProject: make(map[uuid.UUID][]db.Wb),
		costCodes:    make(map[uuid.UUID]db.CostCode),
		ccByProject:  make(map[uuid.UUID][]db.CostCode),
	}
}

func (m *mockRepository) CreateProject(ctx context.Context, arg db.CreateProjectParams) (db.Project, error) {
	id := uuid.New()
	p := db.Project{
		ID:          id,
		ProjectCode: arg.ProjectCode,
		Name:        arg.Name,
		Location:    arg.Location,
		StartDate:   arg.StartDate,
		EndDate:     arg.EndDate,
		Status:      arg.Status,
		CreatedBy:   arg.CreatedBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	m.projects[id] = p
	m.projectCode[arg.ProjectCode] = p
	return p, nil
}

func (m *mockRepository) GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return db.Project{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockRepository) GetProjectByCode(ctx context.Context, code string) (db.Project, error) {
	p, ok := m.projectCode[code]
	if !ok {
		return db.Project{}, pgx.ErrNoRows
	}
	return p, nil
}

func (m *mockRepository) ListProjects(ctx context.Context, arg db.ListProjectsParams) ([]db.Project, error) {
	var result []db.Project
	for _, p := range m.projects {
		result = append(result, p)
	}
	// Apply pagination
	start := int(arg.Offset)
	if start >= len(result) {
		return []db.Project{}, nil
	}
	end := start + int(arg.Limit)
	if end > len(result) {
		end = len(result)
	}
	return result[start:end], nil
}

func (m *mockRepository) ListProjectsByStatus(ctx context.Context, arg db.ListProjectsByStatusParams) ([]db.Project, error) {
	var result []db.Project
	for _, p := range m.projects {
		if p.Status == arg.Status {
			result = append(result, p)
		}
	}
	start := int(arg.Offset)
	if start >= len(result) {
		return []db.Project{}, nil
	}
	end := start + int(arg.Limit)
	if end > len(result) {
		end = len(result)
	}
	return result[start:end], nil
}

func (m *mockRepository) ListProjectBudgetOverviews(ctx context.Context) ([]db.ListProjectBudgetOverviewsRow, error) {
	return []db.ListProjectBudgetOverviewsRow{}, nil
}

func (m *mockRepository) CountProjects(ctx context.Context) (int64, error) {
	return int64(len(m.projects)), nil
}

func (m *mockRepository) UpdateProject(ctx context.Context, arg db.UpdateProjectParams) (db.Project, error) {
	p, ok := m.projects[arg.ID]
	if !ok {
		return db.Project{}, pgx.ErrNoRows
	}
	p.Name = arg.Name
	p.Location = arg.Location
	p.StartDate = arg.StartDate
	p.EndDate = arg.EndDate
	p.Status = arg.Status
	p.UpdatedAt = time.Now()
	m.projects[arg.ID] = p
	return p, nil
}

func (m *mockRepository) UpdateProjectStatus(ctx context.Context, id uuid.UUID, status string) (db.Project, error) {
	p, ok := m.projects[id]
	if !ok {
		return db.Project{}, pgx.ErrNoRows
	}
	p.Status = status
	p.UpdatedAt = time.Now()
	m.projects[id] = p
	return p, nil
}

func (m *mockRepository) CreateWBS(ctx context.Context, arg db.CreateWBSParams) (db.Wb, error) {
	id := uuid.New()
	w := db.Wb{
		ID:        id,
		ProjectID: arg.ProjectID,
		ParentID:  arg.ParentID,
		Code:      arg.Code,
		Name:      arg.Name,
		Level:     arg.Level,
		CreatedAt: time.Now(),
	}
	m.wbs[id] = w
	m.wbsByProject[arg.ProjectID] = append(m.wbsByProject[arg.ProjectID], w)
	return w, nil
}

func (m *mockRepository) GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error) {
	w, ok := m.wbs[id]
	if !ok {
		return db.Wb{}, pgx.ErrNoRows
	}
	return w, nil
}

func (m *mockRepository) ListWBSByProject(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error) {
	return m.wbsByProject[projectID], nil
}

func (m *mockRepository) ListWBSRoots(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error) {
	var roots []db.Wb
	for _, w := range m.wbsByProject[projectID] {
		if !w.ParentID.Valid {
			roots = append(roots, w)
		}
	}
	return roots, nil
}

func (m *mockRepository) ListWBSByParent(ctx context.Context, arg db.ListWBSByParentParams) ([]db.Wb, error) {
	var children []db.Wb
	for _, w := range m.wbsByProject[arg.ProjectID] {
		if w.ParentID.Valid && w.ParentID.Bytes == arg.ParentID.Bytes {
			children = append(children, w)
		}
	}
	return children, nil
}

func (m *mockRepository) CreateCostCode(ctx context.Context, arg db.CreateCostCodeParams) (db.CostCode, error) {
	id := uuid.New()
	cc := db.CostCode{
		ID:        id,
		ProjectID: arg.ProjectID,
		Code:      arg.Code,
		Name:      arg.Name,
		Category:  arg.Category,
		CreatedAt: time.Now(),
	}
	m.costCodes[id] = cc
	m.ccByProject[arg.ProjectID] = append(m.ccByProject[arg.ProjectID], cc)
	return cc, nil
}

func (m *mockRepository) GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error) {
	cc, ok := m.costCodes[id]
	if !ok {
		return db.CostCode{}, pgx.ErrNoRows
	}
	return cc, nil
}

func (m *mockRepository) ListCostCodesByProject(ctx context.Context, projectID uuid.UUID) ([]db.CostCode, error) {
	return m.ccByProject[projectID], nil
}

func (m *mockRepository) ListCostCodesByCategory(ctx context.Context, arg db.ListCostCodesByCategoryParams) ([]db.CostCode, error) {
	var result []db.CostCode
	for _, cc := range m.ccByProject[arg.ProjectID] {
		if cc.Category == arg.Category {
			result = append(result, cc)
		}
	}
	return result, nil
}

// mockBudgetChecker implements BudgetChecker for testing.
type mockBudgetChecker struct {
	projectsWithBudget map[uuid.UUID]bool
}

func newMockBudgetChecker() *mockBudgetChecker {
	return &mockBudgetChecker{
		projectsWithBudget: make(map[uuid.UUID]bool),
	}
}

func (m *mockBudgetChecker) HasProjectBudget(ctx context.Context, projectID uuid.UUID) (bool, error) {
	return m.projectsWithBudget[projectID], nil
}

type mockApprovalRequester struct {
	latest      *approval.ApprovalRequestResponse
	latestErr   error
	submitErr   error
	submitInput approval.SubmitApprovalInput
}

func (m *mockApprovalRequester) SubmitForApproval(ctx context.Context, userID uuid.UUID, input approval.SubmitApprovalInput) (*approval.ApprovalRequestResponse, error) {
	m.submitInput = input
	if m.submitErr != nil {
		return nil, m.submitErr
	}
	objectID, err := uuid.Parse(input.ObjectID)
	if err != nil {
		return nil, err
	}
	return &approval.ApprovalRequestResponse{
		ID:          uuid.New(),
		ObjectType:  input.ObjectType,
		ObjectID:    objectID,
		Status:      "submitted",
		SubmittedBy: userID,
		SubmittedAt: time.Now(),
		CreatedAt:   time.Now(),
	}, nil
}

func (m *mockApprovalRequester) GetLatestRequestByObject(ctx context.Context, objectType string, objectID uuid.UUID) (*approval.ApprovalRequestResponse, error) {
	if m.latestErr != nil {
		return nil, m.latestErr
	}
	if m.latest == nil {
		return nil, approval.ErrRequestNotFound
	}
	return m.latest, nil
}

// Helper to set up a project in the mock repo.
func setupProject(repo *mockRepository) uuid.UUID {
	id := uuid.New()
	p := db.Project{
		ID:          id,
		ProjectCode: "PRJ001",
		Name:        "Test Project",
		Status:      "active",
		CreatedBy:   uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	repo.projects[id] = p
	repo.projectCode["PRJ001"] = p
	return id
}

// --- Project Tests ---

func TestCreateProject_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := CreateProjectInput{
		ProjectCode: "PRJ001",
		Name:        "New Project",
		Location:    "Jakarta",
		StartDate:   "2025-01-01",
		EndDate:     "2025-12-31",
		Status:      "draft",
		CreatedBy:   uuid.New(),
	}

	result, err := svc.CreateProject(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ProjectCode != "PRJ001" {
		t.Errorf("expected project code PRJ001, got %s", result.ProjectCode)
	}
	if result.Name != "New Project" {
		t.Errorf("expected name 'New Project', got %s", result.Name)
	}
	if result.Status != "draft" {
		t.Errorf("expected status 'draft', got %s", result.Status)
	}
	if result.Location == nil || *result.Location != "Jakarta" {
		t.Errorf("expected location 'Jakarta', got %v", result.Location)
	}
	if result.StartDate == nil || *result.StartDate != "2025-01-01" {
		t.Errorf("expected start date '2025-01-01', got %v", result.StartDate)
	}
}

func TestCreateProject_DuplicateCode(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	setupProject(repo) // Creates PRJ001

	input := CreateProjectInput{
		ProjectCode: "PRJ001",
		Name:        "Another Project",
		Status:      "draft",
		CreatedBy:   uuid.New(),
	}

	_, err := svc.CreateProject(context.Background(), input)
	if err != ErrProjectCodeExists {
		t.Errorf("expected ErrProjectCodeExists, got %v", err)
	}
}

func TestCreateProject_NonDraftStatusRejected(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := CreateProjectInput{
		ProjectCode: "PRJ002",
		Name:        "Active Project",
		Status:      "active",
		CreatedBy:   uuid.New(),
	}

	_, err := svc.CreateProject(context.Background(), input)
	if err != ErrManualStatusChange {
		t.Errorf("expected ErrManualStatusChange, got %v", err)
	}
}

func TestGetProject_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	result, err := svc.GetProject(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ID != projectID {
		t.Errorf("expected ID %s, got %s", projectID, result.ID)
	}
	if result.ProjectCode != "PRJ001" {
		t.Errorf("expected project code PRJ001, got %s", result.ProjectCode)
	}
}

func TestGetProject_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	_, err := svc.GetProject(context.Background(), uuid.New())
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestListProjects_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	setupProject(repo)

	results, total, err := svc.ListProjects(context.Background(), 1, 20, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if total != 1 {
		t.Errorf("expected total 1, got %d", total)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result, got %d", len(results))
	}
}

func TestListProjects_FilterByStatus(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	setupProject(repo) // status = "active"

	// Filter by active - should find 1
	results, _, err := svc.ListProjects(context.Background(), 1, 20, "active")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 result for active, got %d", len(results))
	}

	// Filter by draft - should find 0
	results, _, err = svc.ListProjects(context.Background(), 1, 20, "draft")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected 0 results for draft, got %d", len(results))
	}
}

func TestListProjects_InvalidStatus(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	_, _, err := svc.ListProjects(context.Background(), 1, 20, "invalid_status")
	if err != ErrInvalidStatus {
		t.Errorf("expected ErrInvalidStatus, got %v", err)
	}
}

func TestUpdateProject_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	input := UpdateProjectInput{
		Name:      "Updated Project",
		Location:  "Surabaya",
		StartDate: "2025-02-01",
		EndDate:   "2025-11-30",
		Status:    "active",
	}

	result, err := svc.UpdateProject(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Name != "Updated Project" {
		t.Errorf("expected name 'Updated Project', got %s", result.Name)
	}
	if result.Location == nil || *result.Location != "Surabaya" {
		t.Errorf("expected location 'Surabaya', got %v", result.Location)
	}
}

func TestUpdateProject_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := UpdateProjectInput{
		Name:   "Updated",
		Status: "active",
	}

	_, err := svc.UpdateProject(context.Background(), uuid.New(), input)
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestUpdateProject_ManualStatusChangeRejected(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	// Set up a draft project
	projectID := uuid.New()
	p := db.Project{
		ID:          projectID,
		ProjectCode: "PRJ-DRAFT",
		Name:        "Draft Project",
		Status:      "draft",
		CreatedBy:   uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	repo.projects[projectID] = p
	repo.projectCode["PRJ-DRAFT"] = p

	input := UpdateProjectInput{
		Name:   "Draft Project",
		Status: "active",
	}

	_, err := svc.UpdateProject(context.Background(), projectID, input)
	if err != ErrManualStatusChange {
		t.Errorf("expected ErrManualStatusChange, got %v", err)
	}

	// Verify project status remains unchanged
	project, _ := repo.GetProjectByID(context.Background(), projectID)
	if project.Status != "draft" {
		t.Errorf("expected project status to remain 'draft', got %s", project.Status)
	}
}

func TestSubmitProject_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	projectID := uuid.New()
	p := db.Project{
		ID:          projectID,
		ProjectCode: "PRJ-BUDGETED",
		Name:        "Budgeted Project",
		Status:      "draft",
		CreatedBy:   uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	repo.projects[projectID] = p
	repo.projectCode["PRJ-BUDGETED"] = p

	bc := newMockBudgetChecker()
	bc.projectsWithBudget[projectID] = true
	svc.SetBudgetChecker(bc)
	approvalRequester := &mockApprovalRequester{}
	svc.SetApprovalRequester(approvalRequester)

	result, err := svc.SubmitProject(context.Background(), projectID, uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Project.Status != "submitted" {
		t.Errorf("expected project status 'submitted', got %s", result.Project.Status)
	}
	if result.ApprovalRequest == nil || result.ApprovalRequest.ObjectType != "project" {
		t.Fatalf("expected project approval request, got %+v", result.ApprovalRequest)
	}
	if approvalRequester.submitInput.ObjectType != "project" {
		t.Errorf("expected submit object_type project, got %s", approvalRequester.submitInput.ObjectType)
	}
}

func TestUpdateProject_ActivationSkippedWhenAlreadyActive(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	// Set up an already active project
	projectID := uuid.New()
	p := db.Project{
		ID:          projectID,
		ProjectCode: "PRJ-ACTIVE",
		Name:        "Active Project",
		Status:      "active",
		CreatedBy:   uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	repo.projects[projectID] = p
	repo.projectCode["PRJ-ACTIVE"] = p

	// Set up budget checker with NO budget (shouldn't matter since already active)
	bc := newMockBudgetChecker()
	svc.SetBudgetChecker(bc)

	input := UpdateProjectInput{
		Name:   "Active Project",
		Status: "active",
	}

	// Should succeed because the project is already active (no transition)
	result, err := svc.UpdateProject(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != "active" {
		t.Errorf("expected status 'active', got %s", result.Status)
	}
}

func TestSubmitProject_RequiresActiveBudget(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	projectID := uuid.New()
	p := db.Project{
		ID:          projectID,
		ProjectCode: "PRJ-NOCHECK",
		Name:        "No Check Project",
		Status:      "draft",
		CreatedBy:   uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	repo.projects[projectID] = p
	repo.projectCode["PRJ-NOCHECK"] = p

	bc := newMockBudgetChecker()
	svc.SetBudgetChecker(bc)
	svc.SetApprovalRequester(&mockApprovalRequester{})

	_, err := svc.SubmitProject(context.Background(), projectID, uuid.New())
	if err != ErrBudgetRequired {
		t.Errorf("expected ErrBudgetRequired, got %v", err)
	}
}

func TestSubmitProject_PreventsDuplicatePendingApproval(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	projectID := uuid.New()
	p := db.Project{
		ID:          projectID,
		ProjectCode: "PRJ-PENDING",
		Name:        "Pending Project",
		Status:      "draft",
		CreatedBy:   uuid.New(),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	repo.projects[projectID] = p
	repo.projectCode["PRJ-PENDING"] = p

	bc := newMockBudgetChecker()
	bc.projectsWithBudget[projectID] = true
	svc.SetBudgetChecker(bc)
	svc.SetApprovalRequester(&mockApprovalRequester{
		latest: &approval.ApprovalRequestResponse{
			ID:         uuid.New(),
			ObjectType: "project",
			ObjectID:   projectID,
			Status:     "submitted",
		},
	})

	_, err := svc.SubmitProject(context.Background(), projectID, uuid.New())
	if err != ErrApprovalInProgress {
		t.Errorf("expected ErrApprovalInProgress, got %v", err)
	}
}

// --- WBS Tests ---

func TestCreateWBS_RootLevel(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	input := CreateWBSInput{
		Code: "WBS001",
		Name: "Foundation",
	}

	result, err := svc.CreateWBS(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Code != "WBS001" {
		t.Errorf("expected code WBS001, got %s", result.Code)
	}
	if result.Level != 1 {
		t.Errorf("expected level 1, got %d", result.Level)
	}
	if result.ParentID != nil {
		t.Errorf("expected nil parent ID for root, got %v", result.ParentID)
	}
}

func TestCreateWBS_ChildLevel(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	// Create root WBS
	rootInput := CreateWBSInput{Code: "WBS001", Name: "Foundation"}
	root, err := svc.CreateWBS(context.Background(), projectID, rootInput)
	if err != nil {
		t.Fatalf("unexpected error creating root: %v", err)
	}

	// Create child WBS
	childInput := CreateWBSInput{
		ParentID: root.ID.String(),
		Code:     "WBS001.1",
		Name:     "Excavation",
	}

	child, err := svc.CreateWBS(context.Background(), projectID, childInput)
	if err != nil {
		t.Fatalf("unexpected error creating child: %v", err)
	}
	if child.Level != 2 {
		t.Errorf("expected level 2, got %d", child.Level)
	}
	if child.ParentID == nil || *child.ParentID != root.ID {
		t.Errorf("expected parent ID %s, got %v", root.ID, child.ParentID)
	}
}

func TestCreateWBS_MaxDepthExceeded(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	// Create a WBS at level 5 directly in the mock
	wbsID := uuid.New()
	repo.wbs[wbsID] = db.Wb{
		ID:        wbsID,
		ProjectID: projectID,
		Level:     5,
		Code:      "WBS-L5",
		Name:      "Level 5",
		CreatedAt: time.Now(),
	}

	// Try to create a child of level 5 (would be level 6)
	input := CreateWBSInput{
		ParentID: wbsID.String(),
		Code:     "WBS-L6",
		Name:     "Level 6 - Should Fail",
	}

	_, err := svc.CreateWBS(context.Background(), projectID, input)
	if err != ErrWBSMaxDepth {
		t.Errorf("expected ErrWBSMaxDepth, got %v", err)
	}
}

func TestCreateWBS_ParentNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	input := CreateWBSInput{
		ParentID: uuid.New().String(),
		Code:     "WBS002",
		Name:     "Orphan",
	}

	_, err := svc.CreateWBS(context.Background(), projectID, input)
	if err != ErrWBSParentNotFound {
		t.Errorf("expected ErrWBSParentNotFound, got %v", err)
	}
}

func TestCreateWBS_ParentProjectMismatch(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	// Create a WBS belonging to a different project
	otherProjectID := uuid.New()
	repo.projects[otherProjectID] = db.Project{ID: otherProjectID, ProjectCode: "PRJ002", Name: "Other"}

	wbsID := uuid.New()
	repo.wbs[wbsID] = db.Wb{
		ID:        wbsID,
		ProjectID: otherProjectID,
		Level:     1,
		Code:      "WBS-OTHER",
		Name:      "Other Project WBS",
		CreatedAt: time.Now(),
	}

	input := CreateWBSInput{
		ParentID: wbsID.String(),
		Code:     "WBS-CHILD",
		Name:     "Mismatched Parent",
	}

	_, err := svc.CreateWBS(context.Background(), projectID, input)
	if err != ErrWBSProjectMismatch {
		t.Errorf("expected ErrWBSProjectMismatch, got %v", err)
	}
}

func TestCreateWBS_ProjectNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := CreateWBSInput{Code: "WBS001", Name: "Foundation"}

	_, err := svc.CreateWBS(context.Background(), uuid.New(), input)
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestGetWBSTree_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	// Create root and child WBS nodes
	rootID := uuid.New()
	root := db.Wb{ID: rootID, ProjectID: projectID, Code: "WBS001", Name: "Foundation", Level: 1, CreatedAt: time.Now()}
	repo.wbs[rootID] = root

	childID := uuid.New()
	child := db.Wb{
		ID:        childID,
		ProjectID: projectID,
		ParentID:  pgtype.UUID{Bytes: rootID, Valid: true},
		Code:      "WBS001.1",
		Name:      "Excavation",
		Level:     2,
		CreatedAt: time.Now(),
	}
	repo.wbs[childID] = child
	repo.wbsByProject[projectID] = []db.Wb{root, child}

	tree, err := svc.GetWBSTree(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tree) != 1 {
		t.Fatalf("expected 1 root node, got %d", len(tree))
	}
	if tree[0].Code != "WBS001" {
		t.Errorf("expected root code WBS001, got %s", tree[0].Code)
	}
	if len(tree[0].Children) != 1 {
		t.Fatalf("expected 1 child, got %d", len(tree[0].Children))
	}
	if tree[0].Children[0].Code != "WBS001.1" {
		t.Errorf("expected child code WBS001.1, got %s", tree[0].Children[0].Code)
	}
}

func TestGetWBSTree_ProjectNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	_, err := svc.GetWBSTree(context.Background(), uuid.New())
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

// --- Cost Code Tests ---

func TestCreateCostCode_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	input := CreateCostCodeInput{
		Code:     "CC001",
		Name:     "Materials",
		Category: "material",
	}

	result, err := svc.CreateCostCode(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Code != "CC001" {
		t.Errorf("expected code CC001, got %s", result.Code)
	}
	if result.Name != "Materials" {
		t.Errorf("expected name 'Materials', got %s", result.Name)
	}
	if result.Category != "material" {
		t.Errorf("expected category 'material', got %s", result.Category)
	}
	if result.ProjectID != projectID {
		t.Errorf("expected project ID %s, got %s", projectID, result.ProjectID)
	}
}

func TestCreateCostCode_ProjectNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := CreateCostCodeInput{
		Code:     "CC001",
		Name:     "Materials",
		Category: "material",
	}

	_, err := svc.CreateCostCode(context.Background(), uuid.New(), input)
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}

func TestListCostCodes_All(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	// Add cost codes
	cc1 := db.CostCode{ID: uuid.New(), ProjectID: projectID, Code: "CC001", Name: "Materials", Category: "material", CreatedAt: time.Now()}
	cc2 := db.CostCode{ID: uuid.New(), ProjectID: projectID, Code: "CC002", Name: "Labor", Category: "labor", CreatedAt: time.Now()}
	repo.costCodes[cc1.ID] = cc1
	repo.costCodes[cc2.ID] = cc2
	repo.ccByProject[projectID] = []db.CostCode{cc1, cc2}

	results, err := svc.ListCostCodes(context.Background(), projectID, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("expected 2 cost codes, got %d", len(results))
	}
}

func TestListCostCodes_FilterByCategory(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)
	projectID := setupProject(repo)

	cc1 := db.CostCode{ID: uuid.New(), ProjectID: projectID, Code: "CC001", Name: "Materials", Category: "material", CreatedAt: time.Now()}
	cc2 := db.CostCode{ID: uuid.New(), ProjectID: projectID, Code: "CC002", Name: "Labor", Category: "labor", CreatedAt: time.Now()}
	repo.costCodes[cc1.ID] = cc1
	repo.costCodes[cc2.ID] = cc2
	repo.ccByProject[projectID] = []db.CostCode{cc1, cc2}

	results, err := svc.ListCostCodes(context.Background(), projectID, "material")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 {
		t.Errorf("expected 1 cost code for material, got %d", len(results))
	}
	if len(results) > 0 && results[0].Category != "material" {
		t.Errorf("expected category 'material', got %s", results[0].Category)
	}
}

func TestListCostCodes_ProjectNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	_, err := svc.ListCostCodes(context.Background(), uuid.New(), "")
	if err != ErrProjectNotFound {
		t.Errorf("expected ErrProjectNotFound, got %v", err)
	}
}
