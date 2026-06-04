package analytics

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
	r.Route("/analytics", func(r chi.Router) {
		r.Post("/refresh", h.Refresh)
		r.Get("/dashboard", h.GetDashboard)
		r.Get("/spend-cube", h.ListSpendCube)
		r.Get("/classifications", h.ListClassifications)
		r.Post("/classifications", h.UpsertClassification)
		r.Get("/savings-pipeline", h.ListSavingsPipeline)
		r.Post("/savings-pipeline", h.CreateSavingsPipelineItem)
		r.Get("/saved-views", h.ListSavedViews)
		r.Post("/saved-views", h.CreateSavedView)
		r.Post("/scheduled-reports", h.ScheduleReport)
		r.Get("/export-jobs", h.ListExportJobs)
		r.Post("/export-jobs", h.CreateExportJob)
		r.Get("/fraud-board", h.ListFraudBoard)
	})
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	if err := h.service.Refresh(r.Context()); err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, map[string]string{"status": "refreshed"})
}

func (h *Handler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetDashboard(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListSpendCube(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSpendCube(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListClassifications(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListClassifications(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) UpsertClassification(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input ClassificationInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.UpsertClassification(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateSavingsPipelineItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input SavingsPipelineInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateSavingsPipelineItem(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListSavingsPipeline(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListSavingsPipeline(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) CreateSavedView(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input SaveReportViewInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateSavedView(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListSavedViews(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	result, err := h.service.ListSavedViews(r.Context(), userID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ScheduleReport(w http.ResponseWriter, r *http.Request) {
	var input ScheduleReportInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.ScheduleReport(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) CreateExportJob(w http.ResponseWriter, r *http.Request) {
	userID, ok := h.userID(w, r)
	if !ok {
		return
	}
	var input ExportJobInput
	if !h.decodeAndValidate(w, r, &input) {
		return
	}
	result, err := h.service.CreateExportJob(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.Created(w, result)
}

func (h *Handler) ListExportJobs(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListExportJobs(r.Context())
	if err != nil {
		h.handleError(w, err)
		return
	}
	response.OK(w, result)
}

func (h *Handler) ListFraudBoard(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.ListFraudBoard(r.Context())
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
	case errors.Is(err, ErrViewNotFound):
		response.NotFound(w, err.Error())
	default:
		response.InternalError(w)
	}
}
