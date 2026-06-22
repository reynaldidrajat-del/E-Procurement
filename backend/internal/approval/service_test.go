package approval

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// mockRepository implements Repository for testing.
type mockRepository struct {
	matrices     []db.ApprovalMatrix
	matrixSteps  map[uuid.UUID][]db.ApprovalMatrixStep
	requests     map[uuid.UUID]db.ApprovalRequest
	steps        map[uuid.UUID][]db.ApprovalStep
	userRoles    map[uuid.UUID][]uuid.UUID
	delegates    map[uuid.UUID]map[uuid.UUID]bool
	sodViolation bool
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		matrixSteps: make(map[uuid.UUID][]db.ApprovalMatrixStep),
		requests:    make(map[uuid.UUID]db.ApprovalRequest),
		steps:       make(map[uuid.UUID][]db.ApprovalStep),
		userRoles:   make(map[uuid.UUID][]uuid.UUID),
		delegates:   make(map[uuid.UUID]map[uuid.UUID]bool),
	}
}

func (m *mockRepository) ListApprovalMatrices(ctx context.Context) ([]db.ApprovalMatrix, error) {
	return m.matrices, nil
}

func (m *mockRepository) CreateApprovalMatrix(ctx context.Context, arg db.CreateApprovalMatrixParams) (db.ApprovalMatrix, error) {
	matrix := db.ApprovalMatrix{
		ID:               uuid.New(),
		ObjectType:       arg.ObjectType,
		MinValue:         arg.MinValue,
		MaxValue:         arg.MaxValue,
		RiskLevel:        arg.RiskLevel,
		ProcurementRoute: arg.ProcurementRoute,
		ProjectID:        arg.ProjectID,
		IsActive:         arg.IsActive,
		CreatedAt:        time.Now(),
	}
	m.matrices = append(m.matrices, matrix)
	return matrix, nil
}

func (m *mockRepository) GetApprovalMatrixByID(ctx context.Context, id uuid.UUID) (db.ApprovalMatrix, error) {
	for _, matrix := range m.matrices {
		if matrix.ID == id {
			return matrix, nil
		}
	}
	return db.ApprovalMatrix{}, ErrMatrixNotFound
}

func (m *mockRepository) DeleteApprovalMatrix(ctx context.Context, id uuid.UUID) error {
	return nil
}

func (m *mockRepository) FindApprovalMatrix(ctx context.Context, arg db.FindApprovalMatrixParams) (db.ApprovalMatrix, error) {
	for _, matrix := range m.matrices {
		if matrix.ObjectType == arg.ObjectType && matrix.IsActive {
			return matrix, nil
		}
	}
	return db.ApprovalMatrix{}, ErrNoMatchingMatrix
}

func (m *mockRepository) FindDirectAppointmentMatrix(ctx context.Context, objectType string) (db.ApprovalMatrix, error) {
	for _, matrix := range m.matrices {
		if matrix.ObjectType == objectType && matrix.ProcurementRoute.Valid && matrix.ProcurementRoute.String == "direct_appointment" {
			return matrix, nil
		}
	}
	return db.ApprovalMatrix{}, ErrNoMatchingMatrix
}

func (m *mockRepository) ListApprovalMatrixSteps(ctx context.Context, matrixID uuid.UUID) ([]db.ApprovalMatrixStep, error) {
	return m.matrixSteps[matrixID], nil
}

func (m *mockRepository) CreateApprovalMatrixStep(ctx context.Context, arg db.CreateApprovalMatrixStepParams) (db.ApprovalMatrixStep, error) {
	step := db.ApprovalMatrixStep{
		ID:             uuid.New(),
		MatrixID:       arg.MatrixID,
		StepOrder:      arg.StepOrder,
		ApproverRoleID: arg.ApproverRoleID,
		SlaHours:       arg.SlaHours,
	}
	m.matrixSteps[arg.MatrixID] = append(m.matrixSteps[arg.MatrixID], step)
	return step, nil
}

func (m *mockRepository) DeleteApprovalMatrixStepsByMatrix(ctx context.Context, matrixID uuid.UUID) error {
	delete(m.matrixSteps, matrixID)
	return nil
}

