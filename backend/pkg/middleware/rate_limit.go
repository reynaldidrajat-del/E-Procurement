package middleware

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// RateLimitConfig holds configuration for rate limiting middleware.
type RateLimitConfig struct {
	// RequestsPerWindow is the maximum number of requests allowed per window.
	RequestsPerWindow int
	// WindowDuration is the time window for rate limiting.
	WindowDuration time.Duration
	// KeyPrefix is the Redis key prefix for rate limit counters.
	KeyPrefix string
	// ExemptPaths are paths that skip rate limiting.
	ExemptPaths []string
	// OnLimitExceeded is called when rate limit is exceeded (for audit logging).
	OnLimitExceeded func(r *http.Request, key string)
}

// DefaultRateLimitConfig returns a default rate limit configuration.
// 100 requests per minute per IP for general API usage.
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		RequestsPerWindow: 100,
		WindowDuration:    1 * time.Minute,
		KeyPrefix:         "ratelimit",
		ExemptPaths:       []string{"/health"},
	}
}

// StrictRateLimitConfig returns a stricter rate limit for sensitive endpoints.
// 10 requests per minute (e.g., login, password reset).
func StrictRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		RequestsPerWindow: 10,
		WindowDuration:    1 * time.Minute,
		KeyPrefix:         "ratelimit:strict",
		ExemptPaths:       nil,
	}
}

// RateLimit returns a middleware that implements token bucket rate limiting per IP/user via Redis.
// Uses a sliding window counter approach with Redis INCR and EXPIRE for atomic operations.
func RateLimit(rdb *redis.Client, cfg RateLimitConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip exempt paths
			if isRateLimitExempt(r.URL.Path, cfg.ExemptPaths) {
				next.ServeHTTP(w, r)
				return
			}

			// Determine rate limit key (prefer user ID, fall back to IP)
			key := buildRateLimitKey(r, cfg.KeyPrefix)

			// Check and increment rate limit
			allowed, remaining, resetAt, err := checkRateLimit(r.Context(), rdb, key, cfg)
			if err != nil {
				// On Redis error, allow the request but log the error
				log.Error().Err(err).Str("key", key).Msg("rate limit check failed")
				next.ServeHTTP(w, r)
				return
			}

			// Set rate limit headers
			w.Header().Set("X-RateLimit-Limit", strconv.Itoa(cfg.RequestsPerWindow))
			w.Header().Set("X-RateLimit-Remaining", strconv.Itoa(remaining))
			w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(resetAt, 10))

			if !allowed {
				w.Header().Set("Retry-After", strconv.Itoa(int(cfg.WindowDuration.Seconds())))

				log.Warn().
					Str("key", key).
					Str("path", r.URL.Path).
					Str("remote_addr", r.RemoteAddr).
					Msg("rate limit exceeded")

				if cfg.OnLimitExceeded != nil {
					cfg.OnLimitExceeded(r, key)
				}

				response.Error(w, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED",
					"Too many requests. Please try again later.")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// checkRateLimit implements a sliding window rate limit using Redis.
// Returns: allowed, remaining requests, reset timestamp, error.
func checkRateLimit(ctx context.Context, rdb *redis.Client, key string, cfg RateLimitConfig) (bool, int, int64, error) {
	now := time.Now()
	windowKey := fmt.Sprintf("%s:%d", key, now.Unix()/int64(cfg.WindowDuration.Seconds()))
	resetAt := (now.Unix()/int64(cfg.WindowDuration.Seconds()) + 1) * int64(cfg.WindowDuration.Seconds())

	// Use a pipeline for atomic increment and expire
	pipe := rdb.Pipeline()
	incrCmd := pipe.Incr(ctx, windowKey)
	pipe.Expire(ctx, windowKey, cfg.WindowDuration+time.Second) // Extra second for safety

	_, err := pipe.Exec(ctx)
	if err != nil {
		return true, cfg.RequestsPerWindow, resetAt, err
	}

	count := int(incrCmd.Val())
	remaining := cfg.RequestsPerWindow - count
	if remaining < 0 {
		remaining = 0
	}

	allowed := count <= cfg.RequestsPerWindow
	return allowed, remaining, resetAt, nil
}

// buildRateLimitKey creates a rate limit key from the request.
// Uses authenticated user ID if available, otherwise falls back to client IP.
func buildRateLimitKey(r *http.Request, prefix string) string {
	// Try to get user ID from context (set by auth middleware)
	if userID := r.Context().Value("auth_user_id"); userID != nil {
		return fmt.Sprintf("%s:user:%v", prefix, userID)
	}

	// Fall back to client IP
	ip := extractClientIP(r)
	return fmt.Sprintf("%s:ip:%s", prefix, ip)
}

// extractClientIP extracts the real client IP from the request.
func extractClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (first IP is the client)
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

// isRateLimitExempt checks if the path is exempt from rate limiting.
func isRateLimitExempt(path string, exemptPaths []string) bool {
	for _, exempt := range exemptPaths {
		if strings.HasPrefix(path, exempt) {
			return true
		}
	}
	return false
}
