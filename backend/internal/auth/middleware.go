package auth

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// Context keys for auth data.
type contextKey string

const (
	// UserIDKey is the context key for the authenticated user ID.
	UserIDKey contextKey = "auth_user_id"
	// UserEmailKey is the context key for the authenticated user email.
	UserEmailKey contextKey = "auth_user_email"
	// UserTypeKey is the context key for the authenticated user type.
	UserTypeKey contextKey = "auth_user_type"
	// SessionIDKey is the context key for the session ID.
	SessionIDKey contextKey = "auth_session_id"
)

// Middleware provides JWT authentication and session validation middleware.
type Middleware struct {
	service Service
}

// NewMiddleware creates a new auth middleware.
func NewMiddleware(service Service) *Middleware {
	return &Middleware{service: service}
}

// Authenticate validates the JWT token or API key and checks the session.
// Requirement 27.8: API key or bearer token authentication for all endpoints.
func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Try API key authentication first (Requirement 27.8)
		if apiKey := extractAPIKey(r); apiKey != "" {
			claims, err := m.service.ValidateAPIKey(r.Context(), apiKey)
			if err != nil {
				response.Unauthorized(w, "invalid API key")
				return
			}

			// Add user info to context from API key claims
			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
			ctx = context.WithValue(ctx, UserTypeKey, claims.UserType)
			ctx = context.WithValue(ctx, SessionIDKey, "apikey")

			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		// Fall back to Bearer token authentication
		tokenString := extractToken(r)
		if tokenString == "" {
			response.Unauthorized(w, "missing authorization token or API key")
			return
		}

		// Validate JWT token
		claims, err := m.service.ValidateToken(r.Context(), tokenString)
		if err != nil {
			response.Unauthorized(w, "invalid or expired token")
			return
		}

		// Validate session in Redis
		_, err = m.service.GetSession(r.Context(), claims.SessionID)
		if err != nil {
			response.Unauthorized(w, "session expired")
			return
		}

		// Add user info to context
		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, UserEmailKey, claims.Email)
		ctx = context.WithValue(ctx, UserTypeKey, claims.UserType)
		ctx = context.WithValue(ctx, SessionIDKey, claims.SessionID)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// extractToken extracts the JWT token from the Authorization header.
func extractToken(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		return ""
	}

	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "bearer") {
		return ""
	}

	return strings.TrimSpace(parts[1])
}

// extractAPIKey extracts the API key from the X-API-Key header or query parameter.
// Requirement 27.8: API key authentication for REST API endpoints.
func extractAPIKey(r *http.Request) string {
	// Check X-API-Key header first
	if key := r.Header.Get("X-API-Key"); key != "" {
		return key
	}
	// Fall back to query parameter (for webhook callbacks, etc.)
	if key := r.URL.Query().Get("api_key"); key != "" {
		return key
	}
	return ""
}

// GetUserID retrieves the authenticated user ID from context.
func GetUserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(UserIDKey).(uuid.UUID)
	return id, ok
}

// GetUserEmail retrieves the authenticated user email from context.
func GetUserEmail(ctx context.Context) (string, bool) {
	email, ok := ctx.Value(UserEmailKey).(string)
	return email, ok
}

// GetUserType retrieves the authenticated user type from context.
func GetUserType(ctx context.Context) (string, bool) {
	userType, ok := ctx.Value(UserTypeKey).(string)
	return userType, ok
}

// GetSessionID retrieves the session ID from context.
func GetSessionID(ctx context.Context) (string, bool) {
	sessionID, ok := ctx.Value(SessionIDKey).(string)
	return sessionID, ok
}
