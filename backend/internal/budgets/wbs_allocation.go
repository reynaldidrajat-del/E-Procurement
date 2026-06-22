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

	budgetversion "github.com/nicofx/e-procurement/backend/internal/budget-version"
)

// WBS Allocation errors.
var (
	ErrWBSAllocationNotFound   = errors.New("WBS allocation not found")
	ErrAllocationExceedsBudget = errors.New("WBS allocation sum exceeds project budget total")
	ErrProjectBudgetNotActive  = errors.New("project budget is not active")
	ErrWBSNotInProject         = errors.New("WBS does not belong to this project")
)

// WBSAllocation represents a single WBS budget allocation record.
type WBSAllocation struct {
	ID              uuid.UUID `json:"id"`
	ProjectID       uuid.UUID `json:"project_id"`
	WbsID           uuid.UUID `json:"wbs_id"`
	AllocatedBudget float64   `json:"allocated_budget"`
	CommittedAmount float64   `json:"committed_amount"`
	SpentAmount     float64   `json:"spent_amount"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// WBSAllocationResponse represents the API response for a WBS allocation with calculated fields.
type WBSAllocationResponse struct {
	ID              uuid.UUID `json:"id"`
	ProjectID       uuid.UUID `json:"project_id"`
	WbsID           uuid.UUID `json:"wbs_id"`
	WbsCode         string    `json:"wbs_code"`
	WbsName         string    `json:"wbs_name"`
	AllocatedBudget float64   `json:"allocated_budget"`
	CommittedAmount float64   `json:"committed_amount"`
	SpentAmount     float64   `json:"spent_amount"`
	RemainingBudget float64   `json:"remaining_budget"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// SetWBSAllocationRequest represents the input for setting a WBS allocation.
type SetWBSAllocationRequest struct {
	AllocatedBudget float64 `json:"allocated_budget" validate:"gte=0"`
}

// WBSAllocationListResponse represents the list response with project summary.
type WBSAllocationListResponse struct {
	ProjectID           uuid.UUID               `json:"project_id"`
	ProjectBudgetTotal  float64                 `json:"project_budget_total"`
	TotalAllocated      float64                 `json:"total_allocated"`
	RemainingToAllocate float64                 `json:"remaining_to_allocate"`
	Allocations         []WBSAllocationResponse `json:"allocations"`
}

// WBSAllocationRepository defines the data access interface for WBS allocations.
type WBSAllocationRepository interface {
	// GetWBSAllocation returns a WBS allocation by project and WBS ID.
	GetWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID) (*WBSAllocation, error)

	// UpsertWBSAllocation inserts or updates a WBS allocation.
	// Uses SELECT FOR UPDATE on all allocations for the project to ensure concurrent safety.
	UpsertWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID, allocatedBudget float64) (*WBSAllocation, error)

	// ListWBSAllocations returns all WBS allocations for a project.
	ListWBSAllocations(ctx context.Context, projectID uuid.UUID) ([]WBSAllocation, error)

	// GetTotalWBSAllocations returns the sum of all allocated budgets for a project.
	// If forUpdate is true, uses SELECT FOR UPDATE for row-level locking.
	GetTotalWBSAllocations(ctx context.Context, projectID uuid.UUID, forUpdate bool) (float64, error)
}

// wbsAllocationRepository implements WBSAllocationRepository using pgx pool.
type wbsAllocationRepository struct {
	pool *pgxpool.Pool
}

// NewWBSAllocationRepository creates a new WBS allocation repository.
func NewWBSAllocationRepository(pool *pgxpool.Pool) WBSAllocationRepository {
	return &wbsAllocationRepository{pool: pool}
}

func (r *wbsAllocationRepository) GetWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID) (*WBSAllocation, error) {
	query := `
		SELECT id, project_id, wbs_id, allocated_budget, committed_amount, spent_amount, created_at, updated_at
		FROM wbs_allocations
		WHERE project_id = $1 AND wbs_id = $2`

	var a WBSAllocation
	err := r.pool.QueryRow(ctx, query, projectID, wbsID).Scan(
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
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWBSAllocationNotFound
		}
		return nil, fmt.Errorf("getting WBS allocation: %w", err)
	}

	return &a, nil
}

