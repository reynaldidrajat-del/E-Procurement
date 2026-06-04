package platform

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
	r.Route("/platform", func(r chi.Router) {
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/organizations", h.ListOrganizations)
		r.Post("/organizations", h.CreateOrganization)
		r.Get("/settings", h.ListSettings)
		r.Post("/settings", h.UpsertSetting)
		r.Get("/identity-providers", h.ListIdentityProviders)
		r.Post("/identity-providers", h.UpsertIdentityProvider)
		r.Get("/siem-events", h.ListSIEMEvents)
		r.Post("/siem-events", h.CreateSIEMEvent)
		r.Get("/runbooks", h.ListRunbooks)
		r.Post("/runbooks", h.UpsertRunbook)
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

func (h *Handler) ListOrganizations(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListOrganizations(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateOrganization(w http.ResponseWriter, r *http.Request) {
	var input OrganizationInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateOrganization(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListSettings(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSettings(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertSetting(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input PlatformSettingInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertSetting(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListIdentityProviders(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListIdentityProviders(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertIdentityProvider(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input IdentityProviderInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertIdentityProvider(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListSIEMEvents(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSIEMEvents(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateSIEMEvent(w http.ResponseWriter, r *http.Request) {
	var input SIEMEventInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateSIEMEvent(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListRunbooks(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListRunbooks(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertRunbook(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input RunbookInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertRunbook(r.Context(), userID, input)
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
	case errors.Is(err, ErrNotFound):
		response.NotFound(w, err.Error())
	default:
		response.InternalError(w)
	}
}
