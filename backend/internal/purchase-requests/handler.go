package purchaserequests

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/internal/budget"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for purchase request management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new purchase requests handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers purchase request routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/purchase-requests", func(r chi.Router) {
		r.Post("/", h.CreatePR)
		r.Get("/", h.ListPRs)
		r.Get("/queue", h.GetQueue)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetPR)
			r.Get("/items", h.GetPRLineItems)
			r.Post("/items", h.AddLineItems)
			r.Post("/submit", h.SubmitPR)
			r.Post("/approve", h.ApprovePR)
			r.Post("/reject", h.RejectPR)
		})
	})
}

// ListPRs handles GET /api/v1/purchase-requests
func (h *Handler) ListPRs(w http.ResponseWriter, r *http.Request) {
	limit := int32(20)
	offset := int32(0)
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = int32(v)
		}
	}
	if page := r.URL.Query().Get("page"); page != "" {
		if v, err := strconv.Atoi(page); err == nil && v > 0 {
			pageSize := int32(20)
			if ps := r.URL.Query().Get("page_size"); ps != "" {
				if parsed, err := strconv.Atoi(ps); err == nil {
					pageSize = int32(parsed)
				}
			}
			limit = pageSize
			offset = int32(v-1) * pageSize
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = int32(v)
		}
	}

	prs, err := h.service.ListPRs(r.Context(), limit, offset, r.URL.Query().Get("project_id"), r.URL.Query().Get("status"))
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, prs)
}

// CreatePR handles POST /api/v1/purchase-requests
func (h *Handler) CreatePR(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreatePRInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	pr, err := h.service.CreatePR(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, pr)
}

// GetPR handles GET /api/v1/purchase-requests/:id
func (h *Handler) GetPR(w http.ResponseWriter, r *http.Request) {
	prID, err := h.parsePRID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase request ID")
		return
	}

	pr, err := h.service.GetPR(r.Context(), prID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, pr)
}

// GetPRLineItems handles GET /api/v1/purchase-requests/:id/items
func (h *Handler) GetPRLineItems(w http.ResponseWriter, r *http.Request) {
	prID, err := h.parsePRID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase request ID")
		return
	}

	items, err := h.service.GetPRLineItems(r.Context(), prID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, items)
}

// AddLineItems handles POST /api/v1/purchase-requests/:id/items
func (h *Handler) AddLineItems(w http.ResponseWriter, r *http.Request) {
	prID, err := h.parsePRID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase request ID")
		return
	}

	var input AddLineItemsInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	items, err := h.service.AddLineItems(r.Context(), prID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, items)
}

// SubmitPR handles POST /api/v1/purchase-requests/:id/submit
func (h *Handler) SubmitPR(w http.ResponseWriter, r *http.Request) {
	prID, err := h.parsePRID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase request ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	result, err := h.service.SubmitPR(r.Context(), prID, userID)
	if err != nil {
		// Special handling for budget insufficient - return the result with shortfall info
		if errors.Is(err, ErrBudgetInsufficient) && result != nil {
			response.JSON(w, http.StatusUnprocessableEntity, response.Response{
				Success: false,
				Data:    result,
				Error: &response.ErrorBody{
					Code:    "BUDGET_INSUFFICIENT",
					Message: err.Error(),
				},
			})
			return
		}
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// ApprovePR handles POST /api/v1/purchase-requests/:id/approve
func (h *Handler) ApprovePR(w http.ResponseWriter, r *http.Request) {
	prID, err := h.parsePRID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase request ID")
		return
	}

	pr, err := h.service.ApprovePR(r.Context(), prID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, pr)
}

// RejectPR handles POST /api/v1/purchase-requests/:id/reject
func (h *Handler) RejectPR(w http.ResponseWriter, r *http.Request) {
	prID, err := h.parsePRID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase request ID")
		return
	}

	var input RejectPRInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	pr, err := h.service.RejectPR(r.Context(), prID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, pr)
}

// GetQueue handles GET /api/v1/purchase-requests/queue
func (h *Handler) GetQueue(w http.ResponseWriter, r *http.Request) {
	limit := int32(20)
	offset := int32(0)

	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil {
			limit = int32(v)
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil {
			offset = int32(v)
		}
	}

	queue, err := h.service.GetQueue(r.Context(), limit, offset)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, queue)
}

// --- Helper Methods ---

func (h *Handler) parsePRID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPRNotFound):
		response.NotFound(w, "Purchase request not found")
	case errors.Is(err, ErrProjectNotFound):
		response.BadRequest(w, "Project not found")
	case errors.Is(err, ErrProjectNotActive):
		response.BadRequest(w, "Project must be in active status")
	case errors.Is(err, ErrWBSNotFound):
		response.BadRequest(w, "WBS not found or does not belong to project")
	case errors.Is(err, ErrCostCodeNotFound):
		response.BadRequest(w, "Cost code not found or does not belong to project")
	case errors.Is(err, ErrBudgetLineNotFound):
		response.BadRequest(w, "Budget line not found for the given project/WBS/cost code combination")
	case errors.Is(err, ErrPRNotDraft):
		response.BadRequest(w, "Purchase request must be in draft status to modify")
	case errors.Is(err, ErrPRNotSubmittable):
		response.BadRequest(w, "Purchase request cannot be submitted in current status")
	case errors.Is(err, ErrNoLineItems):
		response.BadRequest(w, "Purchase request must have at least 1 product line, BOQ selection, or addendum line before submission")
	case errors.Is(err, ErrMaxLineItemsExceeded):
		response.BadRequest(w, "Purchase request cannot have more than 200 line items")
	case errors.Is(err, ErrBudgetInsufficient):
		response.Error(w, http.StatusUnprocessableEntity, "BUDGET_INSUFFICIENT", err.Error())
	case errors.Is(err, ErrInvalidRejectionRemarks):
		response.BadRequest(w, "Rejection remarks must be between 10 and 1000 characters")
	case errors.Is(err, ErrPRNotApprovable):
		response.BadRequest(w, "Purchase request is not in a status that can be approved")
	case errors.Is(err, ErrPRNotRejectable):
		response.BadRequest(w, "Purchase request is not in a status that can be rejected")
	case errors.Is(err, ErrBOQLineNotFound):
		response.BadRequest(w, "BOQ line not found or does not belong to the selected project/WBS")
	case errors.Is(err, ErrBOQQuantityExceeded):
		response.Error(w, http.StatusConflict, "BOQ_QUANTITY_EXCEEDED", err.Error())
	case errors.Is(err, ErrInvalidAddendumType):
		response.BadRequest(w, "Addendum type must be addition or reduction")
	case errors.Is(err, ErrInvalidAddendumLine):
		response.BadRequest(w, "Addendum lines must have valid quantity, unit price, reason, and a positive final PR value")
	case errors.Is(err, budget.ErrBudgetLineNotFound):
		response.BadRequest(w, "Budget line not found")
	default:
		response.InternalError(w)
	}
}
