package validator

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/nicofx/e-procurement/backend/pkg/response"
)

// Validator wraps go-playground/validator with custom validators.
type Validator struct {
	validate *validator.Validate
}

// New creates a new Validator instance with custom validators registered.
func New() *Validator {
	v := validator.New()

	// Use JSON tag names for field names in error messages
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return fld.Name
		}
		return name
	})

	// Register custom validators
	_ = v.RegisterValidation("vendor_status", validateVendorStatus)
	_ = v.RegisterValidation("project_status", validateProjectStatus)
	_ = v.RegisterValidation("project_code", validateProjectCode)
	_ = v.RegisterValidation("procurement_route", validateProcurementRoute)
	_ = v.RegisterValidation("risk_level", validateRiskLevel)
	_ = v.RegisterValidation("currency_code", validateCurrencyCode)

	return &Validator{validate: v}
}

// Validate validates a struct and returns field-level errors.
func (v *Validator) Validate(s interface{}) map[string]string {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	errors := make(map[string]string)
	for _, e := range err.(validator.ValidationErrors) {
		errors[e.Field()] = formatError(e)
	}
	return errors
}

// ValidateAndRespond validates a struct and sends a validation error response if invalid.
// Returns true if validation passed, false if it failed (and response was sent).
func (v *Validator) ValidateAndRespond(w http.ResponseWriter, s interface{}) bool {
	errors := v.Validate(s)
	if errors != nil {
		response.ValidationError(w, errors)
		return false
	}
	return true
}

// Instance returns the underlying validator instance for advanced usage.
func (v *Validator) Instance() *validator.Validate {
	return v.validate
}

func formatError(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Must be a valid email address"
	case "min":
		return fmt.Sprintf("Must be at least %s characters", e.Param())
	case "max":
		return fmt.Sprintf("Must be at most %s characters", e.Param())
	case "gte":
		return fmt.Sprintf("Must be greater than or equal to %s", e.Param())
	case "lte":
		return fmt.Sprintf("Must be less than or equal to %s", e.Param())
	case "oneof":
		return fmt.Sprintf("Must be one of: %s", e.Param())
	case "uuid":
		return "Must be a valid UUID"
	case "url":
		return "Must be a valid URL"
	case "numeric":
		return "Must be a numeric value"
	case "alphanum":
		return "Must contain only alphanumeric characters"
	case "vendor_status":
		return "Must be a valid vendor status"
	case "project_status":
		return "Must be a valid project status"
	case "project_code":
		return "Must contain only letters, numbers, and hyphens"
	case "procurement_route":
		return "Must be a valid procurement route"
	case "risk_level":
		return "Must be a valid risk level"
	case "currency_code":
		return "Must be a valid currency code"
	default:
		return fmt.Sprintf("Failed validation: %s", e.Tag())
	}
}

// Custom validators

var projectCodePattern = regexp.MustCompile(`^[A-Za-z0-9]+(?:-[A-Za-z0-9]+)*$`)

func validateProjectCode(fl validator.FieldLevel) bool {
	return projectCodePattern.MatchString(fl.Field().String())
}

func validateVendorStatus(fl validator.FieldLevel) bool {
	validStatuses := map[string]bool{
		"draft": true, "submitted": true, "under_review": true,
		"registered": true, "qualified": true, "preferred": true,
		"restricted": true, "suspended": true, "blacklisted": true,
	}
	return validStatuses[fl.Field().String()]
}

func validateProjectStatus(fl validator.FieldLevel) bool {
	validStatuses := map[string]bool{
		"draft": true, "submitted": true, "in_review": true,
		"need_revision": true, "rejected": true, "active": true,
		"on_hold": true, "completed": true, "cancelled": true,
	}
	return validStatuses[fl.Field().String()]
}

func validateProcurementRoute(fl validator.FieldLevel) bool {
	validRoutes := map[string]bool{
		"simple_rfq": true, "competitive_rfq": true,
		"technical_commercial_rfq": true, "formal_tender": true,
		"two_envelope_tender": true, "direct_appointment": true,
		"emergency_purchase": true,
	}
	return validRoutes[fl.Field().String()]
}

func validateRiskLevel(fl validator.FieldLevel) bool {
	validLevels := map[string]bool{
		"low": true, "medium": true, "high": true, "restricted": true,
	}
	return validLevels[fl.Field().String()]
}

func validateCurrencyCode(fl validator.FieldLevel) bool {
	validCurrencies := map[string]bool{
		"IDR": true, "USD": true, "EUR": true, "SGD": true, "MYR": true,
	}
	return validCurrencies[fl.Field().String()]
}