func (r *wbsAllocationRepository) UpsertWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID, allocatedBudget float64) (*WBSAllocation, error) {
	query := `
		INSERT INTO wbs_allocations (project_id, wbs_id, allocated_budget, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		ON CONFLICT (project_id, wbs_id)
		DO UPDATE SET allocated_budget = $3, updated_at = NOW()
		RETURNING id, project_id, wbs_id, allocated_budget, committed_amount, spent_amount, created_at, updated_at`

	var a WBSAllocation
	err := r.pool.QueryRow(ctx, query, projectID, wbsID, allocatedBudget).Scan(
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
		return nil, fmt.Errorf("upserting WBS allocation: %w", err)
	}

	return &a, nil
}

func (r *wbsAllocationRepository) ListWBSAllocations(ctx context.Context, projectID uuid.UUID) ([]WBSAllocation, error) {
	query := `
		SELECT id, project_id, wbs_id, allocated_budget, committed_amount, spent_amount, created_at, updated_at
		FROM wbs_allocations
		WHERE project_id = $1
		ORDER BY created_at ASC`

	rows, err := r.pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing WBS allocations: %w", err)
	}
	defer rows.Close()

	var allocations []WBSAllocation
	for rows.Next() {
		var a WBSAllocation
		err := rows.Scan(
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
			return nil, fmt.Errorf("scanning WBS allocation: %w", err)
		}
		allocations = append(allocations, a)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating WBS allocations: %w", err)
	}

	return allocations, nil
}

func (r *wbsAllocationRepository) GetTotalWBSAllocations(ctx context.Context, projectID uuid.UUID, forUpdate bool) (float64, error) {
	query := `
		SELECT COALESCE(SUM(allocated_budget), 0)
		FROM wbs_allocations
		WHERE project_id = $1`

	if forUpdate {
		query = `
		SELECT COALESCE(SUM(allocated_budget), 0)
		FROM wbs_allocations
		WHERE project_id = $1
		FOR UPDATE`
	}

	var total float64
	err := r.pool.QueryRow(ctx, query, projectID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("getting total WBS allocations: %w", err)
	}

	return total, nil
}

// WBSAllocationService defines the business logic for WBS budget allocation.
type WBSAllocationService interface {
	// SetWBSAllocation validates and sets the budget allocation for a WBS.
	// Validates that sum of all allocations does not exceed the project budget total.
	SetWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID, input SetWBSAllocationRequest) (*WBSAllocationResponse, error)

	// ListWBSAllocations returns all WBS allocations with calculated remaining budgets.
	ListWBSAllocations(ctx context.Context, projectID uuid.UUID) (*WBSAllocationListResponse, error)
}

// wbsAllocationService implements WBSAllocationService.
type wbsAllocationService struct {
	repo       WBSAllocationRepository
	budgetRepo budgetversion.Repository
	pool       *pgxpool.Pool
}

// NewWBSAllocationService creates a new WBS allocation service.
func NewWBSAllocationService(repo WBSAllocationRepository, budgetRepo budgetversion.Repository, pool *pgxpool.Pool) WBSAllocationService {
	return &wbsAllocationService{
		repo:       repo,
		budgetRepo: budgetRepo,
		pool:       pool,
	}
}

func (s *wbsAllocationService) SetWBSAllocation(ctx context.Context, projectID, wbsID uuid.UUID, input SetWBSAllocationRequest) (*WBSAllocationResponse, error) {
	// Use a transaction with SELECT FOR UPDATE to prevent concurrent budget violations
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			log.Error().Err(rbErr).Msg("rollback failed in SetWBSAllocation")
		}
	}()

	// 1. Get the active project budget with lock
	projectBudget, err := s.getProjectBudgetForUpdate(ctx, tx, projectID)
	if err != nil {
		return nil, err
	}

	if projectBudget.Status != "active" && projectBudget.Status != "revised" {
		return nil, ErrProjectBudgetNotActive
	}

	// 2. Verify the WBS belongs to the project
	wbsExists, err := s.verifyWBSBelongsToProject(ctx, tx, projectID, wbsID)
	if err != nil {
		return nil, err
	}
	if !wbsExists {
		return nil, ErrWBSNotInProject
	}

	// 3. Get current total allocations (excluding the current WBS) with lock
	currentTotal, currentWBSAllocation, err := s.getTotalAllocationsExcludingWBS(ctx, tx, projectID, wbsID)
	if err != nil {
		return nil, fmt.Errorf("getting current allocations: %w", err)
	}

	// 4. Validate: sum of all allocations (excluding current WBS) + new allocation <= project budget total
	newTotal := currentTotal + input.AllocatedBudget
	if newTotal > projectBudget.TotalAmount {
		available := projectBudget.TotalAmount - currentTotal
		log.Warn().
			Str("project_id", projectID.String()).
			Str("wbs_id", wbsID.String()).
			Float64("requested", input.AllocatedBudget).
			Float64("available", available).
			Msg("WBS allocation exceeds project budget")
		return nil, fmt.Errorf("%w: requested %.2f, available %.2f", ErrAllocationExceedsBudget, input.AllocatedBudget, available)
	}

	// 5. Upsert the allocation within the transaction
	allocation, err := s.upsertAllocationInTx(ctx, tx, projectID, wbsID, input.AllocatedBudget, currentWBSAllocation)
	if err != nil {
		return nil, err
	}

	// 6. Commit
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	// Build response
	wbsCode, wbsName := s.getWBSInfo(ctx, wbsID)
	resp := toWBSAllocationResponse(*allocation, wbsCode, wbsName)

	log.Info().
		Str("project_id", projectID.String()).
		Str("wbs_id", wbsID.String()).
		Float64("allocated_budget", input.AllocatedBudget).
		Msg("WBS allocation set successfully")

	return &resp, nil
}

