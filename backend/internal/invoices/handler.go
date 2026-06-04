package invoices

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

// Handler handles HTTP requests for invoice management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new invoice handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers invoice routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/invoices", func(r chi.Router) {
		r.Get("/", h.ListInvoices)
		r.Post("/", h.CreateInvoice)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetInvoice)
			r.Post("/match", h.TriggerMatch)
			r.Post("/verify", h.VerifyInvoice)
			r.Patch("/payment-status", h.UpdatePaymentStatus)
		})
	})
}

// ListInvoices handles GET /api/v1/invoices
func (h *Handler) ListInvoices(w http.ResponseWriter, r *http.Request) {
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

	invoices, err := h.service.ListInvoices(r.Context(), limit, offset, r.URL.Query().Get("vendor_id"), r.URL.Query().Get("status"))
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, invoices)
}

// CreateInvoice handles POST /api/v1/invoices
// Vendor invoice submission with duplicate check (Req 15.1, 15.8).
func (h *Handler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreateInvoiceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	invoice, err := h.service.CreateInvoice(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, invoice)
}

// GetInvoice handles GET /api/v1/invoices/:id
func (h *Handler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	invoiceID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid invoice ID")
		return
	}

	invoice, err := h.service.GetInvoice(r.Context(), invoiceID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, invoice)
}

// TriggerMatch handles POST /api/v1/invoices/:id/match
// Triggers three-way matching for material or service invoices (Req 15.2, 15.3, 15.4, 15.5, 15.9).
func (h *Handler) TriggerMatch(w http.ResponseWriter, r *http.Request) {
	invoiceID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid invoice ID")
		return
	}

	var input TriggerMatchInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		// Allow empty body — GRN IDs are optional
		input = TriggerMatchInput{}
	}

	result, err := h.service.TriggerMatch(r.Context(), invoiceID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// VerifyInvoice handles POST /api/v1/invoices/:id/verify
// Finance verification of an invoice (Req 15.5, 15.6).
func (h *Handler) VerifyInvoice(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	invoiceID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid invoice ID")
		return
	}

	invoice, err := h.service.VerifyInvoice(r.Context(), invoiceID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, invoice)
}

// UpdatePaymentStatus handles PATCH /api/v1/invoices/:id/payment-status
// Payment status updates (Req 15.6).
func (h *Handler) UpdatePaymentStatus(w http.ResponseWriter, r *http.Request) {
	invoiceID, err := h.parseID(r)
	if err != nil {
		response.BadRequest(w, "Invalid invoice ID")
		return
	}

	var input UpdatePaymentStatusInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	invoice, err := h.service.UpdatePaymentStatus(r.Context(), invoiceID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, invoice)
}

// --- Helper Methods ---

func (h *Handler) parseID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvoiceNotFound):
		response.NotFound(w, "Invoice not found")
	case errors.Is(err, ErrPONotFound):
		response.NotFound(w, "Purchase order not found")
	case errors.Is(err, ErrContractNotFound):
		response.NotFound(w, "Contract not found")
	case errors.Is(err, ErrDuplicateInvoice):
		response.Conflict(w, "Duplicate invoice: same invoice number already exists for this vendor and PO/contract")
	case errors.Is(err, ErrMissingReference):
		response.BadRequest(w, "Invoice must reference either a PO or a contract")
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidStatus):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrNotPendingVerify):
		response.BadRequest(w, "Invoice must be in pending_verification status for verification")
	case errors.Is(err, ErrNotVerified):
		response.BadRequest(w, "Invoice must be in verified status for payment approval")
	case errors.Is(err, ErrInvoiceOnHold):
		response.Error(w, http.StatusUnprocessableEntity, "INVOICE_ON_HOLD", "Invoice is on hold due to matching discrepancies")
	default:
		response.InternalError(w)
	}
}
