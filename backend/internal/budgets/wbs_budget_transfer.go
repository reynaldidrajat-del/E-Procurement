package budgets

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog/log"
)

// WBS Budget Transfer errors.
var (
	ErrWBSTransferSameSourceDest     = errors.New("source and destination WBS must be different")
	ErrWBSTransferInsufficientBudget = errors.New("source WBS has insufficient remaining budget for transfer")
	ErrWBSTransferCrossProject       = errors.New("source and destination WBS must belong to the same project")
	ErrWBSTransferInvalidAmount      = errors.New("transfer amount must be greater than zero")
	ErrWBSTransferNotFound           = errors.New("WBS budget transfer not found")
	ErrWBSTransferSourceNotFound     = errors.New("source WBS allocation not found")
	ErrWBSTransferDestNotFound       = errors.New("destination WBS allocation not found")
)

// WBSBudgetTransfer represents a budget transfer record between two WBS allocations.
type WBSBudgetTransfer struct {
	ID             uuid.UUID  `json:"id"`
	ProjectID      uuid.UUID  `json:"project_id"`
	TransferNumber string     `json:"transfer_number"`
	SourceWbsID    uuid.UUID  `json:"source_wbs_id"`
	DestWbsID      uuid.UUID  `json:"dest_wbs_id"`
	Amount         float64    `json:"amount"`
	Reason         string     `json:"reason"`
	Status         string     `json:"status"` // approved (instant approval for WBS transfers)
	RequestedBy    uuid.UUID  `json:"requested_by"`
	ApprovedBy     *uuid.UUID `json:"approved_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// CreateWBSBudgetTransferRequest represents the input for creating a WBS budget transfer.
type CreateWBSBudgetTransferRequest struct {
	SourceWbsID uuid.UUID `json:"source_wbs_id" validate:"required"`
	DestWbsID   uuid.UUID `json:"dest_wbs_id" validate:"required"`
	Amount      float64   `json:"amount" validate:"required,gt=0"`
	Reason      string    `json:"reason" validate:"required,min=3,max=1000"`
	RequestedBy uuid.UUID
}

// WBSBudgetTransferResponse represents the API response for a WBS budget transfer.
type WBSBudgetTransferResponse struct {
	ID             uuid.UUID  `json:"id"`
	ProjectID      uuid.UUID  `json:"project_id"`
	TransferNumber string     `json:"transfer_number"`
	SourceWbsID    uuid.UUID  `json:"source_wbs_id"`
	SourceWbsCode  string     `json:"source_wbs_code"`
	SourceWbsName  string     `json:"source_wbs_name"`
	DestWbsID      uuid.UUID  `json:"dest_wbs_id"`
	DestWbsCode    string     `json:"dest_wbs_code"`
	DestWbsName    string     `json:"dest_wbs_name"`
	Amount         float64    `json:"amount"`
	Reason         string     `json:"reason"`
	Status         string     `json:"status"`
	RequestedBy    uuid.UUID  `json:"requested_by"`
	ApprovedBy     *uuid.UUID `json:"approved_by,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

// WBSBudgetTransferRepository defines the data access interface for WBS budget transfers.
type WBSBudgetTransferRepository interface {
	// CreateWBSBudgetTransfer records a transfer in the wbs_budget_transfers table.
	CreateWBSBudgetTransfer(ctx context.Context, transfer *WBSBudgetTransfer) (*WBSBudgetTransfer, error)

	// ListWBSBudgetTransfers returns all WBS budget transfers for a project.
	ListWBSBudgetTransfers(ctx context.Context, projectID uuid.UUID) ([]WBSBudgetTransfer, error)

	// GetWBSBudgetTransfer returns a single WBS budget transfer by ID.
	GetWBSBudgetTransfer(ctx context.Context, id uuid.UUID) (*WBSBudgetTransfer, error)
}

// wbsBudgetTransferRepository implements WBSBudgetTransferRepository.
type wbsBudgetTransferRepository struct {
	pool *pgxpool.Pool
}

// NewWBSBudgetTransferRepository creates a new WBS budget transfer repository.
func NewWBSBudgetTransferRepository(pool *pgxpool.Pool) WBSBudgetTransferRepository {
	return &wbsBudgetTransferRepository{pool: pool}
}

func (r *wbsBudgetTransferRepository) CreateWBSBudgetTransfer(ctx context.Context, transfer *WBSBudgetTransfer) (*WBSBudgetTransfer, error) {
	query := `
		INSERT INTO wbs_budget_transfers (id, project_id, transfer_number, source_wbs_id, dest_wbs_id, amount, reason, status, requested_by, approved_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, project_id, transfer_number, source_wbs_id, dest_wbs_id, amount, reason, status, requested_by, approved_by, created_at`

	var t WBSBudgetTransfer
	var approvedBy *uuid.UUID
	err := r.pool.QueryRow(ctx, query,
		transfer.ID,
		transfer.ProjectID,
		transfer.TransferNumber,
		transfer.SourceWbsID,
		transfer.DestWbsID,
		transfer.Amount,
		transfer.Reason,
		transfer.Status,
		transfer.RequestedBy,
		transfer.ApprovedBy,
		transfer.CreatedAt,
	).Scan(
		&t.ID,
		&t.ProjectID,
		&t.TransferNumber,
		&t.SourceWbsID,
		&t.DestWbsID,
		&t.Amount,
		&t.Reason,
		&t.Status,
		&t.RequestedBy,
		&approvedBy,
		&t.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating WBS budget transfer: %w", err)
	}
	t.ApprovedBy = approvedBy
	return &t, nil
}

func (r *wbsBudgetTransferRepository) ListWBSBudgetTransfers(ctx context.Context, projectID uuid.UUID) ([]WBSBudgetTransfer, error) {
	query := `
		SELECT id, project_id, transfer_number, source_wbs_id, dest_wbs_id, amount, reason, status, requested_by, approved_by, created_at
		FROM wbs_budget_transfers
		WHERE project_id = $1
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing WBS budget transfers: %w", err)
	}
	defer rows.Close()

	var transfers []WBSBudgetTransfer
	for rows.Next() {
		var t WBSBudgetTransfer
		var approvedBy *uuid.UUID
		err := rows.Scan(
			&t.ID,
			&t.ProjectID,
			&t.TransferNumber,
			&t.SourceWbsID,
			&t.DestWbsID,
			&t.Amount,
			&t.Reason,
			&t.Status,
			&t.RequestedBy,
			&approvedBy,
			&t.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning WBS budget transfer: %w", err)
		}
		t.ApprovedBy = approvedBy
		transfers = append(transfers, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating WBS budget transfers: %w", err)
	}

	return transfers, nil
}

func (r *wbsBudgetTransferRepository) GetWBSBudgetTransfer(ctx context.Context, id uuid.UUID) (*WBSBudgetTransfer, error) {
	query := `
		SELECT id, project_id, transfer_number, source_wbs_id, dest_wbs_id, amount, reason, status, requested_by, approved_by, created_at
		FROM wbs_budget_transfers
		WHERE id = $1`

	var t WBSBudgetTransfer
	var approvedBy *uuid.UUID
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&t.ID,
		&t.ProjectID,
		&t.TransferNumber,
		&t.SourceWbsID,
		&t.DestWbsID,
		&t.Amount,
		&t.Reason,
		&t.Status,
		&t.RequestedBy,
		&approvedBy,
		&t.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWBSTransferNotFound
		}
		return nil, fmt.Errorf("getting WBS budget transfer: %w", err)
	}
	t.ApprovedBy = approvedBy
	return &t, nil
}

// WBSBudgetTransferService defines the business logic for WBS-level budget transfers.
type WBSBudgetTransferService interface {
	// CreateWBSBudgetTransfer validates and executes an atomic budget transfer between two WBS.
	CreateWBSBudgetTransfer(ctx context.Context, projectID uuid.UUID, input CreateWBSBudgetTransferRequest) (*WBSBudgetTransferResponse, error)

	// ListWBSBudgetTransfers returns the transfer history for a project.
	ListWBSBudgetTransfers(ctx context.Context, projectID uuid.UUID) ([]WBSBudgetTransferResponse, error)
}

// wbsBudgetTransferService implements WBSBudgetTransferService.
type wbsBudgetTransferService struct {
	transferRepo WBSBudgetTransferRepository
	pool         *pgxpool.Pool
}

// NewWBSBudgetTransferService creates a new WBS budget transfer service.
func NewWBSBudgetTransferService(transferRepo WBSBudgetTransferRepository, pool *pgxpool.Pool) WBSBudgetTransferService {
	return &wbsBudgetTransferService{
		transferRepo: transferRepo,
		pool:         pool,
	}
}

func (s *wbsBudgetTransferService) CreateWBSBudgetTransfer(ctx context.Context, projectID uuid.UUID, input CreateWBSBudgetTransferRequest) (*WBSBudgetTransferResponse, error) {
	// 1. Validate amount > 0
	if input.Amount <= 0 {
		return nil, ErrWBSTransferInvalidAmount
	}

	// 2. Validate source != destination
	if input.SourceWbsID == input.DestWbsID {
		return nil, ErrWBSTransferSameSourceDest
	}

	// 3. Execute atomic transfer within a transaction
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			log.Error().Err(rbErr).Msg("rollback failed in CreateWBSBudgetTransfer")
		}
	}()

	// 4. Verify both WBS belong to the same project using SELECT FOR UPDATE
	//    Lock in consistent order (lower UUID first) to prevent deadlocks.
	sourceWbsID := input.SourceWbsID
	destWbsID := input.DestWbsID

	sourceWbsBelongs, err := s.verifyWBSProject(ctx, tx, projectID, sourceWbsID)
	if err != nil {
		return nil, err
	}
	if !sourceWbsBelongs {
		return nil, ErrWBSTransferCrossProject
	}

	destWbsBelongs, err := s.verifyWBSProject(ctx, tx, projectID, destWbsID)
	if err != nil {
		return nil, err
	}
	if !destWbsBelongs {
		return nil, ErrWBSTransferCrossProject
	}

	var firstID, secondID uuid.UUID
	if sourceWbsID.String() < destWbsID.String() {
		firstID, secondID = sourceWbsID, destWbsID
	} else {
		firstID, secondID = destWbsID, sourceWbsID
	}

	firstAlloc, err := s.getWBSAllocationForUpdate(ctx, tx, projectID, firstID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if firstID == sourceWbsID {
				return nil, ErrWBSTransferSourceNotFound
			}
			firstAlloc, err = s.createZeroWBSAllocationForUpdate(ctx, tx, projectID, firstID)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	secondAlloc, err := s.getWBSAllocationForUpdate(ctx, tx, projectID, secondID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			if secondID == sourceWbsID {
				return nil, ErrWBSTransferSourceNotFound
			}
			secondAlloc, err = s.createZeroWBSAllocationForUpdate(ctx, tx, projectID, secondID)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}

	// Resolve which is source and which is destination
	var sourceAlloc, destAlloc *WBSAllocation
	if firstID == sourceWbsID {
		sourceAlloc = firstAlloc
		destAlloc = secondAlloc
	} else {
		sourceAlloc = secondAlloc
		destAlloc = firstAlloc
	}

	// 5. Validate both belong to the project
	if sourceAlloc.ProjectID != projectID || destAlloc.ProjectID != projectID {
		return nil, ErrWBSTransferCrossProject
	}

	// 7. Validate source has sufficient remaining budget (allocated - committed)
	sourceRemaining := sourceAlloc.AllocatedBudget - sourceAlloc.CommittedAmount
	if input.Amount > sourceRemaining {
		return nil, fmt.Errorf("%w: requested %.2f, available %.2f",
			ErrWBSTransferInsufficientBudget, input.Amount, sourceRemaining)
	}

	// 8. Execute atomic transfer: decrease source, increase destination
	newSourceAllocated := sourceAlloc.AllocatedBudget - input.Amount
	newDestAllocated := destAlloc.AllocatedBudget + input.Amount

	if err := s.updateAllocationInTx(ctx, tx, projectID, sourceWbsID, newSourceAllocated); err != nil {
		return nil, fmt.Errorf("decreasing source allocation: %w", err)
	}

	if err := s.updateAllocationInTx(ctx, tx, projectID, destWbsID, newDestAllocated); err != nil {
		return nil, fmt.Errorf("increasing destination allocation: %w", err)
	}

	// 9. Record transfer history
	transferRecord := &WBSBudgetTransfer{
		ID:             uuid.New(),
		ProjectID:      projectID,
		TransferNumber: generateWBSTransferNumber(),
		SourceWbsID:    sourceWbsID,
		DestWbsID:      destWbsID,
		Amount:         input.Amount,
		Reason:         input.Reason,
		Status:         "approved",
		RequestedBy:    input.RequestedBy,
		ApprovedBy:     &input.RequestedBy, // auto-approved for WBS-level transfers
		CreatedAt:      time.Now(),
	}

	// Insert transfer record within the same transaction
	insertQuery := `
		INSERT INTO wbs_budget_transfers (id, project_id, transfer_number, source_wbs_id, dest_wbs_id, amount, reason, status, requested_by, approved_by, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	_, err = tx.Exec(ctx, insertQuery,
		transferRecord.ID,
		transferRecord.ProjectID,
		transferRecord.TransferNumber,
		transferRecord.SourceWbsID,
		transferRecord.DestWbsID,
		transferRecord.Amount,
		transferRecord.Reason,
		transferRecord.Status,
		transferRecord.RequestedBy,
		transferRecord.ApprovedBy,
		transferRecord.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("recording transfer history: %w", err)
	}

	// 10. Commit the transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transfer transaction: %w", err)
	}

	log.Info().
		Str("project_id", projectID.String()).
		Str("source_wbs_id", sourceWbsID.String()).
		Str("dest_wbs_id", destWbsID.String()).
		Float64("amount", input.Amount).
		Str("transfer_number", transferRecord.TransferNumber).
		Msg("WBS budget transfer completed successfully")

	// Build response with WBS names
	sourceCode, sourceName := s.getWBSInfo(ctx, sourceWbsID)
	destCode, destName := s.getWBSInfo(ctx, destWbsID)

	return &WBSBudgetTransferResponse{
		ID:             transferRecord.ID,
		ProjectID:      transferRecord.ProjectID,
		TransferNumber: transferRecord.TransferNumber,
		SourceWbsID:    transferRecord.SourceWbsID,
		SourceWbsCode:  sourceCode,
		SourceWbsName:  sourceName,
		DestWbsID:      transferRecord.DestWbsID,
		DestWbsCode:    destCode,
		DestWbsName:    destName,
		Amount:         transferRecord.Amount,
		Reason:         transferRecord.Reason,
		Status:         transferRecord.Status,
		RequestedBy:    transferRecord.RequestedBy,
		ApprovedBy:     transferRecord.ApprovedBy,
		CreatedAt:      transferRecord.CreatedAt,
	}, nil
}

func (s *wbsBudgetTransferService) ListWBSBudgetTransfers(ctx context.Context, projectID uuid.UUID) ([]WBSBudgetTransferResponse, error) {
	transfers, err := s.transferRepo.ListWBSBudgetTransfers(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing WBS budget transfers: %w", err)
	}

	// Build WBS lookup map
	wbsMap := s.buildWBSInfoMap(ctx, projectID)

	responses := make([]WBSBudgetTransferResponse, 0, len(transfers))
	for _, t := range transfers {
		sourceInfo := wbsMap[t.SourceWbsID]
		destInfo := wbsMap[t.DestWbsID]

		responses = append(responses, WBSBudgetTransferResponse{
			ID:             t.ID,
			ProjectID:      t.ProjectID,
			TransferNumber: t.TransferNumber,
			SourceWbsID:    t.SourceWbsID,
			SourceWbsCode:  sourceInfo.code,
			SourceWbsName:  sourceInfo.name,
			DestWbsID:      t.DestWbsID,
			DestWbsCode:    destInfo.code,
			DestWbsName:    destInfo.name,
			Amount:         t.Amount,
			Reason:         t.Reason,
			Status:         t.Status,
			RequestedBy:    t.RequestedBy,
			ApprovedBy:     t.ApprovedBy,
			CreatedAt:      t.CreatedAt,
		})
	}

	return responses, nil
}

// Internal helpers

// getWBSAllocationForUpdate retrieves a WBS allocation with a row lock within a transaction.
func (s *wbsBudgetTransferService) getWBSAllocationForUpdate(ctx context.Context, tx pgx.Tx, projectID, wbsID uuid.UUID) (*WBSAllocation, error) {
	query := `
		SELECT id, project_id, wbs_id, allocated_budget, committed_amount, spent_amount, created_at, updated_at
		FROM wbs_allocations
		WHERE project_id = $1 AND wbs_id = $2
		FOR UPDATE`

	var a WBSAllocation
	err := tx.QueryRow(ctx, query, projectID, wbsID).Scan(
		&a.ID,
		&a.ProjectID,
		&a.WbsID,
		&a.AllocatedBudget,
		&a.CommittedAmount,
		&a.SpentAmount,
		&a.CreatedAt,
		&a.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *wbsBudgetTransferService) createZeroWBSAllocationForUpdate(ctx context.Context, tx pgx.Tx, projectID, wbsID uuid.UUID) (*WBSAllocation, error) {
	insertQuery := `
		INSERT INTO wbs_allocations (project_id, wbs_id, allocated_budget, created_at, updated_at)
		VALUES ($1, $2, 0, NOW(), NOW())
		ON CONFLICT (project_id, wbs_id) DO NOTHING`

	if _, err := tx.Exec(ctx, insertQuery, projectID, wbsID); err != nil {
		return nil, fmt.Errorf("creating destination WBS allocation: %w", err)
	}

	return s.getWBSAllocationForUpdate(ctx, tx, projectID, wbsID)
}

// verifyWBSProject checks that a WBS belongs to the specified project.
func (s *wbsBudgetTransferService) verifyWBSProject(ctx context.Context, tx pgx.Tx, projectID, wbsID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM wbs WHERE id = $1 AND project_id = $2)`

	var exists bool
	err := tx.QueryRow(ctx, query, wbsID, projectID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("verifying WBS belongs to project: %w", err)
	}
	return exists, nil
}

// updateAllocationInTx updates a WBS allocation's allocated_budget within a transaction.
func (s *wbsBudgetTransferService) updateAllocationInTx(ctx context.Context, tx pgx.Tx, projectID, wbsID uuid.UUID, newAllocatedBudget float64) error {
	query := `
		UPDATE wbs_allocations
		SET allocated_budget = $1, updated_at = NOW()
		WHERE project_id = $2 AND wbs_id = $3`

	_, err := tx.Exec(ctx, query, newAllocatedBudget, projectID, wbsID)
	return err
}

// getWBSInfo retrieves WBS code and name for display purposes.
func (s *wbsBudgetTransferService) getWBSInfo(ctx context.Context, wbsID uuid.UUID) (string, string) {
	query := `SELECT code, name FROM wbs WHERE id = $1`

	var code, name string
	err := s.pool.QueryRow(ctx, query, wbsID).Scan(&code, &name)
	if err != nil {
		return "", ""
	}
	return code, name
}

// buildWBSInfoMap builds a map of WBS ID -> info for a project.
func (s *wbsBudgetTransferService) buildWBSInfoMap(ctx context.Context, projectID uuid.UUID) map[uuid.UUID]wbsInfo {
	query := `SELECT id, code, name FROM wbs WHERE project_id = $1`

	rows, err := s.pool.Query(ctx, query, projectID)
	if err != nil {
		return make(map[uuid.UUID]wbsInfo)
	}
	defer rows.Close()

	m := make(map[uuid.UUID]wbsInfo)
	for rows.Next() {
		var id uuid.UUID
		var code, name string
		if err := rows.Scan(&id, &code, &name); err != nil {
			continue
		}
		m[id] = wbsInfo{code: code, name: name}
	}

	return m
}

// generateWBSTransferNumber creates a unique transfer number for WBS budget transfers.
func generateWBSTransferNumber() string {
	return fmt.Sprintf("WBT-%s-%s", time.Now().Format("20060102"), uuid.NewString()[:8])
}