func (m *mockRepository) CreateApprovalRequest(ctx context.Context, arg db.CreateApprovalRequestParams) (db.ApprovalRequest, error) {
	req := db.ApprovalRequest{
		ID:          uuid.New(),
		ObjectType:  arg.ObjectType,
		ObjectID:    arg.ObjectID,
		MatrixID:    arg.MatrixID,
		Status:      arg.Status,
		SubmittedBy: arg.SubmittedBy,
		SubmittedAt: time.Now(),
		CreatedAt:   time.Now(),
	}
	m.requests[req.ID] = req
	return req, nil
}

func (m *mockRepository) GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (db.ApprovalRequest, error) {
	req, ok := m.requests[id]
	if !ok {
		return db.ApprovalRequest{}, ErrRequestNotFound
	}
	return req, nil
}

func (m *mockRepository) GetApprovalRequestByObject(ctx context.Context, objectType string, objectID uuid.UUID) (db.ApprovalRequest, error) {
	var latest db.ApprovalRequest
	var found bool
	for _, request := range m.requests {
		if request.ObjectType == objectType && request.ObjectID == objectID {
			if !found || request.CreatedAt.After(latest.CreatedAt) {
				latest = request
				found = true
			}
		}
	}
	if !found {
		return db.ApprovalRequest{}, pgx.ErrNoRows
	}
	return latest, nil
}

func (m *mockRepository) UpdateApprovalRequestStatus(ctx context.Context, arg db.UpdateApprovalRequestStatusParams) error {
	if req, ok := m.requests[arg.ID]; ok {
		req.Status = arg.Status
		m.requests[arg.ID] = req
	}
	return nil
}

func (m *mockRepository) CompleteApprovalRequest(ctx context.Context, arg db.CompleteApprovalRequestParams) error {
	if req, ok := m.requests[arg.ID]; ok {
		req.Status = arg.Status
		req.CompletedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
		m.requests[arg.ID] = req
	}
	return nil
}

func (m *mockRepository) CreateApprovalStep(ctx context.Context, arg db.CreateApprovalStepParams) (db.ApprovalStep, error) {
	step := db.ApprovalStep{
		ID:             uuid.New(),
		RequestID:      arg.RequestID,
		StepOrder:      arg.StepOrder,
		ApproverRoleID: arg.ApproverRoleID,
		ApproverID:     arg.ApproverID,
		SlaDeadline:    arg.SlaDeadline,
		CreatedAt:      time.Now(),
	}
	m.steps[arg.RequestID] = append(m.steps[arg.RequestID], step)
	return step, nil
}

func (m *mockRepository) GetCurrentApprovalStep(ctx context.Context, requestID uuid.UUID) (db.ApprovalStep, error) {
	steps := m.steps[requestID]
	for _, step := range steps {
		if !step.Decision.Valid {
			return step, nil
		}
	}
	return db.ApprovalStep{}, ErrStepNotFound
}

func (m *mockRepository) ListApprovalSteps(ctx context.Context, requestID uuid.UUID) ([]db.ApprovalStep, error) {
	return m.steps[requestID], nil
}

func (m *mockRepository) DecideApprovalStep(ctx context.Context, arg db.DecideApprovalStepParams) error {
	steps := m.steps
	for reqID, reqSteps := range steps {
		for i, step := range reqSteps {
			if step.ID == arg.ID {
				reqSteps[i].Decision = arg.Decision
				reqSteps[i].Remarks = arg.Remarks
				reqSteps[i].ApproverID = arg.ApproverID
				reqSteps[i].DelegateID = arg.DelegateID
				reqSteps[i].DecidedAt = pgtype.Timestamptz{Time: time.Now(), Valid: true}
				m.steps[reqID] = reqSteps
				return nil
			}
		}
	}
	return nil
}

func (m *mockRepository) ListPendingApprovalStepsByRole(ctx context.Context, roleID uuid.UUID) ([]db.ApprovalStep, error) {
	var result []db.ApprovalStep
	for _, reqSteps := range m.steps {
		for _, step := range reqSteps {
			if step.ApproverRoleID == roleID && !step.Decision.Valid {
				result = append(result, step)
			}
		}
	}
	return result, nil
}

func (m *mockRepository) UserHasRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, error) {
	roles := m.userRoles[userID]
	for _, r := range roles {
		if r == roleID {
			return true, nil
		}
	}
	return false, nil
}

func (m *mockRepository) IsUserDelegate(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, error) {
	if delegateMap, ok := m.delegates[userID]; ok {
		return delegateMap[roleID], nil
	}
	return false, nil
}

func (m *mockRepository) GetUserRoleIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	return m.userRoles[userID], nil
}

