package users

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/response"
)

type contextKey string

const (
	// UserIDKey is the context key for the authenticated user ID.
	UserIDKey contextKey = "user_id"
	// UserPermissionsKey is the context key for the user's permissions.
	UserPermissionsKey contextKey = "user_permissions"
)

// RBACMiddleware provides role-based access control middleware.
type RBACMiddleware struct {
	service Service
}

// NewRBACMiddleware creates a new RBAC middleware instance.
func NewRBACMiddleware(service Service) *RBACMiddleware {
	return &RBACMiddleware{service: service}
}

// RequirePermission returns middleware that checks if the authenticated user
// has the specified permission (resource:action format).
func (m *RBACMiddleware) RequirePermission(resource, action string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserIDFromContext(r.Context())
			if userID == uuid.Nil {
				response.Unauthorized(w, "Authentication required")
				return
			}

			// Check if user has the required permission
			permissions, err := m.service.GetUserPermissions(r.Context(), userID)
			if err != nil {
				log.Error().Err(err).Str("user_id", userID.String()).Msg("failed to get user permissions")
				response.InternalError(w)
				return
			}

			if !hasPermission(permissions, resource, action) {
				response.Forbidden(w, "You do not have permission to perform this action")
				return
			}

			// Store permissions in context for downstream use
			ctx := context.WithValue(r.Context(), UserPermissionsKey, permissions)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// RequireAnyPermission returns middleware that checks if the authenticated user
// has at least one of the specified permissions.
// Permissions are specified as "resource:action" strings.
func (m *RBACMiddleware) RequireAnyPermission(perms ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserIDFromContext(r.Context())
			if userID == uuid.Nil {
				response.Unauthorized(w, "Authentication required")
				return
			}

			// Check if user has any of the required permissions
			permissions, err := m.service.GetUserPermissions(r.Context(), userID)
			if err != nil {
				log.Error().Err(err).Str("user_id", userID.String()).Msg("failed to get user permissions")
				response.InternalError(w)
				return
			}

			for _, perm := range perms {
				parts := strings.SplitN(perm, ":", 2)
				if len(parts) != 2 {
					continue
				}
				if hasPermission(permissions, parts[0], parts[1]) {
					ctx := context.WithValue(r.Context(), UserPermissionsKey, permissions)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}

			response.Forbidden(w, "You do not have permission to perform this action")
		})
	}
}

// RequireAllPermissions returns middleware that checks if the authenticated user
// has all of the specified permissions.
// Permissions are specified as "resource:action" strings.
func (m *RBACMiddleware) RequireAllPermissions(perms ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID := GetUserIDFromContext(r.Context())
			if userID == uuid.Nil {
				response.Unauthorized(w, "Authentication required")
				return
			}

			// Check if user has all required permissions
			permissions, err := m.service.GetUserPermissions(r.Context(), userID)
			if err != nil {
				log.Error().Err(err).Str("user_id", userID.String()).Msg("failed to get user permissions")
				response.InternalError(w)
				return
			}

			for _, perm := range perms {
				parts := strings.SplitN(perm, ":", 2)
				if len(parts) != 2 {
					response.Forbidden(w, "You do not have permission to perform this action")
					return
				}
				if !hasPermission(permissions, parts[0], parts[1]) {
					response.Forbidden(w, "You do not have permission to perform this action")
					return
				}
			}

			ctx := context.WithValue(r.Context(), UserPermissionsKey, permissions)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetUserIDFromContext retrieves the authenticated user ID from the request context.
func GetUserIDFromContext(ctx context.Context) uuid.UUID {
	if id, ok := ctx.Value(UserIDKey).(uuid.UUID); ok {
		return id
	}
	return uuid.Nil
}

// GetPermissionsFromContext retrieves the user permissions from the request context.
func GetPermissionsFromContext(ctx context.Context) []PermissionResponse {
	if perms, ok := ctx.Value(UserPermissionsKey).([]PermissionResponse); ok {
		return perms
	}
	return nil
}

// SetUserIDInContext stores the user ID in the context (used by auth middleware).
func SetUserIDInContext(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, UserIDKey, userID)
}

// hasPermission checks if the given permissions list contains the specified resource:action.
func hasPermission(permissions []PermissionResponse, resource, action string) bool {
	for _, p := range permissions {
		// Wildcard support: "*" resource or "*" action matches everything
		if (p.Resource == resource || p.Resource == "*") &&
			(p.Action == action || p.Action == "*") {
			return true
		}
	}
	return false
}
