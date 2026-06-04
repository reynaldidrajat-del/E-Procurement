package clm

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRenderTemplateReplacesKnownTokens(t *testing.T) {
	rendered := renderTemplate("Contract {{contract_id}} for {{title}} on {{date}}", map[string]string{
		"contract_id": "CTR-1",
		"title":       "Tower works",
		"date":        "2026-06-01",
	})

	if rendered != "Contract CTR-1 for Tower works on 2026-06-01" {
		t.Fatalf("unexpected rendered template: %s", rendered)
	}
}

func TestOverallComplianceStatusPrioritizesFailures(t *testing.T) {
	status := overallComplianceStatus(map[string]CheckResult{
		"validity": {Status: "passed"},
		"amount":   {Status: "warning"},
		"supplier": {Status: "failed"},
	})

	if status != "failed" {
		t.Fatalf("expected failed status, got %s", status)
	}
}

func TestBuildComplianceChecksDetectsSupplierMismatch(t *testing.T) {
	contractVendorID := uuid.New()
	otherVendorID := uuid.New()
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

	checks := buildComplianceChecks(contractRecord{
		VendorID:     contractVendorID,
		CurrentValue: 1000,
		StartDate:    now.AddDate(0, -1, 0),
		EndDate:      now.AddDate(0, 1, 0),
	}, ComplianceCheckInput{
		VendorID: otherVendorID.String(),
		Amount:   100,
	}, now)

	if checks["supplier"].Status != "failed" {
		t.Fatalf("expected supplier failure, got %#v", checks["supplier"])
	}
	if overallComplianceStatus(checks) != "failed" {
		t.Fatal("expected failed overall compliance")
	}
}

func TestBuildVariationImpactEscalatesHighCumulativeVO(t *testing.T) {
	impact := buildVariationImpact(variationRecord{
		ID:                 uuid.New(),
		ContractID:         uuid.New(),
		PriceChange:        20,
		ScheduleImpactDays: 7,
	}, 100, 0)

	if impact.ApprovalThreshold != "executive" {
		t.Fatalf("expected executive threshold, got %s", impact.ApprovalThreshold)
	}
	if impact.RiskLevel != "high" {
		t.Fatalf("expected high risk, got %s", impact.RiskLevel)
	}
	if impact.CumulativeVOPercentage != 20 {
		t.Fatalf("expected 20 percent cumulative impact, got %f", impact.CumulativeVOPercentage)
	}
}