func (m *mockRepository) ListApprovalDelegates(ctx context.Context, userID uuid.UUID) ([]ApprovalDelegateRecord, error) {
	var records []ApprovalDelegateRecord
	for delegateUserID, roleMap := range m.delegates {
		for roleID, active := range roleMap {
			if active {
				records = append(records, ApprovalDelegateRecord{
					ID:               uuid.New(),
					UserID:           userID,
					UserName:         "Owner User",
					DelegateUserID:   delegateUserID,
					DelegateUserName: "Delegate User",
					RoleID:           roleID,
					RoleName:         "Role",
					StartDate:        time.Now(),
					IsActive:         true,
					CreatedAt:        time.Now(),
				})
			}
		}
	}
	return records, nil
}

func (m *mockRepository) CreateApprovalDelegate(ctx context.Context, arg CreateApprovalDelegateParams) (ApprovalDelegateRecord, error) {
	if m.delegates[arg.DelegateUserID] == nil {
		m.delegates[arg.DelegateUserID] = make(map[uuid.UUID]bool)
	}
	m.delegates[arg.DelegateUserID][arg.RoleID] = true
	return ApprovalDelegateRecord{
		ID:               uuid.New(),
		UserID:           arg.UserID,
		UserName:         "Owner User",
		DelegateUserID:   arg.DelegateUserID,
		DelegateUserName: "Delegate User",
		RoleID:           arg.RoleID,
		RoleName:         "Role",
		StartDate:        arg.StartDate,
		EndDate:          arg.EndDate,
		IsActive:         true,
		CreatedAt:        time.Now(),
	}, nil
}

func (m *mockRepository) DeleteApprovalDelegate(ctx context.Context, userID uuid.UUID, delegateID uuid.UUID) error {
	return nil
}

func (m *mockRepository) CheckSODViolation(ctx context.Context, userID uuid.UUID, objectType string, objectID uuid.UUID) (bool, error) {
	return m.sodViolation, nil
}

// --- Test Functions ---

func TestConfigureApprovalMatrix_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	roleID := uuid.New()
	input := ConfigureMatrixInput{
		ObjectType: "purchase_request",
		IsActive:   true,
		Steps: []MatrixStepInput{
			{StepOrder: 1, ApproverRoleID: roleID.String(), SLAHours: 48},
			{StepOrder: 2, ApproverRoleID: uuid.New().String(), SLAHours: 24},
		},
	}

	result, err := svc.ConfigureApprovalMatrix(context.Background(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.ObjectType != "purchase_request" {
		t.Errorf("expected object_type purchase_request, got %s", result.ObjectType)
	}
	if len(result.Steps) != 2 {
		t.Errorf("expected 2 steps, got %d", len(result.Steps))
	}
	if result.Steps[0].SLAHours != 48 {
		t.Errorf("expected SLA 48h, got %d", result.Steps[0].SLAHours)
	}
}

func TestConfigureApprovalMatrix_InvalidObjectType(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := ConfigureMatrixInput{
		ObjectType: "invalid_type",
		IsActive:   true,
		Steps: []MatrixStepInput{
			{StepOrder: 1, ApproverRoleID: uuid.New().String(), SLAHours: 48},
		},
	}

	_, err := svc.ConfigureApprovalMatrix(context.Background(), input)
	if err != ErrInvalidObjectType {
		t.Errorf("expected ErrInvalidObjectType, got %v", err)
	}
}

func TestConfigureApprovalMatrix_InvalidSLAHours(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := ConfigureMatrixInput{
		ObjectType: "purchase_request",
		IsActive:   true,
		Steps: []MatrixStepInput{
			{StepOrder: 1, ApproverRoleID: uuid.New().String(), SLAHours: 200},
		},
	}

	_, err := svc.ConfigureApprovalMatrix(context.Background(), input)
	if err != ErrInvalidSLAHours {
		t.Errorf("expected ErrInvalidSLAHours, got %v", err)
	}
}

func TestSubmitForApproval_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	// Setup a matrix with steps
	roleID := uuid.New()
	matrix := db.ApprovalMatrix{
		ID:         uuid.New(),
		ObjectType: "purchase_request",
		IsActive:   true,
		CreatedAt:  time.Now(),
	}
	repo.matrices = append(repo.matrices, matrix)
	repo.matrixSteps[matrix.ID] = []db.ApprovalMatrixStep{
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 1, ApproverRoleID: roleID, SlaHours: 48},
	}

	userID := uuid.New()
	objectID := uuid.New()
	input := SubmitApprovalInput{
		ObjectType: "purchase_request",
		ObjectID:   objectID.String(),
		Value:      50000,
	}

	result, err := svc.SubmitForApproval(context.Background(), userID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Status != "submitted" {
		t.Errorf("expected status submitted, got %s", result.Status)
	}
	if result.ObjectType != "purchase_request" {
		t.Errorf("expected object_type purchase_request, got %s", result.ObjectType)
	}
	if len(result.Steps) != 1 {
		t.Errorf("expected 1 step, got %d", len(result.Steps))
	}
}

