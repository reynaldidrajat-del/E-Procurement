package budgets

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	budgetversion "github.com/nicofx/e-procurement/backend/internal/budget-version"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// mockWBSAllocationService implements WBSAllocationService for handler testing.
type mockWBSAllocationService struct {
	setResult  *WBSAllocationResponse
	setErr     error
	listResult *WBSAllocationListResponse
	listErr    error
}

func (m *mockWBSAllocationService) SetWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID, input SetWBSAllocationRequest) (*WBSAllocationResponse, error) {
	if m.setErr != nil {
		return nil, m.setErr
	}
	return m.setResult, nil
}

func (m *mockWBSAllocationService) ListWBSAllocations(ctx context.Context, projectID uuid.UUID) (*WBSAllocationListResponse, error) {
	if m.listErr != nil {
		return nil, m.listErr
	}
	return m.listResult, nil
}

func setupWBSAllocationHandler(svc WBSAllocationService) (*WBSAllocationHandler, chi.Router) {
	v := validator.New()
	h := NewWBSAllocationHandler(svc, v)

	r := chi.NewRouter()
	r.Route("/api/v1/projects/{projectID}", func(r chi.Router) {
		h.RegisterRoutes(r)
	})

	return h, r
}

func TestSetWBSAllocation_Success(t *testing.T) {
	projectID := uuid.New()
	wbsID := uuid.New()

	svc := &mockWBSAllocationService{
		setResult: &WBSAllocationResponse{
			ID:              uuid.New(),
			ProjectID:       projectID,
			WbsID:           wbsID,
			AllocatedBudget: 500000,
			RemainingBudget: 500000,
		},
	}

	_, router := setupWBSAllocationHandler(svc)

	body, _ := json.Marshal(SetWBSAllocationRequest{AllocatedBudget: 500000})
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/projects/%s/wbs/%s/allocation", projectID, wbsID), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSetWBSAllocation_InvalidProjectID(t *testing.T) {
	svc := &mockWBSAllocationService{}
	_, router := setupWBSAllocationHandler(svc)

	body, _ := json.Marshal(SetWBSAllocationRequest{AllocatedBudget: 500000})
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/projects/not-a-uuid/wbs/"+uuid.New().String()+"/allocation", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestSetWBSAllocation_InvalidWBSID(t *testing.T) {
	svc := &mockWBSAllocationService{}
	_, router := setupWBSAllocationHandler(svc)

	body, _ := json.Marshal(SetWBSAllocationRequest{AllocatedBudget: 500000})
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/projects/%s/wbs/not-a-uuid/allocation", uuid.New()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestSetWBSAllocation_InvalidBody(t *testing.T) {
	svc := &mockWBSAllocationService{}
	_, router := setupWBSAllocationHandler(svc)

	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/projects/%s/wbs/%s/allocation", uuid.New(), uuid.New()), bytes.NewReader([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestSetWBSAllocation_ExceedsBudget(t *testing.T) {
	svc := &mockWBSAllocationService{
		setErr: fmt.Errorf("%w: requested 500000.00, available 200000.00", ErrAllocationExceedsBudget),
	}
	_, router := setupWBSAllocationHandler(svc)

	body, _ := json.Marshal(SetWBSAllocationRequest{AllocatedBudget: 500000})
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/projects/%s/wbs/%s/allocation", uuid.New(), uuid.New()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusConflict {
		t.Errorf("expected status 409, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSetWBSAllocation_BudgetNotActive(t *testing.T) {
	svc := &mockWBSAllocationService{
		setErr: ErrProjectBudgetNotActive,
	}
	_, router := setupWBSAllocationHandler(svc)

	body, _ := json.Marshal(SetWBSAllocationRequest{AllocatedBudget: 500000})
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/projects/%s/wbs/%s/allocation", uuid.New(), uuid.New()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSetWBSAllocation_WBSNotInProject(t *testing.T) {
	svc := &mockWBSAllocationService{
		setErr: ErrWBSNotInProject,
	}
	_, router := setupWBSAllocationHandler(svc)

	body, _ := json.Marshal(SetWBSAllocationRequest{AllocatedBudget: 500000})
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/projects/%s/wbs/%s/allocation", uuid.New(), uuid.New()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("expected status 422, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestSetWBSAllocation_BudgetNotFound(t *testing.T) {
	svc := &mockWBSAllocationService{
		setErr: budgetversion.ErrProjectBudgetNotFound,
	}
	_, router := setupWBSAllocationHandler(svc)

	body, _ := json.Marshal(SetWBSAllocationRequest{AllocatedBudget: 500000})
	req := httptest.NewRequest(http.MethodPatch, fmt.Sprintf("/api/v1/projects/%s/wbs/%s/allocation", uuid.New(), uuid.New()), bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestListWBSAllocationsHandler_Success(t *testing.T) {
	projectID := uuid.New()

	svc := &mockWBSAllocationService{
		listResult: &WBSAllocationListResponse{
			ProjectID:           projectID,
			ProjectBudgetTotal:  1000000,
			TotalAllocated:      800000,
			RemainingToAllocate: 200000,
			Allocations:         []WBSAllocationResponse{},
		},
	}
	_, router := setupWBSAllocationHandler(svc)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/wbs/allocations", projectID), nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestListWBSAllocationsHandler_InvalidProjectID(t *testing.T) {
	svc := &mockWBSAllocationService{}
	_, router := setupWBSAllocationHandler(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/not-a-uuid/wbs/allocations", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rec.Code)
	}
}

func TestListWBSAllocationsHandler_BudgetNotFound(t *testing.T) {
	svc := &mockWBSAllocationService{
		listErr: fmt.Errorf("project budget not found for project %s", uuid.New()),
	}
	_, router := setupWBSAllocationHandler(svc)

	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/v1/projects/%s/wbs/allocations", uuid.New()), nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d: %s", rec.Code, rec.Body.String())
	}
}
