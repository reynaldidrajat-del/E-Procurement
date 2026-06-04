package normalization

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for Normalization management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new Normalization handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers Normalization routes on the given router.
// These routes are nested under /rfqs/{rfqId}/normalization
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/rfqs/{rfqId}/normalization", func(r chi.Router) {
		r.Get("/checklist", h.GetChecklist)
		r.Post("/adjustments", h.AddAdjustment)
		r.Get("/summary", h.GetSummary)
	})
}

// GetChecklist handles GET /api/v1/rfqs/:rfqId/normalization/checklist
func (h *Handler) GetChecklist(w http.ResponseWriter, r *http.Request) {
	_, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	checklist, err := h.service.GetChecklist(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, checklist)
}

// AddAdjustment handles POST /api/v1/rfqs/:rfqId/normalization/adjustments
func (h *Handler) AddAdjustment(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	var input AddAdjustmentInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	result, err := h.service.AddAdjustment(r.Context(), rfqID, userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// GetSummary handles GET /api/v1/rfqs/:rfqId/normalization/summary
func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	_, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	summary, err := h.service.GetSummary(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, summary)
}

// --- Helper Methods ---

func (h *Handler) parseRFQID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "rfqId")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRFQNotFound):
		response.NotFound(w, "RFQ not found")
	case errors.Is(err, ErrBidNotFound):
		response.NotFound(w, "Bid not found")
	case errors.Is(err, ErrBidNotInRFQ):
		response.BadRequest(w, "Bid does not belong to this RFQ")
	case errors.Is(err, ErrInvalidCategory):
		response.BadRequest(w, "Invalid adjustment category. Must be one of: missing_delivery_costs, installation, payment_term_differences, lead_time_variations, alternative_specifications, missing_warranty")
	case errors.Is(err, ErrJustificationTooShort):
		response.BadRequest(w, "Justification must be at least 10 characters")
	case errors.Is(err, ErrNoBidsFound):
		response.NotFound(w, "No submitted bids found for this RFQ")
	case errors.Is(err, ErrAdjustmentNotFound):
		response.NotFound(w, "Adjustment not found")
	default:
		response.InternalError(w)
	}
}
