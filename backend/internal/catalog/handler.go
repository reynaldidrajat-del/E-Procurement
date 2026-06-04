package catalog

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/internal/vendors"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for catalog management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new catalog handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers catalog routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// Vendor-scoped routes (vendor adds their own catalog items)
	r.Route("/vendors/{id}/catalog", func(r chi.Router) {
		r.Get("/materials", h.ListMaterials)
		r.Post("/materials", h.AddMaterial)
		r.Post("/materials/bulk", h.BulkUploadMaterials)
		r.Delete("/materials/{itemId}", h.DeleteMaterial)
		r.Get("/services", h.ListServices)
		r.Post("/services", h.AddService)
		r.Delete("/services/{itemId}", h.DeleteService)
	})

	// Catalog management routes (procurement staff)
	r.Route("/catalog", func(r chi.Router) {
		r.Get("/", h.ListCatalogItems)
		r.Get("/search", h.Search)
		r.Get("/{itemId}", h.GetCatalogItem)
		r.Patch("/{itemId}/approve", h.ApproveItem)
		r.Patch("/{itemId}/reject", h.RejectItem)
	})
}

// AddMaterial handles POST /api/v1/vendors/:id/catalog/materials
func (h *Handler) AddMaterial(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	var input AddMaterialInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	material, err := h.service.AddMaterial(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, material)
}

// ListMaterials handles GET /api/v1/vendors/:id/catalog/materials
func (h *Handler) ListMaterials(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	input := h.parseListInput(r)
	materials, total, page, perPage, err := h.service.ListMaterials(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Paginated(w, materials, response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages(total, perPage),
	})
}

// BulkUploadMaterials handles POST /api/v1/vendors/:id/catalog/materials/bulk
func (h *Handler) BulkUploadMaterials(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	// Parse multipart form with 5MB max
	if err := r.ParseMultipartForm(maxBulkUploadSize); err != nil {
		response.BadRequest(w, "File too large or invalid multipart form")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.BadRequest(w, "File is required")
		return
	}
	defer file.Close()

	result, err := h.service.BulkUploadMaterials(r.Context(), vendorID, callerVendorID, header.Size, file)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// DeleteMaterial handles DELETE /api/v1/vendors/:id/catalog/materials/:itemId
func (h *Handler) DeleteMaterial(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	itemID, err := h.parseItemID(r)
	if err != nil {
		response.BadRequest(w, "Invalid material ID")
		return
	}

	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	if err := h.service.DeleteMaterial(r.Context(), vendorID, callerVendorID, itemID); err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.NoContent(w)
}

// AddService handles POST /api/v1/vendors/:id/catalog/services
func (h *Handler) AddService(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	var input AddServiceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	svc, err := h.service.AddService(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, svc)
}

// ListServices handles GET /api/v1/vendors/:id/catalog/services
func (h *Handler) ListServices(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	input := h.parseListInput(r)
	services, total, page, perPage, err := h.service.ListServices(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Paginated(w, services, response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages(total, perPage),
	})
}

// DeleteService handles DELETE /api/v1/vendors/:id/catalog/services/:itemId
func (h *Handler) DeleteService(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	itemID, err := h.parseItemID(r)
	if err != nil {
		response.BadRequest(w, "Invalid service ID")
		return
	}

	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	if err := h.service.DeleteService(r.Context(), vendorID, callerVendorID, itemID); err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.NoContent(w)
}

// ListCatalogItems handles GET /api/v1/catalog
func (h *Handler) ListCatalogItems(w http.ResponseWriter, r *http.Request) {
	input := h.parseListInput(r)
	items, total, page, perPage, err := h.service.ListCatalogItems(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Paginated(w, items, response.Meta{
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages(total, perPage),
	})
}

// GetCatalogItem handles GET /api/v1/catalog/:itemId
func (h *Handler) GetCatalogItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := h.parseItemID(r)
	if err != nil {
		response.BadRequest(w, "Invalid item ID")
		return
	}

	item, err := h.service.GetCatalogItem(r.Context(), itemID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, item)
}

// ApproveItem handles PATCH /api/v1/catalog/:itemId/approve
func (h *Handler) ApproveItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := h.parseItemID(r)
	if err != nil {
		response.BadRequest(w, "Invalid item ID")
		return
	}

	approverID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "Authentication required")
		return
	}

	var input ApproveItemInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	// Determine item type from query param (default: try material first, then service)
	itemType := r.URL.Query().Get("type")
	if itemType == "" {
		itemType = "material"
	}

	if err := h.service.ApproveItem(r.Context(), itemID, itemType, approverID, input); err != nil {
		// If material not found and no explicit type, try service
		if errors.Is(err, ErrCatalogItemNotFound) && r.URL.Query().Get("type") == "" {
			if err2 := h.service.ApproveItem(r.Context(), itemID, "service", approverID, input); err2 != nil {
				h.handleServiceError(w, err2)
				return
			}
			response.OK(w, map[string]string{"message": "Catalog item approved"})
			return
		}
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "Catalog item approved"})
}

