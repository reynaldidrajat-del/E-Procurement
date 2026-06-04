package sourcing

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
	r.Route("/sourcing", func(r chi.Router) {
		r.Get("/templates", h.ListTemplates)
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/events", h.ListEvents)
		r.Post("/events", h.CreateEvent)
		r.Route("/events/{eventId}", func(r chi.Router) {
			r.Patch("/stage", h.UpdateStage)
			r.Get("/team", h.ListTeamMembers)
			r.Post("/team", h.AddTeamMember)
			r.Get("/criteria", h.ListCriteria)
			r.Post("/criteria", h.AddCriteria)
			r.Post("/evaluators", h.AssignEvaluator)
			r.Post("/conflicts", h.DeclareConflict)
			r.Post("/bid-opening", h.OpenBids)
			r.Post("/negotiation-rounds", h.CreateNegotiationRound)
			r.Post("/award-scenarios", h.ComputeAwardScenario)
		})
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

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetDashboard(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateEvent(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input CreateEventInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateEvent(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListEvents(r.Context(), r.URL.Query().Get("stage"))
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpdateStage(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	var input UpdateStageInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpdateStage(r.Context(), eventID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) AddTeamMember(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	var input TeamMemberInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.AddTeamMember(r.Context(), eventID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListTeamMembers(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	result, err := h.service.ListTeamMembers(r.Context(), eventID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) AddCriteria(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	var input CriteriaInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.AddCriteria(r.Context(), eventID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListCriteria(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	result, err := h.service.ListCriteria(r.Context(), eventID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) AssignEvaluator(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input AssignmentInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.AssignEvaluator(r.Context(), eventID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) DeclareConflict(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input ConflictDeclarationInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.DeclareConflict(r.Context(), eventID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) OpenBids(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input BidOpeningInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.OpenBids(r.Context(), eventID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) CreateNegotiationRound(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input NegotiationRoundInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateNegotiationRound(r.Context(), eventID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ComputeAwardScenario(w http.ResponseWriter, r *http.Request) {
	eventID, ok := h.eventID(w, r)
	if !ok {
		return
	}
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}
	var input AwardScenarioInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.ComputeAwardScenario(r.Context(), eventID, userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) eventID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "eventId"))
	if err != nil {
		response.BadRequest(w, "Invalid sourcing event ID")
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) decodeAndValidate(w http.ResponseWriter, r *http.Request, input interface{}) bool {
	if err := json.NewDecoder(r.Body).Decode(input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return false
	}
	return h.validator.ValidateAndRespond(w, input)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrSourcingEventNotFound):
		response.NotFound(w, "Sourcing event not found")
	case errors.Is(err, ErrInvalidInput), errors.Is(err, ErrConflictNotDeclared):
		response.BadRequest(w, err.Error())
	default:
		response.InternalError(w)
	}
}
