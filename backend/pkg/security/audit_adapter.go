package security

import (
	"context"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/middleware"
)

// AuditService defines the minimal interface needed from the audit service.
type AuditService interface {
	Log(ctx context.Context, input AuditLogInput) error
}

// AuditLogInput mirrors the audit service's LogInput for decoupling.
type AuditLogInput struct {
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

// SecurityAuditAdapter adapts the audit service to the SecurityAuditLogger interface
// used by the security middleware. This bridges the middleware layer with the
// internal audit service without creating circular dependencies.
type SecurityAuditAdapter struct {
	auditSvc AuditService
}

// NewSecurityAuditAdapter creates a new adapter.
func NewSecurityAuditAdapter(auditSvc AuditService) *SecurityAuditAdapter {
	return &SecurityAuditAdapter{auditSvc: auditSvc}
}

// LogSecurityViolation implements middleware.SecurityAuditLogger.
// Records security violations in the audit log within 5 seconds as required by Req 22.13.
func (a *SecurityAuditAdapter) LogSecurityViolation(ctx context.Context, event middleware.SecurityEvent) error {
	actorType := "anonymous"
	if event.UserID != uuid.Nil {
		actorType = "user"
	}

	input := AuditLogInput{
		ActorID:    event.UserID,
		ActorType:  actorType,
		Action:     "security_violation:" + string(event.ViolationType),
		ObjectType: "security",
		ObjectID:   uuid.Nil,
		AfterState: map[string]interface{}{
			"violation_type": event.ViolationType,
			"source_ip":      event.SourceIP,
			"request_path":   event.RequestPath,
			"request_method": event.RequestMethod,
			"detail":         event.Detail,
			"timestamp":      event.Timestamp,
		},
		IPAddress: event.SourceIP,
		UserAgent: event.UserAgent,
	}

	if err := a.auditSvc.Log(ctx, input); err != nil {
		log.Error().
			Err(err).
			Str("violation_type", string(event.ViolationType)).
			Str("source_ip", event.SourceIP).
			Str("path", event.RequestPath).
			Msg("failed to log security violation to audit service")
		return err
	}

	return nil
}
