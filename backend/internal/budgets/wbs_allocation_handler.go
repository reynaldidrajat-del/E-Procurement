package budgets

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	budgetversion "github.com/nicofx/e-procurement/backend/internal/budget-version"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// WBSAllocationHandler handles HTTP requests for WBS budget allocation.
type WBSAllocationHandler struct {
	service   WBSAllocationService
	validator *validator.Validator
}

// NewWBSAllocationHandler creates a new WBS allocation handler.
func NewWBSAllocationHandler(service WBSAllocationService, validator *validator.Validator) *WBSAllocationHandler {
	return &WBSAllocationHandler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers WBS allocation routes on the given router.
// Expected to be mounted under /api/v1/projects/{projectID}
func (h *WBSAllocationHandler) RegisterRoutes(r chi.Router) {
	r.Patch("/wbs/{wbsID}/allocation", h.SetWBSAllocation)
	r.Get("/wbs/allocations", h.ListWBSAllocations)
}

// SetWBSAllocation handles PATCH /api/v1/projects/{projectID}/wbs/{wbsID}/allocation
// Sets or updates the budget allocation for a WBS within a project.
func (h *WBSAllocationHandler) SetWBSAllocation(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	wbsID, err := h.parseWBSID(r)
	if err != nil {
		response.BadRequest(w, "invalid WBS ID")
		return
	}

	var input SetWBSAllocationRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if errs := h.validator.Validate(input); errs != nil {
		response.ValidationError(w, errs)
		return
	}

	result, err := h.service.SetWBSAllocation(r.Context(), projectID, wbsID, input)
	if err != nil {
		h.handleAllocationError(w, err)
		return
	}

	response.OK(w, result)
}

// ListWBSAllocations handles GET /api/v1/projects/{projectID}/wbs/allocations
// Returns all WBS allocations for a project with summary information.
func (h *WBSAllocationHandler) ListWBSAllocations(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	result, err := h.service.ListWBSAllocations(r.Context(), projectID)
	if err != nil {
		h.handleAllocationError(w, err)
		return
	}

	response.OK(w, result)
}

// parseProjectID extracts and validates the project ID from the URL.
func (h *WBSAllocationHandler) parseProjectID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "projectID")
	if idStr == "" {
		idStr = chi.URLParam(r, "id")
	}
	return uuid.Parse(idStr)
}

// parseWBSID extracts and validates the WBS ID from the URL.
func (h *WBSAllocationHandler) parseWBSID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "wbsID"))
}

// handleAllocationError maps WBS allocation service errors to HTTP responses.
func (h *WBSAllocationHandler) handleAllocationError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrAllocationExceedsBudget):
		// 409 Conflict with available amount details
		available := extractAvailableAmount(err)
		response.ErrorWithDetails(w, http.StatusConflict, "BUDGET_EXCEEDED",
			"WBS allocation sum exceeds project budget total",
			map[string]string{
				"available_remaining": fmt.Sprintf("%.2f", available),
			},
		)
	case errors.Is(err, ErrProjectBudgetNotActive):
		// 422 Unprocessable Entity
		response.Error(w, http.StatusUnprocessableEntity, "BUDGET_NOT_ACTIVE",
			"project budget is not active")
	case errors.Is(err, ErrWBSNotInProject):
		// 422 Unprocessable Entity
		response.Error(w, http.StatusUnprocessableEntity, "WBS_NOT_IN_PROJECT",
			"WBS does not belong to this project")
	case errors.Is(err, budgetversion.ErrProjectBudgetNotFound):
		// 404 Not Found
		response.NotFound(w, "project budget not found")
	default:
		// Check if error message contains "project budget not found"
		if strings.Contains(err.Error(), "project budget not found") {
			response.NotFound(w, "project budget not found")
			return
		}
		log.Error().Err(err).Msg("unhandled WBS allocation service error")
		response.InternalError(w)
	}
}

// extractAvailableAmount parses the available amount from an ErrAllocationExceedsBudget wrapped error.
// The error format is: "WBS allocation sum exceeds project budget total: requested X, available Y"
func extractAvailableAmount(err error) float64 {
	errMsg := err.Error()
	var requested, available float64
	_, scanErr := fmt.Sscanf(errMsg, "WBS allocation sum exceeds project budget total: requested %f, available %f", &requested, &available)
	if scanErr != nil {
		return 0
	}
	return available
}
