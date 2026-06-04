package orders

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for purchase order management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new orders handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers purchase order routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/purchase-orders", func(r chi.Router) {
		r.Post("/", h.CreatePO)
		r.Get("/", h.ListPOs)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetPO)
			r.Patch("/issue", h.IssuePO)
			r.Post("/acknowledge", h.AcknowledgePO)
			r.Patch("/cancel", h.CancelPO)
		})
	})
}

// CreatePO handles POST /api/v1/purchase-orders
// Generates a PO from an award with auto-numbered PO-YYYY-NNNN (Req 12.1).
func (h *Handler) CreatePO(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreatePOInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	po, err := h.service.CreatePO(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, po)
}

// GetPO handles GET /api/v1/purchase-orders/:id
func (h *Handler) GetPO(w http.ResponseWriter, r *http.Request) {
	poID, err := h.parsePOID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}

	po, err := h.service.GetPO(r.Context(), poID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, po)
}

// IssuePO handles PATCH /api/v1/purchase-orders/:id/issue
// Issues a PO with budget validation (Req 12.6, 12.7).
func (h *Handler) IssuePO(w http.ResponseWriter, r *http.Request) {
	poID, err := h.parsePOID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}

	po, err := h.service.IssuePO(r.Context(), poID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, po)
}

// AcknowledgePO handles POST /api/v1/purchase-orders/:id/acknowledge
// Records vendor acknowledgment (Req 12.4).
func (h *Handler) AcknowledgePO(w http.ResponseWriter, r *http.Request) {
	poID, err := h.parsePOID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}

	po, err := h.service.AcknowledgePO(r.Context(), poID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, po)
}

// CancelPO handles PATCH /api/v1/purchase-orders/:id/cancel
// Cancels a PO with committed cost release (Req 12.8).
func (h *Handler) CancelPO(w http.ResponseWriter, r *http.Request) {
	poID, err := h.parsePOID(r)
	if err != nil {
		response.BadRequest(w, "Invalid purchase order ID")
		return
	}

	var input CancelPOInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	po, err := h.service.CancelPO(r.Context(), poID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, po)
}

// ListPOs handles GET /api/v1/purchase-orders
// Supports filtering by project_id and vendor_id query params.
func (h *Handler) ListPOs(w http.ResponseWriter, r *http.Request) {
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

	// Filter by project_id if provided
	if projectIDStr := r.URL.Query().Get("project_id"); projectIDStr != "" {
		projectID, err := uuid.Parse(projectIDStr)
		if err != nil {
			response.BadRequest(w, "Invalid project_id")
			return
		}
		result, err := h.service.ListPOsByProject(r.Context(), projectID, limit, offset)
		if err != nil {
			h.handleServiceError(w, err)
			return
		}
		response.OK(w, result)
		return
	}

	// Filter by vendor_id if provided
	if vendorIDStr := r.URL.Query().Get("vendor_id"); vendorIDStr != "" {
		vendorID, err := uuid.Parse(vendorIDStr)
		if err != nil {
			response.BadRequest(w, "Invalid vendor_id")
			return
		}
		result, err := h.service.ListPOsByVendor(r.Context(), vendorID, limit, offset)
		if err != nil {
			h.handleServiceError(w, err)
			return
		}
		response.OK(w, result)
		return
	}

	// Default: list all
	result, err := h.service.ListPOs(r.Context(), limit, offset)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// --- Helper Methods ---

func (h *Handler) parsePOID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrPONotFound):
		response.NotFound(w, "Purchase order not found")
	case errors.Is(err, ErrPONotDraft):
		response.BadRequest(w, "Purchase order must be in draft status")
	case errors.Is(err, ErrPONotIssuable):
		response.BadRequest(w, "Purchase order cannot be issued in current status (must be draft)")
	case errors.Is(err, ErrPONotAcknowledgable):
		response.BadRequest(w, "Purchase order must be in issued status to acknowledge")
	case errors.Is(err, ErrPONotCancellable):
		response.BadRequest(w, "Purchase order cannot be cancelled in current status")
	case errors.Is(err, ErrBudgetInsufficient):
		response.Error(w, http.StatusUnprocessableEntity, "BUDGET_INSUFFICIENT", err.Error())
	case errors.Is(err, ErrMissingLineItems):
		response.BadRequest(w, "Purchase order must have at least one line item")
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, "Invalid input parameters")
	case errors.Is(err, ErrCancellationReason):
		response.BadRequest(w, "Cancellation reason is required (minimum 10 characters)")
	default:
		response.InternalError(w)
	}
}
