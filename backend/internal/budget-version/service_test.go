package budgetversion

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
)

type mockRepository struct {
	budgets          map[uuid.UUID]*ProjectBudget
	versions         map[uuid.UUID][]BudgetVersion
	increaseRequests map[uuid.UUID]*BudgetIncreaseRequest
	wbsAllocations   map[uuid.UUID]float64
	wbsCommitted     map[uuid.UUID]float64
	wbsSpent         map[uuid.UUID]float64
	pendingPR        map[uuid.UUID]float64
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		budgets:          make(map[uuid.UUID]*ProjectBudget),
		versions:         make(map[uuid.UUID][]BudgetVersion),
		increaseRequests: make(map[uuid.UUID]*BudgetIncreaseRequest),
		wbsAllocations:   make(map[uuid.UUID]float64),
		wbsCommitted:     make(map[uuid.UUID]float64),
		wbsSpent:         make(map[uuid.UUID]float64),
		pendingPR:        make(map[uuid.UUID]float64),
	}
}

func (m *mockRepository) GetProjectBudget(_ context.Context, projectID uuid.UUID, _ bool) (*ProjectBudget, error) {
	b, ok := m.budgets[projectID]
	if !ok {
		return nil, ErrProjectBudgetNotFound
	}
	return b, nil
}

func (m *mockRepository) GetProjectBudgetByVersion(_ context.Context, projectID uuid.UUID, version int) (*ProjectBudget, error) {
	b, ok := m.budgets[projectID]
	if !ok || b.Version != version {
		return nil, ErrProjectBudgetNotFound
	}
	return b, nil
}

func (m *mockRepository) CreateProjectBudget(_ context.Context, budget *ProjectBudget) (*ProjectBudget, error) {
	m.budgets[budget.ProjectID] = budget
	return budget, nil
}

func (m *mockRepository) UpdateBudgetStatus(_ context.Context, id uuid.UUID, status string, totalAmount float64) (*ProjectBudget, error) {
	for _, b := range m.budgets {
		if b.ID == id {
			b.Status = status
			b.TotalAmount = totalAmount
			b.UpdatedAt = time.Now()
			return b, nil
		}
	}
	return nil, ErrProjectBudgetNotFound
}

func (m *mockRepository) CreateBudgetVersion(_ context.Context, version *BudgetVersion) (*BudgetVersion, error) {
	m.versions[version.ProjectID] = append(m.versions[version.ProjectID], *version)
	return version, nil
}

func (m *mockRepository) ListBudgetVersions(_ context.Context, projectID uuid.UUID) ([]BudgetVersion, error) {
	return m.versions[projectID], nil
}

func (m *mockRepository) CreateIncreaseRequest(_ context.Context, req *BudgetIncreaseRequest) (*BudgetIncreaseRequest, error) {
	m.increaseRequests[req.ID] = req
	return req, nil
}

func (m *mockRepository) GetIncreaseRequest(_ context.Context, id uuid.UUID) (*BudgetIncreaseRequest, error) {
	r, ok := m.increaseRequests[id]
	if !ok {
		return nil, ErrIncreaseRequestNotFound
	}
	return r, nil
}

func (m *mockRepository) ListIncreaseRequests(_ context.Context, projectID uuid.UUID) ([]BudgetIncreaseRequest, error) {
	var result []BudgetIncreaseRequest
	for _, r := range m.increaseRequests {
		if r.ProjectID == projectID {
			result = append(result, *r)
		}
	}
	return result, nil
}

func (m *mockRepository) UpdateIncreaseRequest(_ context.Context, req *BudgetIncreaseRequest) (*BudgetIncreaseRequest, error) {
	m.increaseRequests[req.ID] = req
	return req, nil
}

func (m *mockRepository) GetTotalWBSAllocations(_ context.Context, projectID uuid.UUID) (float64, error) {
	return m.wbsAllocations[projectID], nil
}

func (m *mockRepository) GetWBSUsageSummary(_ context.Context, projectID uuid.UUID) (float64, float64, error) {
	return m.wbsCommitted[projectID], m.wbsSpent[projectID], nil
}

func (m *mockRepository) GetPendingPRTotal(_ context.Context, projectID uuid.UUID) (float64, error) {
	return m.pendingPR[projectID], nil
}

