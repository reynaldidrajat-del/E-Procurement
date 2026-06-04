package dataplatform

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
	r.Route("/data-platform", func(r chi.Router) {
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/cache", h.ListCacheEntries)
		r.Post("/cache", h.UpsertCacheEntry)
		r.Get("/subscriptions", h.ListSubscriptions)
		r.Post("/subscriptions", h.UpsertSubscription)
		r.Get("/quality-findings", h.ListQualityFindings)
		r.Post("/quality-findings", h.CreateQualityFinding)
		r.Get("/performance-samples", h.ListPerformanceSamples)
		r.Post("/performance-samples", h.CreatePerformanceSample)
		r.Get("/benchmarks", h.ListBenchmarks)
		r.Post("/benchmarks", h.UpsertBenchmark)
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

func (h *Handler) ListCacheEntries(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListCacheEntries(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertCacheEntry(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input CacheEntryInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertCacheEntry(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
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
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input ReportSubscriptionInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertSubscription(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListQualityFindings(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListQualityFindings(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateQualityFinding(w http.ResponseWriter, r *http.Request) {
	var input QualityFindingInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateQualityFinding(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListPerformanceSamples(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListPerformanceSamples(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreatePerformanceSample(w http.ResponseWriter, r *http.Request) {
	var input QueryPerformanceInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreatePerformanceSample(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListBenchmarks(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListBenchmarks(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertBenchmark(w http.ResponseWriter, r *http.Request) {
	var input BenchmarkInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertBenchmark(r.Context(), input)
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
