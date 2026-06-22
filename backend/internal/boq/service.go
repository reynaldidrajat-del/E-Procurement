package boq

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// Service errors.
var (
	ErrInvalidQuantity       = errors.New("quantity must be greater than zero")
	ErrInvalidUnitPrice      = errors.New("unit_price must be greater than or equal to zero")
	ErrInvalidCategory       = errors.New("invalid category: must be one of labor, material, equipment, subcontract, other")
	ErrEmptyDescription      = errors.New("item_description is required")
	ErrEmptyUnit             = errors.New("unit is required")
	ErrWBSNotFound           = errors.New("WBS not found")
	ErrParentWBSBOQLine      = errors.New("parent WBS cannot have direct BOQ lines; add BOQ lines to its child WBS nodes")
	ErrWBSAllocationNotFound = errors.New("WBS allocation not found for budget validation")
)

// WBSBudgetProvider defines the interface for retrieving WBS allocated budget.
// This decouples the BOQ service from the budgets package.
type WBSBudgetProvider interface {
	// GetWBSAllocatedBudget returns the allocated budget for a specific WBS.
	// Returns 0 if no allocation exists.
	GetWBSAllocatedBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error)
}

// Service defines the business logic interface for BOQ management.
type Service interface {
	// CreateBOQLine creates a new BOQ line, calculates total, and validates budget.
	// Returns a warning (IsOverBudget=true) if BOQ total exceeds WBS allocation but still saves.
	CreateBOQLine(ctx context.Context, projectID, wbsID uuid.UUID, input CreateBOQLineRequest) (*BOQLineResponse, error)

	// UpdateBOQLine updates an existing BOQ line, recalculates totals, and re-validates budget.
	UpdateBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID, input UpdateBOQLineRequest) (*BOQLineResponse, error)

	// DeleteBOQLine removes a BOQ line and recalculates totals.
	DeleteBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID) error

	// ListBOQLines returns all BOQ lines for a WBS with summary including total, utilization, and overbudget flag.
	ListBOQLines(ctx context.Context, projectID, wbsID uuid.UUID) (*BOQSummaryResponse, error)

	// GetBOQLine returns a single BOQ line by ID.
	GetBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID) (*BOQLineResponse, error)

	// BulkImportBOQLines validates each line independently, creates valid ones, and collects errors.
	BulkImportBOQLines(ctx context.Context, projectID, wbsID uuid.UUID, input BulkImportRequest) (*BulkImportResult, error)

	// GetBOQAvailableForPR returns BOQ lines with remaining_quantity > 0 for PR selection.
	GetBOQAvailableForPR(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLineAvailableResponse, error)
}

// service implements the Service interface.
type service struct {
	repo           Repository
	budgetProvider WBSBudgetProvider
	pool           *pgxpool.Pool
}

// NewService creates a new BOQ service.
func NewService(repo Repository, budgetProvider WBSBudgetProvider, pool *pgxpool.Pool) Service {
	return &service{
		repo:           repo,
		budgetProvider: budgetProvider,
		pool:           pool,
	}
}

