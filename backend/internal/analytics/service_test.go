package analytics

import (
	"testing"

	"github.com/google/uuid"
)

func TestSavingsRecordFromInputComputesSavings(t *testing.T) {
	userID := uuid.New()
	record, err := savingsRecordFromInput(userID, SavingsPipelineInput{
		SourceObjectType: "contract",
		Category:         "Construction",
		Stage:            "realized",
		BaselineAmount:   100,
		CurrentAmount:    80,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if record.SavingsAmount != 20 {
		t.Fatalf("expected savings 20, got %f", record.SavingsAmount)
	}
	if record.OwnerUserID == nil || *record.OwnerUserID != userID {
		t.Fatal("expected owner user id to be set")
	}
}

func TestSavingsRecordFromInputRejectsInvalidUUID(t *testing.T) {
	_, err := savingsRecordFromInput(uuid.New(), SavingsPipelineInput{
		SourceObjectType: "rfq",
		ProjectID:        "bad-id",
		Category:         "Materials",
		Stage:            "identified",
	})
	if err == nil {
		t.Fatal("expected invalid input error")
	}
}

func TestExportFileNameUsesExportType(t *testing.T) {
	name := exportFileName("ocds")
	if len(name) < len("ocds-.json") || name[:5] != "ocds-" {
		t.Fatalf("unexpected export name: %s", name)
	}
}