// RejectItem handles PATCH /api/v1/catalog/:itemId/reject
func (h *Handler) RejectItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := h.parseItemID(r)
	if err != nil {
		response.BadRequest(w, "Invalid item ID")
		return
	}

	rejectorID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "Authentication required")
		return
	}

	var input RejectItemInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	// Determine item type from query param
	itemType := r.URL.Query().Get("type")
	if itemType == "" {
		itemType = "material"
	}

	if err := h.service.RejectItem(r.Context(), itemID, itemType, rejectorID, input); err != nil {
		// If material not found and no explicit type, try service
		if errors.Is(err, ErrCatalogItemNotFound) && r.URL.Query().Get("type") == "" {
			if err2 := h.service.RejectItem(r.Context(), itemID, "service", rejectorID, input); err2 != nil {
				h.handleServiceError(w, err2)
				return
			}
			response.OK(w, map[string]string{"message": "Catalog item rejected"})
			return
		}
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "Catalog item rejected"})
}

// Search handles GET /api/v1/catalog/search
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))

	input := SearchInput{
		Category:    query.Get("category"),
		Subcategory: query.Get("subcategory"),
		Brand:       query.Get("brand"),
		Keyword:     query.Get("keyword"),
		ItemType:    query.Get("type"),
		Page:        page,
		PerPage:     perPage,
	}

	results, total, err := h.service.Search(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	if input.Page < 1 {
		input.Page = 1
	}
	if input.PerPage < 1 || input.PerPage > 100 {
		input.PerPage = 20
	}

	totalPages := int(total) / input.PerPage
	if int(total)%input.PerPage > 0 {
		totalPages++
	}

	response.Paginated(w, results, response.Meta{
		Page:       input.Page,
		PerPage:    input.PerPage,
		Total:      total,
		TotalPages: totalPages,
	})
}

// --- Helper Methods ---

func (h *Handler) parseVendorID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

func (h *Handler) parseItemID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "itemId")
	return uuid.Parse(idStr)
}

func (h *Handler) parseListInput(r *http.Request) ListCatalogInput {
	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	perPage, _ := strconv.Atoi(query.Get("per_page"))
	if perPage == 0 {
		perPage, _ = strconv.Atoi(query.Get("pageSize"))
	}

	itemType := query.Get("type")
	if itemType == "" {
		itemType = query.Get("item_type")
	}
	if itemType == "" {
		itemType = query.Get("itemType")
	}

	search := query.Get("search")
	if search == "" {
		search = query.Get("keyword")
	}

	vendorID := query.Get("vendor_id")
	if vendorID == "" {
		vendorID = query.Get("vendorId")
	}

	return ListCatalogInput{
		Search:   search,
		Status:   query.Get("status"),
		ItemType: itemType,
		VendorID: vendorID,
		Page:     page,
		PerPage:  perPage,
	}
}

func totalPages(total int64, perPage int) int {
	if perPage < 1 {
		return 0
	}
	pages := int(total) / perPage
	if int(total)%perPage > 0 {
		pages++
	}
	return pages
}

// getCallerVendorID extracts the vendor ID from the authenticated user context.
// For vendor users, this is their associated vendor_id.
// For internal users, we return the URL vendor ID (they can access any vendor).
func (h *Handler) getCallerVendorID(r *http.Request) (uuid.UUID, error) {
	userType, ok := auth.GetUserType(r.Context())
	if !ok {
		return uuid.Nil, errors.New("no user type in context")
	}

	// Internal users can access any vendor data
	if userType == "internal" {
		idStr := chi.URLParam(r, "id")
		return uuid.Parse(idStr)
	}

	// Vendor users: get vendor_id from context
	vendorID, ok := vendors.GetVendorIDFromContext(r.Context())
	if !ok {
		return uuid.Nil, errors.New("no vendor_id in context")
	}
	return vendorID, nil
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrCatalogItemNotFound):
		response.NotFound(w, "Catalog item not found")
	case errors.Is(err, ErrAccessDenied):
		response.Forbidden(w, "Access denied")
	case errors.Is(err, ErrVendorNotFound):
		response.NotFound(w, "Vendor not found")
	case errors.Is(err, ErrItemNotEditable):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidStatus):
		response.BadRequest(w, "Item is not in a valid status for this operation")
	case errors.Is(err, ErrRejectionReasonRequired):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrBulkUploadTooManyRows):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrBulkUploadTooLarge):
		response.BadRequest(w, err.Error())
	default:
		response.InternalError(w)
	}
}