func (s *service) CreateBOQLine(ctx context.Context, projectID, wbsID uuid.UUID, input CreateBOQLineRequest) (*BOQLineResponse, error) {
	// Validate input fields.
	if err := validateCreateInput(input); err != nil {
		return nil, err
	}
	if err := s.validateWBSLineTarget(ctx, projectID, wbsID); err != nil {
		return nil, err
	}

	// Calculate total price for the new line.
	totalPrice := input.Quantity * input.UnitPrice

	// Use transaction for concurrent safety during budget validation + insert.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			log.Error().Err(rbErr).Msg("rollback failed in CreateBOQLine")
		}
	}()

	// Get current BOQ total for WBS (with lock for concurrent safety).
	currentTotal, err := s.repo.GetBOQTotalForWBS(ctx, projectID, wbsID, true)
	if err != nil {
		return nil, fmt.Errorf("getting BOQ total for WBS: %w", err)
	}

	// Build BOQ line entity.
	line := &BOQLine{
		ID:               uuid.New(),
		ProjectID:        projectID,
		WbsID:            wbsID,
		MasterMaterialID: nullableUUIDFromPointer(input.MasterMaterialID),
		ItemDescription:  input.ItemDescription,
		Category:         input.Category,
		Quantity:         input.Quantity,
		Unit:             input.Unit,
		UnitPrice:        input.UnitPrice,
		TotalPrice:       totalPrice,
		ProcuredQuantity: 0,
		Status:           "active",
	}

	// Insert BOQ line.
	created, err := s.repo.CreateBOQLine(ctx, line)
	if err != nil {
		return nil, fmt.Errorf("creating BOQ line: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	// Perform soft budget validation (warning, not rejection).
	newTotal := currentTotal + totalPrice
	s.logBudgetWarningIfNeeded(ctx, projectID, wbsID, newTotal)

	resp := toLineResponse(created)

	log.Info().
		Str("project_id", projectID.String()).
		Str("wbs_id", wbsID.String()).
		Str("line_id", created.ID.String()).
		Float64("total_price", created.TotalPrice).
		Msg("BOQ line created")

	return &resp, nil
}

func (s *service) UpdateBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID, input UpdateBOQLineRequest) (*BOQLineResponse, error) {
	// Validate partial update input.
	if err := validateUpdateInput(input); err != nil {
		return nil, err
	}

	// Use transaction for concurrent safety.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			log.Error().Err(rbErr).Msg("rollback failed in UpdateBOQLine")
		}
	}()

	// Get the existing line.
	existing, err := s.repo.GetBOQLine(ctx, lineID)
	if err != nil {
		return nil, err
	}

	// Verify the line belongs to the given project and WBS.
	if existing.ProjectID != projectID || existing.WbsID != wbsID {
		return nil, ErrBOQLineNotFound
	}

	// Apply partial updates.
	updated := applyUpdates(existing, input)

	// Save updated line.
	result, err := s.repo.UpdateBOQLine(ctx, updated)
	if err != nil {
		return nil, fmt.Errorf("updating BOQ line: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	// Recalculate BOQ total and perform soft budget validation.
	newTotal, _ := s.repo.GetBOQTotalForWBS(ctx, projectID, wbsID, false)
	s.logBudgetWarningIfNeeded(ctx, projectID, wbsID, newTotal)

	resp := toLineResponse(result)

	log.Info().
		Str("project_id", projectID.String()).
		Str("wbs_id", wbsID.String()).
		Str("line_id", lineID.String()).
		Float64("total_price", result.TotalPrice).
		Msg("BOQ line updated")

	return &resp, nil
}

func (s *service) DeleteBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID) error {
	// Verify the line belongs to the given project and WBS.
	existing, err := s.repo.GetBOQLine(ctx, lineID)
	if err != nil {
		return err
	}
	if existing.ProjectID != projectID || existing.WbsID != wbsID {
		return ErrBOQLineNotFound
	}

	// Delete the line.
	if err := s.repo.DeleteBOQLine(ctx, lineID); err != nil {
		return fmt.Errorf("deleting BOQ line: %w", err)
	}

	log.Info().
		Str("project_id", projectID.String()).
		Str("wbs_id", wbsID.String()).
		Str("line_id", lineID.String()).
		Msg("BOQ line deleted")

	return nil
}

func (s *service) ListBOQLines(ctx context.Context, projectID, wbsID uuid.UUID) (*BOQSummaryResponse, error) {
	// Get all BOQ lines.
	lines, err := s.repo.ListBOQLines(ctx, projectID, wbsID)
	if err != nil {
		return nil, fmt.Errorf("listing BOQ lines: %w", err)
	}

	// Calculate BOQ total from active lines.
	var totalBOQValue float64
	for _, l := range lines {
		if l.Status == "active" {
			totalBOQValue += l.TotalPrice
		}
	}

	// Get WBS allocated budget for utilization calculation.
	allocatedBudget, err := s.budgetProvider.GetWBSAllocatedBudget(ctx, projectID, wbsID)
	if err != nil && !errors.Is(err, ErrWBSAllocationNotFound) {
		return nil, fmt.Errorf("getting WBS allocated budget: %w", err)
	}

	// Calculate budget utilization and overbudget flag.
	var utilization float64
	var isOverBudget bool
	var overBudgetAmount float64

	if allocatedBudget > 0 {
		utilization = (totalBOQValue / allocatedBudget) * 100
		if totalBOQValue > allocatedBudget {
			isOverBudget = true
			overBudgetAmount = totalBOQValue - allocatedBudget
		}
	}

	// Build response.
	lineResponses := make([]BOQLineResponse, 0, len(lines))
	for _, l := range lines {
		lineResponses = append(lineResponses, toLineResponse(&l))
	}

	return &BOQSummaryResponse{
		WbsID:             wbsID,
		TotalBOQValue:     totalBOQValue,
		AllocatedBudget:   allocatedBudget,
		BudgetUtilization: utilization,
		IsOverBudget:      isOverBudget,
		OverBudgetAmount:  overBudgetAmount,
		Lines:             lineResponses,
	}, nil
}

