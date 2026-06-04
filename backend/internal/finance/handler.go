package finance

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

type Handler struct {
	service   Service
	validator *validator.Validator
}

func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{service: service, validator: validator}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/finance", func(r chi.Router) {
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/tax-codes", h.ListTaxCodes)
		r.Get("/tolerances", h.ListTolerances)
		r.Post("/tolerances", h.UpsertTolerance)
		r.Get("/invoice-exceptions", h.ListInvoiceExceptions)
		r.Get("/integration-events", h.ListIntegrationEvents)
		r.Get("/payment-proposals", h.ListPaymentProposals)
		r.Post("/payment-proposals", h.CreatePaymentProposal)
		r.Get("/payment-runs", h.ListPaymentRuns)
		r.Post("/payment-runs", h.CreatePaymentRun)
		r.Post("/payment-runs/{runId}/remittances", h.CreateRemittance)
		r.Route("/invoices/{invoiceId}", func(r chi.Router) {
			r.Get("/accounting-distributions", h.ListDistributions)
			r.Post("/accounting-distributions", h.AddDistribution)
			r.Post("/tax-details", h.AddTaxDetail)
			r.Post("/adjustment-notes", h.CreateAdjustmentNote)
			r.Post("/ap-postings", h.PostAPInvoice)
		})
	})
}

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetDashboard(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListTaxCodes(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListTaxCodes(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListTolerances(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListTolerances(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertTolerance(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input ToleranceInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertTolerance(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) AddDistribution(w http.ResponseWriter, r *http.Request) {
	invoiceID, ok := h.pathUUID(w, r, "invoiceId")
	if !ok {
		return
	}
	var input DistributionInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.AddDistribution(r.Context(), invoiceID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListDistributions(w http.ResponseWriter, r *http.Request) {
	invoiceID, ok := h.pathUUID(w, r, "invoiceId")
	if !ok {
		return
	}
	result, err := h.service.ListDistributions(r.Context(), invoiceID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) AddTaxDetail(w http.ResponseWriter, r *http.Request) {
	invoiceID, ok := h.pathUUID(w, r, "invoiceId")
	if !ok {
		return
	}
	var input TaxDetailInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.AddTaxDetail(r.Context(), invoiceID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) CreateAdjustmentNote(w http.ResponseWriter, r *http.Request) {
	invoiceID, ok := h.pathUUID(w, r, "invoiceId")
	if !ok {
		return
	}
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input AdjustmentNoteInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateAdjustmentNote(r.Context(), invoiceID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) PostAPInvoice(w http.ResponseWriter, r *http.Request) {
	invoiceID, ok := h.pathUUID(w, r, "invoiceId")
	if !ok {
		return
	}
	var input APPostingInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.PostAPInvoice(r.Context(), invoiceID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) CreatePaymentProposal(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input PaymentProposalInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreatePaymentProposal(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListPaymentProposals(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListPaymentProposals(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreatePaymentRun(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input PaymentRunInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreatePaymentRun(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListPaymentRuns(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListPaymentRuns(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateRemittance(w http.ResponseWriter, r *http.Request) {
	runID, ok := h.pathUUID(w, r, "runId")
	if !ok {
		return
	}
	var input RemittanceInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateRemittance(r.Context(), runID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListInvoiceExceptions(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListInvoiceExceptions(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListIntegrationEvents(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListIntegrationEvents(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) decodeAndValidate(w http.ResponseWriter, r *http.Request, target interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(target); err != nil {
		response.BadRequest(w, "invalid request body")
		return false
	}
	return h.validator.ValidateAndRespond(w, target)
}

func (h *Handler) pathUUID(w http.ResponseWriter, r *http.Request, key string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, key))
	if err != nil {
		response.BadRequest(w, "invalid "+key)
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) userID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return uuid.Nil, false
	}
	return userID, true
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvoiceNotFound), errors.Is(err, ErrPostingNotFound), errors.Is(err, ErrProposalNotFound):
		response.NotFound(w, err.Error())
	default:
		response.InternalError(w)
	}
}
