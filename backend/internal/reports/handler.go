package reports

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for the report engine.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new reports handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers report routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/reports", func(r chi.Router) {
		// GET /api/v1/reports/operational (Req 17.1)
		r.Get("/operational", h.GetOperationalDashboard)
		// GET /api/v1/reports/project-control/:projectId (Req 17.2)
		r.Get("/project-control/{projectId}", h.GetProjectControlDashboard)
		// GET /api/v1/reports/executive (Req 17.3)
		r.Get("/executive", h.GetExecutiveDashboard)
		// POST /api/v1/reports/export (Req 17.7)
		r.Post("/export", h.Export)
	})
}

// GetOperationalDashboard handles GET /api/v1/reports/operational (Req 17.1).
func (h *Handler) GetOperationalDashboard(w http.ResponseWriter, r *http.Request) {
	filter, err := parseFilter(r)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	if err := h.service.ValidateFilter(filter); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	dashboard, err := h.service.GetOperationalDashboard(r.Context(), filter)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.OK(w, dashboard)
}

// GetProjectControlDashboard handles GET /api/v1/reports/project-control/:projectId (Req 17.2).
func (h *Handler) GetProjectControlDashboard(w http.ResponseWriter, r *http.Request) {
	projectIDStr := chi.URLParam(r, "projectId")
	projectID, err := uuid.Parse(projectIDStr)
	if err != nil {
		response.BadRequest(w, "Invalid project ID")
		return
	}

	filter, err := parseFilter(r)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	if err := h.service.ValidateFilter(filter); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	dashboard, err := h.service.GetProjectControlDashboard(r.Context(), projectID, filter)
	if err != nil {
		if errors.Is(err, ErrProjectNotFound) {
			response.NotFound(w, "Project not found")
			return
		}
		response.InternalError(w)
		return
	}

	response.OK(w, dashboard)
}

// GetExecutiveDashboard handles GET /api/v1/reports/executive (Req 17.3).
func (h *Handler) GetExecutiveDashboard(w http.ResponseWriter, r *http.Request) {
	filter, err := parseFilter(r)
	if err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	if err := h.service.ValidateFilter(filter); err != nil {
		response.BadRequest(w, err.Error())
		return
	}

	dashboard, err := h.service.GetExecutiveDashboard(r.Context(), filter)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.OK(w, dashboard)
}

// Export handles POST /api/v1/reports/export (Req 17.7, 17.9).
func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	var req ExportRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &req) {
		return
	}

	if req.Filter != nil {
		if err := h.service.ValidateFilter(req.Filter); err != nil {
			response.BadRequest(w, err.Error())
			return
		}
	}

	result, err := h.service.Export(r.Context(), &req)
	if err != nil {
		if errors.Is(err, ErrExportTooLarge) {
			response.BadRequest(w, "Export exceeds size limit (50,000 rows for Excel or 200 pages for PDF). Please apply additional filters.")
			return
		}
		if errors.Is(err, ErrExportTimeout) {
			response.Error(w, http.StatusGatewayTimeout, "EXPORT_TIMEOUT", "Export timed out after 30 seconds")
			return
		}
		response.InternalError(w)
		return
	}

	response.OK(w, result)
}

// parseFilter extracts filter parameters from query string (Req 17.6).
func parseFilter(r *http.Request) (*ReportFilter, error) {
	q := r.URL.Query()

	filter := &ReportFilter{
		Category: q.Get("category"),
		Status:   q.Get("status"),
	}

	// Parse project_id
	if projectIDStr := q.Get("project_id"); projectIDStr != "" {
		id, err := uuid.Parse(projectIDStr)
		if err != nil {
			return nil, errors.New("invalid project_id filter")
		}
		filter.ProjectID = &id
	}

	// Parse vendor_id
	if vendorIDStr := q.Get("vendor_id"); vendorIDStr != "" {
		id, err := uuid.Parse(vendorIDStr)
		if err != nil {
			return nil, errors.New("invalid vendor_id filter")
		}
		filter.VendorID = &id
	}

	// Parse date_from (Req 17.6: date range max 24 months)
	if dateFromStr := q.Get("date_from"); dateFromStr != "" {
		t, err := time.Parse("2006-01-02", dateFromStr)
		if err != nil {
			return nil, errors.New("invalid date_from format, use YYYY-MM-DD")
		}
		filter.DateFrom = &t
	}

	// Parse date_to
	if dateToStr := q.Get("date_to"); dateToStr != "" {
		t, err := time.Parse("2006-01-02", dateToStr)
		if err != nil {
			return nil, errors.New("invalid date_to format, use YYYY-MM-DD")
		}
		filter.DateTo = &t
	}

	return filter, nil
}
