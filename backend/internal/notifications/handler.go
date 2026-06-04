package notifications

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

// Handler handles HTTP requests for the notification service.
type Handler struct {
	service   Service
	validator *validator.Validator
}

// NewHandler creates a new notifications handler.
func NewHandler(service Service, validator *validator.Validator) *Handler {
	return &Handler{
		service:   service,
		validator: validator,
	}
}

// RegisterRoutes registers notification routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/notifications", func(r chi.Router) {
		// GET /api/v1/notifications — list notifications with unread count (Req 20.9)
		r.Get("/", h.ListNotifications)

		// GET /api/v1/notifications/preferences — get user preferences (Req 20.7)
		r.Get("/preferences", h.GetPreferences)

		// PUT /api/v1/notifications/preferences — update preferences per event type (Req 20.7)
		r.Put("/preferences", h.UpdatePreferences)

		// PATCH /api/v1/notifications/:id/read — mark as read (Req 20.6)
		r.Patch("/read-all", h.MarkAllAsRead)
		r.Patch("/{id}/read", h.MarkAsRead)
	})
}

// ListNotifications handles GET /api/v1/notifications
// Returns notifications in reverse chronological order with unread count (Req 20.9).
func (h *Handler) ListNotifications(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	// Parse pagination params
	page := parseIntParam(r, "page", 1)
	pageSize := parseIntParam(r, "page_size", DefaultPageSize)

	result, err := h.service.ListNotifications(r.Context(), userID, page, pageSize)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.Paginated(w, result, response.Meta{
		Page:    page,
		PerPage: pageSize,
		Total:   result.Total,
	})
}

// MarkAsRead handles PATCH /api/v1/notifications/:id/read
// Marks a notification as read (Req 20.6).
func (h *Handler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	notificationID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		response.BadRequest(w, "Invalid notification ID")
		return
	}

	err = h.service.MarkAsRead(r.Context(), notificationID, userID)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.NoContent(w)
}

func (h *Handler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	if err := h.service.MarkAllAsRead(r.Context(), userID); err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.NoContent(w)
}

// GetPreferences handles GET /api/v1/notifications/preferences
// Returns notification preferences for the authenticated user (Req 20.7).
func (h *Handler) GetPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	prefs, err := h.service.GetPreferences(r.Context(), userID)
	if err != nil {
		response.InternalError(w)
		return
	}

	response.OK(w, prefs)
}

// UpdatePreferences handles PUT /api/v1/notifications/preferences
// Updates notification preferences per event type (Req 20.7).
func (h *Handler) UpdatePreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.GetUserID(r.Context())
	if !ok {
		response.Unauthorized(w, "missing user identity")
		return
	}

	var input UpdatePreferenceInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		response.BadRequest(w, "Invalid request body")
		return
	}

	if !h.validator.ValidateAndRespond(w, &input) {
		return
	}

	result, err := h.service.UpdatePreferences(r.Context(), userID, input)
	if err != nil {
		h.handleServiceError(w, err)
		return
	}

	response.OK(w, result)
}

// --- Helper Methods ---

// parseIntParam parses an integer query parameter with a default value.
func parseIntParam(r *http.Request, key string, defaultVal int) int {
	val := r.URL.Query().Get(key)
	if val == "" {
		return defaultVal
	}
	parsed, err := strconv.Atoi(val)
	if err != nil || parsed < 1 {
		return defaultVal
	}
	return parsed
}

// handleServiceError maps service errors to HTTP responses.
func (h *Handler) handleServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotificationNotFound):
		response.NotFound(w, "Notification not found")
	case errors.Is(err, ErrUnauthorized):
		response.Forbidden(w, "You do not have access to this notification")
	case errors.Is(err, ErrInvalidEventType):
		response.BadRequest(w, "Invalid event type")
	case errors.Is(err, ErrInvalidInput):
		response.BadRequest(w, "Invalid input")
	default:
		response.InternalError(w)
	}
}
