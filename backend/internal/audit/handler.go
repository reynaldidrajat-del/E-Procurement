package audit

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/pagination"
	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// Handler handles HTTP requests for audit log operations.
type Handler struct {
	service Service
}

// NewHandler creates a new audit handler.
func NewHandler(service Service) *Handler {
	return &Handler{
		service: service,
	}
}

// RegisterRoutes registers audit log routes on the given chi router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/audit-logs", func(r chi.Router) {
		r.Get("/", h.SearchAuditLogs)
		r.Post("/export", h.ExportAuditLogs)

		// Immutability enforcement: reject PUT, PATCH, DELETE on audit logs
		r.Put("/{id}", h.RejectModification)
		r.Patch("/{id}", h.RejectModification)
		r.Delete("/{id}", h.RejectModification)
	})
}

// SearchAuditLogs handles GET /api/v1/audit-logs with search filters and pagination.
func (h *Handler) SearchAuditLogs(w http.ResponseWriter, r *http.Request) {
	// Parse pagination
	paging := pagination.ParseOffsetFromRequest(r)
	// Enforce max 100 per page for audit logs
	if paging.PerPage > 100 {
		paging.PerPage = 100
	}

	// Parse filters from query params
	input := SearchInput{
		Page:    paging.Page,
		PerPage: paging.PerPage,
	}

	// Actor ID filter
	if actorIDStr := r.URL.Query().Get("actor_id"); actorIDStr != "" {
		actorID, err := uuid.Parse(actorIDStr)
		if err != nil {
			response.BadRequest(w, "invalid actor_id format")
			return
		}
		input.ActorID = &actorID
	}

	// Action filter
	if action := r.URL.Query().Get("action"); action != "" {
		input.Action = &action
	}

	// Object type filter
	if objectType := r.URL.Query().Get("object_type"); objectType != "" {
		input.ObjectType = &objectType
	}

	// Object ID filter
	if objectIDStr := r.URL.Query().Get("object_id"); objectIDStr != "" {
		objectID, err := uuid.Parse(objectIDStr)
		if err != nil {
			response.BadRequest(w, "invalid object_id format")
			return
		}
		input.ObjectID = &objectID
	}

	// Date range filters
	if dateFromStr := r.URL.Query().Get("date_from"); dateFromStr != "" {
		dateFrom, err := time.Parse(time.RFC3339, dateFromStr)
		if err != nil {
			response.BadRequest(w, "invalid date_from format, use RFC3339 (e.g., 2026-01-01T00:00:00Z)")
			return
		}
		input.DateFrom = &dateFrom
	}

	if dateToStr := r.URL.Query().Get("date_to"); dateToStr != "" {
		dateTo, err := time.Parse(time.RFC3339, dateToStr)
		if err != nil {
			response.BadRequest(w, "invalid date_to format, use RFC3339 (e.g., 2026-12-31T23:59:59Z)")
			return
		}
		input.DateTo = &dateTo
	}

	// Execute search
	result, err := h.service.Search(r.Context(), input)
	if err != nil {
		log.Error().Err(err).Msg("failed to search audit logs")
		response.InternalError(w)
		return
	}

	response.Paginated(w, result.Entries, response.Meta{
		Page:       result.Page,
		PerPage:    result.PerPage,
		Total:      result.Total,
		TotalPages: result.TotalPages,
	})
}

// ExportAuditLogs handles POST /api/v1/audit-logs/export.
func (h *Handler) ExportAuditLogs(w http.ResponseWriter, r *http.Request) {
	// Parse export request body
	type exportRequest struct {
		Format     string `json:"format"`
		ActorID    string `json:"actor_id,omitempty"`
		Action     string `json:"action,omitempty"`
		ObjectType string `json:"object_type,omitempty"`
		ObjectID   string `json:"object_id,omitempty"`
		DateFrom   string `json:"date_from,omitempty"`
		DateTo     string `json:"date_to,omitempty"`
	}

	var req exportRequest
	if err := decodeJSON(r, &req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	// Validate format
	var format ExportFormat
	switch req.Format {
	case "excel", "csv":
		format = ExportFormatExcel
	case "pdf":
		format = ExportFormatPDF
	default:
		response.BadRequest(w, "format must be 'excel', 'csv', or 'pdf'")
		return
	}

	// Build filters
	filters := SearchFilters{}

	if req.ActorID != "" {
		actorID, err := uuid.Parse(req.ActorID)
		if err != nil {
			response.BadRequest(w, "invalid actor_id format")
			return
		}
		filters.ActorID = &actorID
	}

	if req.Action != "" {
		filters.Action = &req.Action
	}

	if req.ObjectType != "" {
		filters.ObjectType = &req.ObjectType
	}

	if req.ObjectID != "" {
		objectID, err := uuid.Parse(req.ObjectID)
		if err != nil {
			response.BadRequest(w, "invalid object_id format")
			return
		}
		filters.ObjectID = &objectID
	}

	if req.DateFrom != "" {
		dateFrom, err := time.Parse(time.RFC3339, req.DateFrom)
		if err != nil {
			response.BadRequest(w, "invalid date_from format, use RFC3339")
			return
		}
		filters.DateFrom = &dateFrom
	}

	if req.DateTo != "" {
		dateTo, err := time.Parse(time.RFC3339, req.DateTo)
		if err != nil {
			response.BadRequest(w, "invalid date_to format, use RFC3339")
			return
		}
		filters.DateTo = &dateTo
	}

	// Execute export
	result, err := h.service.Export(r.Context(), ExportInput{
		Filters: filters,
		Format:  format,
	})
	if err != nil {
		log.Error().Err(err).Msg("failed to export audit logs")
		response.InternalError(w)
		return
	}

	// Send file response
	w.Header().Set("Content-Type", result.ContentType)
	w.Header().Set("Content-Disposition", "attachment; filename="+result.Filename)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result.Data)
}

// RejectModification handles PUT/PATCH/DELETE requests on audit logs.
// It enforces immutability by rejecting all modification attempts and logging them.
func (h *Handler) RejectModification(w http.ResponseWriter, r *http.Request) {
	// Extract actor info from context (set by auth middleware)
	actorID := getActorIDFromContext(r.Context())
	actorType := getActorTypeFromContext(r.Context())
	ipAddress := extractIPAddress(r)
	userAgent := r.UserAgent()

	attemptedAction := r.Method + " " + r.URL.Path

	// Log the unauthorized attempt
	if err := h.service.LogUnauthorizedAccess(r.Context(), actorID, actorType, attemptedAction, ipAddress, userAgent); err != nil {
		log.Error().Err(err).Msg("failed to log unauthorized audit access attempt")
	}

	response.Forbidden(w, "audit logs are immutable and cannot be modified or deleted")
}
