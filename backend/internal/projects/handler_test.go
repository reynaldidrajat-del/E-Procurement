package projects

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestBudgetOverviewRouteDoesNotMatchProjectIDRoute(t *testing.T) {
	router := chi.NewRouter()
	handler := NewHandler(NewService(newMockRepo()), nil)
	handler.RegisterRoutes(router)

	request := httptest.NewRequest(http.MethodGet, "/projects/budget-overview", nil)
	response := httptest.NewRecorder()

	router.ServeHTTP(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("expected budget overview route status 200, got %d: %s", response.Code, response.Body.String())
	}
}