func (s *wbsAllocationService) ListWBSAllocations(ctx context.Context, projectID uuid.UUID) (*WBSAllocationListResponse, error) {
	// Get project budget
	projectBudget, err := s.budgetRepo.GetProjectBudget(ctx, projectID, false)
	if err != nil {
		if errors.Is(err, budgetversion.ErrProjectBudgetNotFound) {
			return nil, fmt.Errorf("project budget not found for project %s", projectID)
		}
		return nil, fmt.Errorf("getting project budget: %w", err)
	}

	// Get all allocations
	allocations, err := s.repo.ListWBSAllocations(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing WBS allocations: %w", err)
	}

	wbsInfos := s.listWBSInfo(ctx, projectID)
	budgetLineAllocations := s.getBudgetLineAllocationsByWBS(ctx, projectID)
	allocationByWBS := make(map[uuid.UUID]WBSAllocation, len(allocations))

	for _, a := range allocations {
		allocationByWBS[a.WbsID] = a
	}

	// Build response
	totalAllocated := s.getTotalBudgetLineAllocation(ctx, projectID)
	allocationResponses := make([]WBSAllocationResponse, 0, len(wbsInfos))
	for _, info := range wbsInfos {
		budgetLineAllocation := budgetLineAllocations[info.id]
		allocation := WBSAllocation{
			ProjectID:       projectID,
			WbsID:           info.id,
			AllocatedBudget: budgetLineAllocation.AllocatedBudget,
			CommittedAmount: budgetLineAllocation.CommittedAmount,
			SpentAmount:     budgetLineAllocation.SpentAmount,
		}
		if existing, ok := allocationByWBS[info.id]; ok {
			allocation.ID = existing.ID
			allocation.CreatedAt = existing.CreatedAt
			allocation.UpdatedAt = existing.UpdatedAt
		}

		resp := toWBSAllocationResponse(allocation, info.code, info.name)
		allocationResponses = append(allocationResponses, resp)
	}

	if len(wbsInfos) == 0 {
		wbsMap := s.buildWBSMap(ctx, projectID)
		for _, a := range allocations {
			wbsCode := ""
			wbsName := ""
			if info, ok := wbsMap[a.WbsID]; ok {
				wbsCode = info.code
				wbsName = info.name
			}

			resp := toWBSAllocationResponse(a, wbsCode, wbsName)
			allocationResponses = append(allocationResponses, resp)
			totalAllocated += resp.AllocatedBudget
		}
	}

	return &WBSAllocationListResponse{
		ProjectID:           projectID,
		ProjectBudgetTotal:  projectBudget.TotalAmount,
		TotalAllocated:      totalAllocated,
		RemainingToAllocate: projectBudget.TotalAmount - totalAllocated,
		Allocations:         allocationResponses,
	}, nil
}

// Internal helpers

// getProjectBudgetForUpdate retrieves the latest project budget with a row lock within a transaction.
func (s *wbsAllocationService) getProjectBudgetForUpdate(ctx context.Context, tx pgx.Tx, projectID uuid.UUID) (*budgetversion.ProjectBudget, error) {
	query := `
		SELECT id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at
		FROM project_budgets
		WHERE project_id = $1
		ORDER BY version DESC
		LIMIT 1
		FOR UPDATE`

	var pb budgetversion.ProjectBudget
	err := tx.QueryRow(ctx, query, projectID).Scan(
		&pb.ID,
		&pb.ProjectID,
		&pb.TotalAmount,
		&pb.Currency,
		&pb.Version,
		&pb.Status,
		&pb.CreatedBy,
		&pb.CreatedAt,
		&pb.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, budgetversion.ErrProjectBudgetNotFound
		}
		return nil, fmt.Errorf("getting project budget for update: %w", err)
	}

	return &pb, nil
}

