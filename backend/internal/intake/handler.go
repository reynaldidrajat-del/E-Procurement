package intake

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
	r.Route("/intake-requests", func(r chi.Router) {
		r.Get("/types", h.GetRequestTypes)
		r.Get("/dashboard", h.GetDashboard)
		r.Post("/policy-check", h.CheckPolicy)
		r.Get("/recommendations", h.GetRecommendations)
		r.Get("/", h.ListRequests)
		r.Post("/", h.CreateRequest)
		r.Post("/{id}/convert-to-pr", h.ConvertToPR)
	})
}

func (h *Handler) GetRequestTypes(w http.ResponseWriter, r *http.Request) {
	response.OK(w, h.service.GetRequestTypes(r.Context()))
}

func (h *Handler) CreateRequest(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreateRequestInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	request, err := h.service.CreateRequest(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.Created(w, request)
}

func (h *Handler) ListRequests(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	requests, err := h.service.ListRequests(r.Context(), userID, ListInput{
		Status: r.URL.Query().Get("status"),
		Limit:  parseInt32(r.URL.Query().Get("limit"), 20),
		Offset: parseInt32(r.URL.Query().Get("offset"), 0),
	})
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.OK(w, requests)
}

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	dashboard, err := h.service.GetDashboard(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.OK(w, dashboard)
}

func (h *Handler) CheckPolicy(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input PolicyCheckInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	result, err := h.service.CheckPolicy(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.OK(w, result)
}

func (h *Handler) GetRecommendations(w http.ResponseWriter, r *http.Request) {
	input := RecommendationInput{
		RequestType: r.URL.Query().Get("request_type"),
		Category:    r.URL.Query().Get("category"),
		Query:       r.URL.Query().Get("query"),
		ProjectID:   r.URL.Query().Get("project_id"),
		Limit:       parseInt32(r.URL.Query().Get("limit"), 5),
	}

	recommendations, err := h.service.GetRecommendations(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.OK(w, recommendations)
}

func (h *Handler) ConvertToPR(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	intakeID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.BadRequest(w, "Invalid intake request ID")
		return
	}

	var input ConvertToPRInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	result, err := h.service.ConvertToPR(r.Context(), userID, intakeID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.Created(w, result)
}

func parseInt32(value string, fallback int32) int32 {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return int32(parsed)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRequestNotFound):
		response.NotFound(w, "Intake request not found")
	case errors.Is(err, ErrInvalidRequestType):
		response.BadRequest(w, "Invalid intake request type")
	case errors.Is(err, ErrInvalidRequestState):
		response.BadRequest(w, "Invalid intake request state")
	case errors.Is(err, ErrInvalidRequiredDate):
		response.BadRequest(w, ErrInvalidRequiredDate.Error())
	case errors.Is(err, ErrConverterUnavailable):
		response.Error(w, http.StatusServiceUnavailable, "CONVERTER_UNAVAILABLE", ErrConverterUnavailable.Error())
	case errors.Is(err, ErrConversionBlocked):
		response.Error(w, http.StatusUnprocessableEntity, "INTAKE_POLICY_BLOCKED", ErrConversionBlocked.Error())
	case errors.Is(err, ErrConversionMissingContext):
		response.BadRequest(w, ErrConversionMissingContext.Error())
	case errors.Is(err, ErrConversionRequiresLineItems):
		response.BadRequest(w, ErrConversionRequiresLineItems.Error())
	default:
		if uuid.IsInvalidLengthError(err) {
			response.BadRequest(w, "Invalid UUID value")
			return
		}
		response.InternalError(w)
	}
}
