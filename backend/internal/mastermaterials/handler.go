package mastermaterials

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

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
	r.Route("/master/materials", func(r chi.Router) {
		r.Get("/", h.ListMaterials)
		r.Get("/stats", h.GetStats)
		r.Post("/", h.CreateMaterial)
		r.Put("/{id}", h.UpdateMaterial)
	})
}

func (h *Handler) ListMaterials(w http.ResponseWriter, r *http.Request) {
	input := ListInput{
		Search:      r.URL.Query().Get("search"),
		Category:    r.URL.Query().Get("category"),
		Subcategory: r.URL.Query().Get("subcategory"),
		Active:      r.URL.Query().Get("active"),
		Page:        parseInt(r.URL.Query().Get("page"), 1),
		PerPage:     parsePerPage(r),
	}

	materials, total, page, perPage, err := h.service.ListMaterials(r.Context(), input)
	if err != nil {
		log.Error().Err(err).Msg("failed to list master materials")
		response.InternalError(w)
		return
	}

	response.Paginated(w, materials, response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages(total, perPage),
	})
}

func (h *Handler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.service.GetStats(r.Context())
	if err != nil {
		log.Error().Err(err).Msg("failed to get master material stats")
		response.InternalError(w)
		return
	}

	response.OK(w, stats)
}

func (h *Handler) CreateMaterial(w http.ResponseWriter, r *http.Request) {
	var input CreateMaterialInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	material, err := h.service.CreateMaterial(r.Context(), input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.Created(w, material)
}

func (h *Handler) UpdateMaterial(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.BadRequest(w, "invalid master material ID")
		return
	}

	var input UpdateMaterialInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	material, err := h.service.UpdateMaterial(r.Context(), id, input)
	if err != nil {
		h.handleError(w, err)
		return
	}

	response.OK(w, material)
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrMaterialNotFound):
		response.NotFound(w, "master material not found")
	case errors.Is(err, ErrMaterialCodeExists):
		response.Conflict(w, "master material code already exists")
	default:
		log.Error().Err(err).Msg("master material service error")
		response.InternalError(w)
	}
}

func parsePerPage(r *http.Request) int {
	if value := r.URL.Query().Get("per_page"); value != "" {
		return parseInt(value, defaultPerPage)
	}
	return parseInt(r.URL.Query().Get("pageSize"), defaultPerPage)
}

func parseInt(value string, fallback int) int {
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func totalPages(total int64, perPage int) int {
	if total == 0 || perPage <= 0 {
		return 0
	}
	pages := int(total) / perPage
	if int(total)%perPage > 0 {
		pages++
	}
	return pages
}
