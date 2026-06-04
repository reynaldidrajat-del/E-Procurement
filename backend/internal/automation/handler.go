package automation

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
	r.Route("/automation", func(r chi.Router) {
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/rule-sets", h.ListRuleSets)
		r.Post("/rule-sets", h.UpsertRuleSet)
		r.Get("/rules", h.ListRules)
		r.Post("/rules", h.UpsertRule)
		r.Get("/domain-events", h.ListDomainEvents)
		r.Post("/domain-events", h.CreateDomainEvent)
		r.Get("/subscriptions", h.ListSubscriptions)
		r.Post("/subscriptions", h.UpsertSubscription)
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

func (h *Handler) ListRuleSets(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListRuleSets(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertRuleSet(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input RuleSetInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertRuleSet(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	var ruleSetID *uuid.UUID
	if raw := r.URL.Query().Get("rule_set_id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			response.BadRequest(w, "invalid rule_set_id")
			return
		}
		ruleSetID = &parsed
	}
	result, err := h.service.ListRules(r.Context(), ruleSetID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertRule(w http.ResponseWriter, r *http.Request) {
	var input RuleInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertRule(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListDomainEvents(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListDomainEvents(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateDomainEvent(w http.ResponseWriter, r *http.Request) {
	var input DomainEventInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateDomainEvent(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListSubscriptions(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSubscriptions(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertSubscription(w http.ResponseWriter, r *http.Request) {
	var input SubscriptionInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertSubscription(r.Context(), input)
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
	if errors.Is(err, ErrInvalidInput) {
		response.BadRequest(w, err.Error())
		return
	}
	response.InternalError(w)
}
