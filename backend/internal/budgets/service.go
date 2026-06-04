package budgets

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Common errors for the budgets service.
var (
	ErrProjectNotFound                  = errors.New("project not found")
	ErrWBSNotFound                      = errors.New("WBS not found")
	ErrCostCodeNotFound                 = errors.New("cost code not found")
	ErrBudgetLineNotFound               = errors.New("budget line not found")
	ErrBudgetLineLocked                 = errors.New("budget line is locked; submit a revision through approval workflow")
	ErrBudgetLineNotLocked              = errors.New("budget line is not locked")
	ErrBudgetAlreadyLocked              = errors.New("budget is already locked")
	ErrNoBudgetLines                    = errors.New("no budget lines found for this project")
	ErrWBSProjectMismatch               = errors.New("WBS does not belong to this project")
	ErrCostCodeProjectMismatch          = errors.New("cost code does not belong to this project")
	ErrDuplicateBudgetLine              = errors.New("budget line already exists for this project/WBS/cost code combination")
	ErrApprovalMatrixNotFound           = errors.New("no approval matrix configured for budget revision")
	ErrInvalidBudgetLineType            = errors.New("budget line cannot be both contingency and unbudgeted")
	ErrUnbudgetedHasBudget              = errors.New("unbudgeted lines must keep original, approved, and revised budget at zero")
	ErrBudgetTransferNotFound           = errors.New("budget transfer not found")
	ErrBudgetTransferNotSubmitted       = errors.New("budget transfer must be submitted before approval")
	ErrBudgetTransferInvalidLine        = errors.New("budget transfer line is invalid")
	ErrBudgetTransferInsufficientSource = errors.New("source budget line does not have enough available budget")
)

// BudgetUploadLine represents a single line in a budget upload request.
type BudgetUploadLine struct {
	WBSCode           string  `json:"wbs_code" validate:"required"`
	CostCodeCode      string  `json:"cost_code_code" validate:"required"`
	OriginalBudget    float64 `json:"original_budget" validate:"gte=0"`
	ApprovedBudget    float64 `json:"approved_budget" validate:"gte=0"`
	RevisedBudget     float64 `json:"revised_budget" validate:"gte=0"`
	ForecastFinalCost float64 `json:"forecast_final_cost" validate:"gte=0"`
}

// BudgetUploadRequest represents the bulk budget upload request.
type BudgetUploadRequest struct {
	Lines []BudgetUploadLine `json:"lines" validate:"required,min=1,dive"`
}

// CreateBudgetLineRequest represents a manually created budget line.
type CreateBudgetLineRequest struct {
	WBSID             string  `json:"wbs_id" validate:"required,uuid"`
	CostCodeID        string  `json:"cost_code_id" validate:"required,uuid"`
	OriginalBudget    float64 `json:"original_budget" validate:"gte=0"`
	ApprovedBudget    float64 `json:"approved_budget" validate:"gte=0"`
	RevisedBudget     float64 `json:"revised_budget" validate:"gte=0"`
	ForecastFinalCost float64 `json:"forecast_final_cost" validate:"gte=0"`
	IsContingency     bool    `json:"is_contingency"`
	IsUnbudgeted      bool    `json:"is_unbudgeted"`
	Notes             string  `json:"notes,omitempty" validate:"max=1000"`
}

// BudgetUploadResult represents the result of a budget upload operation.
type BudgetUploadResult struct {
	TotalLines   int                  `json:"total_lines"`
	SuccessCount int                  `json:"success_count"`
	ErrorCount   int                  `json:"error_count"`
	CreatedLines []BudgetLineResponse `json:"created_lines"`
	Errors       []BudgetUploadError  `json:"errors,omitempty"`
}

// BudgetUploadError represents an error for a specific line in the upload.
type BudgetUploadError struct {
	LineNumber int    `json:"line_number"`
	WBSCode    string `json:"wbs_code"`
	CostCode   string `json:"cost_code"`
	Error      string `json:"error"`
}

