package budgetversion

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// Service errors for budget-version operations.
var (
	ErrInvalidTotalAmount        = errors.New("total_amount must be greater than zero")
	ErrInvalidCurrency           = errors.New("currency must be a 3-letter ISO code")
	ErrBudgetNotDraft            = errors.New("project budget is not in draft status")
	ErrIncreaseRequestNotPending = errors.New("increase request is not in pending status")
	ErrInvalidRejectReason       = errors.New("rejection reason must be at least 10 characters")
	ErrInvalidJustification      = errors.New("justification must be at least 10 characters")
	ErrInvalidRequestedAmount    = errors.New("requested amount must be greater than zero")
	ErrBudgetNotActive           = errors.New("project budget is not in active status")
)

// ProjectBudgetResponse is the response returned for project budget queries.
type ProjectBudgetResponse struct {
	ID                uuid.UUID `json:"id"`
	ProjectID         uuid.UUID `json:"project_id"`
	TotalAmount       float64   `json:"total_amount"`
	Currency          string    `json:"currency"`
	Version           int       `json:"version"`
	Status            string    `json:"status"`
	RemainingBudget   float64   `json:"remaining_budget"`
	TotalWBSAllocated float64   `json:"total_wbs_allocated"`
	CommittedAmount   float64   `json:"committed_amount"`
	SpentAmount       float64   `json:"spent_amount"`
	PendingPRAmount   float64   `json:"pending_pr_amount"`
	IsOverbudget      bool      `json:"is_overbudget"`
	OverbudgetAmount  float64   `json:"overbudget_amount"`
	CreatedBy         uuid.UUID `json:"created_by"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// BudgetTimelineEntry represents a single event in the budget timeline.
type BudgetTimelineEntry struct {
	EventType      string     `json:"event_type"`
	VersionNumber  int        `json:"version_number"`
	PreviousTotal  float64    `json:"previous_total"`
	NewTotal       float64    `json:"new_total"`
	IncreaseAmount float64    `json:"increase_amount"`
	Committed      float64    `json:"committed"`
	Spent          float64    `json:"spent"`
	Remaining      float64    `json:"remaining"`
	Reason         string     `json:"reason"`
	ApprovedBy     *uuid.UUID `json:"approved_by"`
	EventDate      time.Time  `json:"event_date"`
}

// BudgetTimelineResponse is the timeline view of all budget changes.
type BudgetTimelineResponse struct {
	ProjectID    uuid.UUID             `json:"project_id"`
	CurrentTotal float64               `json:"current_total"`
	Currency     string                `json:"currency"`
	Entries      []BudgetTimelineEntry `json:"entries"`
}

// Service defines the business logic interface for budget versioning.
type Service interface {
	GetProjectBudget(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetResponse, error)
	HasProjectBudget(ctx context.Context, projectID uuid.UUID) (bool, error)
	CreateProjectBudget(ctx context.Context, projectID uuid.UUID, input CreateProjectBudgetRequest) (*ProjectBudgetResponse, error)
	ActivateProjectBudget(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetResponse, error)
	RequestBudgetIncrease(ctx context.Context, projectID uuid.UUID, input BudgetIncreaseRequestInput) (*BudgetIncreaseRequest, error)
	ApproveBudgetIncrease(ctx context.Context, projectID, requestID uuid.UUID, approverID uuid.UUID) (*ProjectBudgetResponse, error)
	RejectBudgetIncrease(ctx context.Context, projectID, requestID uuid.UUID, input RejectBudgetIncreaseInput) error
	ListBudgetVersions(ctx context.Context, projectID uuid.UUID) ([]BudgetVersion, error)
	GetBudgetTimeline(ctx context.Context, projectID uuid.UUID) (*BudgetTimelineResponse, error)
	ListIncreaseRequests(ctx context.Context, projectID uuid.UUID) ([]BudgetIncreaseRequest, error)
}

// service implements the Service interface.
type service struct {
	repo Repository
	pool *pgxpool.Pool
}

// NewService creates a new budget-version service.
func NewService(repo Repository, pool *pgxpool.Pool) Service {
	return &service{repo: repo, pool: pool}
}

// GetProjectBudget returns the current active budget with calculated remaining budget.
// Remaining = TotalAmount - WBS budget lines.
func (s *service) GetProjectBudget(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetResponse, error) {
	budget, err := s.repo.GetProjectBudget(ctx, projectID, false)
	if err != nil {
		return nil, err
	}

	totalAllocated, err := s.getEffectiveTotalWBSAllocated(ctx, projectID)
	if err != nil {
		return nil, err
	}

	committed, spent, err := s.repo.GetWBSUsageSummary(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("getting WBS usage summary: %w", err)
	}

	pendingPR, err := s.repo.GetPendingPRTotal(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("getting pending PR total: %w", err)
	}

	remaining := budget.TotalAmount - totalAllocated

	// Overbudget detection: flag when committed + pending exceeds project budget total
	totalUsage := committed + pendingPR
	isOverbudget := totalUsage > budget.TotalAmount
	overbudgetAmount := 0.0
	if isOverbudget {
		overbudgetAmount = totalUsage - budget.TotalAmount
	}

	return &ProjectBudgetResponse{
		ID:                budget.ID,
		ProjectID:         budget.ProjectID,
		TotalAmount:       budget.TotalAmount,
		Currency:          budget.Currency,
		Version:           budget.Version,
		Status:            budget.Status,
		RemainingBudget:   remaining,
		TotalWBSAllocated: totalAllocated,
		CommittedAmount:   committed,
		SpentAmount:       spent,
		PendingPRAmount:   pendingPR,
		IsOverbudget:      isOverbudget,
		OverbudgetAmount:  overbudgetAmount,
		CreatedBy:         budget.CreatedBy,
		CreatedAt:         budget.CreatedAt,
		UpdatedAt:         budget.UpdatedAt,
	}, nil
}

// HasProjectBudget returns true when the project has an active top-level budget.
func (s *service) HasProjectBudget(ctx context.Context, projectID uuid.UUID) (bool, error) {
	budget, err := s.repo.GetProjectBudget(ctx, projectID, false)
	if err != nil {
		if errors.Is(err, ErrProjectBudgetNotFound) {
			return false, nil
		}
		return false, err
	}
	return budget.Status == "active" || budget.Status == "revised", nil
}

// CreateProjectBudget creates a new project budget in draft status with version=1.
// Validates: total_amount > 0, currency is 3-letter code, budget doesn't already exist.
func (s *service) CreateProjectBudget(ctx context.Context, projectID uuid.UUID, input CreateProjectBudgetRequest) (*ProjectBudgetResponse, error) {
	if input.TotalAmount <= 0 {
		return nil, ErrInvalidTotalAmount
	}

	if len(input.Currency) != 3 {
		return nil, ErrInvalidCurrency
	}

	// Check if budget already exists for this project
	existing, err := s.repo.GetProjectBudget(ctx, projectID, false)
	if err == nil && existing != nil {
		return nil, ErrProjectBudgetAlreadyExists
	}
	if err != nil && !errors.Is(err, ErrProjectBudgetNotFound) {
		return nil, err
	}

	budget := &ProjectBudget{
		ID:          uuid.New(),
		ProjectID:   projectID,
		TotalAmount: input.TotalAmount,
		Currency:    input.Currency,
		Version:     1,
		Status:      "draft",
		CreatedBy:   input.CreatedBy,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	created, err := s.repo.CreateProjectBudget(ctx, budget)
	if err != nil {
		return nil, err
	}

	log.Info().
		Str("project_id", projectID.String()).
		Float64("total_amount", input.TotalAmount).
		Str("currency", input.Currency).
		Msg("project budget created")

	return &ProjectBudgetResponse{
		ID:                created.ID,
		ProjectID:         created.ProjectID,
		TotalAmount:       created.TotalAmount,
		Currency:          created.Currency,
		Version:           created.Version,
		Status:            created.Status,
		RemainingBudget:   created.TotalAmount,
		TotalWBSAllocated: 0,
		CommittedAmount:   0,
		SpentAmount:       0,
		CreatedBy:         created.CreatedBy,
		CreatedAt:         created.CreatedAt,
		UpdatedAt:         created.UpdatedAt,
	}, nil
}

// ActivateProjectBudget transitions a budget from draft to active.
// Validates: budget exists and is in draft status.
func (s *service) ActivateProjectBudget(ctx context.Context, projectID uuid.UUID) (*ProjectBudgetResponse, error) {
	budget, err := s.repo.GetProjectBudget(ctx, projectID, false)
	if err != nil {
		return nil, err
	}

	if budget.Status != "draft" {
		return nil, ErrBudgetNotDraft
	}

	updated, err := s.repo.UpdateBudgetStatus(ctx, budget.ID, "active", budget.TotalAmount)
	if err != nil {
		return nil, err
	}

	// Create initial budget version record (version 1)
	_, versionErr := s.repo.CreateBudgetVersion(ctx, &BudgetVersion{
		ID:                uuid.New(),
		ProjectID:         projectID,
		VersionNumber:     1,
		PreviousTotal:     0,
		NewTotal:          updated.TotalAmount,
		IncreaseAmount:    updated.TotalAmount,
		CommittedAtChange: 0,
		SpentAtChange:     0,
		RemainingAtChange: updated.TotalAmount,
		ChangeReason:      "Initial budget activation",
		ApprovedBy:        nil,
		EffectiveDate:     time.Now(),
		CreatedAt:         time.Now(),
	})
	if versionErr != nil {
		log.Error().Err(versionErr).Msg("failed to create initial budget version")
	}

	log.Info().
		Str("project_id", projectID.String()).
		Msg("project budget activated")

	totalAllocated, _ := s.getEffectiveTotalWBSAllocated(ctx, projectID)
	committed, spent, _ := s.repo.GetWBSUsageSummary(ctx, projectID)

	return &ProjectBudgetResponse{
		ID:                updated.ID,
		ProjectID:         updated.ProjectID,
		TotalAmount:       updated.TotalAmount,
		Currency:          updated.Currency,
		Version:           updated.Version,
		Status:            updated.Status,
		RemainingBudget:   updated.TotalAmount - totalAllocated,
		TotalWBSAllocated: totalAllocated,
		CommittedAmount:   committed,
		SpentAmount:       spent,
		CreatedBy:         updated.CreatedBy,
		CreatedAt:         updated.CreatedAt,
		UpdatedAt:         updated.UpdatedAt,
	}, nil
}

// RequestBudgetIncrease creates a new pending budget increase request.
// Validates: requested_amount > 0, justification >= 10 chars.
func (s *service) RequestBudgetIncrease(ctx context.Context, projectID uuid.UUID, input BudgetIncreaseRequestInput) (*BudgetIncreaseRequest, error) {
	if input.RequestedAmount <= 0 {
		return nil, ErrInvalidRequestedAmount
	}

	if len(input.Justification) < 10 {
		return nil, ErrInvalidJustification
	}

	docs := input.SupportingDocuments
	if docs == nil {
		docs = []string{}
	}

	req := &BudgetIncreaseRequest{
		ID:                  uuid.New(),
		ProjectID:           projectID,
		RequestedAmount:     input.RequestedAmount,
		Justification:       input.Justification,
		SupportingDocuments: docs,
		Status:              "pending",
		RequestedBy:         input.RequestedBy,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}

	created, err := s.repo.CreateIncreaseRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	log.Info().
		Str("project_id", projectID.String()).
		Str("request_id", created.ID.String()).
		Float64("amount", input.RequestedAmount).
		Msg("budget increase request created")

	return created, nil
}

// ApproveBudgetIncrease approves a pending increase request:
// 1. Updates request status to approved
// 2. Increases the project budget total
// 3. Creates a new budget version with incremented version_number
// 4. Carries forward committed and spent amounts
func (s *service) ApproveBudgetIncrease(ctx context.Context, projectID, requestID uuid.UUID, approverID uuid.UUID) (*ProjectBudgetResponse, error) {
	req, err := s.repo.GetIncreaseRequest(ctx, requestID)
	if err != nil {
		return nil, err
	}

	if req.ProjectID != projectID {
		return nil, ErrIncreaseRequestNotFound
	}

	if req.Status != "pending" {
		return nil, ErrIncreaseRequestNotPending
	}

	budget, err := s.repo.GetProjectBudget(ctx, projectID, false)
	if err != nil {
		return nil, err
	}

	// Get current usage to carry forward
	committed, spent, err := s.repo.GetWBSUsageSummary(ctx, projectID)
	if err != nil {
		return nil, err
	}

	totalAllocated, err := s.getEffectiveTotalWBSAllocated(ctx, projectID)
	if err != nil {
		return nil, err
	}

	// Calculate new total
	previousTotal := budget.TotalAmount
	newTotal := previousTotal + req.RequestedAmount
	newVersion := budget.Version + 1

	// Update request status to approved
	now := time.Now()
	req.Status = "approved"
	req.ApprovedBy = &approverID
	req.ApprovedAt = &now
	_, err = s.repo.UpdateIncreaseRequest(ctx, req)
	if err != nil {
		return nil, err
	}

	// Update budget total and status to revised
	_, err = s.repo.UpdateBudgetStatus(ctx, budget.ID, "revised", newTotal)
	if err != nil {
		return nil, err
	}

	// Create new budget version with carried forward usage
	remaining := newTotal - totalAllocated
	_, err = s.repo.CreateBudgetVersion(ctx, &BudgetVersion{
		ID:                uuid.New(),
		ProjectID:         projectID,
		VersionNumber:     newVersion,
		PreviousTotal:     previousTotal,
		NewTotal:          newTotal,
		IncreaseAmount:    req.RequestedAmount,
		CommittedAtChange: committed,
		SpentAtChange:     spent,
		RemainingAtChange: remaining,
		ChangeReason:      req.Justification,
		ApprovedBy:        &approverID,
		EffectiveDate:     now,
		CreatedAt:         now,
	})
	if err != nil {
		return nil, err
	}

	log.Info().
		Str("project_id", projectID.String()).
		Str("request_id", requestID.String()).
		Float64("previous_total", previousTotal).
		Float64("new_total", newTotal).
		Int("new_version", newVersion).
		Msg("budget increase approved")

	return &ProjectBudgetResponse{
		ID:                budget.ID,
		ProjectID:         projectID,
		TotalAmount:       newTotal,
		Currency:          budget.Currency,
		Version:           newVersion,
		Status:            "revised",
		RemainingBudget:   remaining,
		TotalWBSAllocated: totalAllocated,
		CommittedAmount:   committed,
		SpentAmount:       spent,
		CreatedBy:         budget.CreatedBy,
		CreatedAt:         budget.CreatedAt,
		UpdatedAt:         now,
	}, nil
}

// RejectBudgetIncrease rejects a pending increase request with a reason.
// Validates: request is pending, reason >= 10 chars.
func (s *service) RejectBudgetIncrease(ctx context.Context, projectID, requestID uuid.UUID, input RejectBudgetIncreaseInput) error {
	if len(input.Reason) < 10 {
		return ErrInvalidRejectReason
	}

	req, err := s.repo.GetIncreaseRequest(ctx, requestID)
	if err != nil {
		return err
	}

	if req.ProjectID != projectID {
		return ErrIncreaseRequestNotFound
	}

	if req.Status != "pending" {
		return ErrIncreaseRequestNotPending
	}

	now := time.Now()
	req.Status = "rejected"
	req.RejectedReason = &input.Reason
	req.ApprovedBy = &input.RejectedBy
	req.ApprovedAt = &now
	_, err = s.repo.UpdateIncreaseRequest(ctx, req)
	if err != nil {
		return err
	}

	log.Info().
		Str("project_id", projectID.String()).
		Str("request_id", requestID.String()).
		Str("reason", input.Reason).
		Msg("budget increase rejected")

	return nil
}

// ListBudgetVersions returns all budget version history for a project.
func (s *service) ListBudgetVersions(ctx context.Context, projectID uuid.UUID) ([]BudgetVersion, error) {
	versions, err := s.repo.ListBudgetVersions(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if versions == nil {
		return []BudgetVersion{}, nil
	}
	return versions, nil
}

// GetBudgetTimeline returns the full budget timeline including creation event and all version changes.
func (s *service) GetBudgetTimeline(ctx context.Context, projectID uuid.UUID) (*BudgetTimelineResponse, error) {
	budget, err := s.repo.GetProjectBudget(ctx, projectID, false)
	if err != nil {
		return nil, err
	}

	versions, err := s.repo.ListBudgetVersions(ctx, projectID)
	if err != nil {
		return nil, err
	}

	entries := make([]BudgetTimelineEntry, 0, len(versions)+1)

	// Add the initial creation event
	entries = append(entries, BudgetTimelineEntry{
		EventType:      "created",
		VersionNumber:  1,
		PreviousTotal:  0,
		NewTotal:       budget.TotalAmount,
		IncreaseAmount: budget.TotalAmount,
		Committed:      0,
		Spent:          0,
		Remaining:      budget.TotalAmount,
		Reason:         "Budget created",
		ApprovedBy:     nil,
		EventDate:      budget.CreatedAt,
	})

	// Add version change events (skip version 1 since it is the creation event above)
	for _, v := range versions {
		if v.VersionNumber <= 1 {
			continue
		}
		entries = append(entries, BudgetTimelineEntry{
			EventType:      "increase_approved",
			VersionNumber:  v.VersionNumber,
			PreviousTotal:  v.PreviousTotal,
			NewTotal:       v.NewTotal,
			IncreaseAmount: v.IncreaseAmount,
			Committed:      v.CommittedAtChange,
			Spent:          v.SpentAtChange,
			Remaining:      v.RemainingAtChange,
			Reason:         v.ChangeReason,
			ApprovedBy:     v.ApprovedBy,
			EventDate:      v.EffectiveDate,
		})
	}

	return &BudgetTimelineResponse{
		ProjectID:    projectID,
		CurrentTotal: budget.TotalAmount,
		Currency:     budget.Currency,
		Entries:      entries,
	}, nil
}

// ListIncreaseRequests returns all budget increase requests for a project.
func (s *service) ListIncreaseRequests(ctx context.Context, projectID uuid.UUID) ([]BudgetIncreaseRequest, error) {
	requests, err := s.repo.ListIncreaseRequests(ctx, projectID)
	if err != nil {
		return nil, err
	}
	if requests == nil {
		return []BudgetIncreaseRequest{}, nil
	}
	return requests, nil
}

func (s *service) getEffectiveTotalWBSAllocated(ctx context.Context, projectID uuid.UUID) (float64, error) {
	if s.pool == nil {
		return s.repo.GetTotalWBSAllocations(ctx, projectID)
	}

	query := `
		WITH budget_line_totals AS (
			SELECT
				wbs_id,
				COUNT(*) AS line_count,
				COALESCE(SUM(approved_budget), 0) AS allocated_budget
			FROM budget_lines
			WHERE project_id = $1
			  AND is_unbudgeted IS NOT TRUE
			GROUP BY wbs_id
		),
		boq_totals AS (
			SELECT
				wbs_id,
				COUNT(*) AS line_count,
				COALESCE(SUM(total_price), 0) AS boq_total
			FROM boq_lines
			WHERE project_id = $1
			  AND status = 'active'
			GROUP BY wbs_id
		)
		SELECT COALESCE(SUM(
			CASE
				WHEN boq_totals.line_count > 0 THEN boq_totals.boq_total
				ELSE COALESCE(budget_line_totals.allocated_budget, 0)
			END
		), 0)
		FROM wbs
		LEFT JOIN budget_line_totals ON budget_line_totals.wbs_id = wbs.id
		LEFT JOIN boq_totals ON boq_totals.wbs_id = wbs.id
		WHERE wbs.project_id = $1`

	var total float64
	if err := s.pool.QueryRow(ctx, query, projectID).Scan(&total); err != nil {
		return 0, fmt.Errorf("getting effective WBS allocations: %w", err)
	}

	return total, nil
}
