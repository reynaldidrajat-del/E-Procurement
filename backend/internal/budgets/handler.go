package budgets

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for budget management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new budget handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers budget routes on the given router.
// Expected to be mounted under /api/v1/projects/{projectID}/budgets
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/upload", h.UploadBudget)
	r.Post("/lines", h.CreateBudgetLine)
	r.Post("/lock", h.LockBudget)
	r.Get("/summary", h.GetBudgetSummary)
	r.Post("/revision", h.RequestBudgetRevision)
	r.Get("/transfers", h.ListBudgetTransfers)
	r.Post("/transfers", h.CreateBudgetTransfer)
	r.Post("/transfers/{transferID}/approve", h.ApproveBudgetTransfer)
	r.Post("/transfers/{transferID}/reject", h.RejectBudgetTransfer)
}

// UploadBudget handles POST /api/v1/projects/:id/budgets/upload
// Bulk budget upload with per-line validation.
func (h *Handler) UploadBudget(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input BudgetUploadRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate request
	if errs := h.validator.Validate(input); errs != nil {
		response.ValidationError(w, errs)
		return
	}

	result, err := h.service.UploadBudget(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	// Return 200 with result (partial success is still 200 with error details)
	response.OK(w, result)
}

// CreateBudgetLine handles POST /api/v1/projects/:id/budgets/lines
// Creates a single budget, contingency, or unbudgeted line.
func (h *Handler) CreateBudgetLine(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input CreateBudgetLineRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if errs := h.validator.Validate(input); errs != nil {
		response.ValidationError(w, errs)
		return
	}

	result, err := h.service.CreateBudgetLine(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// LockBudget handles POST /api/v1/projects/:id/budgets/lock
// Lock baseline budget to prevent modifications.
func (h *Handler) LockBudget(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input BudgetLockRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate: either lock_all or specific IDs must be provided
	if !input.LockAll && len(input.BudgetLineIDs) == 0 {
		response.BadRequest(w, "either 'lock_all' must be true or 'budget_line_ids' must be provided")
		return
	}

	lockedCount, err := h.service.LockBudget(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, map[string]interface{}{
		"locked_count": lockedCount,
		"message":      "budget baseline locked successfully",
	})
}

// GetBudgetSummary handles GET /api/v1/projects/:id/budgets/summary
// Returns budget summary with calculated fields.
func (h *Handler) GetBudgetSummary(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	summary, err := h.service.GetBudgetSummary(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, summary)
}

// RequestBudgetRevision handles POST /api/v1/projects/:id/budgets/revision
// Submit a budget revision request through the Approval Engine.
func (h *Handler) RequestBudgetRevision(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input BudgetRevisionRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate request
	if errs := h.validator.Validate(input); errs != nil {
		response.ValidationError(w, errs)
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	input.RequestedBy = userID

	approvalReq, err := h.service.RequestBudgetRevision(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, map[string]interface{}{
		"approval_request_id": approvalReq.ID,
		"status":              approvalReq.Status,
		"message":             "budget revision request submitted for approval",
	})
}

// ListBudgetTransfers handles GET /api/v1/projects/:id/budgets/transfers
// Returns transfer requests and their line items.
func (h *Handler) ListBudgetTransfers(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	transfers, err := h.service.ListBudgetTransfers(r.Context(), projectID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, transfers)
}

// CreateBudgetTransfer handles POST /api/v1/projects/:id/budgets/transfers
// Creates a submitted budget transfer request.
func (h *Handler) CreateBudgetTransfer(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	var input CreateBudgetTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if errs := h.validator.Validate(input); errs != nil {
		response.ValidationError(w, errs)
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	input.RequestedBy = userID

	transfer, err := h.service.CreateBudgetTransfer(r.Context(), projectID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, transfer)
}

// ApproveBudgetTransfer handles POST /api/v1/projects/:id/budgets/transfers/:transferID/approve
// Approves and applies a submitted budget transfer.
func (h *Handler) ApproveBudgetTransfer(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}
	transferID, err := h.parseTransferID(r)
	if err != nil {
		response.BadRequest(w, "invalid transfer ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	transfer, err := h.service.ApproveBudgetTransfer(r.Context(), projectID, transferID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, transfer)
}

// RejectBudgetTransfer handles POST /api/v1/projects/:id/budgets/transfers/:transferID/reject
// Rejects a submitted budget transfer request.
func (h *Handler) RejectBudgetTransfer(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}
	transferID, err := h.parseTransferID(r)
	if err != nil {
		response.BadRequest(w, "invalid transfer ID")
		return
	}

	var input RejectBudgetTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if errs := h.validator.Validate(input); errs != nil {
		response.ValidationError(w, errs)
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	input.RejectedBy = userID

	transfer, err := h.service.RejectBudgetTransfer(r.Context(), projectID, transferID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, transfer)
}

// parseProjectID extracts and validates the project ID from the URL.
func (h *Handler) parseProjectID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "projectID")
	if idStr == "" {
		idStr = chi.URLParam(r, "id")
	}
	return uuid.Parse(idStr)
}

func (h *Handler) parseTransferID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "transferID"))
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrProjectNotFound):
		response.NotFound(w, "project not found")
	case errors.Is(err, ErrWBSNotFound):
		response.NotFound(w, "WBS not found")
	case errors.Is(err, ErrCostCodeNotFound):
		response.NotFound(w, "cost code not found")
	case errors.Is(err, ErrBudgetLineNotFound):
		response.NotFound(w, "budget line not found")
	case errors.Is(err, ErrBudgetLineLocked):
		response.Conflict(w, err.Error())
	case errors.Is(err, ErrBudgetLineNotLocked):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrBudgetAlreadyLocked):
		response.Conflict(w, err.Error())
	case errors.Is(err, ErrNoBudgetLines):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrDuplicateBudgetLine):
		response.Conflict(w, err.Error())
	case errors.Is(err, ErrApprovalMatrixNotFound):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidBudgetLineType):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrUnbudgetedHasBudget):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrBudgetTransferNotFound):
		response.NotFound(w, err.Error())
	case errors.Is(err, ErrBudgetTransferNotSubmitted):
		response.Conflict(w, err.Error())
	case errors.Is(err, ErrBudgetTransferInvalidLine):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrBudgetTransferInsufficientSource):
		response.Conflict(w, err.Error())
	default:
		log.Error().Err(err).Msg("unhandled budget service error")
		response.InternalError(w)
	}
}
