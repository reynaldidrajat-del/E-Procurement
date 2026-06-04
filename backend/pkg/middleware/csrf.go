package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/response"
)

const (
	// CSRFTokenLength is the byte length of the CSRF token.
	CSRFTokenLength = 32

	// CSRFHeaderName is the HTTP header name for the CSRF token.
	CSRFHeaderName = "X-CSRF-Token"

	// CSRFCookieName is the cookie name for the CSRF token.
	CSRFCookieName = "_csrf_token"

	// CSRFCookieMaxAge is the max age of the CSRF cookie in seconds (1 hour).
	CSRFCookieMaxAge = 3600
)

// CSRFConfig holds configuration for CSRF middleware.
type CSRFConfig struct {
	// Secure sets the Secure flag on the cookie (should be true in production).
	Secure bool
	// Domain sets the cookie domain.
	Domain string
	// Path sets the cookie path.
	Path string
	// SameSite sets the SameSite attribute.
	SameSite http.SameSite
	// ExemptPaths are paths that skip CSRF validation (e.g., login, public APIs).
	ExemptPaths []string
	// OnViolation is called when a CSRF violation is detected (for audit logging).
	OnViolation func(r *http.Request, reason string)
}

// DefaultCSRFConfig returns a default CSRF configuration.
func DefaultCSRFConfig() CSRFConfig {
	return CSRFConfig{
		Secure:   true,
		Path:     "/",
		SameSite: http.SameSiteStrictMode,
		ExemptPaths: []string{
			"/api/v1/auth/login",
			"/api/v1/auth/refresh",
			"/api/v1/vendors/register",
			"/health",
		},
	}
}

// CSRF returns a middleware that provides CSRF protection for session-based interactions.
// It uses the double-submit cookie pattern: a token is set in a cookie and must be
// sent back in the X-CSRF-Token header for state-changing requests.
// Requests with a valid Bearer token (API/JWT auth) are exempt since CSRF only applies
// to cookie-based authentication.
func CSRF(cfg CSRFConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip CSRF for safe methods (GET, HEAD, OPTIONS, TRACE)
			if isSafeMethod(r.Method) {
				// Ensure a CSRF token cookie exists for subsequent requests
				ensureCSRFCookie(w, r, cfg)
				next.ServeHTTP(w, r)
				return
			}

			// Skip CSRF for exempt paths
			if isExemptPath(r.URL.Path, cfg.ExemptPaths) {
				next.ServeHTTP(w, r)
				return
			}

			// Skip CSRF for requests authenticated via Bearer token (JWT/API key)
			// CSRF attacks only exploit cookie-based auth; Bearer tokens are not auto-attached
			if authHeader := r.Header.Get("Authorization"); authHeader != "" {
				if len(authHeader) > 7 && strings.EqualFold(authHeader[:7], "bearer ") {
					next.ServeHTTP(w, r)
					return
				}
			}

			// Validate CSRF token
			cookieToken := getCSRFCookieToken(r)
			headerToken := r.Header.Get(CSRFHeaderName)

			if cookieToken == "" || headerToken == "" {
				logCSRFViolation(r, cfg, "missing CSRF token")
				response.Error(w, http.StatusForbidden, "CSRF_ERROR", "CSRF token missing")
				return
			}

			if !validateCSRFToken(cookieToken, headerToken) {
				logCSRFViolation(r, cfg, "CSRF token mismatch")
				response.Error(w, http.StatusForbidden, "CSRF_ERROR", "CSRF token invalid")
				return
			}

			// Rotate token after successful validation
			ensureCSRFCookie(w, r, cfg)
			next.ServeHTTP(w, r)
		})
	}
}

// generateCSRFToken generates a cryptographically secure random token.
func generateCSRFToken() (string, error) {
	b := make([]byte, CSRFTokenLength)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(b), nil
}

// ensureCSRFCookie sets a CSRF token cookie if one doesn't exist.
func ensureCSRFCookie(w http.ResponseWriter, r *http.Request, cfg CSRFConfig) {
	if _, err := r.Cookie(CSRFCookieName); err == nil {
		return // Cookie already exists
	}

	token, err := generateCSRFToken()
	if err != nil {
		log.Error().Err(err).Msg("failed to generate CSRF token")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     CSRFCookieName,
		Value:    token,
		Path:     cfg.Path,
		Domain:   cfg.Domain,
		MaxAge:   CSRFCookieMaxAge,
		Secure:   cfg.Secure,
		HttpOnly: false, // Must be readable by JavaScript to send in header
		SameSite: cfg.SameSite,
	})
}

// getCSRFCookieToken retrieves the CSRF token from the cookie.
func getCSRFCookieToken(r *http.Request) string {
	cookie, err := r.Cookie(CSRFCookieName)
	if err != nil {
		return ""
	}
	return cookie.Value
}

// validateCSRFToken performs constant-time comparison of the cookie and header tokens.
func validateCSRFToken(cookieToken, headerToken string) bool {
	return subtle.ConstantTimeCompare([]byte(cookieToken), []byte(headerToken)) == 1
}

// isSafeMethod returns true for HTTP methods that don't modify state.
func isSafeMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
		return true
	}
	return false
}

// isExemptPath checks if the request path is in the exempt list.
func isExemptPath(path string, exemptPaths []string) bool {
	for _, exempt := range exemptPaths {
		if strings.HasPrefix(path, exempt) {
			return true
		}
	}
	return false
}

// logCSRFViolation logs a CSRF violation and calls the violation callback.
func logCSRFViolation(r *http.Request, cfg CSRFConfig, reason string) {
	log.Warn().
		Str("path", r.URL.Path).
		Str("method", r.Method).
		Str("remote_addr", r.RemoteAddr).
		Str("user_agent", r.UserAgent()).
		Str("reason", reason).
		Time("timestamp", time.Now().UTC()).
		Msg("CSRF violation detected")

	if cfg.OnViolation != nil {
		cfg.OnViolation(r, reason)
	}
}
