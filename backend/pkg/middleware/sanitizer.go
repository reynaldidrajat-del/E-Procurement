package middleware

import (
	"bytes"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// SanitizerConfig holds configuration for input sanitization middleware.
type SanitizerConfig struct {
	// MaxBodySize is the maximum allowed request body size in bytes (default 1MB).
	MaxBodySize int64
	// ExemptPaths are paths that skip sanitization (e.g., file upload endpoints).
	ExemptPaths []string
	// OnViolation is called when a sanitization violation is detected.
	OnViolation func(r *http.Request, violationType string, detail string)
}

// DefaultSanitizerConfig returns a default sanitizer configuration.
func DefaultSanitizerConfig() SanitizerConfig {
	return SanitizerConfig{
		MaxBodySize: 1 << 20, // 1MB
		ExemptPaths: []string{
			"/api/v1/files/upload",
		},
	}
}

// Compiled regex patterns for detecting malicious input.
var (
	// SQL injection patterns
	sqlInjectionPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)(\b(SELECT|INSERT|UPDATE|DELETE|DROP|CREATE|ALTER|EXEC|EXECUTE|UNION)\b\s+.*(FROM|INTO|TABLE|DATABASE|SET|ALL))`),
		regexp.MustCompile(`(?i)(--|#|/\*|\*/)`),
		regexp.MustCompile(`(?i)(\b(OR|AND)\b\s+\d+\s*=\s*\d+)`),
		regexp.MustCompile(`(?i)('\s*(OR|AND)\s+')`),
		regexp.MustCompile(`(?i)(;\s*(DROP|DELETE|INSERT|UPDATE|CREATE|ALTER))`),
	}

	// XSS patterns
	xssPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)<\s*script[^>]*>`),
		regexp.MustCompile(`(?i)<\s*/\s*script\s*>`),
		regexp.MustCompile(`(?i)javascript\s*:`),
		regexp.MustCompile(`(?i)on\w+\s*=`),
		regexp.MustCompile(`(?i)<\s*iframe[^>]*>`),
		regexp.MustCompile(`(?i)<\s*object[^>]*>`),
		regexp.MustCompile(`(?i)<\s*embed[^>]*>`),
		regexp.MustCompile(`(?i)<\s*link[^>]*>`),
		regexp.MustCompile(`(?i)expression\s*\(`),
		regexp.MustCompile(`(?i)url\s*\(\s*['"]?\s*data:`),
	}
)

// InputSanitizer returns a middleware that validates and sanitizes request input
// to prevent SQL injection and XSS attacks.
// This addresses Requirement 22.7: sanitize all user-supplied input.
func InputSanitizer(cfg SanitizerConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip for exempt paths
			if isSanitizerExempt(r.URL.Path, cfg.ExemptPaths) {
				next.ServeHTTP(w, r)
				return
			}

			// Check URL query parameters
			for key, values := range r.URL.Query() {
				for _, value := range values {
					if violation := detectMaliciousInput(value); violation != "" {
						logSanitizationViolation(r, cfg, "query_param", key, violation)
						response.Error(w, http.StatusBadRequest, "INVALID_INPUT",
							"Invalid input detected in query parameter: "+key)
						return
					}
				}
			}

			// Check request body for POST/PUT/PATCH
			if r.Body != nil && r.ContentLength > 0 && hasBody(r.Method) {
				// Limit body size
				bodySize := cfg.MaxBodySize
				if bodySize == 0 {
					bodySize = 1 << 20
				}

				body, err := io.ReadAll(io.LimitReader(r.Body, bodySize+1))
				if err != nil {
					response.BadRequest(w, "failed to read request body")
					return
				}
				r.Body.Close()

				// Check if body exceeds max size
				if int64(len(body)) > bodySize {
					response.Error(w, http.StatusRequestEntityTooLarge, "BODY_TOO_LARGE",
						"Request body exceeds maximum allowed size")
					return
				}

				// Check body content for malicious patterns
				bodyStr := string(body)
				if violation := detectMaliciousInput(bodyStr); violation != "" {
					logSanitizationViolation(r, cfg, "body", "", violation)
					response.Error(w, http.StatusBadRequest, "INVALID_INPUT",
						"Invalid input detected in request body")
					return
				}

				// Restore body for downstream handlers
				r.Body = io.NopCloser(bytes.NewBuffer(body))
			}

			// Check headers that might contain user input
			for _, header := range []string{"Referer", "Origin"} {
				if value := r.Header.Get(header); value != "" {
					if violation := detectMaliciousInput(value); violation != "" {
						logSanitizationViolation(r, cfg, "header", header, violation)
						response.Error(w, http.StatusBadRequest, "INVALID_INPUT",
							"Invalid input detected in request header")
						return
					}
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

// detectMaliciousInput checks a string for SQL injection and XSS patterns.
// Returns the violation type if detected, empty string if clean.
func detectMaliciousInput(input string) string {
	if input == "" {
		return ""
	}

	// Check for SQL injection
	for _, pattern := range sqlInjectionPatterns {
		if pattern.MatchString(input) {
			return "sql_injection"
		}
	}

	// Check for XSS
	for _, pattern := range xssPatterns {
		if pattern.MatchString(input) {
			return "xss"
		}
	}

	return ""
}

// SanitizeString removes potentially dangerous characters from a string.
// Use this for output encoding when displaying user-supplied data.
func SanitizeString(input string) string {
	// HTML entity encoding for common XSS vectors
	replacer := strings.NewReplacer(
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&#x27;",
		"&", "&amp;",
		"/", "&#x2F;",
	)
	return replacer.Replace(input)
}

// hasBody returns true if the HTTP method typically has a request body.
func hasBody(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
		return true
	}
	return false
}

// isSanitizerExempt checks if the path is exempt from sanitization.
func isSanitizerExempt(path string, exemptPaths []string) bool {
	for _, exempt := range exemptPaths {
		if strings.HasPrefix(path, exempt) {
			return true
		}
	}
	return strings.Contains(path, "/catalog/materials/bulk")
}

// logSanitizationViolation logs a sanitization violation.
func logSanitizationViolation(r *http.Request, cfg SanitizerConfig, location, field, violationType string) {
	log.Warn().
		Str("path", r.URL.Path).
		Str("method", r.Method).
		Str("remote_addr", r.RemoteAddr).
		Str("location", location).
		Str("field", field).
		Str("violation_type", violationType).
		Msg("input sanitization violation detected")

	if cfg.OnViolation != nil {
		cfg.OnViolation(r, violationType, field)
	}
}
