package approval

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

// Handler handles HTTP requests for the Approval Engine.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new Approval handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers approval routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/approval-matrix", func(r chi.Router) {
		r.Get("/", h.GetApprovalMatrix)
		r.Put("/", h.ConfigureApprovalMatrix)
	})
	r.Route("/approvals", func(r chi.Router) {
		r.Post("/submit", h.SubmitForApproval)
		r.Get("/pending", h.GetPendingApprovals)
		r.Get("/delegates", h.ListDelegates)
		r.Post("/delegates", h.CreateDelegate)
		r.Delete("/delegates/{delegateId}", h.RemoveDelegate)
		r.Route("/{id}", func(r chi.Router) {
			r.Post("/approve", h.Approve)
			r.Post("/reject", h.Reject)
			r.Post("/revise", h.Revise)
		})
	})
}

// GetApprovalMatrix handles GET /api/v1/approval-matrix
func (h *Handler) GetApprovalMatrix(w http.ResponseWriter, r *http.Request) {
	matrices, err := h.service.GetApprovalMatrix(r.Context())
	if err != nil {
		response.InternalError(w)
		return
	}
	response.OK(w, matrices)
}

// ConfigureApprovalMatrix handles PUT /api/v1/approval-matrix
func (h *Handler) ConfigureApprovalMatrix(w http.ResponseWriter, r *http.Request) {
	var input ConfigureMatrixInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	matrix, err := h.service.ConfigureApprovalMatrix(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, matrix)
}

// SubmitForApproval handles POST /api/v1/approvals/submit
func (h *Handler) SubmitForApproval(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input SubmitApprovalInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}
	if input.ObjectType == "project" {
		response.BadRequest(w, "Submit project approvals through /projects/{id}/submit")
		return
	}

	result, err := h.service.SubmitForApproval(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// Approve handles POST /api/v1/approvals/:id/approve
func (h *Handler) Approve(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	requestID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid approval request ID")
		return
	}

	var input ApproveInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		// Allow empty body for simple approvals
		input = ApproveInput{}
	}

	result, err := h.service.Approve(r.Context(), requestID, userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// Reject handles POST /api/v1/approvals/:id/reject
func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	requestID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid approval request ID")
		return
	}

	var input RejectInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	result, err := h.service.Reject(r.Context(), requestID, userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// Revise handles POST /api/v1/approvals/:id/revise
func (h *Handler) Revise(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	requestID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid approval request ID")
		return
	}

	var input ReviseInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		input = ReviseInput{}
	}

	result, err := h.service.Revise(r.Context(), requestID, userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// GetPendingApprovals handles GET /api/v1/approvals/pending
func (h *Handler) GetPendingApprovals(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	approvals, err := h.service.GetPendingApprovals(r.Context(), userID)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.OK(w, approvals)
}

// ListDelegates handles GET /api/v1/approvals/delegates
func (h *Handler) ListDelegates(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	delegates, err := h.service.ListDelegates(r.Context(), userID)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.OK(w, delegates)
}

// CreateDelegate handles POST /api/v1/approvals/delegates
func (h *Handler) CreateDelegate(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreateDelegateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	delegate, err := h.service.CreateDelegate(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.Created(w, delegate)
}

// RemoveDelegate handles DELETE /api/v1/approvals/delegates/:delegateId
func (h *Handler) RemoveDelegate(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	delegateID, err := uuid.Parse(chi.URLParam(r, "delegateId"))
	if err != nil {
		response.BadRequest(w, "Invalid delegate ID")
		return
	}
	if err := h.service.RemoveDelegate(r.Context(), userID, delegateID); err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.NoContent(w)
}

// --- Helper Methods ---

func (h *Handler) parseID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrMatrixNotFound):
		response.NotFound(w, "Approval matrix not found")
	case errors.Is(err, ErrRequestNotFound):
		response.NotFound(w, "Approval request not found")
	case errors.Is(err, ErrStepNotFound):
		response.NotFound(w, "Approval step not found")
	case errors.Is(err, ErrNotAuthorized):
		response.Forbidden(w, "Not authorized to perform this action")
	case errors.Is(err, ErrAlreadyDecided):
		response.Conflict(w, "Step already decided")
	case errors.Is(err, ErrRejectReasonRequired):
		response.BadRequest(w, "Rejection reason required (minimum 10 characters)")
	case errors.Is(err, ErrSODViolation):
		response.Forbidden(w, "Segregation of duties violation: approver cannot be the submitter")
	case errors.Is(err, ErrNoMatchingMatrix):
		response.BadRequest(w, "No matching approval matrix found for the given parameters")
	case errors.Is(err, ErrInvalidObjectType):
		response.BadRequest(w, "Invalid object type. Must be one of: project, purchase_request, rfq, award, purchase_order, contract, variation_order, invoice, budget_revision")
	case errors.Is(err, ErrRequestNotPending):
		response.BadRequest(w, "Request is not in a pending state")
	case errors.Is(err, ErrInvalidStepCount):
		response.BadRequest(w, "Steps must be between 1 and 10")
	case errors.Is(err, ErrInvalidSLAHours):
		response.BadRequest(w, "SLA hours must be between 1 and 168")
	case errors.Is(err, ErrInvalidDelegateDate):
		response.BadRequest(w, "Invalid delegate date range")
	default:
		response.InternalError(w)
	}
}
