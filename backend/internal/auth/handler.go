package auth

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-playground/validator/v10"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// Handler handles HTTP requests for authentication.
type Handler struct {
	service  Service
	validate *validator.Validate
}

// NewHandler creates a new auth handler.
func NewHandler(service Service) *Handler {
	return &Handler{
		service:  service,
		validate: validator.New(),
	}
}

// RegisterRoutes registers auth routes on the given router.
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", h.Login)
		r.Post("/mfa/verify", h.VerifyMFA)
		r.Post("/refresh", h.RefreshToken)
		r.Post("/logout", h.Logout)
	})
}

// RegisterProtectedRoutes registers authenticated auth routes.
func (h *Handler) RegisterProtectedRoutes(r chi.Router) {
	r.Get("/auth/me", h.Me)
}

// Login handles POST /api/v1/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		details := make(map[string]string)
		for _, e := range err.(validator.ValidationErrors) {
			field := strings.ToLower(e.Field())
			details[field] = formatValidationError(e)
		}
		response.ValidationError(w, details)
		return
	}

	// Extract IP and user agent
	ipAddress := extractIP(r)
	userAgent := r.UserAgent()

	result, err := h.service.Login(r.Context(), req, ipAddress, userAgent)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	// If MFA is required, return partial response
	if result.MFARequired {
		response.OK(w, result)
		return
	}

	response.OK(w, result)
}

// VerifyMFA handles POST /api/v1/auth/mfa/verify
func (h *Handler) VerifyMFA(w http.ResponseWriter, r *http.Request) {
	var req MFAVerifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		details := make(map[string]string)
		for _, e := range err.(validator.ValidationErrors) {
			field := strings.ToLower(e.Field())
			details[field] = formatValidationError(e)
		}
		response.ValidationError(w, details)
		return
	}

	ipAddress := extractIP(r)
	userAgent := r.UserAgent()

	result, err := h.service.VerifyMFA(r.Context(), req, ipAddress, userAgent)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	response.OK(w, result)
}

// RefreshToken handles POST /api/v1/auth/refresh
func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	if err := h.validate.Struct(req); err != nil {
		details := make(map[string]string)
		for _, e := range err.(validator.ValidationErrors) {
			field := strings.ToLower(e.Field())
			details[field] = formatValidationError(e)
		}
		response.ValidationError(w, details)
		return
	}

	result, err := h.service.RefreshToken(r.Context(), req)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	response.OK(w, result)
}

// Logout handles POST /api/v1/auth/logout
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	// Extract session ID from the Authorization header token
	tokenString := extractBearerToken(r)
	if tokenString == "" {
		response.Unauthorized(w, "missing authorization token")
		return
	}

	claims, err := h.service.ValidateToken(r.Context(), tokenString)
	if err != nil {
		response.Unauthorized(w, "invalid token")
		return
	}

	if err := h.service.Logout(r.Context(), claims.SessionID); err != nil {
		log.Error().Err(err).Msg("logout failed")
		response.InternalError(w)
		return
	}

	response.OK(w, map[string]string{"message": "logged out successfully"})
}

// Me handles GET /api/v1/auth/me.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	tokenString := extractBearerToken(r)
	if tokenString == "" {
		response.Unauthorized(w, "missing authorization token")
		return
	}

	claims, err := h.service.ValidateToken(r.Context(), tokenString)
	if err != nil {
		response.Unauthorized(w, "invalid token")
		return
	}

	user, err := h.service.GetCurrentUser(r.Context(), claims.UserID)
	if err != nil {
		h.handleAuthError(w, err)
		return
	}

	response.OK(w, user)
}

// handleAuthError maps service errors to HTTP responses.
func (h *Handler) handleAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		response.Unauthorized(w, "invalid email or password")
	case errors.Is(err, ErrAccountLocked):
		response.Error(w, http.StatusTooManyRequests, "ACCOUNT_LOCKED", err.Error())
	case errors.Is(err, ErrAccountInactive):
		response.Unauthorized(w, "account is not active")
	case errors.Is(err, ErrInvalidMFACode):
		response.Unauthorized(w, "invalid MFA code")
	case errors.Is(err, ErrInvalidToken):
		response.Unauthorized(w, "invalid or expired token")
	case errors.Is(err, ErrSessionNotFound):
		response.Unauthorized(w, "session expired")
	default:
		log.Error().Err(err).Msg("auth error")
		response.InternalError(w)
	}
}

// extractBearerToken extracts the JWT token from the Authorization header.
func extractBearerToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}

	return parts[1]
}

// extractIP extracts the client IP address from the request.
func extractIP(r *http.Request) string {
	// Check X-Forwarded-For header first (for reverse proxy)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.SplitN(xff, ",", 2)
		return strings.TrimSpace(parts[0])
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return strings.Trim(r.RemoteAddr, "[]")
}

// formatValidationError formats a validator.FieldError into a human-readable message.
func formatValidationError(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "this field is required"
	case "email":
		return "must be a valid email address"
	case "min":
		return "must be at least " + e.Param() + " characters"
	case "len":
		return "must be exactly " + e.Param() + " characters"
	default:
		return "invalid value"
	}
}
