package middleware

import (
	"net/http"
)

// SecurityHeadersConfig holds configuration for security headers.
type SecurityHeadersConfig struct {
	// ContentSecurityPolicy defines the CSP header value.
	ContentSecurityPolicy string
	// XFrameOptions defines the X-Frame-Options header value.
	XFrameOptions string
	// XContentTypeOptions defines the X-Content-Type-Options header value.
	XContentTypeOptions string
	// StrictTransportSecurity defines the HSTS header value.
	StrictTransportSecurity string
	// ReferrerPolicy defines the Referrer-Policy header value.
	ReferrerPolicy string
	// PermissionsPolicy defines the Permissions-Policy header value.
	PermissionsPolicy string
	// XPermittedCrossDomainPolicies defines the X-Permitted-Cross-Domain-Policies header.
	XPermittedCrossDomainPolicies string
}

// DefaultSecurityHeadersConfig returns a secure default configuration.
func DefaultSecurityHeadersConfig() SecurityHeadersConfig {
	return SecurityHeadersConfig{
		ContentSecurityPolicy:         "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'",
		XFrameOptions:                 "DENY",
		XContentTypeOptions:           "nosniff",
		StrictTransportSecurity:       "max-age=31536000; includeSubDomains",
		ReferrerPolicy:                "strict-origin-when-cross-origin",
		PermissionsPolicy:             "camera=(), microphone=(), geolocation=()",
		XPermittedCrossDomainPolicies: "none",
	}
}

// SecurityHeaders returns a middleware that sets secure HTTP headers on all responses.
// This addresses Requirement 22.8: Content-Security-Policy, X-Frame-Options, X-Content-Type-Options.
func SecurityHeaders(cfg SecurityHeadersConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Content-Security-Policy: prevents XSS, clickjacking, and other code injection
			if cfg.ContentSecurityPolicy != "" {
				w.Header().Set("Content-Security-Policy", cfg.ContentSecurityPolicy)
			}

			// X-Frame-Options: prevents clickjacking by disabling framing
			if cfg.XFrameOptions != "" {
				w.Header().Set("X-Frame-Options", cfg.XFrameOptions)
			}

			// X-Content-Type-Options: prevents MIME type sniffing
			if cfg.XContentTypeOptions != "" {
				w.Header().Set("X-Content-Type-Options", cfg.XContentTypeOptions)
			}

			// Strict-Transport-Security: enforces HTTPS
			if cfg.StrictTransportSecurity != "" {
				w.Header().Set("Strict-Transport-Security", cfg.StrictTransportSecurity)
			}

			// Referrer-Policy: controls referrer information leakage
			if cfg.ReferrerPolicy != "" {
				w.Header().Set("Referrer-Policy", cfg.ReferrerPolicy)
			}

			// Permissions-Policy: restricts browser features
			if cfg.PermissionsPolicy != "" {
				w.Header().Set("Permissions-Policy", cfg.PermissionsPolicy)
			}

			// X-Permitted-Cross-Domain-Policies: restricts Adobe Flash/PDF cross-domain
			if cfg.XPermittedCrossDomainPolicies != "" {
				w.Header().Set("X-Permitted-Cross-Domain-Policies", cfg.XPermittedCrossDomainPolicies)
			}

			// Remove server identification headers
			w.Header().Del("Server")
			w.Header().Del("X-Powered-By")

			// Cache-Control for API responses (no caching of sensitive data)
			if isAPIPath(r.URL.Path) {
				w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
				w.Header().Set("Pragma", "no-cache")
				w.Header().Set("Expires", "0")
			}

			next.ServeHTTP(w, r)
		})
	}
}

// isAPIPath checks if the request path is an API endpoint.
func isAPIPath(path string) bool {
	return len(path) >= 4 && path[:4] == "/api"
}
