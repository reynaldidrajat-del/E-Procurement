package boq

import (
	"time"

	"github.com/google/uuid"
)

// Valid BOQ line categories.
var ValidCategories = []string{"labor", "material", "equipment", "subcontract", "other"}

// Valid BOQ line statuses.
var ValidStatuses = []string{"active", "consumed", "cancelled"}

// BOQLine represents a single line item in a Bill of Quantities.
type BOQLine struct {
	ID                uuid.UUID     `json:"id"`
	ProjectID         uuid.UUID     `json:"project_id"`
	WbsID             uuid.UUID     `json:"wbs_id"`
	MasterMaterialID  uuid.NullUUID `json:"master_material_id,omitempty"`
	ItemDescription   string        `json:"item_description"`
	Category          string        `json:"category"` // labor, material, equipment, subcontract, other
	Quantity          float64       `json:"quantity"`
	Unit              string        `json:"unit"`
	UnitPrice         float64       `json:"unit_price"`
	TotalPrice        float64       `json:"total_price"` // GENERATED: quantity * unit_price
	ProcuredQuantity  float64       `json:"procured_quantity"`
	RemainingQuantity float64       `json:"remaining_quantity"` // GENERATED: quantity - procured_quantity
	Status            string        `json:"status"`             // active, consumed, cancelled
	CreatedAt         time.Time     `json:"created_at"`
	UpdatedAt         time.Time     `json:"updated_at"`
}

// BOQLineResponse represents the API response for a single BOQ line.
type BOQLineResponse struct {
	ID                uuid.UUID  `json:"id"`
	ProjectID         uuid.UUID  `json:"project_id"`
	WbsID             uuid.UUID  `json:"wbs_id"`
	MasterMaterialID  *uuid.UUID `json:"master_material_id,omitempty"`
	ItemDescription   string     `json:"item_description"`
	Category          string     `json:"category"`
	Quantity          float64    `json:"quantity"`
	Unit              string     `json:"unit"`
	UnitPrice         float64    `json:"unit_price"`
	TotalPrice        float64    `json:"total_price"`
	ProcuredQuantity  float64    `json:"procured_quantity"`
	RemainingQuantity float64    `json:"remaining_quantity"`
	Status            string     `json:"status"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

// BOQSummaryResponse represents the summary of all BOQ lines for a WBS.
type BOQSummaryResponse struct {
	WbsID             uuid.UUID         `json:"wbs_id"`
	TotalBOQValue     float64           `json:"total_boq_value"`
	AllocatedBudget   float64           `json:"allocated_budget"`
	BudgetUtilization float64           `json:"budget_utilization_percent"`
	IsOverBudget      bool              `json:"is_over_budget"`
	OverBudgetAmount  float64           `json:"over_budget_amount"`
	Lines             []BOQLineResponse `json:"lines"`
}

// CreateBOQLineRequest represents the input for creating a BOQ line.
type CreateBOQLineRequest struct {
	MasterMaterialID *uuid.UUID `json:"master_material_id,omitempty"`
	ItemDescription  string     `json:"item_description" validate:"required,max=500"`
	Category         string     `json:"category" validate:"required,oneof=labor material equipment subcontract other"`
	Quantity         float64    `json:"quantity" validate:"required,gt=0"`
	Unit             string     `json:"unit" validate:"required,max=20"`
	UnitPrice        float64    `json:"unit_price" validate:"required,gte=0"`
}

// UpdateBOQLineRequest represents the input for updating a BOQ line.
type UpdateBOQLineRequest struct {
	ItemDescription *string  `json:"item_description,omitempty" validate:"omitempty,max=500"`
	Category        *string  `json:"category,omitempty" validate:"omitempty,oneof=labor material equipment subcontract other"`
	Quantity        *float64 `json:"quantity,omitempty" validate:"omitempty,gt=0"`
	Unit            *string  `json:"unit,omitempty" validate:"omitempty,max=20"`
	UnitPrice       *float64 `json:"unit_price,omitempty" validate:"omitempty,gte=0"`
	Status          *string  `json:"status,omitempty" validate:"omitempty,oneof=active consumed cancelled"`
}

// BulkImportRequest represents the input for bulk importing BOQ lines.
type BulkImportRequest struct {
	Lines []CreateBOQLineRequest `json:"lines" validate:"required,min=1,dive"`
}

// BulkImportLineError represents an error for a single line during bulk import.
type BulkImportLineError struct {
	LineIndex int    `json:"line_index"`
	Error     string `json:"error"`
}

// BulkImportResult represents the result of a bulk import operation.
type BulkImportResult struct {
	TotalLines   int                   `json:"total_lines"`
	SuccessCount int                   `json:"success_count"`
	ErrorCount   int                   `json:"error_count"`
	CreatedLines []BOQLineResponse     `json:"created_lines"`
	Errors       []BulkImportLineError `json:"errors"`
}

// BOQLineAvailableResponse represents a BOQ line available for PR selection.
type BOQLineAvailableResponse struct {
	ID                uuid.UUID  `json:"id"`
	MasterMaterialID  *uuid.UUID `json:"master_material_id,omitempty"`
	ItemDescription   string     `json:"item_description"`
	Category          string     `json:"category"`
	Quantity          float64    `json:"quantity"`
	Unit              string     `json:"unit"`
	UnitPrice         float64    `json:"unit_price"`
	TotalPrice        float64    `json:"total_price"`
	ProcuredQuantity  float64    `json:"procured_quantity"`
	RemainingQuantity float64    `json:"remaining_quantity"`
}

// IsValidCategory checks if a category string is a valid BOQ category.
func IsValidCategory(category string) bool {
	for _, c := range ValidCategories {
		if c == category {
			return true
		}
	}
	return false
}

// IsValidStatus checks if a status string is a valid BOQ line status.
func IsValidStatus(status string) bool {
	for _, s := range ValidStatuses {
		if s == status {
			return true
		}
	}
	return false
}
