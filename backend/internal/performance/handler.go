package performance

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

// Handler handles HTTP requests for vendor performance management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new performance handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers performance routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// POST /api/v1/performance-reviews — submit review (Req 16.3)
	r.Post("/performance-reviews", h.SubmitReview)

	// Vendor performance routes
	r.Route("/vendors/{vendorId}/performance", func(r chi.Router) {
		// GET /api/v1/vendors/:id/performance — vendor performance summary (Req 16.7)
		r.Get("/", h.GetVendorPerformance)
		// GET /api/v1/vendors/:id/performance/history — engagement history (Req 16.8)
		r.Get("/history", h.GetEngagementHistory)
	})
}

// SubmitReview handles POST /api/v1/performance-reviews
// Submits a performance review with 6 dimensions rated 1-5 (Req 16.3, 16.4).
// Calculates weighted average, updates cumulative score, and auto-restricts if below threshold.
func (h *Handler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input SubmitReviewInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	review, err := h.service.SubmitReview(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, review)
}

// GetVendorPerformance handles GET /api/v1/vendors/:id/performance
// Returns vendor performance summary with cumulative score, total engagements,
// and most recent score (Req 16.7).
func (h *Handler) GetVendorPerformance(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	summary, err := h.service.GetVendorPerformance(r.Context(), vendorID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, summary)
}

// GetEngagementHistory handles GET /api/v1/vendors/:id/performance/history
// Returns all engagement reviews for a vendor (Req 16.8).
func (h *Handler) GetEngagementHistory(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	history, err := h.service.GetEngagementHistory(r.Context(), vendorID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, history)
}

// --- Helper Methods ---

func (h *Handler) parseVendorID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "vendorId")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrReviewNotFound):
		response.NotFound(w, "Performance review not found")
	case errors.Is(err, ErrVendorNotFound):
		response.NotFound(w, "Vendor not found")
	case errors.Is(err, ErrReviewAlreadySubmitted):
		response.Error(w, http.StatusConflict, "REVIEW_ALREADY_SUBMITTED", err.Error())
	case errors.Is(err, ErrScoreOutOfRange):
		response.BadRequest(w, "Dimension scores must be between 1 and 5")
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, err.Error())
	default:
		response.InternalError(w)
	}
}
