package rfq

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

// Handler handles HTTP requests for RFQ management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new RFQ handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers RFQ routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/rfqs", func(r chi.Router) {
		r.Get("/", h.ListRFQs)
		r.Post("/", h.CreateRFQ)
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetRFQ)
			r.Post("/vendors", h.InviteVendor)
			r.Get("/vendors", h.ListRFQVendors)
			r.Post("/publish", h.PublishRFQ)
			r.Get("/items", h.GetRFQItems)
			r.Get("/clarifications", h.ListClarifications)
			r.Post("/clarifications", h.SubmitClarification)
			r.Post("/clarifications/answer", h.AnswerClarification)
			r.Get("/addendums", h.ListAddendums)
			r.Post("/addendums", h.IssueAddendum)
			r.Post("/route-override", h.RequestRouteOverride)
			r.Post("/route-override/approve", h.ApproveRouteOverride)
			r.Post("/fewer-vendors-override", h.RequestFewerVendorsOverride)
			r.Post("/fewer-vendors-override/approve", h.ApproveFewerVendorsOverride)
		})
	})
}

// ListRFQs handles GET /api/v1/rfqs
func (h *Handler) ListRFQs(w http.ResponseWriter, r *http.Request) {
	limit := parseInt32Query(r, "limit", 20)
	offset := parseInt32Query(r, "offset", 0)
	if page := parseInt32Query(r, "page", 0); page > 0 {
		pageSize := parseInt32Query(r, "page_size", parseInt32Query(r, "pageSize", limit))
		limit = pageSize
		offset = (page - 1) * pageSize
	}

	rfqs, err := h.service.ListRFQs(r.Context(), limit, offset, r.URL.Query().Get("project_id"), r.URL.Query().Get("status"))
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, rfqs)
}

// GetRFQ handles GET /api/v1/rfqs/:id
func (h *Handler) GetRFQ(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}
	rfq, err := h.service.GetRFQ(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, rfq)
}

// CreateRFQ handles POST /api/v1/rfqs
func (h *Handler) CreateRFQ(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input CreateRFQInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	rfq, err := h.service.CreateRFQ(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, rfq)
}

