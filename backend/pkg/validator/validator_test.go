package validator

import (
	"net/http/httptest"
	"testing"
)

type testStruct struct {
	Email  string `json:"email" validate:"required,email"`
	Name   string `json:"name" validate:"required,max=100"`
	Status string `json:"status" validate:"required,vendor_status"`
}

func TestValidate_Valid(t *testing.T) {
	v := New()
	s := testStruct{
		Email:  "test@example.com",
		Name:   "Test Vendor",
		Status: "draft",
	}

	errors := v.Validate(s)
	if errors != nil {
		t.Errorf("expected no errors, got %v", errors)
	}
}

func TestValidate_MissingRequired(t *testing.T) {
	v := New()
	s := testStruct{}

	errors := v.Validate(s)
	if errors == nil {
		t.Fatal("expected validation errors")
	}
	if _, ok := errors["email"]; !ok {
		t.Error("expected error for email field")
	}
	if _, ok := errors["name"]; !ok {
		t.Error("expected error for name field")
	}
	if _, ok := errors["status"]; !ok {
		t.Error("expected error for status field")
	}
}

func TestValidate_InvalidEmail(t *testing.T) {
	v := New()
	s := testStruct{
		Email:  "not-an-email",
		Name:   "Test",
		Status: "draft",
	}

	errors := v.Validate(s)
	if errors == nil {
		t.Fatal("expected validation errors")
	}
	if _, ok := errors["email"]; !ok {
		t.Error("expected error for email field")
	}
}

func TestValidate_InvalidVendorStatus(t *testing.T) {
	v := New()
	s := testStruct{
		Email:  "test@example.com",
		Name:   "Test",
		Status: "invalid_status",
	}

	errors := v.Validate(s)
	if errors == nil {
		t.Fatal("expected validation errors")
	}
	if _, ok := errors["status"]; !ok {
		t.Error("expected error for status field")
	}
}

func TestValidate_AllVendorStatuses(t *testing.T) {
	v := New()
	validStatuses := []string{
		"draft", "submitted", "under_review", "registered",
		"qualified", "preferred", "restricted", "suspended", "blacklisted",
	}

	for _, status := range validStatuses {
		t.Run(status, func(t *testing.T) {
			s := testStruct{
				Email:  "test@example.com",
				Name:   "Test",
				Status: status,
			}
			errors := v.Validate(s)
			if errors != nil {
				t.Errorf("expected no errors for status '%s', got %v", status, errors)
			}
		})
	}
}

type projectStruct struct {
	Status string `json:"status" validate:"required,project_status"`
}

type projectCodeStruct struct {
	Code string `json:"project_code" validate:"required,max=20,project_code"`
}

func TestValidate_ProjectStatus(t *testing.T) {
	v := New()
	validStatuses := []string{"draft", "active", "on_hold", "completed", "cancelled"}

	for _, status := range validStatuses {
		t.Run(status, func(t *testing.T) {
			s := projectStruct{Status: status}
			errors := v.Validate(s)
			if errors != nil {
				t.Errorf("expected no errors for status '%s', got %v", status, errors)
			}
		})
	}

	// Invalid status
	s := projectStruct{Status: "invalid"}
	errors := v.Validate(s)
	if errors == nil {
		t.Error("expected validation error for invalid project status")
	}
}

func TestValidate_ProjectCode(t *testing.T) {
	v := New()

	validCodes := []string{"PRJ001", "PRJ-2026-001", "A1-B2-C3"}
	for _, code := range validCodes {
		t.Run("valid_"+code, func(t *testing.T) {
			errors := v.Validate(projectCodeStruct{Code: code})
			if errors != nil {
				t.Errorf("expected no errors for code %q, got %v", code, errors)
			}
		})
	}

	invalidCodes := []string{"-PRJ001", "PRJ001-", "PRJ--001", "PRJ 001", "PRJ_001"}
	for _, code := range invalidCodes {
		t.Run("invalid_"+code, func(t *testing.T) {
			errors := v.Validate(projectCodeStruct{Code: code})
			if errors == nil {
				t.Errorf("expected validation error for code %q", code)
			}
		})
	}
}

type routeStruct struct {
	Route string `json:"route" validate:"required,procurement_route"`
}

func TestValidate_ProcurementRoute(t *testing.T) {
	v := New()
	validRoutes := []string{
		"simple_rfq", "competitive_rfq", "technical_commercial_rfq",
		"formal_tender", "two_envelope_tender", "direct_appointment", "emergency_purchase",
	}

	for _, route := range validRoutes {
		t.Run(route, func(t *testing.T) {
			s := routeStruct{Route: route}
			errors := v.Validate(s)
			if errors != nil {
				t.Errorf("expected no errors for route '%s', got %v", route, errors)
			}
		})
	}
}

type riskStruct struct {
	Level string `json:"level" validate:"required,risk_level"`
}

func TestValidate_RiskLevel(t *testing.T) {
	v := New()
	validLevels := []string{"low", "medium", "high", "restricted"}

	for _, level := range validLevels {
		t.Run(level, func(t *testing.T) {
			s := riskStruct{Level: level}
			errors := v.Validate(s)
			if errors != nil {
				t.Errorf("expected no errors for level '%s', got %v", level, errors)
			}
		})
	}
}

func TestValidateAndRespond_Valid(t *testing.T) {
	v := New()
	w := httptest.NewRecorder()
	s := testStruct{
		Email:  "test@example.com",
		Name:   "Test",
		Status: "draft",
	}

	result := v.ValidateAndRespond(w, s)
	if !result {
		t.Error("expected ValidateAndRespond to return true for valid struct")
	}
}

func TestValidateAndRespond_Invalid(t *testing.T) {
	v := New()
	w := httptest.NewRecorder()
	s := testStruct{}

	result := v.ValidateAndRespond(w, s)
	if result {
		t.Error("expected ValidateAndRespond to return false for invalid struct")
	}
	if w.Code != 422 {
		t.Errorf("expected status 422, got %d", w.Code)
	}
}
