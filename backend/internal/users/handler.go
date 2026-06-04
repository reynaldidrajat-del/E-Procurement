package users

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/pkg/pagination"
	"github.com/nicofx/e-procurement/backend/pkg/response"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
)

// Handler handles HTTP requests for user and role management.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new users handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers user and role routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	// User routes
	r.Route("/users", func(r chi.Router) {
		r.Post("/", h.CreateUser)
		r.Get("/", h.ListUsers)
		r.Put("/{id}", h.UpdateUser)
		r.Patch("/{id}/status", h.UpdateUserStatus)
	})

	// Role routes
	r.Route("/roles", func(r chi.Router) {
		r.Post("/", h.CreateRole)
		r.Get("/", h.ListRoles)
		r.Put("/{id}/permissions", h.UpdateRolePermissions)
	})

	r.Get("/permissions", h.ListPermissions)
}

// CreateUser handles POST /api/v1/users
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var input CreateUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	user, err := h.service.CreateUser(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, user)
}

// ListUsers handles GET /api/v1/users
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	params := pagination.ParseOffsetFromRequest(r)
	status := r.URL.Query().Get("status")
	userType := r.URL.Query().Get("user_type")

	users, total, err := h.service.ListUsers(r.Context(), params.Page, params.PerPage, status, userType)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.Paginated(w, users, response.Meta{
		Page:       params.Page,
		PerPage:    params.PerPage,
		Total:      total,
		TotalPages: params.TotalPages(total),
	})
}

// UpdateUser handles PUT /api/v1/users/:id
func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid user ID")
		return
	}

	var input UpdateUserInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	user, err := h.service.UpdateUser(r.Context(), id, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, user)
}

// UpdateUserStatus handles PATCH /api/v1/users/:id/status
func (h *Handler) UpdateUserStatus(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid user ID")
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

	if err := h.service.UpdateUserStatus(r.Context(), id, input); err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, map[string]string{"message": "User status updated successfully"})
}

// CreateRole handles POST /api/v1/roles
func (h *Handler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var input CreateRoleInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	role, err := h.service.CreateRole(r.Context(), input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.Created(w, role)
}

// ListRoles handles GET /api/v1/roles
func (h *Handler) ListRoles(w http.ResponseWriter, r *http.Request) {
	roleType := r.URL.Query().Get("role_type")

	roles, err := h.service.ListRoles(r.Context(), roleType)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.OK(w, roles)
}

// ListPermissions handles GET /api/v1/permissions
func (h *Handler) ListPermissions(w http.ResponseWriter, r *http.Request) {
	permissions, err := h.service.ListPermissions(r.Context())
	if err != nil {
		response.InternalError(w)
		return
	}

	response.OK(w, permissions)
}

// UpdateRolePermissions handles PUT /api/v1/roles/:id/permissions
func (h *Handler) UpdateRolePermissions(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		response.BadRequest(w, "Invalid role ID")
		return
	}

	var input UpdateRolePermissionsInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	role, err := h.service.UpdateRolePermissions(r.Context(), id, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, role)
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrUserNotFound):
		response.NotFound(w, "User not found")
	case errors.Is(err, ErrEmailExists):
		response.Conflict(w, "Email address already in use")
	case errors.Is(err, ErrInvalidUserType):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrInvalidStatus):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrVendorIDRequired):
		response.BadRequest(w, err.Error())
	case errors.Is(err, ErrRoleNotFound):
		response.NotFound(w, "Role not found")
	case errors.Is(err, ErrRoleNameExists):
		response.Conflict(w, "Role name already exists")
	case errors.Is(err, ErrInvalidRoleType):
		response.BadRequest(w, err.Error())
	default:
		response.InternalError(w)
	}
}