// verifyWBSBelongsToProject checks that the WBS belongs to the specified project.
func (s *wbsAllocationService) verifyWBSBelongsToProject(ctx context.Context, tx pgx.Tx, projectID, wbsID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM wbs WHERE id = $1 AND project_id = $2)`

	var exists bool
	err := tx.QueryRow(ctx, query, wbsID, projectID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("verifying WBS belongs to project: %w", err)
	}

	return exists, nil
}

// getTotalAllocationsExcludingWBS gets the sum of all allocations for a project excluding the given WBS.
// Also returns the current allocation for the given WBS (nil if none exists).
// Uses FOR UPDATE to lock the rows.
func (s *wbsAllocationService) getTotalAllocationsExcludingWBS(ctx context.Context, tx pgx.Tx, projectID, wbsID uuid.UUID) (float64, *WBSAllocation, error) {
	// Lock all allocation rows for this project
	lockQuery := `
		SELECT id, project_id, wbs_id, allocated_budget, committed_amount, spent_amount, created_at, updated_at
		FROM wbs_allocations
		WHERE project_id = $1
		FOR UPDATE`

	rows, err := tx.Query(ctx, lockQuery, projectID)
	if err != nil {
		return 0, nil, fmt.Errorf("locking WBS allocations: %w", err)
	}
	defer rows.Close()

	var totalExcluding float64
	var currentAllocation *WBSAllocation
	for rows.Next() {
		var a WBSAllocation
		err := rows.Scan(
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
			return 0, nil, fmt.Errorf("scanning locked WBS allocation: %w", err)
		}
		if a.WbsID == wbsID {
			alloc := a
			currentAllocation = &alloc
		} else {
			totalExcluding += a.AllocatedBudget
		}
	}

	if err := rows.Err(); err != nil {
		return 0, nil, fmt.Errorf("iterating locked WBS allocations: %w", err)
	}

	return totalExcluding, currentAllocation, nil
}

// upsertAllocationInTx inserts or updates a WBS allocation within a transaction.
func (s *wbsAllocationService) upsertAllocationInTx(ctx context.Context, tx pgx.Tx, projectID, wbsID uuid.UUID, allocatedBudget float64, existing *WBSAllocation) (*WBSAllocation, error) {
	query := `
		INSERT INTO wbs_allocations (project_id, wbs_id, allocated_budget, created_at, updated_at)
		VALUES ($1, $2, $3, NOW(), NOW())
		ON CONFLICT (project_id, wbs_id)
		DO UPDATE SET allocated_budget = $3, updated_at = NOW()
		RETURNING id, project_id, wbs_id, allocated_budget, committed_amount, spent_amount, created_at, updated_at`

	var a WBSAllocation
	err := tx.QueryRow(ctx, query, projectID, wbsID, allocatedBudget).Scan(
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
		return nil, fmt.Errorf("upserting WBS allocation in transaction: %w", err)
	}

	return &a, nil
}

// getWBSInfo retrieves WBS code and name for display purposes.
func (s *wbsAllocationService) getWBSInfo(ctx context.Context, wbsID uuid.UUID) (string, string) {
	query := `SELECT code, name FROM wbs WHERE id = $1`

	var code, name string
	err := s.pool.QueryRow(ctx, query, wbsID).Scan(&code, &name)
	if err != nil {
		return "", ""
	}
	return code, name
}

type wbsInfo struct {
	id   uuid.UUID
	code string
	name string
}

type budgetLineAllocationSummary struct {
	AllocatedBudget float64
	CommittedAmount float64
	SpentAmount     float64
}

// listWBSInfo returns all WBS nodes for a project in display order.
func (s *wbsAllocationService) listWBSInfo(ctx context.Context, projectID uuid.UUID) []wbsInfo {
	if s.pool == nil {
		return []wbsInfo{}
	}

	query := `SELECT id, code, name FROM wbs WHERE project_id = $1 ORDER BY code ASC`

	rows, err := s.pool.Query(ctx, query, projectID)
	if err != nil {
		return []wbsInfo{}
	}
	defer rows.Close()

	infos := make([]wbsInfo, 0)
	for rows.Next() {
		var info wbsInfo
		if err := rows.Scan(&info.id, &info.code, &info.name); err != nil {
			continue
		}
		infos = append(infos, info)
	}

	return infos
}

func (s *wbsAllocationService) getTotalBudgetLineAllocation(ctx context.Context, projectID uuid.UUID) float64 {
	if s.pool == nil {
		return 0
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
		return 0
	}

	return total
}

func (s *wbsAllocationService) getBudgetLineAllocationsByWBS(ctx context.Context, projectID uuid.UUID) map[uuid.UUID]budgetLineAllocationSummary {
	summaries := make(map[uuid.UUID]budgetLineAllocationSummary)
	if s.pool == nil {
		return summaries
	}

	query := `
		WITH RECURSIVE line_totals AS (
			SELECT
				wbs_id,
				COUNT(*) AS line_count,
				COALESCE(SUM(approved_budget), 0) AS allocated_budget,
				COALESCE(SUM(committed_cost), 0) AS committed_amount,
				COALESCE(SUM(actual_cost), 0) AS spent_amount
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
		),
		source_totals AS (
			SELECT
				wbs.id AS wbs_id,
				CASE
					WHEN boq_totals.line_count > 0 THEN boq_totals.boq_total
					ELSE COALESCE(line_totals.allocated_budget, 0)
				END AS allocated_budget,
				CASE
					WHEN line_totals.line_count > 0 THEN line_totals.committed_amount
					ELSE 0
				END AS committed_amount,
				CASE
					WHEN line_totals.line_count > 0 THEN line_totals.spent_amount
					ELSE 0
				END AS spent_amount
			FROM wbs
			LEFT JOIN line_totals ON line_totals.wbs_id = wbs.id
			LEFT JOIN boq_totals ON boq_totals.wbs_id = wbs.id
			WHERE wbs.project_id = $1
		),
		wbs_rollup AS (
			SELECT
				id AS ancestor_wbs_id,
				id AS source_wbs_id
			FROM wbs
			WHERE project_id = $1

			UNION ALL

			SELECT
				parent.id AS ancestor_wbs_id,
				wbs_rollup.source_wbs_id
			FROM wbs_rollup
			JOIN wbs child ON child.id = wbs_rollup.ancestor_wbs_id
			JOIN wbs parent ON parent.id = child.parent_id
			WHERE parent.project_id = $1
		)
		SELECT
			wbs_rollup.ancestor_wbs_id,
			COALESCE(SUM(source_totals.allocated_budget), 0),
			COALESCE(SUM(source_totals.committed_amount), 0),
			COALESCE(SUM(source_totals.spent_amount), 0)
		FROM wbs_rollup
		JOIN source_totals ON source_totals.wbs_id = wbs_rollup.source_wbs_id
		GROUP BY wbs_rollup.ancestor_wbs_id`

	rows, err := s.pool.Query(ctx, query, projectID)
	if err != nil {
		return summaries
	}
	defer rows.Close()

	for rows.Next() {
		var wbsID uuid.UUID
		var summary budgetLineAllocationSummary
		if err := rows.Scan(&wbsID, &summary.AllocatedBudget, &summary.CommittedAmount, &summary.SpentAmount); err != nil {
			continue
		}
		summaries[wbsID] = summary
	}

	return summaries
}

// buildWBSMap builds a map of WBS ID -> info for a project.
func (s *wbsAllocationService) buildWBSMap(ctx context.Context, projectID uuid.UUID) map[uuid.UUID]wbsInfo {
	if s.pool == nil {
		return make(map[uuid.UUID]wbsInfo)
	}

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
		m[id] = wbsInfo{id: id, code: code, name: name}
	}

	return m
}

// toWBSAllocationResponse converts a WBSAllocation to a response with calculated remaining_budget.
func toWBSAllocationResponse(a WBSAllocation, wbsCode, wbsName string) WBSAllocationResponse {
	return WBSAllocationResponse{
		ID:              a.ID,
		ProjectID:       a.ProjectID,
		WbsID:           a.WbsID,
		WbsCode:         wbsCode,
		WbsName:         wbsName,
		AllocatedBudget: a.AllocatedBudget,
		CommittedAmount: a.CommittedAmount,
		SpentAmount:     a.SpentAmount,
		RemainingBudget: a.AllocatedBudget - a.CommittedAmount - a.SpentAmount,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}
