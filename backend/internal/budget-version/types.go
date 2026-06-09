package budgetversion

import (
	"time"

	"github.com/google/uuid"
)

// ProjectBudget represents the top-level budget for a project with versioning.
type ProjectBudget struct {
	ID          uuid.UUID `json:"id"`
	ProjectID   uuid.UUID `json:"project_id"`
	TotalAmount float64   `json:"total_amount"`
	Currency    string    `json:"currency"`
	Version     int       `json:"version"`
	Status      string    `json:"status"` // draft, active, revised
	CreatedBy   uuid.UUID `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// BudgetVersion represents a versioned budget history record.
type BudgetVersion struct {
	ID                uuid.UUID  `json:"id"`
	ProjectID         uuid.UUID  `json:"project_id"`
	VersionNumber     int        `json:"version_number"`
	PreviousTotal     float64    `json:"previous_total"`
	NewTotal          float64    `json:"new_total"`
	IncreaseAmount    float64    `json:"increase_amount"`
	CommittedAtChange float64    `json:"committed_at_change"`
	SpentAtChange     float64    `json:"spent_at_change"`
	RemainingAtChange float64    `json:"remaining_at_change"`
	ChangeReason      string     `json:"change_reason"`
	ApprovedBy        *uuid.UUID `json:"approved_by"`
	EffectiveDate     time.Time  `json:"effective_date"`
	CreatedAt         time.Time  `json:"created_at"`
}

// BudgetIncreaseRequest represents a request to increase the project budget.
type BudgetIncreaseRequest struct {
	ID                  uuid.UUID  `json:"id"`
	ProjectID           uuid.UUID  `json:"project_id"`
	RequestedAmount     float64    `json:"requested_amount"`
	Justification       string     `json:"justification"`
	SupportingDocuments []string   `json:"supporting_documents"`
	Status              string     `json:"status"` // pending, approved, rejected
	RequestedBy         uuid.UUID  `json:"requested_by"`
	ApprovedBy          *uuid.UUID `json:"approved_by"`
	ApprovedAt          *time.Time `json:"approved_at"`
	RejectedReason      *string    `json:"rejected_reason"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// CreateProjectBudgetRequest represents the input for creating a project budget.
type CreateProjectBudgetRequest struct {
	TotalAmount float64 `json:"total_amount" validate:"required,gt=0"`
	Currency    string  `json:"currency" validate:"required,len=3"`
	CreatedBy   uuid.UUID
}

// BudgetIncreaseRequestInput represents the input for submitting a budget increase request.
type BudgetIncreaseRequestInput struct {
	RequestedAmount     float64  `json:"requested_amount" validate:"required,gt=0"`
	Justification       string   `json:"justification" validate:"required,min=10,max=2000"`
	SupportingDocuments []string `json:"supporting_documents"`
	RequestedBy         uuid.UUID
}

// RejectBudgetIncreaseInput represents the input for rejecting a budget increase request.
type RejectBudgetIncreaseInput struct {
	Reason     string `json:"reason" validate:"required,min=10,max=1000"`
	RejectedBy uuid.UUID
}