func TestSubmitForApproval_InvalidObjectType(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := SubmitApprovalInput{
		ObjectType: "invalid",
		ObjectID:   uuid.New().String(),
		Value:      1000,
	}

	_, err := svc.SubmitForApproval(context.Background(), uuid.New(), input)
	if err != ErrInvalidObjectType {
		t.Errorf("expected ErrInvalidObjectType, got %v", err)
	}
}

func TestSubmitForApproval_NoMatchingMatrix(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	input := SubmitApprovalInput{
		ObjectType: "purchase_request",
		ObjectID:   uuid.New().String(),
		Value:      1000,
	}

	_, err := svc.SubmitForApproval(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	// The service wraps the error, so check with errors.Is or string match
	if err.Error() != "finding approval matrix: no matching approval matrix found" && err != ErrNoMatchingMatrix {
		t.Errorf("expected ErrNoMatchingMatrix (possibly wrapped), got %v", err)
	}
}

func TestApprove_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	roleID := uuid.New()
	approverID := uuid.New()
	submitterID := uuid.New()

	// Setup matrix with 1 step
	matrix := db.ApprovalMatrix{ID: uuid.New(), ObjectType: "purchase_request", IsActive: true, CreatedAt: time.Now()}
	repo.matrices = append(repo.matrices, matrix)
	repo.matrixSteps[matrix.ID] = []db.ApprovalMatrixStep{
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 1, ApproverRoleID: roleID, SlaHours: 48},
	}

	// Give approver the role
	repo.userRoles[approverID] = []uuid.UUID{roleID}

	// Submit a request
	input := SubmitApprovalInput{ObjectType: "purchase_request", ObjectID: uuid.New().String(), Value: 1000}
	result, err := svc.SubmitForApproval(context.Background(), submitterID, input)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	// Approve it
	approveResult, err := svc.Approve(context.Background(), result.ID, approverID, ApproveInput{Remarks: "Looks good"})
	if err != nil {
		t.Fatalf("approve failed: %v", err)
	}
	if approveResult.Status != "approved" {
		t.Errorf("expected status approved, got %s", approveResult.Status)
	}
}

func TestApprove_SODViolation(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	roleID := uuid.New()
	userID := uuid.New() // same user submits and tries to approve

	matrix := db.ApprovalMatrix{ID: uuid.New(), ObjectType: "purchase_request", IsActive: true, CreatedAt: time.Now()}
	repo.matrices = append(repo.matrices, matrix)
	repo.matrixSteps[matrix.ID] = []db.ApprovalMatrixStep{
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 1, ApproverRoleID: roleID, SlaHours: 48},
	}
	repo.userRoles[userID] = []uuid.UUID{roleID}

	// Submit
	input := SubmitApprovalInput{ObjectType: "purchase_request", ObjectID: uuid.New().String(), Value: 1000}
	result, err := svc.SubmitForApproval(context.Background(), userID, input)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	// Try to approve own request - should fail with SOD violation
	_, err = svc.Approve(context.Background(), result.ID, userID, ApproveInput{})
	if err != ErrSODViolation {
		t.Errorf("expected ErrSODViolation, got %v", err)
	}
}

func TestReject_ReasonTooShort(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	roleID := uuid.New()
	approverID := uuid.New()
	submitterID := uuid.New()

	matrix := db.ApprovalMatrix{ID: uuid.New(), ObjectType: "rfq", IsActive: true, CreatedAt: time.Now()}
	repo.matrices = append(repo.matrices, matrix)
	repo.matrixSteps[matrix.ID] = []db.ApprovalMatrixStep{
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 1, ApproverRoleID: roleID, SlaHours: 24},
	}
	repo.userRoles[approverID] = []uuid.UUID{roleID}

	input := SubmitApprovalInput{ObjectType: "rfq", ObjectID: uuid.New().String(), Value: 5000}
	result, err := svc.SubmitForApproval(context.Background(), submitterID, input)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	// Reject with short reason
	_, err = svc.Reject(context.Background(), result.ID, approverID, RejectInput{Reason: "no"})
	if err != ErrRejectReasonRequired {
		t.Errorf("expected ErrRejectReasonRequired, got %v", err)
	}
}

