package budgets

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// WBSBudgetTransferHandler handles HTTP requests for WBS budget transfers.
type WBSBudgetTransferHandler struct {
	service   WBSBudgetTransferService
	validator *validator.Validator
}

// NewWBSBudgetTransferHandler creates a new WBS budget transfer handler.
func NewWBSBudgetTransferHandler(service WBSBudgetTransferService, validator *validator.Validator) *WBSBudgetTransferHandler {
	return &WBSBudgetTransferHandler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers WBS budget transfer routes on the given router.
// Expected to be mounted under /api/v1/projects/{projectID}
func (h *WBSBudgetTransferHandler) RegisterRoutes(r chi.Router) {
	r.Post("/budget/transfers", h.CreateBudgetTransfer)
	r.Get("/budget/transfers", h.ListBudgetTransfers)
}

// CreateBudgetTransfer handles POST /api/v1/projects/{projectID}/budget/transfers
// Creates a new budget transfer between two WBS within a project.
func (h *WBSBudgetTransferHandler) CreateBudgetTransfer(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input CreateWBSBudgetTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if errs := h.validator.Validate(input); errs != nil {
		response.ValidationError(w, errs)
		return
	}

	// Get user ID from auth context
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "authentication required")
		return
	}
	input.RequestedBy = userID

	result, err := h.service.CreateWBSBudgetTransfer(r.Context(), projectID, input)
	if err != nil {
		h.handleTransferError(w, err)
		return
	}

	response.Created(w, result)
}

// ListBudgetTransfers handles GET /api/v1/projects/{projectID}/budget/transfers
// Returns all budget transfers for a project.
func (h *WBSBudgetTransferHandler) ListBudgetTransfers(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	result, err := h.service.ListWBSBudgetTransfers(r.Context(), projectID)
	if err != nil {
		log.Error().Err(err).Str("project_id", projectID.String()).Msg("failed to list budget transfers")
		response.InternalError(w)
		return
	}

	response.OK(w, result)
}

// parseProjectID extracts and validates the project ID from the URL.
func (h *WBSBudgetTransferHandler) parseProjectID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "projectID")
	if idStr == "" {
		idStr = chi.URLParam(r, "id")
	}
	return uuid.Parse(idStr)
}

// handleTransferError maps WBS budget transfer service errors to HTTP responses.
func (h *WBSBudgetTransferHandler) handleTransferError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrWBSTransferSameSourceDest):
		// 409 Conflict: source and destination are the same
		response.Error(w, http.StatusConflict, "TRANSFER_SAME_SOURCE_DEST",
			"source and destination WBS must be different")

	case errors.Is(err, ErrWBSTransferInsufficientBudget):
		// 409 Conflict: insufficient budget in source WBS
		response.Error(w, http.StatusConflict, "TRANSFER_INSUFFICIENT_BUDGET",
			err.Error())

	case errors.Is(err, ErrWBSTransferCrossProject):
		// 422 Unprocessable Entity: WBS belong to different projects
		response.Error(w, http.StatusUnprocessableEntity, "TRANSFER_CROSS_PROJECT",
			"source and destination WBS must belong to the same project")

	case errors.Is(err, ErrWBSTransferInvalidAmount):
		// 400 Bad Request: transfer amount <= 0
		response.BadRequest(w, "transfer amount must be greater than zero")

	case errors.Is(err, ErrWBSTransferSourceNotFound):
		// 404 Not Found: source WBS allocation not found
		response.NotFound(w, "source WBS allocation not found")

	case errors.Is(err, ErrWBSTransferDestNotFound):
		// 404 Not Found: destination WBS allocation not found
		response.NotFound(w, "destination WBS allocation not found")

	case errors.Is(err, ErrWBSTransferNotFound):
		// 404 Not Found
		response.NotFound(w, "budget transfer not found")

	default:
		// Check for known error substrings
		errMsg := err.Error()
		if strings.Contains(errMsg, "insufficient remaining budget") {
			response.Error(w, http.StatusConflict, "TRANSFER_INSUFFICIENT_BUDGET", errMsg)
			return
		}
		if strings.Contains(errMsg, "cross-project") || strings.Contains(errMsg, "same project") {
			response.Error(w, http.StatusUnprocessableEntity, "TRANSFER_CROSS_PROJECT", errMsg)
			return
		}

		log.Error().Err(err).Msg("unhandled WBS budget transfer service error")
		response.InternalError(w)
	}
}
