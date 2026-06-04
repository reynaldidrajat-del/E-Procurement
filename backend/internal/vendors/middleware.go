package vendors

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// Context key for vendor ID.
type contextKey string

const (
	// VendorIDKey is the context key for the vendor's vendor_id.
	VendorIDKey contextKey = "vendor_id"
)

// VendorIsolationMiddleware extracts vendor_id for vendor users
// and adds it to the request context for data isolation checks.
type VendorIsolationMiddleware struct {
	userRepo UserVendorResolver
}

// UserVendorResolver resolves a user's vendor_id.
type UserVendorResolver interface {
	GetUserVendorID(ctx context.Context, userID uuid.UUID) (uuid.UUID, error)
}

// NewVendorIsolationMiddleware creates the middleware.
func NewVendorIsolationMiddleware(resolver UserVendorResolver) *VendorIsolationMiddleware {
	return &VendorIsolationMiddleware{userRepo: resolver}
}

// Middleware injects vendor_id into context for vendor-type users.
func (m *VendorIsolationMiddleware) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userType, ok := auth.GetUserType(r.Context())
		if !ok {
			// No auth context - let downstream handle it
			next.ServeHTTP(w, r)
			return
		}

		// Internal users don't need vendor isolation
		if userType == "internal" {
			next.ServeHTTP(w, r)
			return
		}

		// Vendor users: resolve their vendor_id
		userID, ok := auth.GetUserID(r.Context())
		if !ok {
			response.Unauthorized(w, "missing user identity")
			return
		}

		vendorID, err := m.userRepo.GetUserVendorID(r.Context(), userID)
		if err != nil {
			response.Forbidden(w, "vendor association not found")
			return
		}

		ctx := context.WithValue(r.Context(), VendorIDKey, vendorID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// getVendorIDFromContext retrieves the vendor ID from context.
func getVendorIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(VendorIDKey).(uuid.UUID)
	return id, ok
}

// GetVendorIDFromContext is the exported version for use by other packages.
func GetVendorIDFromContext(ctx context.Context) (uuid.UUID, bool) {
	return getVendorIDFromContext(ctx)
}
