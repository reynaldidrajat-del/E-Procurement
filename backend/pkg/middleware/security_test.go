package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// --- CSRF Tests ---

func TestCSRF_SafeMethodsPassThrough(t *testing.T) {
	cfg := DefaultCSRFConfig()
	handler := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		req := httptest.NewRequest(method, "/api/v1/users", nil)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("%s: expected 200, got %d", method, w.Code)
		}
	}
}

func TestCSRF_ExemptPathsPassThrough(t *testing.T) {
	cfg := DefaultCSRFConfig()
	handler := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for exempt path, got %d", w.Code)
	}
}

func TestCSRF_BlocksMissingToken(t *testing.T) {
	cfg := DefaultCSRFConfig()
	handler := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{}`))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 for missing CSRF token, got %d", w.Code)
	}
}

func TestCSRF_BlocksMismatchedToken(t *testing.T) {
	cfg := DefaultCSRFConfig()
	handler := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{}`))
	req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: "token-a"})
	req.Header.Set(CSRFHeaderName, "token-b")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 for mismatched CSRF token, got %d", w.Code)
	}
}

func TestCSRF_AllowsMatchingToken(t *testing.T) {
	cfg := DefaultCSRFConfig()
	handler := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	token := "valid-csrf-token-12345"
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", strings.NewReader(`{}`))
	req.AddCookie(&http.Cookie{Name: CSRFCookieName, Value: token})
	req.Header.Set(CSRFHeaderName, token)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for matching CSRF token, got %d", w.Code)
	}
}

func TestCSRF_SetsCookieOnGET(t *testing.T) {
	cfg := DefaultCSRFConfig()
	handler := CSRF(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	cookies := w.Result().Cookies()
	found := false
	for _, c := range cookies {
		if c.Name == CSRFCookieName {
			found = true
			if c.Value == "" {
				t.Error("CSRF cookie value should not be empty")
			}
		}
	}
	if !found {
		t.Error("expected CSRF cookie to be set on GET request")
	}
}

// --- Security Headers Tests ---

func TestSecurityHeaders_SetsAllHeaders(t *testing.T) {
	cfg := DefaultSecurityHeadersConfig()
	handler := SecurityHeaders(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/test", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	tests := []struct {
		header   string
		expected string
	}{
		{"X-Frame-Options", "DENY"},
		{"X-Content-Type-Options", "nosniff"},
		{"Referrer-Policy", "strict-origin-when-cross-origin"},
		{"X-Permitted-Cross-Domain-Policies", "none"},
	}

	for _, tt := range tests {
		got := w.Header().Get(tt.header)
		if got != tt.expected {
			t.Errorf("header %s: expected '%s', got '%s'", tt.header, tt.expected, got)
		}
	}

	// CSP should be set (just check it's not empty)
	if w.Header().Get("Content-Security-Policy") == "" {
		t.Error("expected Content-Security-Policy header to be set")
	}

	// HSTS should be set
	if w.Header().Get("Strict-Transport-Security") == "" {
		t.Error("expected Strict-Transport-Security header to be set")
	}
}

func TestSecurityHeaders_SetsCacheControlForAPI(t *testing.T) {
	cfg := DefaultSecurityHeadersConfig()
	handler := SecurityHeaders(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	cacheControl := w.Header().Get("Cache-Control")
	if !strings.Contains(cacheControl, "no-store") {
		t.Errorf("expected Cache-Control to contain 'no-store', got '%s'", cacheControl)
	}
}

func TestSecurityHeaders_NoCacheControlForNonAPI(t *testing.T) {
	cfg := DefaultSecurityHeadersConfig()
	handler := SecurityHeaders(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	cacheControl := w.Header().Get("Cache-Control")
	if cacheControl != "" {
		t.Errorf("expected no Cache-Control for non-API path, got '%s'", cacheControl)
	}
}

// --- Input Sanitizer Tests ---

func TestSanitizer_AllowsCleanInput(t *testing.T) {
	cfg := DefaultSanitizerConfig()
	handler := InputSanitizer(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	body := `{"name": "PT Maju Jaya", "email": "vendor@example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vendors", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = int64(len(body))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for clean input, got %d", w.Code)
	}
}

func TestSanitizer_BlocksSQLInjection(t *testing.T) {
	cfg := DefaultSanitizerConfig()
	handler := InputSanitizer(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	body := `{"name": "'; DROP TABLE users; --"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vendors", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = int64(len(body))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for SQL injection, got %d", w.Code)
	}
}

func TestSanitizer_BlocksXSS(t *testing.T) {
	cfg := DefaultSanitizerConfig()
	handler := InputSanitizer(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	body := `{"name": "<script>alert('xss')</script>"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/vendors", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.ContentLength = int64(len(body))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for XSS, got %d", w.Code)
	}
}

func TestSanitizer_BlocksXSSInQueryParams(t *testing.T) {
	cfg := DefaultSanitizerConfig()
	handler := InputSanitizer(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vendors?search=<script>alert(1)</script>", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for XSS in query param, got %d", w.Code)
	}
}

func TestSanitizer_ExemptPathsPassThrough(t *testing.T) {
	cfg := DefaultSanitizerConfig()
	handler := InputSanitizer(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	body := `<script>alert('xss')</script>`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/files/upload", strings.NewReader(body))
	req.ContentLength = int64(len(body))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for exempt path, got %d", w.Code)
	}
}

func TestSanitizer_AllowsGETWithoutBody(t *testing.T) {
	cfg := DefaultSanitizerConfig()
	handler := InputSanitizer(cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/vendors?name=test", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected 200 for clean GET, got %d", w.Code)
	}
}

// --- Helper function tests ---

func TestDetectMaliciousInput_SQLInjection(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"normal text", ""},
		{"SELECT * FROM users", "sql_injection"},
		{"1 OR 1=1", "sql_injection"},
		{"'; DROP TABLE users; --", "sql_injection"},
		{"hello world", ""},
	}

	for _, tt := range tests {
		got := detectMaliciousInput(tt.input)
		if got != tt.expected {
			t.Errorf("detectMaliciousInput(%q): expected %q, got %q", tt.input, tt.expected, got)
		}
	}
}

func TestDetectMaliciousInput_XSS(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"<script>alert(1)</script>", "xss"},
		{"<img onerror=alert(1)>", "xss"},
		{"javascript:alert(1)", "xss"},
		{"<iframe src='evil.com'>", "xss"},
		{"normal text with <b>bold</b>", ""},
		{"price > 100", ""},
	}

	for _, tt := range tests {
		got := detectMaliciousInput(tt.input)
		if got != tt.expected {
			t.Errorf("detectMaliciousInput(%q): expected %q, got %q", tt.input, tt.expected, got)
		}
	}
}

func TestSanitizeString(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"hello", "hello"},
		{"<script>", "&lt;script&gt;"},
		{`"quoted"`, "&quot;quoted&quot;"},
		{"a & b", "a &amp; b"},
	}

	for _, tt := range tests {
		got := SanitizeString(tt.input)
		if got != tt.expected {
			t.Errorf("SanitizeString(%q): expected %q, got %q", tt.input, tt.expected, got)
		}
	}
}

func TestIsAPIPath(t *testing.T) {
	tests := []struct {
		path     string
		expected bool
	}{
		{"/api/v1/users", true},
		{"/api/v1/vendors", true},
		{"/health", false},
		{"/", false},
		{"/ap", false},
	}

	for _, tt := range tests {
		got := isAPIPath(tt.path)
		if got != tt.expected {
			t.Errorf("isAPIPath(%q): expected %v, got %v", tt.path, tt.expected, got)
		}
	}
}
