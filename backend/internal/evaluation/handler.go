package evaluation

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

// Handler handles HTTP requests for Evaluation management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new Evaluation handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers Evaluation routes on the given router.
// These routes are nested under /rfqs/{rfqId}/evaluations
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/rfqs/{rfqId}/evaluations", func(r chi.Router) {
		r.Post("/technical", h.SubmitTechnicalEvaluation)
		r.Post("/commercial", h.SubmitCommercialEvaluation)
		r.Get("/ranking", h.GetRanking)
		r.Get("/comparative", h.GetComparativeStatement)
	})
}

// SubmitTechnicalEvaluation handles POST /api/v1/rfqs/:rfqId/evaluations/technical
func (h *Handler) SubmitTechnicalEvaluation(w http.ResponseWriter, r *http.Request) {
	evaluatorID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	var input SubmitEvaluationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	result, err := h.service.SubmitTechnicalEvaluation(r.Context(), rfqID, evaluatorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// SubmitCommercialEvaluation handles POST /api/v1/rfqs/:rfqId/evaluations/commercial
func (h *Handler) SubmitCommercialEvaluation(w http.ResponseWriter, r *http.Request) {
	evaluatorID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	var input SubmitEvaluationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	result, err := h.service.SubmitCommercialEvaluation(r.Context(), rfqID, evaluatorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// GetRanking handles GET /api/v1/rfqs/:rfqId/evaluations/ranking
func (h *Handler) GetRanking(w http.ResponseWriter, r *http.Request) {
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

	ranking, err := h.service.GetRanking(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, ranking)
}

// GetComparativeStatement handles GET /api/v1/rfqs/:rfqId/evaluations/comparative
func (h *Handler) GetComparativeStatement(w http.ResponseWriter, r *http.Request) {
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

	comparative, err := h.service.GetComparativeStatement(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, comparative)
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
	case errors.Is(err, ErrInvalidEvalType):
		response.BadRequest(w, "Invalid evaluation type")
	case errors.Is(err, ErrIncompleteParameters):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrScoreOutOfRange):
		response.BadRequest(w, "Score must be between 0 and 100")
	case errors.Is(err, ErrTechnicalNotComplete):
		response.BadRequest(w, "Technical evaluation must be complete before commercial submission (two-envelope enforcement)")
	case errors.Is(err, ErrEvaluationAlreadySubmitted):
		response.Conflict(w, "Evaluation has already been submitted")
	case errors.Is(err, ErrNoEvaluationsFound):
		response.NotFound(w, "No evaluations found for this RFQ")
	default:
		response.InternalError(w)
	}
}