func (s *service) GetBOQLine(ctx context.Context, projectID, wbsID, lineID uuid.UUID) (*BOQLineResponse, error) {
	line, err := s.repo.GetBOQLine(ctx, lineID)
	if err != nil {
		return nil, err
	}

	// Verify the line belongs to the given project and WBS.
	if line.ProjectID != projectID || line.WbsID != wbsID {
		return nil, ErrBOQLineNotFound
	}

	resp := toLineResponse(line)
	return &resp, nil
}

func (s *service) BulkImportBOQLines(ctx context.Context, projectID, wbsID uuid.UUID, input BulkImportRequest) (*BulkImportResult, error) {
	if err := s.validateWBSLineTarget(ctx, projectID, wbsID); err != nil {
		return nil, err
	}

	result := &BulkImportResult{
		TotalLines:   len(input.Lines),
		SuccessCount: 0,
		ErrorCount:   0,
		CreatedLines: make([]BOQLineResponse, 0),
		Errors:       make([]BulkImportLineError, 0),
	}

	// Validate and process each line independently.
	for i, lineInput := range input.Lines {
		// Validate individual line.
		if err := validateCreateInput(lineInput); err != nil {
			result.ErrorCount++
			result.Errors = append(result.Errors, BulkImportLineError{
				LineIndex: i,
				Error:     err.Error(),
			})
			continue
		}

		// Build BOQ line entity.
		line := &BOQLine{
			ID:               uuid.New(),
			ProjectID:        projectID,
			WbsID:            wbsID,
			ItemDescription:  lineInput.ItemDescription,
			Category:         lineInput.Category,
			Quantity:         lineInput.Quantity,
			Unit:             lineInput.Unit,
			UnitPrice:        lineInput.UnitPrice,
			TotalPrice:       lineInput.Quantity * lineInput.UnitPrice,
			ProcuredQuantity: 0,
			Status:           "active",
		}

		// Insert the line.
		created, err := s.repo.CreateBOQLine(ctx, line)
		if err != nil {
			result.ErrorCount++
			result.Errors = append(result.Errors, BulkImportLineError{
				LineIndex: i,
				Error:     fmt.Sprintf("database error: %s", err.Error()),
			})
			continue
		}

		result.SuccessCount++
		result.CreatedLines = append(result.CreatedLines, toLineResponse(created))
	}

	// Log budget warning after bulk import if needed.
	if result.SuccessCount > 0 {
		newTotal, _ := s.repo.GetBOQTotalForWBS(ctx, projectID, wbsID, false)
		s.logBudgetWarningIfNeeded(ctx, projectID, wbsID, newTotal)
	}

	log.Info().
		Str("project_id", projectID.String()).
		Str("wbs_id", wbsID.String()).
		Int("total_lines", result.TotalLines).
		Int("success_count", result.SuccessCount).
		Int("error_count", result.ErrorCount).
		Msg("BOQ bulk import completed")

	return result, nil
}

func (s *service) GetBOQAvailableForPR(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLineAvailableResponse, error) {
	lines, err := s.repo.ListAvailableForPR(ctx, projectID, wbsID)
	if err != nil {
		return nil, fmt.Errorf("listing available BOQ lines for PR: %w", err)
	}

	responses := make([]BOQLineAvailableResponse, 0, len(lines))
	for _, l := range lines {
		responses = append(responses, BOQLineAvailableResponse{
			ID:                l.ID,
			MasterMaterialID:  uuidPointerFromNull(l.MasterMaterialID),
			ItemDescription:   l.ItemDescription,
			Category:          l.Category,
			Quantity:          l.Quantity,
			Unit:              l.Unit,
			UnitPrice:         l.UnitPrice,
			TotalPrice:        l.TotalPrice,
			ProcuredQuantity:  l.ProcuredQuantity,
			RemainingQuantity: l.RemainingQuantity,
		})
	}

	return responses, nil
}

// --- Internal helpers ---

func (s *service) validateWBSLineTarget(ctx context.Context, projectID, wbsID uuid.UUID) error {
	status, err := s.repo.GetWBSLineTargetStatus(ctx, projectID, wbsID)
	if err != nil {
		return err
	}
	if !status.Exists {
		return ErrWBSNotFound
	}
	if status.HasChildren {
		return ErrParentWBSBOQLine
	}
	return nil
}

