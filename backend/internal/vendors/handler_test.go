package vendors

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nicofx/e-procurement/backend/internal/auth"
	"github.com/nicofx/e-procurement/backend/pkg/validator"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

func TestVendorRoutesRejectCrossVendorProfileUpdate(t *testing.T) {
	svc, repo := setupTestService()
	handler := NewHandler(svc, validator.New())
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	targetVendorID := uuid.New()
	callerVendorID := uuid.New()
	repo.vendors[targetVendorID] = db.Vendor{
		ID:           targetVendorID,
		VendorName:   "PT Target",
		CompanyEmail: "target@example.com",
		Status:       "draft",
	}

	request := httptest.NewRequest(http.MethodPut, "/vendors/"+targetVendorID.String()+"/profile", bytes.NewBufferString(`{
		"vendor_name":"PT Target Updated",
		"company_email":"target@example.com"
	}`))
	request = request.WithContext(withVendorAuth(request.Context(), uuid.New(), callerVendorID))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, recorder.Code)
	}
}

func TestVendorRoutesAllowOwnVendorProfileUpdate(t *testing.T) {
	svc, repo := setupTestService()
	handler := NewHandler(svc, validator.New())
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:                vendorID,
		VendorName:        "PT Own Vendor",
		CompanyEmail:      "own@example.com",
		RegisteredAddress: pgtype.Text{String: "Jl. Existing", Valid: true},
		Status:            "draft",
	}

	request := httptest.NewRequest(http.MethodPut, "/vendors/"+vendorID.String()+"/profile", bytes.NewBufferString(`{
		"vendor_name":"PT Own Vendor Updated",
		"company_email":"own@example.com",
		"registered_address":"Jl. Updated"
	}`))
	request = request.WithContext(withVendorAuth(request.Context(), uuid.New(), vendorID))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recorder.Code)
	}
}

func TestVendorRoutesRejectVendorListForVendorUser(t *testing.T) {
	svc, repo := setupTestService()
	handler := NewHandler(svc, validator.New())
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:           vendorID,
		VendorName:   "PT Own Vendor",
		CompanyEmail: "own@example.com",
		Status:       "draft",
	}

	request := httptest.NewRequest(http.MethodGet, "/vendors", nil)
	request = request.WithContext(withVendorAuth(request.Context(), uuid.New(), vendorID))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, recorder.Code)
	}
}

func TestVendorRoutesAllowVendorListForInternalUser(t *testing.T) {
	svc, repo := setupTestService()
	handler := NewHandler(svc, validator.New())
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:           vendorID,
		VendorName:   "PT Visible Vendor",
		CompanyEmail: "visible@example.com",
		Status:       "registered",
	}

	request := httptest.NewRequest(http.MethodGet, "/vendors", nil)
	request = request.WithContext(withInternalAuth(request.Context(), uuid.New()))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
}

func TestVendorRoutesRejectCrossVendorDetailRead(t *testing.T) {
	svc, repo := setupTestService()
	handler := NewHandler(svc, validator.New())
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	targetVendorID := uuid.New()
	callerVendorID := uuid.New()
	repo.vendors[targetVendorID] = db.Vendor{
		ID:           targetVendorID,
		VendorName:   "PT Target",
		CompanyEmail: "target@example.com",
		Status:       "registered",
	}
	repo.vendors[callerVendorID] = db.Vendor{
		ID:           callerVendorID,
		VendorName:   "PT Caller",
		CompanyEmail: "caller@example.com",
		Status:       "draft",
	}

	request := httptest.NewRequest(http.MethodGet, "/vendors/"+targetVendorID.String(), nil)
	request = request.WithContext(withVendorAuth(request.Context(), uuid.New(), callerVendorID))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected status %d, got %d", http.StatusForbidden, recorder.Code)
	}
}

func TestVendorRoutesAllowOwnVendorDetailRead(t *testing.T) {
	svc, repo := setupTestService()
	handler := NewHandler(svc, validator.New())
	router := chi.NewRouter()
	handler.RegisterRoutes(router)

	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:           vendorID,
		VendorName:   "PT Own Vendor",
		CompanyEmail: "own@example.com",
		Status:       "draft",
	}

	request := httptest.NewRequest(http.MethodGet, "/vendors/"+vendorID.String(), nil)
	request = request.WithContext(withVendorAuth(request.Context(), uuid.New(), vendorID))
	recorder := httptest.NewRecorder()

	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d: %s", http.StatusOK, recorder.Code, recorder.Body.String())
	}
}

func withVendorAuth(ctx context.Context, userID uuid.UUID, vendorID uuid.UUID) context.Context {
	ctx = context.WithValue(ctx, auth.UserIDKey, userID)
	ctx = context.WithValue(ctx, auth.UserTypeKey, "vendor")
	ctx = context.WithValue(ctx, VendorIDKey, vendorID)
	return ctx
}

func withInternalAuth(ctx context.Context, userID uuid.UUID) context.Context {
	ctx = context.WithValue(ctx, auth.UserIDKey, userID)
	ctx = context.WithValue(ctx, auth.UserTypeKey, "internal")
	return ctx
}
