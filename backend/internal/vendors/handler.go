package vendors

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/pagination"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for vendor management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new vendors handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers vendor routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/vendors", func(r chi.Router) {
		// Public route - vendor self-registration
		r.Post("/register", h.Register)
		r.Get("/", h.ListVendors)
		r.Get("/document-rules", h.ListDocumentRules)
		r.Get("/duplicates", h.FindDuplicateCandidates)

		// Routes requiring vendor ID
		r.Route("/{id}", func(r chi.Router) {
			r.Get("/", h.GetVendor)
			r.Post("/verify-email", h.VerifyEmail)
			r.Put("/profile", h.UpdateProfile)
			r.Post("/contacts", h.AddContact)
			r.Put("/contacts/{contactId}", h.UpdateContact)
			r.Delete("/contacts/{contactId}", h.DeleteContact)
			r.Post("/bank-accounts", h.AddBankAccount)
			r.Put("/bank-accounts/{accountId}", h.UpdateBankAccount)
			r.Delete("/bank-accounts/{accountId}", h.DeleteBankAccount)
			r.Patch("/bank-accounts/{accountId}/review", h.ReviewBankAccount)
			r.Post("/documents", h.AddDocument)
			r.Delete("/documents/{documentId}", h.DeleteDocument)
			r.Patch("/documents/{documentId}/review", h.ReviewDocument)
			r.Post("/submit", h.Submit)
			r.Patch("/status", h.UpdateStatus)
		})
	})
}

func (h *Handler) ListDocumentRules(w http.ResponseWriter, r *http.Request) {
	rules, err := h.service.ListDocumentRules(r.Context())
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, rules)
}

func (h *Handler) FindDuplicateCandidates(w http.ResponseWriter, r *http.Request) {
	if !h.requireInternalUser(w, r) {
		return
	}

	candidates, err := h.service.FindDuplicateCandidates(r.Context(), DuplicateCheckInput{
		VendorName:   r.URL.Query().Get("vendor_name"),
		CompanyEmail: r.URL.Query().Get("company_email"),
		Nib:          r.URL.Query().Get("nib"),
		Npwp:         r.URL.Query().Get("npwp"),
	})
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, candidates)
}

// ListVendors handles GET /api/v1/vendors
func (h *Handler) ListVendors(w http.ResponseWriter, r *http.Request) {
	if !h.requireInternalUser(w, r) {
		return
	}

	params := pagination.ParseOffsetFromRequest(r)
	status := r.URL.Query().Get("status")
	search := r.URL.Query().Get("search")

	vendors, total, err := h.service.ListVendors(
		r.Context(),
		int32(params.PerPage),
		int32((params.Page-1)*params.PerPage),
		status,
		search,
	)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.Paginated(w, vendors, response.Meta{
		Page:       params.Page,
		PerPage:    params.PerPage,
		Total:      total,
		TotalPages: params.TotalPages(total),
	})
}

// GetVendor handles GET /api/v1/vendors/:id
func (h *Handler) GetVendor(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	if !h.requireVendorReadAccess(w, r, vendorID) {
		return
	}

	vendor, err := h.service.GetVendorDetail(r.Context(), vendorID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, vendor)
}

// Register handles POST /api/v1/vendors/register
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var input RegisterVendorInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	vendor, err := h.service.Register(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, vendor)
}

// VerifyEmail handles POST /api/v1/vendors/:id/verify-email
func (h *Handler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	var input VerifyEmailInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	if err := h.service.VerifyEmail(r.Context(), vendorID, input); err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "Email verified successfully"})
}

// UpdateProfile handles PUT /api/v1/vendors/:id/profile
func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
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

	var input UpdateProfileInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	vendor, err := h.service.UpdateProfile(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, vendor)
}

// AddContact handles POST /api/v1/vendors/:id/contacts
func (h *Handler) AddContact(w http.ResponseWriter, r *http.Request) {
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

	var input AddContactInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	contact, err := h.service.AddContact(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, contact)
}

// UpdateContact handles PUT /api/v1/vendors/:id/contacts/:contactId
func (h *Handler) UpdateContact(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	contactID, err := h.parseContactID(r)
	if err != nil {
		response.BadRequest(w, "Invalid contact ID")
		return
	}
	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	var input AddContactInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	contact, err := h.service.UpdateContact(r.Context(), vendorID, callerVendorID, contactID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, contact)
}

// DeleteContact handles DELETE /api/v1/vendors/:id/contacts/:contactId
func (h *Handler) DeleteContact(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	contactID, err := h.parseContactID(r)
	if err != nil {
		response.BadRequest(w, "Invalid contact ID")
		return
	}
	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}
	if err := h.service.DeleteContact(r.Context(), vendorID, callerVendorID, contactID); err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.NoContent(w)
}

// AddBankAccount handles POST /api/v1/vendors/:id/bank-accounts
func (h *Handler) AddBankAccount(w http.ResponseWriter, r *http.Request) {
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

	var input AddBankAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	account, err := h.service.AddBankAccount(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, account)
}

// UpdateBankAccount handles PUT /api/v1/vendors/:id/bank-accounts/:accountId
func (h *Handler) UpdateBankAccount(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	accountID, err := h.parseAccountID(r)
	if err != nil {
		response.BadRequest(w, "Invalid bank account ID")
		return
	}
	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}

	var input AddBankAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	account, err := h.service.UpdateBankAccount(r.Context(), vendorID, callerVendorID, accountID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, account)
}

