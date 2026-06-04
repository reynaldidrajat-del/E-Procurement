package contracts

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

// Handler handles HTTP requests for contract management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new contracts handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers contract routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/contracts", func(r chi.Router) {
		r.Post("/", h.CreateContract)
		r.Get("/", h.ListContracts)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetContract)
			r.Post("/variations", h.CreateVariationOrder)
			r.Get("/variations", h.ListVariationOrders)
			r.Get("/milestones", h.ListMilestones)
			r.Get("/audit-trail", h.GetAuditTrail)
		})
	})

	// VO approval/rejection routes
	r.Route("/variations/{voId}", func(r chi.Router) {
		r.Post("/approve", h.ApproveVO)
		r.Post("/reject", h.RejectVO)
	})

	// Milestone due-soon endpoint (for background worker)
	r.Get("/milestones/due-soon", h.ListMilestonesDueSoon)
}

// CreateContract handles POST /api/v1/contracts
// Creates a contract with all commercial terms and milestones (Req 13.1).
// Routes to legal review before issuance (Req 13.2).
func (h *Handler) CreateContract(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreateContractInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	contract, err := h.service.CreateContract(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, contract)
}

// GetContract handles GET /api/v1/contracts/:id
func (h *Handler) GetContract(w http.ResponseWriter, r *http.Request) {
	contractID, err := h.parseContractID(r)
	if err != nil {
		response.BadRequest(w, "Invalid contract ID")
		return
	}

	contract, err := h.service.GetContract(r.Context(), contractID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, contract)
}

// ListContracts handles GET /api/v1/contracts
func (h *Handler) ListContracts(w http.ResponseWriter, r *http.Request) {
	params := pagination.ParseListParams(r)

	result, err := h.service.ListContracts(r.Context(), int32(params.Limit()), int32(params.Offset()))
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// CreateVariationOrder handles POST /api/v1/contracts/:id/variations
// Creates a VO with approval workflow (Req 13.3, 13.4).
func (h *Handler) CreateVariationOrder(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	contractID, err := h.parseContractID(r)
	if err != nil {
		response.BadRequest(w, "Invalid contract ID")
		return
	}

	var input CreateVOInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	vo, err := h.service.CreateVariationOrder(r.Context(), userID, contractID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, vo)
}

// ListVariationOrders handles GET /api/v1/contracts/:id/variations
func (h *Handler) ListVariationOrders(w http.ResponseWriter, r *http.Request) {
	contractID, err := h.parseContractID(r)
	if err != nil {
		response.BadRequest(w, "Invalid contract ID")
		return
	}

	vos, err := h.service.ListVariationOrders(r.Context(), contractID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, vos)
}

// ApproveVO handles POST /api/v1/variations/:voId/approve
// Approves VO: adds price change to contract value (Req 13.5).
func (h *Handler) ApproveVO(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	voID, err := h.parseVOID(r)
	if err != nil {
		response.BadRequest(w, "Invalid variation order ID")
		return
	}

	vo, err := h.service.ApproveVO(r.Context(), userID, voID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, vo)
}

// RejectVO handles POST /api/v1/variations/:voId/reject
// Rejects VO: retains record, contract value unchanged (Req 13.6).
func (h *Handler) RejectVO(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	voID, err := h.parseVOID(r)
	if err != nil {
		response.BadRequest(w, "Invalid variation order ID")
		return
	}

	var input RejectVOInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	vo, err := h.service.RejectVO(r.Context(), userID, voID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, vo)
}

// ListMilestones handles GET /api/v1/contracts/:id/milestones
// Returns milestones with status (Req 13.7).
func (h *Handler) ListMilestones(w http.ResponseWriter, r *http.Request) {
	contractID, err := h.parseContractID(r)
	if err != nil {
		response.BadRequest(w, "Invalid contract ID")
		return
	}

	milestones, err := h.service.ListMilestones(r.Context(), contractID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, milestones)
}

// GetAuditTrail handles GET /api/v1/contracts/:id/audit-trail
// Returns contract history (Req 13.9).
func (h *Handler) GetAuditTrail(w http.ResponseWriter, r *http.Request) {
	contractID, err := h.parseContractID(r)
	if err != nil {
		response.BadRequest(w, "Invalid contract ID")
		return
	}

	limit := int32(50)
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

	trail, err := h.service.GetAuditTrail(r.Context(), contractID, limit, offset)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, trail)
}

// ListMilestonesDueSoon handles GET /api/v1/contracts/milestones/due-soon
// Returns milestones due within 14 days for notification (Req 13.7).
func (h *Handler) ListMilestonesDueSoon(w http.ResponseWriter, r *http.Request) {
	days := 14
	if d := r.URL.Query().Get("days"); d != "" {
		if v, err := strconv.Atoi(d); err == nil && v > 0 {
			days = v
		}
	}

	milestones, err := h.service.ListMilestonesDueSoon(r.Context(), days)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, milestones)
}

// --- Helper Methods ---

func (h *Handler) parseContractID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

func (h *Handler) parseVOID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "voId")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrContractNotFound):
		response.NotFound(w, "Contract not found")
	case errors.Is(err, ErrVONotFound):
		response.NotFound(w, "Variation order not found")
	case errors.Is(err, ErrMilestoneNotFound):
		response.NotFound(w, "Milestone not found")
	case errors.Is(err, ErrContractNotDraft):
		response.BadRequest(w, "Contract must be in draft status")
	case errors.Is(err, ErrVONotSubmitted):
		response.BadRequest(w, "Variation order must be in submitted status")
	case errors.Is(err, ErrVOAlreadyProcessed):
		response.BadRequest(w, "Variation order has already been processed")
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrFraudThreshold):
		response.Error(w, http.StatusUnprocessableEntity, "FRAUD_FLAG",
			"VO threshold exceeded: cumulative VOs exceed 15% of original contract value")
	default:
		response.InternalError(w)
	}
}
