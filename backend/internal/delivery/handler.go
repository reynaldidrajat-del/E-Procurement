package delivery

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

// Handler handles HTTP requests for delivery management (GRN and progress claims).
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new delivery handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers delivery routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// GRN routes
	r.Route("/grn", func(r chi.Router) {
		r.Get("/", h.ListGRNs)
		r.Post("/", h.CreateGRN)
		r.Get("/{id}", h.GetGRN)
	})

	// Progress claim routes
	r.Route("/progress-claims", func(r chi.Router) {
		r.Get("/", h.ListProgressClaims)
		r.Post("/", h.CreateProgressClaim)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetProgressClaim)
			r.Post("/verify", h.VerifyProgressClaim)
			r.Post("/approve", h.ApproveProgressClaim)
		})
	})
}

// ListGRNs handles GET /api/v1/grn
func (h *Handler) ListGRNs(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseLimitOffset(r)
	grns, err := h.service.ListGRNs(
		r.Context(),
		limit,
		offset,
		r.URL.Query().Get("po_id"),
		r.URL.Query().Get("project_id"),
		r.URL.Query().Get("vendor_id"),
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, grns)
}

// CreateGRN handles POST /api/v1/grn
// Creates a GRN with line items matching PO, cumulative qty validation (Req 14.1, 14.2, 14.3).
func (h *Handler) CreateGRN(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreateGRNInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	grn, err := h.service.CreateGRN(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, grn)
}

// GetGRN handles GET /api/v1/grn/:id
func (h *Handler) GetGRN(w http.ResponseWriter, r *http.Request) {
	grnID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid GRN ID")
		return
	}

	grn, err := h.service.GetGRN(r.Context(), grnID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, grn)
}

// CreateProgressClaim handles POST /api/v1/progress-claims
// Submits a progress claim with cumulative validation (Req 14.4, 14.6).
func (h *Handler) CreateProgressClaim(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreateProgressClaimInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	claim, err := h.service.CreateProgressClaim(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, claim)
}

// ListProgressClaims handles GET /api/v1/progress-claims
func (h *Handler) ListProgressClaims(w http.ResponseWriter, r *http.Request) {
	limit, offset := parseLimitOffset(r)
	claims, err := h.service.ListProgressClaims(
		r.Context(),
		limit,
		offset,
		r.URL.Query().Get("contract_id"),
		r.URL.Query().Get("status"),
	)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, claims)
}

// GetProgressClaim handles GET /api/v1/progress-claims/:id
func (h *Handler) GetProgressClaim(w http.ResponseWriter, r *http.Request) {
	claimID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid progress claim ID")
		return
	}

	claim, err := h.service.GetProgressClaim(r.Context(), claimID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, claim)
}

// VerifyProgressClaim handles POST /api/v1/progress-claims/:id/verify
// QS verification of measured volume and calculated value (Req 14.5).
func (h *Handler) VerifyProgressClaim(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	claimID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid progress claim ID")
		return
	}

	claim, err := h.service.VerifyProgressClaim(r.Context(), claimID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, claim)
}

// ApproveProgressClaim handles POST /api/v1/progress-claims/:id/approve
// PM approval of a progress claim (Req 14.5).
func (h *Handler) ApproveProgressClaim(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	claimID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid progress claim ID")
		return
	}

	claim, err := h.service.ApproveProgressClaim(r.Context(), claimID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, claim)
}

// --- Helper Methods ---

func (h *Handler) parseID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

func parseLimitOffset(r *http.Request) (int32, int32) {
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
	return limit, offset
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrGRNNotFound):
		response.NotFound(w, "GRN not found")
	case errors.Is(err, ErrPONotFound):
		response.NotFound(w, "Purchase order not found")
	case errors.Is(err, ErrContractNotFound):
		response.NotFound(w, "Contract not found")
	case errors.Is(err, ErrProgressClaimNotFound):
		response.NotFound(w, "Progress claim not found")
	case errors.Is(err, ErrCumulativeQtyExceeded):
		response.Error(w, http.StatusUnprocessableEntity, "CUMULATIVE_QTY_EXCEEDED", err.Error())
	case errors.Is(err, ErrCumulativeProgressExceed):
		response.Error(w, http.StatusUnprocessableEntity, "CUMULATIVE_PROGRESS_EXCEEDED", err.Error())
	case errors.Is(err, ErrRejectionNoteRequired):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrClaimNotSubmitted):
		response.BadRequest(w, "Progress claim must be in submitted status for QS verification")
	case errors.Is(err, ErrClaimNotVerified):
		response.BadRequest(w, "Progress claim must be in qs_verified status for PM approval")
	case errors.Is(err, ErrMissingLineItems):
		response.BadRequest(w, "GRN must have at least one line item")
	default:
		response.InternalError(w)
	}
}