// BudgetLineResponse represents the API response for a budget line.
type BudgetLineResponse struct {
	ID                uuid.UUID `json:"id"`
	ProjectID         uuid.UUID `json:"project_id"`
	WbsID             uuid.UUID `json:"wbs_id"`
	CostCodeID        uuid.UUID `json:"cost_code_id"`
	WBSCode           string    `json:"wbs_code,omitempty"`
	CostCodeCode      string    `json:"cost_code_code,omitempty"`
	OriginalBudget    float64   `json:"original_budget"`
	ApprovedBudget    float64   `json:"approved_budget"`
	RevisedBudget     float64   `json:"revised_budget"`
	CommittedCost     float64   `json:"committed_cost"`
	ActualCost        float64   `json:"actual_cost"`
	ForecastFinalCost float64   `json:"forecast_final_cost"`
	AvailableBudget   float64   `json:"available_budget"`
	ForecastVariance  float64   `json:"forecast_variance"`
	IsContingency     bool      `json:"is_contingency"`
	IsUnbudgeted      bool      `json:"is_unbudgeted"`
	Notes             *string   `json:"notes,omitempty"`
	IsLocked          bool      `json:"is_locked"`
	LockedAt          *string   `json:"locked_at,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// BudgetSummaryResponse represents the budget summary for a project.
type BudgetSummaryResponse struct {
	ProjectID               uuid.UUID            `json:"project_id"`
	TotalOriginalBudget     float64              `json:"total_original_budget"`
	TotalApprovedBudget     float64              `json:"total_approved_budget"`
	TotalRevisedBudget      float64              `json:"total_revised_budget"`
	TotalCommittedCost      float64              `json:"total_committed_cost"`
	TotalActualCost         float64              `json:"total_actual_cost"`
	TotalForecastFinalCost  float64              `json:"total_forecast_final_cost"`
	TotalAvailableBudget    float64              `json:"total_available_budget"`
	TotalForecastVariance   float64              `json:"total_forecast_variance"`
	TotalUnbudgetedExposure float64              `json:"total_unbudgeted_exposure"`
	TotalContingencyBudget  float64              `json:"total_contingency_budget"`
	BudgetUtilization       float64              `json:"budget_utilization"`
	LineCount               int                  `json:"line_count"`
	LockedCount             int                  `json:"locked_count"`
	UnbudgetedCount         int                  `json:"unbudgeted_count"`
	Lines                   []BudgetLineResponse `json:"lines"`
}

// BudgetLockRequest represents the request to lock budget lines.
type BudgetLockRequest struct {
	BudgetLineIDs []string `json:"budget_line_ids,omitempty"`
	LockAll       bool     `json:"lock_all"`
}

// BudgetRevisionRequest represents a budget revision request.
type BudgetRevisionRequest struct {
	BudgetLineID      string  `json:"budget_line_id" validate:"required,uuid"`
	RevisedBudget     float64 `json:"revised_budget" validate:"gte=0"`
	ForecastFinalCost float64 `json:"forecast_final_cost" validate:"gte=0"`
	Reason            string  `json:"reason" validate:"required,min=10,max=1000"`
	RequestedBy       uuid.UUID
}

// BudgetTransferLineRequest represents one transfer movement.
type BudgetTransferLineRequest struct {
	FromBudgetLineID string  `json:"from_budget_line_id" validate:"required,uuid"`
	ToBudgetLineID   string  `json:"to_budget_line_id" validate:"required,uuid"`
	Amount           float64 `json:"amount" validate:"gt=0"`
	Notes            string  `json:"notes,omitempty" validate:"max=500"`
}

// CreateBudgetTransferRequest represents a budget transfer request.
type CreateBudgetTransferRequest struct {
	Description string                      `json:"description" validate:"required,min=3,max=200"`
	Reason      string                      `json:"reason" validate:"required,min=10,max=1000"`
	Items       []BudgetTransferLineRequest `json:"items" validate:"required,min=1,dive"`
	RequestedBy uuid.UUID
}

// RejectBudgetTransferRequest represents a transfer rejection.
type RejectBudgetTransferRequest struct {
	Reason     string `json:"reason" validate:"required,min=10,max=1000"`
	RejectedBy uuid.UUID
}

// BudgetTransferItemResponse represents one transfer item in an API response.
type BudgetTransferItemResponse struct {
	ID                  uuid.UUID `json:"id"`
	TransferID          uuid.UUID `json:"transfer_id"`
	FromBudgetLineID    uuid.UUID `json:"from_budget_line_id"`
	ToBudgetLineID      uuid.UUID `json:"to_budget_line_id"`
	FromBudgetLineLabel string    `json:"from_budget_line_label"`
	ToBudgetLineLabel   string    `json:"to_budget_line_label"`
	Amount              float64   `json:"amount"`
	Notes               *string   `json:"notes,omitempty"`
	CreatedAt           time.Time `json:"created_at"`
}

// BudgetTransferResponse represents a budget transfer with audit metadata.
type BudgetTransferResponse struct {
	ID             uuid.UUID                    `json:"id"`
	ProjectID      uuid.UUID                    `json:"project_id"`
	TransferNumber string                       `json:"transfer_number"`
	Description    string                       `json:"description"`
	Reason         string                       `json:"reason"`
	Status         string                       `json:"status"`
	TotalAmount    float64                      `json:"total_amount"`
	RequestedBy    uuid.UUID                    `json:"requested_by"`
	ApprovedBy     *uuid.UUID                   `json:"approved_by,omitempty"`
	ApprovedAt     *string                      `json:"approved_at,omitempty"`
	RejectedReason *string                      `json:"rejected_reason,omitempty"`
	Items          []BudgetTransferItemResponse `json:"items"`
	CreatedAt      time.Time                    `json:"created_at"`
	UpdatedAt      time.Time                    `json:"updated_at"`
}

// Service defines the business logic interface for budget management.
type Service interface {
	UploadBudget(ctx context.Context, projectID uuid.UUID, input BudgetUploadRequest) (*BudgetUploadResult, error)
	CreateBudgetLine(ctx context.Context, projectID uuid.UUID, input CreateBudgetLineRequest) (*BudgetLineResponse, error)
	LockBudget(ctx context.Context, projectID uuid.UUID, input BudgetLockRequest) (int, error)
	GetBudgetSummary(ctx context.Context, projectID uuid.UUID) (*BudgetSummaryResponse, error)
	RequestBudgetRevision(ctx context.Context, projectID uuid.UUID, input BudgetRevisionRequest) (*db.ApprovalRequest, error)
	ListBudgetTransfers(ctx context.Context, projectID uuid.UUID) ([]BudgetTransferResponse, error)
	CreateBudgetTransfer(ctx context.Context, projectID uuid.UUID, input CreateBudgetTransferRequest) (*BudgetTransferResponse, error)
	ApproveBudgetTransfer(ctx context.Context, projectID, transferID, approvedBy uuid.UUID) (*BudgetTransferResponse, error)
	RejectBudgetTransfer(ctx context.Context, projectID, transferID uuid.UUID, input RejectBudgetTransferRequest) (*BudgetTransferResponse, error)
}

// service implements Service.
type service struct {
	repo Repository
}

// NewService creates a new budget service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) UploadBudget(ctx context.Context, projectID uuid.UUID, input BudgetUploadRequest) (*BudgetUploadResult, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	// Build lookup maps for WBS and cost codes
	wbsList, err := s.repo.ListWBSByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing WBS: %w", err)
	}
	wbsMap := make(map[string]db.Wb)
	for _, w := range wbsList {
		wbsMap[w.Code] = w
	}

	costCodesList, err := s.repo.ListCostCodesByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing cost codes: %w", err)
	}
	costCodeMap := make(map[string]db.CostCode)
	for _, cc := range costCodesList {
		costCodeMap[cc.Code] = cc
	}

	result := &BudgetUploadResult{
		TotalLines:   len(input.Lines),
		CreatedLines: make([]BudgetLineResponse, 0),
		Errors:       make([]BudgetUploadError, 0),
	}

	// Process each line
	for i, line := range input.Lines {
		lineNum := i + 1

		// Validate WBS reference
		wbs, wbsOK := wbsMap[line.WBSCode]
		if !wbsOK {
			result.Errors = append(result.Errors, BudgetUploadError{
				LineNumber: lineNum,
				WBSCode:    line.WBSCode,
				CostCode:   line.CostCodeCode,
				Error:      fmt.Sprintf("WBS code '%s' not found in project", line.WBSCode),
			})
			result.ErrorCount++
			continue
		}

		// Validate cost code reference
		costCode, ccOK := costCodeMap[line.CostCodeCode]
		if !ccOK {
			result.Errors = append(result.Errors, BudgetUploadError{
				LineNumber: lineNum,
				WBSCode:    line.WBSCode,
				CostCode:   line.CostCodeCode,
				Error:      fmt.Sprintf("cost code '%s' not found in project", line.CostCodeCode),
			})
			result.ErrorCount++
			continue
		}

		// Check if budget line already exists for this combination
		_, err := s.repo.GetBudgetLineByKeys(ctx, db.GetBudgetLineByKeysParams{
			ProjectID:  projectID,
			WbsID:      wbs.ID,
			CostCodeID: costCode.ID,
		})
		if err == nil {
			// Budget line already exists - skip with error
			result.Errors = append(result.Errors, BudgetUploadError{
				LineNumber: lineNum,
				WBSCode:    line.WBSCode,
				CostCode:   line.CostCodeCode,
				Error:      "budget line already exists for this WBS/cost code combination",
			})
			result.ErrorCount++
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			result.Errors = append(result.Errors, BudgetUploadError{
				LineNumber: lineNum,
				WBSCode:    line.WBSCode,
				CostCode:   line.CostCodeCode,
				Error:      fmt.Sprintf("database error: %v", err),
			})
			result.ErrorCount++
			continue
		}

		// Create budget line
		budgetLine, err := s.repo.CreateBudgetLine(ctx, db.CreateBudgetLineParams{
			ProjectID:         projectID,
			WbsID:             wbs.ID,
			CostCodeID:        costCode.ID,
			OriginalBudget:    float64ToNumeric(line.OriginalBudget),
			ApprovedBudget:    float64ToNumeric(line.ApprovedBudget),
			RevisedBudget:     float64ToNumeric(line.RevisedBudget),
			CommittedCost:     float64ToNumeric(0),
			ActualCost:        float64ToNumeric(0),
			ForecastFinalCost: float64ToNumeric(line.ForecastFinalCost),
		})
		if err != nil {
			log.Error().Err(err).Int("line", lineNum).Msg("failed to create budget line")
			result.Errors = append(result.Errors, BudgetUploadError{
				LineNumber: lineNum,
				WBSCode:    line.WBSCode,
				CostCode:   line.CostCodeCode,
				Error:      fmt.Sprintf("failed to create budget line: %v", err),
			})
			result.ErrorCount++
			continue
		}

		result.CreatedLines = append(result.CreatedLines, toBudgetLineResponse(budgetLine, line.WBSCode, line.CostCodeCode))
		result.SuccessCount++
	}

	log.Info().
		Str("project_id", projectID.String()).
		Int("total", result.TotalLines).
		Int("success", result.SuccessCount).
		Int("errors", result.ErrorCount).
		Msg("budget upload completed")

	return result, nil
}

func (s *service) CreateBudgetLine(ctx context.Context, projectID uuid.UUID, input CreateBudgetLineRequest) (*BudgetLineResponse, error) {
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	if input.IsContingency && input.IsUnbudgeted {
		return nil, ErrInvalidBudgetLineType
	}

	if input.IsUnbudgeted && (input.OriginalBudget > 0 || input.ApprovedBudget > 0 || input.RevisedBudget > 0) {
		return nil, ErrUnbudgetedHasBudget
	}

	wbsID, err := uuid.Parse(input.WBSID)
	if err != nil {
		return nil, fmt.Errorf("invalid WBS ID: %w", err)
	}
	costCodeID, err := uuid.Parse(input.CostCodeID)
	if err != nil {
		return nil, fmt.Errorf("invalid cost code ID: %w", err)
	}

	wbs, err := s.repo.GetWBSByID(ctx, wbsID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWBSNotFound
		}
		return nil, fmt.Errorf("getting WBS: %w", err)
	}
	if wbs.ProjectID != projectID {
		return nil, ErrWBSProjectMismatch
	}

	costCode, err := s.repo.GetCostCodeByID(ctx, costCodeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCostCodeNotFound
		}
		return nil, fmt.Errorf("getting cost code: %w", err)
	}
	if costCode.ProjectID != projectID {
		return nil, ErrCostCodeProjectMismatch
	}

	_, err = s.repo.GetBudgetLineByKeys(ctx, db.GetBudgetLineByKeysParams{
		ProjectID:  projectID,
		WbsID:      wbsID,
		CostCodeID: costCodeID,
	})
	if err == nil {
		return nil, ErrDuplicateBudgetLine
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("checking duplicate budget line: %w", err)
	}

	line, err := s.repo.CreateBudgetLineWithFlags(ctx, db.CreateBudgetLineWithFlagsParams{
		ProjectID:         projectID,
		WbsID:             wbsID,
		CostCodeID:        costCodeID,
		OriginalBudget:    float64ToNumeric(input.OriginalBudget),
		ApprovedBudget:    float64ToNumeric(input.ApprovedBudget),
		RevisedBudget:     float64ToNumeric(input.RevisedBudget),
		CommittedCost:     float64ToNumeric(0),
		ActualCost:        float64ToNumeric(0),
		ForecastFinalCost: float64ToNumeric(input.ForecastFinalCost),
		IsContingency:     input.IsContingency,
		IsUnbudgeted:      input.IsUnbudgeted,
		Notes:             textToPgtype(input.Notes),
	})
	if err != nil {
		return nil, fmt.Errorf("creating budget line: %w", err)
	}

	resp := toBudgetLineResponse(line, wbs.Code, costCode.Code)
	return &resp, nil
}

func (s *service) LockBudget(ctx context.Context, projectID uuid.UUID, input BudgetLockRequest) (int, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrProjectNotFound
		}
		return 0, fmt.Errorf("getting project: %w", err)
	}

	var linesToLock []db.BudgetLine

	if input.LockAll {
		// Lock all budget lines for the project
		lines, err := s.repo.ListBudgetLinesByProject(ctx, projectID)
		if err != nil {
			return 0, fmt.Errorf("listing budget lines: %w", err)
		}
		if len(lines) == 0 {
			return 0, ErrNoBudgetLines
		}
		linesToLock = lines
	} else {
		// Lock specific budget lines
		for _, idStr := range input.BudgetLineIDs {
			id, err := uuid.Parse(idStr)
			if err != nil {
				return 0, fmt.Errorf("invalid budget line ID '%s': %w", idStr, err)
			}
			line, err := s.repo.GetBudgetLineByID(ctx, id)
			if err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return 0, fmt.Errorf("budget line '%s' not found", idStr)
				}
				return 0, fmt.Errorf("getting budget line: %w", err)
			}
			if line.ProjectID != projectID {
				return 0, fmt.Errorf("budget line '%s' does not belong to this project", idStr)
			}
			linesToLock = append(linesToLock, line)
		}
	}

	lockedCount := 0
	for _, line := range linesToLock {
		if line.IsLocked {
			continue // Already locked, skip
		}
		if err := s.repo.LockBudgetLine(ctx, line.ID); err != nil {
			log.Error().Err(err).Str("budget_line_id", line.ID.String()).Msg("failed to lock budget line")
			continue
		}
		lockedCount++
	}

	log.Info().
		Str("project_id", projectID.String()).
		Int("locked_count", lockedCount).
		Msg("budget lines locked")

	return lockedCount, nil
}

func (s *service) GetBudgetSummary(ctx context.Context, projectID uuid.UUID) (*BudgetSummaryResponse, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	// Get all budget lines
	lines, err := s.repo.ListBudgetLinesByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing budget lines: %w", err)
	}

	// Build WBS and cost code lookup maps for display
	wbsList, err := s.repo.ListWBSByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing WBS: %w", err)
	}
	wbsMap := make(map[uuid.UUID]string)
	for _, w := range wbsList {
		wbsMap[w.ID] = w.Code
	}

	costCodesList, err := s.repo.ListCostCodesByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing cost codes: %w", err)
	}
	costCodeMap := make(map[uuid.UUID]string)
	for _, cc := range costCodesList {
		costCodeMap[cc.ID] = cc.Code
	}

	summary := &BudgetSummaryResponse{
		ProjectID: projectID,
		LineCount: len(lines),
		Lines:     make([]BudgetLineResponse, 0, len(lines)),
	}

	for _, line := range lines {
		resp := toBudgetLineResponse(line, wbsMap[line.WbsID], costCodeMap[line.CostCodeID])
		summary.Lines = append(summary.Lines, resp)

		summary.TotalOriginalBudget += resp.OriginalBudget
		summary.TotalApprovedBudget += resp.ApprovedBudget
		summary.TotalRevisedBudget += resp.RevisedBudget
		summary.TotalCommittedCost += resp.CommittedCost
		summary.TotalActualCost += resp.ActualCost
		summary.TotalForecastFinalCost += resp.ForecastFinalCost
		summary.TotalAvailableBudget += resp.AvailableBudget
		summary.TotalForecastVariance += resp.ForecastVariance

		if resp.IsContingency {
			summary.TotalContingencyBudget += resp.ApprovedBudget
		}
		if resp.IsUnbudgeted {
			summary.TotalUnbudgetedExposure += resp.ForecastFinalCost
			summary.UnbudgetedCount++
		}

		if line.IsLocked {
			summary.LockedCount++
		}
	}

	if summary.TotalApprovedBudget > 0 {
		summary.BudgetUtilization = (summary.TotalCommittedCost + summary.TotalActualCost) / summary.TotalApprovedBudget * 100
	}

	return summary, nil
}

func (s *service) RequestBudgetRevision(ctx context.Context, projectID uuid.UUID, input BudgetRevisionRequest) (*db.ApprovalRequest, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	// Parse budget line ID
	budgetLineID, err := uuid.Parse(input.BudgetLineID)
	if err != nil {
		return nil, fmt.Errorf("invalid budget line ID: %w", err)
	}

	// Get budget line and verify it's locked
	budgetLine, err := s.repo.GetBudgetLineByID(ctx, budgetLineID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBudgetLineNotFound
		}
		return nil, fmt.Errorf("getting budget line: %w", err)
	}

	if budgetLine.ProjectID != projectID {
		return nil, ErrBudgetLineNotFound
	}

	if !budgetLine.IsLocked {
		return nil, ErrBudgetLineNotLocked
	}

	// Find approval matrix for budget revision
	matrix, err := s.repo.FindApprovalMatrix(ctx, db.FindApprovalMatrixParams{
		ObjectType:       "budget_revision",
		MinValue:         float64ToNumeric(input.RevisedBudget),
		RiskLevel:        pgtype.Text{Valid: false},
		ProcurementRoute: pgtype.Text{Valid: false},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrApprovalMatrixNotFound
		}
		return nil, fmt.Errorf("finding approval matrix: %w", err)
	}

	// Create approval request
	approvalReq, err := s.repo.CreateApprovalRequest(ctx, db.CreateApprovalRequestParams{
		ObjectType:  "budget_revision",
		ObjectID:    budgetLineID,
		MatrixID:    matrix.ID,
		Status:      "submitted",
		SubmittedBy: input.RequestedBy,
	})
	if err != nil {
		return nil, fmt.Errorf("creating approval request: %w", err)
	}

	// Create approval steps from matrix
	steps, err := s.repo.ListApprovalMatrixSteps(ctx, matrix.ID)
	if err != nil {
		return nil, fmt.Errorf("listing approval matrix steps: %w", err)
	}

	for _, step := range steps {
		slaDeadline := time.Now().Add(time.Duration(step.SlaHours) * time.Hour)
		_, err := s.repo.CreateApprovalStep(ctx, db.CreateApprovalStepParams{
			RequestID:      approvalReq.ID,
			StepOrder:      step.StepOrder,
			ApproverRoleID: step.ApproverRoleID,
			ApproverID:     pgtype.UUID{Valid: false},
			SlaDeadline:    slaDeadline,
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create approval step")
		}
	}

	log.Info().
		Str("project_id", projectID.String()).
		Str("budget_line_id", budgetLineID.String()).
		Str("approval_request_id", approvalReq.ID.String()).
		Msg("budget revision request submitted")

	return &approvalReq, nil
}

func (s *service) ListBudgetTransfers(ctx context.Context, projectID uuid.UUID) ([]BudgetTransferResponse, error) {
	if err := s.ensureProjectExists(ctx, projectID); err != nil {
		return nil, err
	}

	transfers, err := s.repo.ListBudgetTransfersByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing budget transfers: %w", err)
	}

	labelMap, err := s.buildBudgetLineLabelMap(ctx, projectID)
	if err != nil {
		return nil, err
	}

	responses := make([]BudgetTransferResponse, 0, len(transfers))
	for _, transfer := range transfers {
		items, err := s.repo.ListBudgetTransferItemsByTransfer(ctx, transfer.ID)
		if err != nil {
			return nil, fmt.Errorf("listing budget transfer items: %w", err)
		}
		responses = append(responses, toBudgetTransferResponse(transfer, items, labelMap))
	}

	return responses, nil
}

func (s *service) CreateBudgetTransfer(ctx context.Context, projectID uuid.UUID, input CreateBudgetTransferRequest) (*BudgetTransferResponse, error) {
	if err := s.ensureProjectExists(ctx, projectID); err != nil {
		return nil, err
	}

	labelMap, linesByID, err := s.buildBudgetLineContext(ctx, projectID)
	if err != nil {
		return nil, err
	}

	totalAmount := 0.0
	drafts := make([]BudgetTransferItemDraft, 0, len(input.Items))
	for _, item := range input.Items {
		fromID, err := uuid.Parse(item.FromBudgetLineID)
		if err != nil {
			return nil, fmt.Errorf("invalid source budget line ID: %w", err)
		}
		toID, err := uuid.Parse(item.ToBudgetLineID)
		if err != nil {
			return nil, fmt.Errorf("invalid destination budget line ID: %w", err)
		}
		if fromID == toID {
			return nil, ErrBudgetTransferInvalidLine
		}

		source, sourceOK := linesByID[fromID]
		destination, destinationOK := linesByID[toID]
		if !sourceOK || !destinationOK {
			return nil, ErrBudgetLineNotFound
		}
		if source.ProjectID != projectID || destination.ProjectID != projectID {
			return nil, ErrBudgetLineNotFound
		}

		available := numericToFloat64(source.ApprovedBudget) - numericToFloat64(source.CommittedCost)
		if item.Amount > available {
			return nil, ErrBudgetTransferInsufficientSource
		}

		totalAmount += item.Amount
		drafts = append(drafts, BudgetTransferItemDraft{
			FromBudgetLineID: fromID,
			ToBudgetLineID:   toID,
			Amount:           float64ToNumeric(item.Amount),
			Notes:            textToPgtype(item.Notes),
		})
	}

	transfer, items, err := s.repo.CreateBudgetTransferWithItems(ctx, db.CreateBudgetTransferParams{
		ProjectID:      projectID,
		TransferNumber: generateTransferNumber(),
		Description:    input.Description,
		Reason:         input.Reason,
		TotalAmount:    float64ToNumeric(totalAmount),
		RequestedBy:    input.RequestedBy,
	}, drafts)
	if err != nil {
		return nil, fmt.Errorf("creating budget transfer: %w", err)
	}

	response := toBudgetTransferResponse(transfer, items, labelMap)
	return &response, nil
}

func (s *service) ApproveBudgetTransfer(ctx context.Context, projectID, transferID, approvedBy uuid.UUID) (*BudgetTransferResponse, error) {
	if err := s.ensureTransferBelongsToProject(ctx, projectID, transferID); err != nil {
		return nil, err
	}

	transfer, err := s.repo.ApproveBudgetTransferAndApply(ctx, transferID, approvedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBudgetTransferNotFound
		}
		return nil, fmt.Errorf("approving budget transfer: %w", err)
	}

	items, err := s.repo.ListBudgetTransferItemsByTransfer(ctx, transfer.ID)
	if err != nil {
		return nil, fmt.Errorf("listing budget transfer items: %w", err)
	}
	labelMap, err := s.buildBudgetLineLabelMap(ctx, projectID)
	if err != nil {
		return nil, err
	}

	response := toBudgetTransferResponse(transfer, items, labelMap)
	return &response, nil
}

func (s *service) RejectBudgetTransfer(ctx context.Context, projectID, transferID uuid.UUID, input RejectBudgetTransferRequest) (*BudgetTransferResponse, error) {
	if err := s.ensureTransferBelongsToProject(ctx, projectID, transferID); err != nil {
		return nil, err
	}

	transfer, err := s.repo.RejectBudgetTransfer(ctx, db.RejectBudgetTransferParams{
		ID:             transferID,
		ApprovedBy:     pgtype.UUID{Bytes: input.RejectedBy, Valid: true},
		RejectedReason: pgtype.Text{String: input.Reason, Valid: true},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBudgetTransferNotSubmitted
		}
		return nil, fmt.Errorf("rejecting budget transfer: %w", err)
	}

	items, err := s.repo.ListBudgetTransferItemsByTransfer(ctx, transfer.ID)
	if err != nil {
		return nil, fmt.Errorf("listing budget transfer items: %w", err)
	}
	labelMap, err := s.buildBudgetLineLabelMap(ctx, projectID)
	if err != nil {
		return nil, err
	}

	response := toBudgetTransferResponse(transfer, items, labelMap)
	return &response, nil
}

// Helper functions

func (s *service) ensureProjectExists(ctx context.Context, projectID uuid.UUID) error {
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProjectNotFound
		}
		return fmt.Errorf("getting project: %w", err)
	}
	return nil
}

func (s *service) ensureTransferBelongsToProject(ctx context.Context, projectID, transferID uuid.UUID) error {
	if err := s.ensureProjectExists(ctx, projectID); err != nil {
		return err
	}

	transfer, err := s.repo.GetBudgetTransferByID(ctx, transferID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBudgetTransferNotFound
		}
		return fmt.Errorf("getting budget transfer: %w", err)
	}
	if transfer.ProjectID != projectID {
		return ErrBudgetTransferNotFound
	}
	return nil
}

func (s *service) buildBudgetLineLabelMap(ctx context.Context, projectID uuid.UUID) (map[uuid.UUID]string, error) {
	labelMap, _, err := s.buildBudgetLineContext(ctx, projectID)
	return labelMap, err
}

func (s *service) buildBudgetLineContext(ctx context.Context, projectID uuid.UUID) (map[uuid.UUID]string, map[uuid.UUID]db.BudgetLine, error) {
	lines, err := s.repo.ListBudgetLinesByProject(ctx, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("listing budget lines: %w", err)
	}

	wbsList, err := s.repo.ListWBSByProject(ctx, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("listing WBS: %w", err)
	}
	wbsMap := make(map[uuid.UUID]string)
	for _, w := range wbsList {
		wbsMap[w.ID] = w.Code
	}

	costCodesList, err := s.repo.ListCostCodesByProject(ctx, projectID)
	if err != nil {
		return nil, nil, fmt.Errorf("listing cost codes: %w", err)
	}
	costCodeMap := make(map[uuid.UUID]string)
	for _, cc := range costCodesList {
		costCodeMap[cc.ID] = cc.Code
	}

	labelMap := make(map[uuid.UUID]string)
	linesByID := make(map[uuid.UUID]db.BudgetLine)
	for _, line := range lines {
		labelMap[line.ID] = budgetLineLabel(line, wbsMap[line.WbsID], costCodeMap[line.CostCodeID])
		linesByID[line.ID] = line
	}

	return labelMap, linesByID, nil
}

func budgetLineLabel(line db.BudgetLine, wbsCode, costCodeCode string) string {
	label := fmt.Sprintf("%s / %s", fallbackCode(wbsCode, line.WbsID), fallbackCode(costCodeCode, line.CostCodeID))
	switch {
	case line.IsUnbudgeted:
		return label + " (unbudgeted)"
	case line.IsContingency:
		return label + " (contingency)"
	default:
		return label
	}
}

func fallbackCode(code string, id uuid.UUID) string {
	if code != "" {
		return code
	}
	return id.String()
}

func toBudgetLineResponse(bl db.BudgetLine, wbsCode, costCodeCode string) BudgetLineResponse {
	approved := numericToFloat64(bl.ApprovedBudget)
	committed := numericToFloat64(bl.CommittedCost)
	available := approved - committed
	forecast := numericToFloat64(bl.ForecastFinalCost)

	resp := BudgetLineResponse{
		ID:                bl.ID,
		ProjectID:         bl.ProjectID,
		WbsID:             bl.WbsID,
		CostCodeID:        bl.CostCodeID,
		WBSCode:           wbsCode,
		CostCodeCode:      costCodeCode,
		OriginalBudget:    numericToFloat64(bl.OriginalBudget),
		ApprovedBudget:    approved,
		RevisedBudget:     numericToFloat64(bl.RevisedBudget),
		CommittedCost:     committed,
		ActualCost:        numericToFloat64(bl.ActualCost),
		ForecastFinalCost: forecast,
		AvailableBudget:   available,
		ForecastVariance:  approved - forecast,
		IsContingency:     bl.IsContingency,
		IsUnbudgeted:      bl.IsUnbudgeted,
		IsLocked:          bl.IsLocked,
		CreatedAt:         bl.CreatedAt,
		UpdatedAt:         bl.UpdatedAt,
	}

	if bl.Notes.Valid {
		resp.Notes = &bl.Notes.String
	}
	if bl.LockedAt.Valid {
		s := bl.LockedAt.Time.Format(time.RFC3339)
		resp.LockedAt = &s
	}

	return resp
}

func toBudgetTransferResponse(transfer db.BudgetTransfer, items []db.BudgetTransferItem, labelMap map[uuid.UUID]string) BudgetTransferResponse {
	resp := BudgetTransferResponse{
		ID:             transfer.ID,
		ProjectID:      transfer.ProjectID,
		TransferNumber: transfer.TransferNumber,
		Description:    transfer.Description,
		Reason:         transfer.Reason,
		Status:         transfer.Status,
		TotalAmount:    numericToFloat64(transfer.TotalAmount),
		RequestedBy:    transfer.RequestedBy,
		Items:          make([]BudgetTransferItemResponse, 0, len(items)),
		CreatedAt:      transfer.CreatedAt,
		UpdatedAt:      transfer.UpdatedAt,
	}

	if transfer.ApprovedBy.Valid {
		approvedBy := uuid.UUID(transfer.ApprovedBy.Bytes)
		resp.ApprovedBy = &approvedBy
	}
	if transfer.ApprovedAt.Valid {
		approvedAt := transfer.ApprovedAt.Time.Format(time.RFC3339)
		resp.ApprovedAt = &approvedAt
	}
	if transfer.RejectedReason.Valid {
		resp.RejectedReason = &transfer.RejectedReason.String
	}

	for _, item := range items {
		itemResp := BudgetTransferItemResponse{
			ID:                  item.ID,
			TransferID:          item.TransferID,
			FromBudgetLineID:    item.FromBudgetLineID,
			ToBudgetLineID:      item.ToBudgetLineID,
			FromBudgetLineLabel: labelMap[item.FromBudgetLineID],
			ToBudgetLineLabel:   labelMap[item.ToBudgetLineID],
			Amount:              numericToFloat64(item.Amount),
			CreatedAt:           item.CreatedAt,
		}
		if item.Notes.Valid {
			itemResp.Notes = &item.Notes.String
		}
		resp.Items = append(resp.Items, itemResp)
	}

	return resp
}

func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func textToPgtype(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}

func generateTransferNumber() string {
	return fmt.Sprintf("BT-%s-%s", time.Now().Format("20060102"), uuid.NewString()[:8])
}
