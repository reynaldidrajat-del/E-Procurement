package clm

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

type Handler struct {
	service   Service
	validator *validator.Validator
}

func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{service: service, validator: validator}
}

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/clm", func(r chi.Router) {
		r.Get("/templates", h.ListTemplates)
		r.Get("/clauses", h.ListClauses)
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/requests", h.ListContractRequests)
		r.Post("/requests", h.CreateContractRequest)
		r.Get("/guarantees/expiring", h.ListExpiringGuarantees)
		r.Route("/contracts/{contractId}", func(r chi.Router) {
			r.Get("/documents", h.ListDocuments)
			r.Post("/documents", h.GenerateDocument)
			r.Get("/obligations", h.ListObligations)
			r.Post("/obligations", h.CreateObligation)
			r.Post("/guarantees", h.CreateGuarantee)
			r.Post("/compliance-check", h.CheckCompliance)
		})
		r.Post("/documents/{documentId}/reviews", h.SubmitDocumentReview)
		r.Post("/documents/{documentId}/signature-requests", h.RequestSignature)
		r.Post("/variations/{variationId}/impact", h.AnalyzeVariationImpact)
	})
}

func (h *Handler) ListTemplates(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListTemplates(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListClauses(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListClauses(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetDashboard(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateContractRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input CreateContractRequestInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateContractRequest(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListContractRequests(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListContractRequests(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) GenerateDocument(w http.ResponseWriter, r *http.Request) {
	contractID, ok := h.pathUUID(w, r, "contractId")
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input GenerateDocumentInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.GenerateDocument(r.Context(), userID, contractID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListDocuments(w http.ResponseWriter, r *http.Request) {
	contractID, ok := h.pathUUID(w, r, "contractId")
	if !ok {
		return
	}
	result, err := h.service.ListDocuments(r.Context(), contractID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) SubmitDocumentReview(w http.ResponseWriter, r *http.Request) {
	documentID, ok := h.pathUUID(w, r, "documentId")
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input SubmitDocumentReviewInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.SubmitDocumentReview(r.Context(), documentID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) RequestSignature(w http.ResponseWriter, r *http.Request) {
	documentID, ok := h.pathUUID(w, r, "documentId")
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input SignatureRequestInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.RequestSignature(r.Context(), documentID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) CreateObligation(w http.ResponseWriter, r *http.Request) {
	contractID, ok := h.pathUUID(w, r, "contractId")
	if !ok {
		return
	}
	var input CreateObligationInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateObligation(r.Context(), contractID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListObligations(w http.ResponseWriter, r *http.Request) {
	contractID, ok := h.pathUUID(w, r, "contractId")
	if !ok {
		return
	}
	result, err := h.service.ListObligations(r.Context(), contractID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateGuarantee(w http.ResponseWriter, r *http.Request) {
	contractID, ok := h.pathUUID(w, r, "contractId")
	if !ok {
		return
	}
	var input CreateGuaranteeInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateGuarantee(r.Context(), contractID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListExpiringGuarantees(w http.ResponseWriter, r *http.Request) {
	days, err := strconv.Atoi(r.URL.Query().Get("days"))
	if err != nil {
		days = 30
	}
	result, err := h.service.ListExpiringGuarantees(r.Context(), days)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CheckCompliance(w http.ResponseWriter, r *http.Request) {
	contractID, ok := h.pathUUID(w, r, "contractId")
	if !ok {
		return
	}
	var input ComplianceCheckInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CheckCompliance(r.Context(), contractID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) AnalyzeVariationImpact(w http.ResponseWriter, r *http.Request) {
	variationID, ok := h.pathUUID(w, r, "variationId")
	if !ok {
		return
	}
	result, err := h.service.AnalyzeVariationImpact(r.Context(), variationID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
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

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrTemplateNotFound), errors.Is(err, ErrContractNotFound), errors.Is(err, ErrDocumentNotFound), errors.Is(err, ErrVariationNotFound):
		response.NotFound(w, err.Error())
	default:
		response.InternalError(w)
	}
}
