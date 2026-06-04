package sourcing

import (
	"testing"

	"github.com/google/uuid"
)

func TestComputeScenarioLowestEvaluatedPrice(t *testing.T) {
	vendorA := uuid.New()
	vendorB := uuid.New()
	bidA := uuid.New()
	bidB := uuid.New()
	high := 1500.0
	low := 1000.0

	recommendation, vendorID := computeScenario(AwardScenarioInput{Scenario: "lowest_evaluated_price"}, []bidSummary{
		{BidID: bidA, VendorID: vendorA, TotalPrice: &high},
		{BidID: bidB, VendorID: vendorB, TotalPrice: &low},
	})

	if vendorID == nil || *vendorID != vendorB {
		t.Fatalf("expected lowest-price vendor %s, got %v", vendorB, vendorID)
	}
	if recommendation["recommended_bid_id"] != bidB.String() {
		t.Fatalf("expected recommended bid %s, got %v", bidB, recommendation["recommended_bid_id"])
	}
}

func TestComputeScenarioBudgetConstrained(t *testing.T) {
	expensiveVendor := uuid.New()
	budgetVendor := uuid.New()
	expensive := 900.0
	withinBudget := 950.0

	recommendation, vendorID := computeScenario(AwardScenarioInput{Scenario: "budget_constrained", Budget: 925}, []bidSummary{
		{BidID: uuid.New(), VendorID: budgetVendor, TotalPrice: &withinBudget},
		{BidID: uuid.New(), VendorID: expensiveVendor, TotalPrice: &expensive},
	})

	if vendorID == nil || *vendorID != expensiveVendor {
		t.Fatalf("expected vendor within budget %s, got %v", expensiveVendor, vendorID)
	}
	if recommendation["budget"] != 925.0 {
		t.Fatalf("expected budget in recommendation, got %v", recommendation["budget"])
	}
}

func TestHashOpeningChangesWhenMinutesChange(t *testing.T) {
	eventID := uuid.New()
	userID := uuid.New()

	first := hashOpening(eventID, userID, 3, "Initial minutes")
	second := hashOpening(eventID, userID, 3, "Updated minutes")

	if first == second {
		t.Fatal("expected opening audit hash to change when minutes change")
	}
}
