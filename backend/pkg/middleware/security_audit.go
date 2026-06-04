package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

// SecurityViolationType represents the type of security violation.
type SecurityViolationType string

const (
	ViolationUnauthorizedAccess SecurityViolationType = "unauthorized_access"
	ViolationAuthFailure        SecurityViolationType = "auth_failure"
	ViolationCSRFMismatch       SecurityViolationType = "csrf_mismatch"
	ViolationRateLimitExceeded  SecurityViolationType = "rate_limit_exceeded"
	ViolationInputSanitization  SecurityViolationType = "input_sanitization"
	ViolationForbiddenAccess    SecurityViolationType = "forbidden_access"
)

// SecurityEvent represents a security violation event for audit logging.
type SecurityEvent struct {
	Timestamp     time.Time
	ViolationType SecurityViolationType
	SourceIP      string
	UserID        uuid.UUID
	UserAgent     string
	RequestPath   string
	RequestMethod string
	Detail        string
}

// SecurityAuditLogger defines the interface for logging security violations.
// This is implemented by the audit service to record security events.
type SecurityAuditLogger interface {
	LogSecurityViolation(ctx context.Context, event SecurityEvent) error
}

// SecurityAuditConfig holds configuration for security audit middleware.
type SecurityAuditConfig struct {
	// Logger is the security audit logger implementation.
	Logger SecurityAuditLogger
	// Enabled controls whether security audit logging is active.
	Enabled bool
}

// NewSecurityViolationCallbacks creates callback functions for use with other security middleware.
// These callbacks integrate CSRF, rate limiting, and sanitization violations with the audit logger.
func NewSecurityViolationCallbacks(logger SecurityAuditLogger) SecurityViolationCallbacks {
	return SecurityViolationCallbacks{logger: logger}
}

// SecurityViolationCallbacks provides callback functions for security middleware.
type SecurityViolationCallbacks struct {
	logger SecurityAuditLogger
}

// OnCSRFViolation returns a callback for CSRF middleware violations.
func (s *SecurityViolationCallbacks) OnCSRFViolation() func(r *http.Request, reason string) {
	return func(r *http.Request, reason string) {
		event := buildSecurityEvent(r, ViolationCSRFMismatch, reason)
		if err := s.logger.LogSecurityViolation(r.Context(), event); err != nil {
			log.Error().Err(err).Msg("failed to log CSRF violation")
		}
	}
}

// OnRateLimitExceeded returns a callback for rate limit middleware violations.
func (s *SecurityViolationCallbacks) OnRateLimitExceeded() func(r *http.Request, key string) {
	return func(r *http.Request, key string) {
		event := buildSecurityEvent(r, ViolationRateLimitExceeded, "key: "+key)
		if err := s.logger.LogSecurityViolation(r.Context(), event); err != nil {
			log.Error().Err(err).Msg("failed to log rate limit violation")
		}
	}
}

// OnSanitizationViolation returns a callback for input sanitization violations.
func (s *SecurityViolationCallbacks) OnSanitizationViolation() func(r *http.Request, violationType string, detail string) {
	return func(r *http.Request, violationType string, detail string) {
		event := buildSecurityEvent(r, ViolationInputSanitization, violationType+": "+detail)
		if err := s.logger.LogSecurityViolation(r.Context(), event); err != nil {
			log.Error().Err(err).Msg("failed to log sanitization violation")
		}
	}
}

// LogUnauthorizedAccess logs an unauthorized access attempt.
func (s *SecurityViolationCallbacks) LogUnauthorizedAccess(ctx context.Context, r *http.Request, detail string) {
	event := buildSecurityEvent(r, ViolationUnauthorizedAccess, detail)
	if err := s.logger.LogSecurityViolation(ctx, event); err != nil {
		log.Error().Err(err).Msg("failed to log unauthorized access")
	}
}

// LogAuthFailure logs an authentication failure.
func (s *SecurityViolationCallbacks) LogAuthFailure(ctx context.Context, r *http.Request, detail string) {
	event := buildSecurityEvent(r, ViolationAuthFailure, detail)
	if err := s.logger.LogSecurityViolation(ctx, event); err != nil {
		log.Error().Err(err).Msg("failed to log auth failure")
	}
}

// LogForbiddenAccess logs a forbidden access attempt (valid auth but insufficient permissions).
func (s *SecurityViolationCallbacks) LogForbiddenAccess(ctx context.Context, r *http.Request, detail string) {
	event := buildSecurityEvent(r, ViolationForbiddenAccess, detail)
	if err := s.logger.LogSecurityViolation(ctx, event); err != nil {
		log.Error().Err(err).Msg("failed to log forbidden access")
	}
}

// buildSecurityEvent creates a SecurityEvent from an HTTP request.
func buildSecurityEvent(r *http.Request, violationType SecurityViolationType, detail string) SecurityEvent {
	var userID uuid.UUID
	if id := r.Context().Value("auth_user_id"); id != nil {
		if uid, ok := id.(uuid.UUID); ok {
			userID = uid
		}
	}

	return SecurityEvent{
		Timestamp:     time.Now().UTC(),
		ViolationType: violationType,
		SourceIP:      extractSecurityIP(r),
		UserID:        userID,
		UserAgent:     r.UserAgent(),
		RequestPath:   r.URL.Path,
		RequestMethod: r.Method,
		Detail:        detail,
	}
}

// extractSecurityIP extracts the client IP for security logging.
func extractSecurityIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}

	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
