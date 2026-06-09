package budgetversion

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// Handler handles HTTP requests for budget versioning and increase requests.
type Handler struct {
	service Service
}

// NewHandler creates a new budget-version handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers budget-version routes on the given router.
// Expected to be mounted under /api/v1/projects/{projectID}/budget
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/", h.CreateProjectBudget)
	r.Get("/", h.GetProjectBudget)
	r.Post("/activate", h.ActivateProjectBudget)
	r.Get("/versions", h.ListBudgetVersions)
	r.Get("/timeline", h.GetBudgetTimeline)
	r.Post("/increase-requests", h.RequestBudgetIncrease)
	r.Get("/increase-requests", h.ListIncreaseRequests)
	r.Post("/increase-requests/{requestID}/approve", h.ApproveBudgetIncrease)
	r.Post("/increase-requests/{requestID}/reject", h.RejectBudgetIncrease)
}

// CreateProjectBudget handles POST /api/v1/projects/{projectID}/budget
func (h *Handler) CreateProjectBudget(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input CreateProjectBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	input.CreatedBy = userID

	result, err := h.service.CreateProjectBudget(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// GetProjectBudget handles GET /api/v1/projects/{projectID}/budget
func (h *Handler) GetProjectBudget(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	result, err := h.service.GetProjectBudget(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// ActivateProjectBudget handles POST /api/v1/projects/{projectID}/budget/activate
func (h *Handler) ActivateProjectBudget(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	result, err := h.service.ActivateProjectBudget(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// ListBudgetVersions handles GET /api/v1/projects/{projectID}/budget/versions
func (h *Handler) ListBudgetVersions(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	versions, err := h.service.ListBudgetVersions(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, versions)
}

// GetBudgetTimeline handles GET /api/v1/projects/{projectID}/budget/timeline
func (h *Handler) GetBudgetTimeline(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	timeline, err := h.service.GetBudgetTimeline(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, timeline)
}

// RequestBudgetIncrease handles POST /api/v1/projects/{projectID}/budget/increase-requests
func (h *Handler) RequestBudgetIncrease(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input BudgetIncreaseRequestInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	input.RequestedBy = userID

	result, err := h.service.RequestBudgetIncrease(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// ListIncreaseRequests handles GET /api/v1/projects/{projectID}/budget/increase-requests
func (h *Handler) ListIncreaseRequests(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	requests, err := h.service.ListIncreaseRequests(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, requests)
}

// ApproveBudgetIncrease handles POST /api/v1/projects/{projectID}/budget/increase-requests/{requestID}/approve
func (h *Handler) ApproveBudgetIncrease(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	requestID, err := h.parseRequestID(r)
	if err != nil {
		response.BadRequest(w, "invalid request ID")
		return
	}

	approverID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	result, err := h.service.ApproveBudgetIncrease(r.Context(), projectID, requestID, approverID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// RejectBudgetIncrease handles POST /api/v1/projects/{projectID}/budget/increase-requests/{requestID}/reject
func (h *Handler) RejectBudgetIncrease(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	requestID, err := h.parseRequestID(r)
	if err != nil {
		response.BadRequest(w, "invalid request ID")
		return
	}

	var input RejectBudgetIncreaseInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	input.RejectedBy = userID

	err = h.service.RejectBudgetIncrease(r.Context(), projectID, requestID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "budget increase request rejected"})
}

// parseProjectID extracts and validates the project ID from the URL.
func (h *Handler) parseProjectID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "projectID")
	if idStr == "" {
		idStr = chi.URLParam(r, "id")
	}
	return uuid.Parse(idStr)
}

// parseRequestID extracts and validates the request ID from the URL.
func (h *Handler) parseRequestID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "requestID"))
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProjectBudgetNotFound):
		response.NotFound(w, "project budget not found")
	case errors.Is(err, ErrIncreaseRequestNotFound):
		response.NotFound(w, "budget increase request not found")
	case errors.Is(err, ErrBudgetVersionNotFound):
		response.NotFound(w, "budget version not found")
	case errors.Is(err, ErrProjectBudgetAlreadyExists):
		response.Conflict(w, "project budget already exists")
	case errors.Is(err, ErrBudgetNotDraft):
		response.Conflict(w, "project budget is not in draft status")
	case errors.Is(err, ErrBudgetNotActive):
		response.Conflict(w, "project budget is not in active status")
	case errors.Is(err, ErrIncreaseRequestNotPending):
		response.Conflict(w, "increase request is not in pending status")
	case errors.Is(err, ErrInvalidTotalAmount):
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "total_amount must be greater than zero")
	case errors.Is(err, ErrInvalidCurrency):
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "currency must be a 3-letter ISO code")
	case errors.Is(err, ErrInvalidRejectReason):
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "rejection reason must be at least 10 characters")
	case errors.Is(err, ErrInvalidJustification):
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "justification must be at least 10 characters")
	case errors.Is(err, ErrInvalidRequestedAmount):
		response.Error(w, http.StatusUnprocessableEntity, "VALIDATION_ERROR", "requested amount must be greater than zero")
	default:
		log.Error().Err(err).Msg("unhandled budget-version service error")
		response.InternalError(w)
	}
}
