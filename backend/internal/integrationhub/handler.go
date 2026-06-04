package integrationhub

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
	r.Route("/integrations", func(r chi.Router) {
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/connectors", h.ListConnectors)
		r.Post("/connectors", h.UpsertConnector)
		r.Get("/jobs", h.ListJobs)
		r.Post("/jobs", h.CreateJob)
		r.Get("/webhooks", h.ListWebhooks)
		r.Post("/webhooks", h.UpsertWebhook)
		r.Get("/sync-runs", h.ListSyncRuns)
		r.Post("/sync-runs", h.CreateSyncRun)
		r.Get("/supplier-messages", h.ListSupplierMessages)
		r.Post("/supplier-messages", h.CreateSupplierMessage)
	})
}

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetDashboard(r.Context())
	h.respond(w, result, err)
}
func (h *Handler) ListConnectors(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListConnectors(r.Context())
	h.respond(w, result, err)
}
func (h *Handler) ListJobs(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListJobs(r.Context())
	h.respond(w, result, err)
}
func (h *Handler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListWebhooks(r.Context())
	h.respond(w, result, err)
}
func (h *Handler) ListSyncRuns(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSyncRuns(r.Context())
	h.respond(w, result, err)
}
func (h *Handler) ListSupplierMessages(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSupplierMessages(r.Context())
	h.respond(w, result, err)
}

func (h *Handler) UpsertConnector(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input ConnectorInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertConnector(r.Context(), userID, input)
	h.respond(w, result, err)
}

func (h *Handler) CreateJob(w http.ResponseWriter, r *http.Request) {
	var input JobInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateJob(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) UpsertWebhook(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input WebhookInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertWebhook(r.Context(), userID, input)
	h.respond(w, result, err)
}

func (h *Handler) CreateSyncRun(w http.ResponseWriter, r *http.Request) {
	var input SyncRunInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateSyncRun(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) CreateSupplierMessage(w http.ResponseWriter, r *http.Request) {
	var input SupplierMessageInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateSupplierMessage(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) respond(w http.ResponseWriter, data interface{}, err error) {
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, data)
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
	if errors.Is(err, ErrInvalidInput) {
		response.BadRequest(w, err.Error())
		return
	}
	response.InternalError(w)
}