func TestReject_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	roleID := uuid.New()
	approverID := uuid.New()
	submitterID := uuid.New()

	matrix := db.ApprovalMatrix{ID: uuid.New(), ObjectType: "rfq", IsActive: true, CreatedAt: time.Now()}
	repo.matrices = append(repo.matrices, matrix)
	repo.matrixSteps[matrix.ID] = []db.ApprovalMatrixStep{
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 1, ApproverRoleID: roleID, SlaHours: 24},
	}
	repo.userRoles[approverID] = []uuid.UUID{roleID}

	input := SubmitApprovalInput{ObjectType: "rfq", ObjectID: uuid.New().String(), Value: 5000}
	result, err := svc.SubmitForApproval(context.Background(), submitterID, input)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	// Reject with valid reason
	rejectResult, err := svc.Reject(context.Background(), result.ID, approverID, RejectInput{Reason: "Budget not available for this quarter"})
	if err != nil {
		t.Fatalf("reject failed: %v", err)
	}
	if rejectResult.Status != "rejected" {
		t.Errorf("expected status rejected, got %s", rejectResult.Status)
	}
}

func TestRevise_Success(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	roleID := uuid.New()
	approverID := uuid.New()
	submitterID := uuid.New()

	matrix := db.ApprovalMatrix{ID: uuid.New(), ObjectType: "purchase_order", IsActive: true, CreatedAt: time.Now()}
	repo.matrices = append(repo.matrices, matrix)
	repo.matrixSteps[matrix.ID] = []db.ApprovalMatrixStep{
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 1, ApproverRoleID: roleID, SlaHours: 48},
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 2, ApproverRoleID: uuid.New(), SlaHours: 24},
	}
	repo.userRoles[approverID] = []uuid.UUID{roleID}

	input := SubmitApprovalInput{ObjectType: "purchase_order", ObjectID: uuid.New().String(), Value: 100000}
	result, err := svc.SubmitForApproval(context.Background(), submitterID, input)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	// Request revision
	reviseResult, err := svc.Revise(context.Background(), result.ID, approverID, ReviseInput{Comments: "Please update the delivery schedule"})
	if err != nil {
		t.Fatalf("revise failed: %v", err)
	}
	if reviseResult.Status != "need_revision" {
		t.Errorf("expected status need_revision, got %s", reviseResult.Status)
	}
}

func TestApprove_MultiStep(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo)

	role1 := uuid.New()
	role2 := uuid.New()
	approver1 := uuid.New()
	approver2 := uuid.New()
	submitterID := uuid.New()

	matrix := db.ApprovalMatrix{ID: uuid.New(), ObjectType: "contract", IsActive: true, CreatedAt: time.Now()}
	repo.matrices = append(repo.matrices, matrix)
	repo.matrixSteps[matrix.ID] = []db.ApprovalMatrixStep{
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 1, ApproverRoleID: role1, SlaHours: 48},
		{ID: uuid.New(), MatrixID: matrix.ID, StepOrder: 2, ApproverRoleID: role2, SlaHours: 24},
	}
	repo.userRoles[approver1] = []uuid.UUID{role1}
	repo.userRoles[approver2] = []uuid.UUID{role2}

	// Submit
	input := SubmitApprovalInput{ObjectType: "contract", ObjectID: uuid.New().String(), Value: 500000}
	result, err := svc.SubmitForApproval(context.Background(), submitterID, input)
	if err != nil {
		t.Fatalf("submit failed: %v", err)
	}

	// Approve step 1
	step1Result, err := svc.Approve(context.Background(), result.ID, approver1, ApproveInput{})
	if err != nil {
		t.Fatalf("approve step 1 failed: %v", err)
	}
	if step1Result.Status != "in_review" {
		t.Errorf("expected status in_review after step 1, got %s", step1Result.Status)
	}

	// Approve step 2
	step2Result, err := svc.Approve(context.Background(), result.ID, approver2, ApproveInput{})
	if err != nil {
		t.Fatalf("approve step 2 failed: %v", err)
	}
	if step2Result.Status != "approved" {
		t.Errorf("expected status approved after step 2, got %s", step2Result.Status)
	}
}
