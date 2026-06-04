package audit

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/nicofx/e-procurement/backend/internal/auth"
)

// Context keys for audit information.
type auditContextKey string

const (
	// ActorIDContextKey is the context key for the authenticated user's ID.
	ActorIDContextKey auditContextKey = "audit_actor_id"

	// ActorTypeContextKey is the context key for the actor type (internal/vendor/system).
	ActorTypeContextKey auditContextKey = "audit_actor_type"
)

// WithActorContext returns a new context with actor information for audit logging.
func WithActorContext(ctx context.Context, actorID uuid.UUID, actorType string) context.Context {
	ctx = context.WithValue(ctx, ActorIDContextKey, actorID)
	ctx = context.WithValue(ctx, ActorTypeContextKey, actorType)
	return ctx
}

// getActorIDFromContext extracts the actor ID from the request context.
func getActorIDFromContext(ctx context.Context) uuid.UUID {
	if id, ok := ctx.Value(ActorIDContextKey).(uuid.UUID); ok {
		return id
	}
	return uuid.Nil
}

// getActorTypeFromContext extracts the actor type from the request context.
func getActorTypeFromContext(ctx context.Context) string {
	if actorType, ok := ctx.Value(ActorTypeContextKey).(string); ok {
		return actorType
	}
	return "unknown"
}

// extractIPAddress extracts the client IP address from the HTTP request.
// It checks X-Forwarded-For, X-Real-IP headers, and falls back to RemoteAddr.
func extractIPAddress(r *http.Request) string {
	// Check X-Forwarded-For header (may contain multiple IPs)
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}

	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	// Fall back to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

// Middleware creates an HTTP middleware that injects audit context into requests.
// It extracts actor information from the authenticated user context and makes it
// available for audit logging throughout the request lifecycle.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Actor info should already be set by auth middleware.
		// This middleware ensures the audit context keys are available.
		// If auth middleware has already set user info in context, we extract it here.
		ctx := r.Context()

		// Try to get actor ID from common auth context keys
		actorID := getActorIDFromContext(ctx)
		if actorID == uuid.Nil {
			if id, ok := auth.GetUserID(ctx); ok {
				actorID = id
			}
		}
		if actorID == uuid.Nil {
			// Try alternative context key patterns used by auth middleware
			if id, ok := ctx.Value("user_id").(uuid.UUID); ok {
				actorID = id
			} else if idStr, ok := ctx.Value("user_id").(string); ok {
				if parsed, err := uuid.Parse(idStr); err == nil {
					actorID = parsed
				}
			}
		}

		actorType := getActorTypeFromContext(ctx)
		if actorType == "unknown" {
			if at, ok := auth.GetUserType(ctx); ok {
				actorType = at
			}
		}
		if actorType == "unknown" {
			if at, ok := ctx.Value("user_type").(string); ok {
				actorType = at
			}
		}

		// Set audit context
		ctx = WithActorContext(ctx, actorID, actorType)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// decodeJSON decodes a JSON request body into the given target.
func decodeJSON(r *http.Request, target interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20)) // 1MB limit
	if err != nil {
		return err
	}
	defer r.Body.Close()
	return json.Unmarshal(body, target)
}

// LogEntry is a convenience struct for building audit log entries from middleware/handlers.
type LogEntry struct {
	ActorID     uuid.UUID
	ActorType   string
	Action      string
	ObjectType  string
	ObjectID    uuid.UUID
	BeforeState interface{}
	AfterState  interface{}
	IPAddress   string
	UserAgent   string
}

// NewLogEntryFromRequest creates a LogEntry pre-populated with request context information.
func NewLogEntryFromRequest(r *http.Request) LogEntry {
	ctx := r.Context()
	return LogEntry{
		ActorID:   getActorIDFromContext(ctx),
		ActorType: getActorTypeFromContext(ctx),
		IPAddress: extractIPAddress(r),
		UserAgent: r.UserAgent(),
	}
}

// ToLogInput converts a LogEntry to a LogInput for the service.
func (e LogEntry) ToLogInput() LogInput {
	return LogInput{
		ActorID:     e.ActorID,
		ActorType:   e.ActorType,
		Action:      e.Action,
		ObjectType:  e.ObjectType,
		ObjectID:    e.ObjectID,
		BeforeState: e.BeforeState,
		AfterState:  e.AfterState,
		IPAddress:   e.IPAddress,
		UserAgent:   e.UserAgent,
	}
}