func TestCreateProjectBudget_Success(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	input := CreateProjectBudgetRequest{TotalAmount: 1000000000, Currency: "IDR", CreatedBy: uuid.New()}
	resp, err := svc.CreateProjectBudget(context.Background(), projectID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TotalAmount != 1000000000 {
		t.Errorf("expected total_amount 1000000000, got %f", resp.TotalAmount)
	}
	if resp.Version != 1 {
		t.Errorf("expected version 1, got %d", resp.Version)
	}
	if resp.Status != "draft" {
		t.Errorf("expected status draft, got %s", resp.Status)
	}
	if resp.Currency != "IDR" {
		t.Errorf("expected currency IDR, got %s", resp.Currency)
	}
	if resp.RemainingBudget != 1000000000 {
		t.Errorf("expected remaining 1000000000, got %f", resp.RemainingBudget)
	}
}

func TestCreateProjectBudget_InvalidAmount(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	tests := []struct {
		name   string
		amount float64
	}{
		{"zero", 0},
		{"negative", -100},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := CreateProjectBudgetRequest{TotalAmount: tt.amount, Currency: "IDR", CreatedBy: uuid.New()}
			_, err := svc.CreateProjectBudget(context.Background(), uuid.New(), input)
			if err != ErrInvalidTotalAmount {
				t.Errorf("expected ErrInvalidTotalAmount, got %v", err)
			}
		})
	}
}

func TestCreateProjectBudget_InvalidCurrency(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	input := CreateProjectBudgetRequest{TotalAmount: 1000000, Currency: "ID", CreatedBy: uuid.New()}
	_, err := svc.CreateProjectBudget(context.Background(), uuid.New(), input)
	if err != ErrInvalidCurrency {
		t.Errorf("expected ErrInvalidCurrency, got %v", err)
	}
}

func TestCreateProjectBudget_AlreadyExists(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{ID: uuid.New(), ProjectID: projectID, Status: "draft", Version: 1}
	input := CreateProjectBudgetRequest{TotalAmount: 500000, Currency: "USD", CreatedBy: uuid.New()}
	_, err := svc.CreateProjectBudget(context.Background(), projectID, input)
	if err != ErrProjectBudgetAlreadyExists {
		t.Errorf("expected ErrProjectBudgetAlreadyExists, got %v", err)
	}
}