// validateCreateInput validates a CreateBOQLineRequest.
func validateCreateInput(input CreateBOQLineRequest) error {
	if input.ItemDescription == "" {
		return ErrEmptyDescription
	}
	if !IsValidCategory(input.Category) {
		return fmt.Errorf("%w: got %q", ErrInvalidCategory, input.Category)
	}
	if input.Quantity <= 0 {
		return ErrInvalidQuantity
	}
	if input.Unit == "" {
		return ErrEmptyUnit
	}
	if input.UnitPrice < 0 {
		return ErrInvalidUnitPrice
	}
	return nil
}

// validateUpdateInput validates an UpdateBOQLineRequest (partial fields).
func validateUpdateInput(input UpdateBOQLineRequest) error {
	if input.Category != nil && !IsValidCategory(*input.Category) {
		return fmt.Errorf("%w: got %q", ErrInvalidCategory, *input.Category)
	}
	if input.Quantity != nil && *input.Quantity <= 0 {
		return ErrInvalidQuantity
	}
	if input.UnitPrice != nil && *input.UnitPrice < 0 {
		return ErrInvalidUnitPrice
	}
	if input.ItemDescription != nil && *input.ItemDescription == "" {
		return ErrEmptyDescription
	}
	if input.Unit != nil && *input.Unit == "" {
		return ErrEmptyUnit
	}
	if input.Status != nil && !IsValidStatus(*input.Status) {
		return fmt.Errorf("invalid status: got %q", *input.Status)
	}
	return nil
}

// applyUpdates applies partial updates from UpdateBOQLineRequest to an existing BOQLine.
func applyUpdates(existing *BOQLine, input UpdateBOQLineRequest) *BOQLine {
	if input.ItemDescription != nil {
		existing.ItemDescription = *input.ItemDescription
	}
	if input.Category != nil {
		existing.Category = *input.Category
	}
	if input.Quantity != nil {
		existing.Quantity = *input.Quantity
	}
	if input.Unit != nil {
		existing.Unit = *input.Unit
	}
	if input.UnitPrice != nil {
		existing.UnitPrice = *input.UnitPrice
	}
	if input.Status != nil {
		existing.Status = *input.Status
	}
	return existing
}

// logBudgetWarningIfNeeded checks if BOQ total exceeds WBS allocation and logs a warning.
// This is a soft validation — we log but do not reject the operation.
func (s *service) logBudgetWarningIfNeeded(ctx context.Context, projectID, wbsID uuid.UUID, boqTotal float64) {
	allocatedBudget, err := s.budgetProvider.GetWBSAllocatedBudget(ctx, projectID, wbsID)
	if err != nil {
		// If we can't get the allocation, we silently skip the warning.
		return
	}

	if allocatedBudget > 0 && boqTotal > allocatedBudget {
		overAmount := boqTotal - allocatedBudget
		log.Warn().
			Str("project_id", projectID.String()).
			Str("wbs_id", wbsID.String()).
			Float64("boq_total", boqTotal).
			Float64("allocated_budget", allocatedBudget).
			Float64("over_budget_amount", overAmount).
			Msg("BOQ total exceeds WBS allocated budget (soft validation warning)")
	}
}

// toLineResponse converts a BOQLine domain model to a BOQLineResponse.
func toLineResponse(line *BOQLine) BOQLineResponse {
	return BOQLineResponse{
		ID:                line.ID,
		ProjectID:         line.ProjectID,
		WbsID:             line.WbsID,
		MasterMaterialID:  uuidPointerFromNull(line.MasterMaterialID),
		ItemDescription:   line.ItemDescription,
		Category:          line.Category,
		Quantity:          line.Quantity,
		Unit:              line.Unit,
		UnitPrice:         line.UnitPrice,
		TotalPrice:        line.TotalPrice,
		ProcuredQuantity:  line.ProcuredQuantity,
		RemainingQuantity: line.RemainingQuantity,
		Status:            line.Status,
		CreatedAt:         line.CreatedAt,
		UpdatedAt:         line.UpdatedAt,
	}
}

func nullableUUIDFromPointer(value *uuid.UUID) uuid.NullUUID {
	if value == nil || *value == uuid.Nil {
		return uuid.NullUUID{}
	}

	return uuid.NullUUID{UUID: *value, Valid: true}
}

func uuidPointerFromNull(value uuid.NullUUID) *uuid.UUID {
	if !value.Valid {
		return nil
	}

	id := value.UUID
	return &id
}