// DeleteBankAccount handles DELETE /api/v1/vendors/:id/bank-accounts/:accountId
func (h *Handler) DeleteBankAccount(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	accountID, err := h.parseAccountID(r)
	if err != nil {
		response.BadRequest(w, "Invalid bank account ID")
		return
	}
	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}
	if err := h.service.DeleteBankAccount(r.Context(), vendorID, callerVendorID, accountID); err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.NoContent(w)
}

// ReviewBankAccount handles PATCH /api/v1/vendors/:id/bank-accounts/:accountId/review
func (h *Handler) ReviewBankAccount(w http.ResponseWriter, r *http.Request) {
	if !h.requireInternalUser(w, r) {
		return
	}

	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	accountID, err := h.parseAccountID(r)
	if err != nil {
		response.BadRequest(w, "Invalid bank account ID")
		return
	}
	reviewerID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input ReviewBankAccountInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	account, err := h.service.ReviewBankAccount(r.Context(), vendorID, accountID, reviewerID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, account)
}

// AddDocument handles POST /api/v1/vendors/:id/documents
func (h *Handler) AddDocument(w http.ResponseWriter, r *http.Request) {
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

	var input AddDocumentInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	doc, err := h.service.AddDocument(r.Context(), vendorID, callerVendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, doc)
}

// DeleteDocument handles DELETE /api/v1/vendors/:id/documents/:documentId
func (h *Handler) DeleteDocument(w http.ResponseWriter, r *http.Request) {
	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	documentID, err := h.parseDocumentID(r)
	if err != nil {
		response.BadRequest(w, "Invalid document ID")
		return
	}
	callerVendorID, err := h.getCallerVendorID(r)
	if err != nil {
		response.Forbidden(w, "Access denied")
		return
	}
	if err := h.service.DeleteDocument(r.Context(), vendorID, callerVendorID, documentID); err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.NoContent(w)
}

// ReviewDocument handles PATCH /api/v1/vendors/:id/documents/:documentId/review
func (h *Handler) ReviewDocument(w http.ResponseWriter, r *http.Request) {
	if !h.requireInternalUser(w, r) {
		return
	}

	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}
	documentID, err := h.parseDocumentID(r)
	if err != nil {
		response.BadRequest(w, "Invalid document ID")
		return
	}
	reviewerID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input ReviewDocumentInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}
	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	doc, err := h.service.ReviewDocument(r.Context(), vendorID, documentID, reviewerID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}
	response.OK(w, doc)
}

// Submit handles POST /api/v1/vendors/:id/submit
func (h *Handler) Submit(w http.ResponseWriter, r *http.Request) {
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

	vendor, err := h.service.Submit(r.Context(), vendorID, callerVendorID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, vendor)
}

// UpdateStatus handles PATCH /api/v1/vendors/:id/status
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	if !h.requireInternalUser(w, r) {
		return
	}

	vendorID, err := h.parseVendorID(r)
	if err != nil {
		response.BadRequest(w, "Invalid vendor ID")
		return
	}

	var input UpdateStatusInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	vendor, err := h.service.UpdateStatus(r.Context(), vendorID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, vendor)
}

// --- Helper Methods ---

func (h *Handler) parseVendorID(r *http.Request) (uuid.UUID, error) {
	idStr := chi.URLParam(r, "id")
	return uuid.Parse(idStr)
}

func (h *Handler) parseContactID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "contactId"))
}

func (h *Handler) parseAccountID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "accountId"))
}

func (h *Handler) parseDocumentID(r *http.Request) (uuid.UUID, error) {
	return uuid.Parse(chi.URLParam(r, "documentId"))
}

func (h *Handler) requireInternalUser(w http.ResponseWriter, r *http.Request) bool {
	userType, ok := auth.GetUserType(r.Context())
	if !ok || userType != "internal" {
		response.Forbidden(w, "Access denied")
		return false
	}
	return true
}

func (h *Handler) requireVendorReadAccess(w http.ResponseWriter, r *http.Request, vendorID uuid.UUID) bool {
	userType, ok := auth.GetUserType(r.Context())
	if !ok {
		response.Forbidden(w, "Access denied")
		return false
	}
	if userType == "internal" {
		return true
	}
	if userType != "vendor" {
		response.Forbidden(w, "Access denied")
		return false
	}

	callerVendorID, ok := getVendorIDFromContext(r.Context())
	if !ok || callerVendorID != vendorID {
		response.Forbidden(w, "Access denied")
		return false
	}
	return true
}

// getCallerVendorID extracts the vendor ID from the authenticated user context.
// For vendor users, this is their associated vendor_id.
// For internal users, we return a special UUID that bypasses isolation checks.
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
	vendorID, ok := getVendorIDFromContext(r.Context())
	if !ok {
		return uuid.Nil, errors.New("no vendor_id in context")
	}
	return vendorID, nil
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrVendorNotFound):
		response.NotFound(w, "Vendor not found")
	case errors.Is(err, ErrEmailAlreadyRegistered):
		response.Conflict(w, "Email address already registered")
	case errors.Is(err, ErrEmailNotVerified):
		response.BadRequest(w, "Email not verified")
	case errors.Is(err, ErrInvalidToken):
		response.BadRequest(w, "Invalid or expired verification token")
	case errors.Is(err, ErrMaxContactsReached):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrMaxBankAccountsReached):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidDocumentType):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrDocumentTooLarge):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrDocumentExpiryRequired):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidFileReference):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrIncompleteSubmission):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidStatusTransition):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrProfileNotEditable):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrAccessDenied):
		response.Forbidden(w, "Access denied")
	case errors.Is(err, ErrBankEvidenceMissing):
		response.BadRequest(w, err.Error())
	default:
		response.InternalError(w)
	}
}