func TestActivateProjectBudget_Success(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	budgetID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{
		ID: budgetID, ProjectID: projectID, TotalAmount: 1000000, Currency: "IDR",
		Version: 1, Status: "draft", CreatedBy: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	resp, err := svc.ActivateProjectBudget(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Status != "active" {
		t.Errorf("expected status active, got %s", resp.Status)
	}
}

func TestActivateProjectBudget_NotDraft(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{ID: uuid.New(), ProjectID: projectID, Status: "active", Version: 1}
	_, err := svc.ActivateProjectBudget(context.Background(), projectID)
	if err != ErrBudgetNotDraft {
		t.Errorf("expected ErrBudgetNotDraft, got %v", err)
	}
}

func TestActivateProjectBudget_NotFound(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	_, err := svc.ActivateProjectBudget(context.Background(), uuid.New())
	if err != ErrProjectBudgetNotFound {
		t.Errorf("expected ErrProjectBudgetNotFound, got %v", err)
	}
}

func TestGetProjectBudget_Success(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{
		ID: uuid.New(), ProjectID: projectID, TotalAmount: 5000000, Currency: "IDR",
		Version: 1, Status: "active", CreatedBy: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	repo.wbsAllocations[projectID] = 2000000
	repo.wbsCommitted[projectID] = 500000
	repo.wbsSpent[projectID] = 200000
	resp, err := svc.GetProjectBudget(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.RemainingBudget != 3000000 {
		t.Errorf("expected remaining 3000000, got %f", resp.RemainingBudget)
	}
	if resp.TotalWBSAllocated != 2000000 {
		t.Errorf("expected allocated 2000000, got %f", resp.TotalWBSAllocated)
	}
	if resp.CommittedAmount != 500000 {
		t.Errorf("expected committed 500000, got %f", resp.CommittedAmount)
	}
	if resp.SpentAmount != 200000 {
		t.Errorf("expected spent 200000, got %f", resp.SpentAmount)
	}
	// Not overbudget: committed (500000) + pending (0) = 500000 < 5000000
	if resp.IsOverbudget {
		t.Error("expected IsOverbudget to be false")
	}
	if resp.OverbudgetAmount != 0 {
		t.Errorf("expected overbudget_amount 0, got %f", resp.OverbudgetAmount)
	}
	if resp.PendingPRAmount != 0 {
		t.Errorf("expected pending_pr_amount 0, got %f", resp.PendingPRAmount)
	}
}

func TestGetProjectBudget_Overbudget(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{
		ID: uuid.New(), ProjectID: projectID, TotalAmount: 1000000, Currency: "IDR",
		Version: 1, Status: "active", CreatedBy: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	repo.wbsAllocations[projectID] = 800000
	repo.wbsCommitted[projectID] = 700000
	repo.wbsSpent[projectID] = 100000
	repo.pendingPR[projectID] = 500000

	resp, err := svc.GetProjectBudget(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Overbudget: committed (700000) + pending (500000) = 1200000 > 1000000
	if !resp.IsOverbudget {
		t.Error("expected IsOverbudget to be true")
	}
	if resp.OverbudgetAmount != 200000 {
		t.Errorf("expected overbudget_amount 200000, got %f", resp.OverbudgetAmount)
	}
	if resp.PendingPRAmount != 500000 {
		t.Errorf("expected pending_pr_amount 500000, got %f", resp.PendingPRAmount)
	}
	if resp.CommittedAmount != 700000 {
		t.Errorf("expected committed 700000, got %f", resp.CommittedAmount)
	}
}

func TestGetProjectBudget_NotOverbudget_WithPending(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{
		ID: uuid.New(), ProjectID: projectID, TotalAmount: 2000000, Currency: "IDR",
		Version: 1, Status: "active", CreatedBy: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	repo.wbsAllocations[projectID] = 1500000
	repo.wbsCommitted[projectID] = 800000
	repo.wbsSpent[projectID] = 200000
	repo.pendingPR[projectID] = 300000

	resp, err := svc.GetProjectBudget(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Not overbudget: committed (800000) + pending (300000) = 1100000 < 2000000
	if resp.IsOverbudget {
		t.Error("expected IsOverbudget to be false")
	}
	if resp.OverbudgetAmount != 0 {
		t.Errorf("expected overbudget_amount 0, got %f", resp.OverbudgetAmount)
	}
	if resp.PendingPRAmount != 300000 {
		t.Errorf("expected pending_pr_amount 300000, got %f", resp.PendingPRAmount)
	}
}

func TestRejectBudgetIncrease_Success(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	requestID := uuid.New()
	repo.increaseRequests[requestID] = &BudgetIncreaseRequest{
		ID: requestID, ProjectID: projectID, RequestedAmount: 500000, Status: "pending", RequestedBy: uuid.New(),
	}
	input := RejectBudgetIncreaseInput{Reason: "Budget not justified for this quarter period", RejectedBy: uuid.New()}
	err := svc.RejectBudgetIncrease(context.Background(), projectID, requestID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.increaseRequests[requestID].Status != "rejected" {
		t.Errorf("expected status rejected, got %s", repo.increaseRequests[requestID].Status)
	}
}

func TestRejectBudgetIncrease_ShortReason(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	requestID := uuid.New()
	repo.increaseRequests[requestID] = &BudgetIncreaseRequest{ID: requestID, ProjectID: projectID, Status: "pending"}
	input := RejectBudgetIncreaseInput{Reason: "short", RejectedBy: uuid.New()}
	err := svc.RejectBudgetIncrease(context.Background(), projectID, requestID, input)
	if err != ErrInvalidRejectReason {
		t.Errorf("expected ErrInvalidRejectReason, got %v", err)
	}
}

func TestRejectBudgetIncrease_NotPending(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	requestID := uuid.New()
	repo.increaseRequests[requestID] = &BudgetIncreaseRequest{ID: requestID, ProjectID: projectID, Status: "approved"}
	input := RejectBudgetIncreaseInput{Reason: "This is a valid rejection reason", RejectedBy: uuid.New()}
	err := svc.RejectBudgetIncrease(context.Background(), projectID, requestID, input)
	if err != ErrIncreaseRequestNotPending {
		t.Errorf("expected ErrIncreaseRequestNotPending, got %v", err)
	}
}

func TestApproveBudgetIncrease_Success(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	budgetID := uuid.New()
	requestID := uuid.New()
	approverID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{
		ID: budgetID, ProjectID: projectID, TotalAmount: 1000000, Currency: "IDR",
		Version: 1, Status: "active", CreatedBy: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(),
	}
	repo.increaseRequests[requestID] = &BudgetIncreaseRequest{
		ID: requestID, ProjectID: projectID, RequestedAmount: 500000,
		Justification: "Additional scope required", Status: "pending", RequestedBy: uuid.New(),
	}
	repo.wbsAllocations[projectID] = 400000
	repo.wbsCommitted[projectID] = 200000
	repo.wbsSpent[projectID] = 100000
	resp, err := svc.ApproveBudgetIncrease(context.Background(), projectID, requestID, approverID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TotalAmount != 1500000 {
		t.Errorf("expected new total 1500000, got %f", resp.TotalAmount)
	}
	if resp.RemainingBudget != 1100000 {
		t.Errorf("expected remaining 1100000, got %f", resp.RemainingBudget)
	}
	if repo.increaseRequests[requestID].Status != "approved" {
		t.Errorf("expected request status approved")
	}
	versions := repo.versions[projectID]
	if len(versions) != 1 {
		t.Fatalf("expected 1 version, got %d", len(versions))
	}
	if versions[0].VersionNumber != 2 {
		t.Errorf("expected version_number 2, got %d", versions[0].VersionNumber)
	}
	if versions[0].PreviousTotal != 1000000 {
		t.Errorf("expected previous_total 1000000, got %f", versions[0].PreviousTotal)
	}
	if versions[0].NewTotal != 1500000 {
		t.Errorf("expected new_total 1500000, got %f", versions[0].NewTotal)
	}
	if versions[0].CommittedAtChange != 200000 {
		t.Errorf("expected committed carried forward 200000, got %f", versions[0].CommittedAtChange)
	}
	if versions[0].SpentAtChange != 100000 {
		t.Errorf("expected spent carried forward 100000, got %f", versions[0].SpentAtChange)
	}
}

func TestListBudgetVersions_Empty(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	versions, err := svc.ListBudgetVersions(context.Background(), uuid.New())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(versions) != 0 {
		t.Errorf("expected 0 versions, got %d", len(versions))
	}
}

func TestGetBudgetTimeline_Success(t *testing.T) {
	repo := newMockRepo()
	svc := &service{repo: repo, pool: nil}
	projectID := uuid.New()
	approverID := uuid.New()
	repo.budgets[projectID] = &ProjectBudget{
		ID: uuid.New(), ProjectID: projectID, TotalAmount: 1500000, Currency: "IDR",
		Version: 2, Status: "revised", CreatedBy: uuid.New(),
		CreatedAt: time.Now().Add(-24 * time.Hour), UpdatedAt: time.Now(),
	}
	repo.versions[projectID] = []BudgetVersion{{
		ID: uuid.New(), ProjectID: projectID, VersionNumber: 2,
		PreviousTotal: 1000000, NewTotal: 1500000, IncreaseAmount: 500000,
		CommittedAtChange: 300000, SpentAtChange: 100000, RemainingAtChange: 1100000,
		ChangeReason: "Scope expansion", ApprovedBy: &approverID,
		EffectiveDate: time.Now(), CreatedAt: time.Now(),
	}}
	timeline, err := svc.GetBudgetTimeline(context.Background(), projectID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if timeline.CurrentTotal != 1500000 {
		t.Errorf("expected current_total 1500000, got %f", timeline.CurrentTotal)
	}
	if len(timeline.Entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(timeline.Entries))
	}
	if timeline.Entries[0].EventType != "created" {
		t.Errorf("expected first entry created, got %s", timeline.Entries[0].EventType)
	}
	if timeline.Entries[1].EventType != "increase_approved" {
		t.Errorf("expected second entry increase_approved, got %s", timeline.Entries[1].EventType)
	}
}
