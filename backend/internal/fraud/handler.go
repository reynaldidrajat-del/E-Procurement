package fraud

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for fraud detection and exception reports.
type Handler struct {
	service    Service
	excService ExceptionService
	validator  *validator.Validator
}

// NewHandler creates a new fraud handler.
func NewHandler(service Service, excService ExceptionService, validator *validator.Validator) *Handler {
	return &Handler{
		service:    service,
		excService: excService,
		validator:  validator,
	}
}

// RegisterRoutes registers fraud detection routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// GET /api/v1/fraud/flags — list active fraud flags (Req 18.1)
	r.Route("/fraud", func(r chi.Router) {
		r.Get("/flags", h.ListActiveFlags)
	})

	// GET /api/v1/vendors/:id/risk-score — vendor risk score (Req 18.4, 18.5)
	r.Get("/vendors/{vendorId}/risk-score", h.GetVendorRiskScore)

	// GET /api/v1/reports/exceptions — exception reports (Req 18.2, 18.6)
	r.Route("/fraud/exceptions", func(r chi.Router) {
		r.Get("/", h.ListExceptions)
		r.Get("/{exceptionId}", h.GetException)
		r.Post("/generate", h.GenerateExceptions)
	})
}


// ListActiveFlags handles GET /api/v1/fraud/flags
// Returns active (open/investigating) fraud flags with pagination (Req 18.1).
func (h *Handler) ListActiveFlags(w http.ResponseWriter, r *http.Request) {
	limit, offset := parsePagination(r)

	flags, err := h.service.ListActiveFlags(r.Context(), limit, offset)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.OK(w, flags)
}

// GetVendorRiskScore handles GET /api/v1/vendors/:id/risk-score
// Returns vendor risk score with parameters and classification (Req 18.4, 18.5).
func (h *Handler) GetVendorRiskScore(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	result, err := h.service.GetVendorRiskScore(r.Context(), vendorID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// --- Helper Methods ---

func (h *Handler) parseVendorID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "vendorId")
	return uuid.Parse(idStr)
}

func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrVendorNotFound):
		response.NotFound(w, "Vendor not found")
	case errors.Is(err, ErrFlagNotFound):
		response.NotFound(w, "Fraud flag not found")
	case errors.Is(err, pgx.ErrNoRows):
		response.NotFound(w, "Resource not found")
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, err.Error())
	default:
		response.InternalError(w)
	}
}

func parsePagination(r *http.Request) (int32, int32) {
	limit := int32(20)
	offset := int32(0)

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = int32(parsed)
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = int32(parsed)
		}
	}

	return limit, offset
}

// --- Exception Report Handlers (Req 18.2, 18.6) ---

// ListExceptions handles GET /api/v1/reports/exceptions
func (h *Handler) ListExceptions(w http.ResponseWriter, r *http.Request) {
	input := ListExceptionsInput{
		ExceptionType: r.URL.Query().Get("type"),
		Severity:      r.URL.Query().Get("severity"),
		EntityType:    r.URL.Query().Get("entity_type"),
		Status:        r.URL.Query().Get("status"),
		Page:          1,
		PerPage:       20,
	}
	if p := r.URL.Query().Get("page"); p != "" {
		if v, err := strconv.Atoi(p); err == nil && v > 0 {
			input.Page = v
		}
	}
	if pp := r.URL.Query().Get("per_page"); pp != "" {
		if v, err := strconv.Atoi(pp); err == nil && v > 0 {
			input.PerPage = v
		}
	}
	result, err := h.excService.ListExceptions(r.Context(), input)
	if err != nil {
		response.InternalError(w)
		return
	}
	response.Paginated(w, result.Exceptions, response.Meta{
		Page:       result.Page,
		PerPage:    result.PerPage,
		Total:      result.Total,
		TotalPages: calcTotalPages(result.Total, result.PerPage),
	})
}

// GetException handles GET /api/v1/reports/exceptions/:id
func (h *Handler) GetException(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "exceptionId"))
	if err != nil {
		response.BadRequest(w, "Invalid exception ID")
		return
	}
	exc, err := h.excService.GetException(r.Context(), id)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, exc)
}

// GenerateExceptions handles POST /api/v1/reports/exceptions/generate
func (h *Handler) GenerateExceptions(w http.ResponseWriter, r *http.Request) {
	count, err := h.excService.GenerateExceptions(r.Context())
	if err != nil {
		response.InternalError(w)
		return
	}
	response.OK(w, map[string]interface{}{
		"message":          "Exception report generation completed",
		"exceptions_found": count,
	})
}

func calcTotalPages(total int64, perPage int) int {
	if perPage <= 0 {
		return 0
	}
	pages := int(total) / perPage
	if int(total)%perPage > 0 {
		pages++
	}
	return pages
}
