package boq

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// Handler handles HTTP requests for BOQ line management.
type Handler struct {
	service Service
}

// NewHandler creates a new BOQ handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// RegisterRoutes registers BOQ routes on the given router.
// Expected to be mounted under /api/v1/projects/{projectID}/wbs/{wbsID}/boq
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/", h.ListBOQLines)
	r.Post("/lines", h.CreateBOQLine)
	r.Put("/lines/{lineID}", h.UpdateBOQLine)
	r.Delete("/lines/{lineID}", h.DeleteBOQLine)
	r.Post("/import", h.BulkImportBOQLines)
	r.Get("/available", h.GetBOQAvailableForPR)
}

// ListBOQLines handles GET /api/v1/projects/{projectID}/wbs/{wbsID}/boq
// Returns all BOQ lines for a WBS with summary totals and budget utilization.
func (h *Handler) ListBOQLines(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	wbsID, err := h.parseWBSID(r)
	if err != nil {
		response.BadRequest(w, "invalid WBS ID")
		return
	}

	result, err := h.service.ListBOQLines(r.Context(), projectID, wbsID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// CreateBOQLine handles POST /api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines
// Creates a new BOQ line item within the specified WBS.
func (h *Handler) CreateBOQLine(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	wbsID, err := h.parseWBSID(r)
	if err != nil {
		response.BadRequest(w, "invalid WBS ID")
		return
	}

	var input CreateBOQLineRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	result, err := h.service.CreateBOQLine(r.Context(), projectID, wbsID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, result)
}

// UpdateBOQLine handles PUT /api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines/{lineID}
// Updates an existing BOQ line item with partial fields.
func (h *Handler) UpdateBOQLine(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	wbsID, err := h.parseWBSID(r)
	if err != nil {
		response.BadRequest(w, "invalid WBS ID")
		return
	}

	lineID, err := h.parseLineID(r)
	if err != nil {
		response.BadRequest(w, "invalid line ID")
		return
	}

	var input UpdateBOQLineRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	result, err := h.service.UpdateBOQLine(r.Context(), projectID, wbsID, lineID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// DeleteBOQLine handles DELETE /api/v1/projects/{projectID}/wbs/{wbsID}/boq/lines/{lineID}
// Removes a BOQ line item.
func (h *Handler) DeleteBOQLine(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	wbsID, err := h.parseWBSID(r)
	if err != nil {
		response.BadRequest(w, "invalid WBS ID")
		return
	}

	lineID, err := h.parseLineID(r)
	if err != nil {
		response.BadRequest(w, "invalid line ID")
		return
	}

	err = h.service.DeleteBOQLine(r.Context(), projectID, wbsID, lineID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.NoContent(w)
}

// BulkImportBOQLines handles POST /api/v1/projects/{projectID}/wbs/{wbsID}/boq/import
// Bulk imports BOQ lines from a JSON payload. Valid lines are created, invalid lines return errors.
func (h *Handler) BulkImportBOQLines(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	wbsID, err := h.parseWBSID(r)
	if err != nil {
		response.BadRequest(w, "invalid WBS ID")
		return
	}

	var input BulkImportRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if len(input.Lines) == 0 {
		response.BadRequest(w, "lines array is required and must not be empty")
		return
	}

	result, err := h.service.BulkImportBOQLines(r.Context(), projectID, wbsID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// GetBOQAvailableForPR handles GET /api/v1/projects/{projectID}/wbs/{wbsID}/boq/available
// Returns BOQ lines with remaining quantity available for Purchase Request selection.
func (h *Handler) GetBOQAvailableForPR(w http.ResponseWriter, r *http.Request) {
	projectID, err := h.parseProjectID(r)
	if err != nil {
		response.BadRequest(w, "invalid project ID")
		return
	}

	wbsID, err := h.parseWBSID(r)
	if err != nil {
		response.BadRequest(w, "invalid WBS ID")
		return
	}

	result, err := h.service.GetBOQAvailableForPR(r.Context(), projectID, wbsID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// --- URL parameter parsing helpers ---

// parseProjectID extracts and validates the project ID from the URL.
func (h *Handler) parseProjectID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "projectID")
	if idStr == "" {
		idStr = chi.URLParam(r, "id")
	}
	return uuid.Parse(idStr)
}

// parseWBSID extracts and validates the WBS ID from the URL.
func (h *Handler) parseWBSID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "wbsID"))
}

// parseLineID extracts and validates the BOQ line ID from the URL.
func (h *Handler) parseLineID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "lineID"))
}

// --- Error handling ---

// handleServiceError maps BOQ service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrBOQLineNotFound):
		response.NotFound(w, "BOQ line not found")
	case errors.Is(err, ErrInvalidQuantity):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidUnitPrice):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidCategory):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrEmptyDescription):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrEmptyUnit):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrWBSNotFound):
		response.NotFound(w, "WBS not found")
	case errors.Is(err, ErrParentWBSBOQLine):
		response.Error(w, http.StatusUnprocessableEntity, "PARENT_WBS_BOQ_LINE", err.Error())
	case errors.Is(err, ErrWBSAllocationNotFound):
		response.NotFound(w, "WBS allocation not found")
	default:
		log.Error().Err(err).Msg("unhandled BOQ service error")
		response.InternalError(w)
	}
}
