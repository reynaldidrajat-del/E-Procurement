package procurementplan

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/pagination"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for procurement plan management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new procurement plan handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers procurement plan routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/procurement-plans", func(r chi.Router) {
		r.Get("/", h.ListPlans)
		r.Post("/", h.CreatePlan)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetPlan)
			r.Get("/packages", h.ListPackages)
			r.Post("/packages", h.AddPackage)
			r.Put("/packages/{packageId}", h.UpdatePackage)
			r.Post("/approve", h.ApprovePlan)
			r.Get("/roadmap", h.GetRoadmap)
			r.Get("/budget-check", h.CheckBudgetOverrun)
		})
	})
}

// ListPlans handles GET /api/v1/procurement-plans
func (h *Handler) ListPlans(w http.ResponseWriter, r *http.Request) {
	page, perPage := parseListPagination(r)
	search := r.URL.Query().Get("search")

	result, err := h.service.ListPlans(r.Context(), page, perPage, search)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Paginated(w, result.Plans, response.Meta{
		Page:       result.Page,
		PerPage:    result.PerPage,
		Total:      result.Total,
		TotalPages: result.TotalPages,
	})
}

// CreatePlan handles POST /api/v1/procurement-plans
func (h *Handler) CreatePlan(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreatePlanInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	plan, err := h.service.CreatePlan(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, plan)
}

// ListPackages handles GET /api/v1/procurement-plans/:id/packages
func (h *Handler) ListPackages(w http.ResponseWriter, r *http.Request) {
	planID, err := h.parsePlanID(r)
	if err != nil {
		response.BadRequest(w, "Invalid plan ID")
		return
	}

	packages, err := h.service.ListPackages(r.Context(), planID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, packages)
}

// GetPlan handles GET /api/v1/procurement-plans/:id
func (h *Handler) GetPlan(w http.ResponseWriter, r *http.Request) {
	planID, err := h.parsePlanID(r)
	if err != nil {
		response.BadRequest(w, "Invalid plan ID")
		return
	}

	plan, err := h.service.GetPlan(r.Context(), planID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, plan)
}

// AddPackage handles POST /api/v1/procurement-plans/:id/packages
func (h *Handler) AddPackage(w http.ResponseWriter, r *http.Request) {
	planID, err := h.parsePlanID(r)
	if err != nil {
		response.BadRequest(w, "Invalid plan ID")
		return
	}

	var input AddPackageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	pkg, err := h.service.AddPackage(r.Context(), planID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, pkg)
}

// UpdatePackage handles PUT /api/v1/procurement-plans/:id/packages/:packageId
func (h *Handler) UpdatePackage(w http.ResponseWriter, r *http.Request) {
	planID, err := h.parsePlanID(r)
	if err != nil {
		response.BadRequest(w, "Invalid plan ID")
		return
	}

	packageID, err := uuid.Parse(chi.URLParam(r, "packageId"))
	if err != nil {
		response.BadRequest(w, "Invalid package ID")
		return
	}

	var input UpdatePackageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	pkg, err := h.service.UpdatePackage(r.Context(), planID, packageID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, pkg)
}

// ApprovePlan handles POST /api/v1/procurement-plans/:id/approve
func (h *Handler) ApprovePlan(w http.ResponseWriter, r *http.Request) {
	planID, err := h.parsePlanID(r)
	if err != nil {
		response.BadRequest(w, "Invalid plan ID")
		return
	}

	approverID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	plan, err := h.service.ApprovePlan(r.Context(), planID, approverID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, plan)
}

// GetRoadmap handles GET /api/v1/procurement-plans/:id/roadmap
func (h *Handler) GetRoadmap(w http.ResponseWriter, r *http.Request) {
	planID, err := h.parsePlanID(r)
	if err != nil {
		response.BadRequest(w, "Invalid plan ID")
		return
	}

	roadmap, err := h.service.GetRoadmap(r.Context(), planID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, roadmap)
}

// CheckBudgetOverrun handles GET /api/v1/procurement-plans/:id/budget-check
func (h *Handler) CheckBudgetOverrun(w http.ResponseWriter, r *http.Request) {
	planID, err := h.parsePlanID(r)
	if err != nil {
		response.BadRequest(w, "Invalid plan ID")
		return
	}

	budgetCheck, err := h.service.CheckBudgetOverrun(r.Context(), planID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, budgetCheck)
}

// --- Helper Methods ---

func (h *Handler) parsePlanID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

func parseListPagination(r *http.Request) (int, int) {
	paging := pagination.ParseOffsetFromRequest(r)
	perPage := paging.PerPage

	for _, key := range []string{"page_size", "pageSize"} {
		if raw := r.URL.Query().Get(key); raw != "" {
			if parsed, err := strconv.Atoi(raw); err == nil {
				perPage = parsed
			}
			break
		}
	}

	if perPage < 1 {
		perPage = 25
	}
	if perPage > 100 {
		perPage = 100
	}

	return paging.Page, perPage
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPlanNotFound):
		response.NotFound(w, "Procurement plan not found")
	case errors.Is(err, ErrPackageNotFound):
		response.NotFound(w, "Procurement package not found")
	case errors.Is(err, ErrProjectNotFound):
		response.BadRequest(w, "Project not found")
	case errors.Is(err, ErrProjectNotActive):
		response.BadRequest(w, "Project must be in active status")
	case errors.Is(err, ErrWBSNotFound):
		response.BadRequest(w, "WBS not found or does not belong to project")
	case errors.Is(err, ErrCostCodeNotFound):
		response.BadRequest(w, "Cost code not found or does not belong to project")
	case errors.Is(err, ErrWBSBudgetNotFound):
		response.BadRequest(w, "Selected WBS does not have an allocated budget")
	case errors.Is(err, ErrInvalidDateOrder):
		response.BadRequest(w, "Date ordering violated: planned RFQ date must be before PO date, and PO date must be before delivery date")
	case errors.Is(err, ErrPlanAlreadyApproved):
		response.BadRequest(w, "Plan is already approved or locked")
	case errors.Is(err, ErrBaselineFieldReadOnly):
		response.BadRequest(w, "Cannot modify baselined fields without change approval")
	case errors.Is(err, ErrBudgetOverrun):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrPlanNotDraft):
		response.BadRequest(w, "Plan must be in draft status to add packages")
	case errors.Is(err, ErrNoPackages):
		response.BadRequest(w, "Plan must have at least one package before approval")
	default:
		response.InternalError(w)
	}
}