// InviteVendor handles POST /api/v1/rfqs/:id/vendors
func (h *Handler) InviteVendor(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	var input struct {
		VendorID  string   `json:"vendor_id"`
		VendorIDs []string `json:"vendor_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	vendorIDs := input.VendorIDs
	if input.VendorID != "" {
		vendorIDs = append(vendorIDs, input.VendorID)
	}
	if len(vendorIDs) == 0 {
		response.BadRequest(w, "vendor_id or vendor_ids is required")
		return
	}

	responses := make([]RFQVendorResponse, 0, len(vendorIDs))
	for _, vendorID := range vendorIDs {
		vendor, err := h.service.InviteVendor(r.Context(), rfqID, InviteVendorInput{VendorID: vendorID})
		if err != nil {
			h.handleServiceError(w, err)
			return
		}
		responses = append(responses, *vendor)
	}

	if len(responses) == 1 && input.VendorID != "" {
		response.Created(w, responses[0])
		return
	}
	response.Created(w, responses)
}

// ListRFQVendors handles GET /api/v1/rfqs/:id/vendors
func (h *Handler) ListRFQVendors(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}
	vendors, err := h.service.ListRFQVendors(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, vendors)
}

// PublishRFQ handles POST /api/v1/rfqs/:id/publish
func (h *Handler) PublishRFQ(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	rfq, err := h.service.PublishRFQ(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, rfq)
}

// GetRFQItems handles GET /api/v1/rfqs/:id/items
func (h *Handler) GetRFQItems(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	items, err := h.service.GetRFQItems(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, items)
}

// SubmitClarification handles POST /api/v1/rfqs/:id/clarifications
func (h *Handler) SubmitClarification(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	var input ClarificationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	c, err := h.service.SubmitClarification(r.Context(), rfqID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, c)
}

// ListClarifications handles GET /api/v1/rfqs/:id/clarifications
func (h *Handler) ListClarifications(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}
	clarifications, err := h.service.ListClarifications(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, clarifications)
}

// AnswerClarification handles POST /api/v1/rfqs/:id/clarifications/answer
func (h *Handler) AnswerClarification(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input AnswerClarificationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	c, err := h.service.AnswerClarification(r.Context(), rfqID, input, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, c)
}

// IssueAddendum handles POST /api/v1/rfqs/:id/addendums
func (h *Handler) IssueAddendum(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input AddendumInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	a, err := h.service.IssueAddendum(r.Context(), rfqID, input, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, a)
}

// ListAddendums handles GET /api/v1/rfqs/:id/addendums
func (h *Handler) ListAddendums(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}
	addendums, err := h.service.ListAddendums(r.Context(), rfqID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, addendums)
}

// RequestRouteOverride handles POST /api/v1/rfqs/:id/route-override
func (h *Handler) RequestRouteOverride(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input RouteOverrideInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	ro, err := h.service.RequestRouteOverride(r.Context(), rfqID, input, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, ro)
}

// ApproveRouteOverride handles POST /api/v1/rfqs/:id/route-override/approve
func (h *Handler) ApproveRouteOverride(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	ro, err := h.service.ApproveRouteOverride(r.Context(), rfqID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, ro)
}

// RequestFewerVendorsOverride handles POST /api/v1/rfqs/:id/fewer-vendors-override
func (h *Handler) RequestFewerVendorsOverride(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input FewerVendorsOverrideInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	fvo, err := h.service.RequestFewerVendorsOverride(r.Context(), rfqID, input, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, fvo)
}

// ApproveFewerVendorsOverride handles POST /api/v1/rfqs/:id/fewer-vendors-override/approve
func (h *Handler) ApproveFewerVendorsOverride(w http.ResponseWriter, r *http.Request) {
	rfqID, err := h.parseRFQID(r)
	if err != nil {
		response.BadRequest(w, "Invalid RFQ ID")
		return
	}

	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	fvo, err := h.service.ApproveFewerVendorsOverride(r.Context(), rfqID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, fvo)
}

// --- Helper Methods ---

func (h *Handler) parseRFQID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

func parseInt32Query(r *http.Request, key string, fallback int32) int32 {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return int32(parsed)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRFQNotFound):
		response.NotFound(w, "RFQ not found")
	case errors.Is(err, ErrPRNotFound):
		response.BadRequest(w, "Purchase request not found")
	case errors.Is(err, ErrPRNotApproved):
		response.BadRequest(w, "Purchase request must be in approved status")
	case errors.Is(err, ErrProjectNotFound):
		response.BadRequest(w, "Project not found")
	case errors.Is(err, ErrProjectNotActive):
		response.BadRequest(w, "Project must be in active status")
	case errors.Is(err, ErrWBSNotFound):
		response.BadRequest(w, "WBS not found or does not belong to project")
	case errors.Is(err, ErrCostCodeNotFound):
		response.BadRequest(w, "Cost code not found or does not belong to project")
	case errors.Is(err, ErrVendorNotFound):
		response.BadRequest(w, "Vendor not found")
	case errors.Is(err, ErrVendorExcluded):
		response.BadRequest(w, "Vendor is suspended or blacklisted and cannot be invited")
	case errors.Is(err, ErrVendorAlreadyInvited):
		response.Conflict(w, "Vendor already invited to this RFQ")
	case errors.Is(err, ErrRFQNotDraft):
		response.BadRequest(w, "RFQ must be in draft status")
	case errors.Is(err, ErrRFQNotPublishable):
		response.BadRequest(w, "RFQ cannot be published in current status")
	case errors.Is(err, ErrWeightsInvalid):
		response.BadRequest(w, "Technical weight + commercial weight must equal 100")
	case errors.Is(err, ErrMinVendorsNotMet):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrMandatoryFieldsMissing):
		response.BadRequest(w, "All mandatory fields must be filled before publishing")
	case errors.Is(err, ErrClarificationDeadline):
		response.BadRequest(w, "Clarification period has closed")
	case errors.Is(err, ErrDirectAppointmentNoJust):
		response.BadRequest(w, "Direct appointment requires justification of at least 50 characters")
	case errors.Is(err, ErrInvalidProcurementRoute):
		response.BadRequest(w, "Invalid procurement route for the given value and risk level")
	case errors.Is(err, ErrRouteOverridePending):
		response.Conflict(w, "A route override request is already pending")
	case errors.Is(err, ErrFewerVendorsOverridePend):
		response.Conflict(w, "A fewer vendors override request is already pending")
	default:
		response.InternalError(w)
	}
}
