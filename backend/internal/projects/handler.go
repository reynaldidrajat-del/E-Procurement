package projects

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/pagination"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for project management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new projects handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers project routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/projects", func(r chi.Router) {
		r.Post("/", h.CreateProject)
		r.Get("/", h.ListProjects)
		r.Get("/budget-overview", h.GetProjectBudgetOverview)
		r.Get("/{id}", h.GetProject)
		r.Put("/{id}", h.UpdateProject)
		r.Post("/{id}/submit", h.SubmitProject)

		// WBS routes
		r.Post("/{id}/wbs", h.CreateWBS)
		r.Get("/{id}/wbs", h.GetWBSTree)

		// Cost code routes
		r.Post("/{id}/cost-codes", h.CreateCostCode)
		r.Get("/{id}/cost-codes", h.ListCostCodes)
	})
}

// CreateProject handles POST /api/v1/projects
func (h *Handler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var input CreateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	input.CreatedBy = userID

	project, err := h.service.CreateProject(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, project)
}

// ListProjects handles GET /api/v1/projects
func (h *Handler) ListProjects(w http.ResponseWriter, r *http.Request) {
	params := pagination.ParseOffsetFromRequest(r)
	status := r.URL.Query().Get("status")

	projects, total, err := h.service.ListProjects(r.Context(), params.Page, params.PerPage, status)
	if err != nil {
		if errors.Is(err, ErrInvalidStatus) {
			response.BadRequest(w, "invalid status filter")
			return
		}
		log.Error().Err(err).Msg("failed to list projects")
		response.InternalError(w)
		return
	}

	response.Paginated(w, projects, response.Meta{
		Page:       params.Page,
		PerPage:    params.PerPage,
		Total:      total,
		TotalPages: params.TotalPages(total),
	})
}

// GetProjectBudgetOverview handles GET /api/v1/projects/budget-overview
func (h *Handler) GetProjectBudgetOverview(w http.ResponseWriter, r *http.Request) {
	overview, err := h.service.GetProjectBudgetOverview(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("failed to get project budget overview")
		response.InternalError(w)
		return
	}

	response.OK(w, overview)
}

// GetProject handles GET /api/v1/projects/:id
func (h *Handler) GetProject(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	project, err := h.service.GetProject(r.Context(), id)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, project)
}

// UpdateProject handles PUT /api/v1/projects/:id
func (h *Handler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input UpdateProjectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	project, err := h.service.UpdateProject(r.Context(), id, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, project)
}

// SubmitProject handles POST /api/v1/projects/:id/submit
func (h *Handler) SubmitProject(w http.ResponseWriter, r *http.Request) {
	id, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	result, err := h.service.SubmitProject(r.Context(), id, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// CreateWBS handles POST /api/v1/projects/:id/wbs
func (h *Handler) CreateWBS(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input CreateWBSInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	wbs, err := h.service.CreateWBS(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, wbs)
}

// GetWBSTree handles GET /api/v1/projects/:id/wbs
func (h *Handler) GetWBSTree(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	tree, err := h.service.GetWBSTree(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, tree)
}

// CreateCostCode handles POST /api/v1/projects/:id/cost-codes
func (h *Handler) CreateCostCode(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input CreateCostCodeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	costCode, err := h.service.CreateCostCode(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, costCode)
}

// ListCostCodes handles GET /api/v1/projects/:id/cost-codes
func (h *Handler) ListCostCodes(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	category := r.URL.Query().Get("category")

	costCodes, err := h.service.ListCostCodes(r.Context(), projectID, category)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, costCodes)
}

// parseID extracts and validates the ID from the URL.
func (h *Handler) parseID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProjectNotFound):
		response.NotFound(w, "project not found")
	case errors.Is(err, ErrProjectCodeExists):
		response.Conflict(w, "project code already exists")
	case errors.Is(err, ErrInvalidStatus):
		response.BadRequest(w, "invalid project status")
	case errors.Is(err, ErrBudgetRequired):
		response.Error(w, http.StatusUnprocessableEntity, "BUDGET_REQUIRED", err.Error())
	case errors.Is(err, ErrApprovalRequired):
		response.Error(w, http.StatusUnprocessableEntity, "APPROVAL_REQUIRED", err.Error())
	case errors.Is(err, ErrApprovalInProgress):
		response.Conflict(w, err.Error())
	case errors.Is(err, ErrProjectNotReady):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrManualStatusChange):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrWBSNotFound):
		response.NotFound(w, "WBS not found")
	case errors.Is(err, ErrWBSMaxDepth):
		response.BadRequest(w, "WBS maximum depth of 5 levels exceeded")
	case errors.Is(err, ErrWBSParentNotFound):
		response.NotFound(w, "WBS parent not found")
	case errors.Is(err, ErrWBSProjectMismatch):
		response.BadRequest(w, "WBS parent belongs to a different project")
	case errors.Is(err, ErrCostCodeNotFound):
		response.NotFound(w, "cost code not found")
	default:
		log.Error().Err(err).Msg("unhandled project service error")
		response.InternalError(w)
	}
}
