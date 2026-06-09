package budgetversion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Common errors for the budget-version repository.
var (
	ErrProjectBudgetNotFound      = errors.New("project budget not found")
	ErrBudgetVersionNotFound      = errors.New("budget version not found")
	ErrIncreaseRequestNotFound    = errors.New("budget increase request not found")
	ErrProjectBudgetAlreadyExists = errors.New("project budget already exists for this project and version")
)

// Repository defines the data access interface for budget versioning.
type Repository interface {
	// GetProjectBudget returns the current active (or latest) project budget.
	// Uses SELECT FOR UPDATE when forUpdate is true for concurrent safety.
	GetProjectBudget(ctx context.Context, projectID uuid.UUID, forUpdate bool) (*ProjectBudget, error)

	// GetProjectBudgetByVersion returns a specific version of the project budget.
	GetProjectBudgetByVersion(ctx context.Context, projectID uuid.UUID, version int) (*ProjectBudget, error)

	// CreateProjectBudget inserts a new project budget record.
	CreateProjectBudget(ctx context.Context, budget *ProjectBudget) (*ProjectBudget, error)

	// UpdateBudgetStatus updates the status and total_amount of a project budget.
	UpdateBudgetStatus(ctx context.Context, id uuid.UUID, status string, totalAmount float64) (*ProjectBudget, error)

	// CreateBudgetVersion inserts a new budget version history record.
	CreateBudgetVersion(ctx context.Context, version *BudgetVersion) (*BudgetVersion, error)

	// ListBudgetVersions returns all budget versions for a project ordered by version_number.
	ListBudgetVersions(ctx context.Context, projectID uuid.UUID) ([]BudgetVersion, error)

	// CreateIncreaseRequest inserts a new budget increase request.
	CreateIncreaseRequest(ctx context.Context, req *BudgetIncreaseRequest) (*BudgetIncreaseRequest, error)

	// GetIncreaseRequest returns a budget increase request by ID.
	GetIncreaseRequest(ctx context.Context, id uuid.UUID) (*BudgetIncreaseRequest, error)

	// ListIncreaseRequests returns all budget increase requests for a project.
	ListIncreaseRequests(ctx context.Context, projectID uuid.UUID) ([]BudgetIncreaseRequest, error)

	// UpdateIncreaseRequest updates the status and approval/rejection fields of an increase request.
	UpdateIncreaseRequest(ctx context.Context, req *BudgetIncreaseRequest) (*BudgetIncreaseRequest, error)

	// GetTotalWBSAllocations returns the sum of all WBS allocated budgets for a project.
	GetTotalWBSAllocations(ctx context.Context, projectID uuid.UUID) (float64, error)

	// GetWBSUsageSummary returns the sum of committed and spent amounts across all WBS for a project.
	GetWBSUsageSummary(ctx context.Context, projectID uuid.UUID) (committed float64, spent float64, err error)

	// GetPendingPRTotal returns the sum of estimated_value for purchase requests
	// with status 'pending' or 'submitted' for the given project.
	GetPendingPRTotal(ctx context.Context, projectID uuid.UUID) (float64, error)
}

// repository implements Repository using pgx pool.
type repository struct {
	pool *pgxpool.Pool
}

// NewRepository creates a new budget-version repository.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) GetProjectBudget(ctx context.Context, projectID uuid.UUID, forUpdate bool) (*ProjectBudget, error) {
	query := `
		SELECT id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at
		FROM project_budgets
		WHERE project_id = $1
		ORDER BY version DESC
		LIMIT 1`

	if forUpdate {
		query = `
		SELECT id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at
		FROM project_budgets
		WHERE project_id = $1
		ORDER BY version DESC
		LIMIT 1
		FOR UPDATE`
	}

	var pb ProjectBudget
	err := r.pool.QueryRow(ctx, query, projectID).Scan(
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
			return nil, ErrProjectBudgetNotFound
		}
		return nil, fmt.Errorf("getting project budget: %w", err)
	}

	return &pb, nil
}

func (r *repository) GetProjectBudgetByVersion(ctx context.Context, projectID uuid.UUID, version int) (*ProjectBudget, error) {
	query := `
		SELECT id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at
		FROM project_budgets
		WHERE project_id = $1 AND version = $2`

	var pb ProjectBudget
	err := r.pool.QueryRow(ctx, query, projectID, version).Scan(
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
			return nil, ErrProjectBudgetNotFound
		}
		return nil, fmt.Errorf("getting project budget by version: %w", err)
	}

	return &pb, nil
}

func (r *repository) CreateProjectBudget(ctx context.Context, budget *ProjectBudget) (*ProjectBudget, error) {
	query := `
		INSERT INTO project_budgets (id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at`

	now := time.Now()
	if budget.ID == uuid.Nil {
		budget.ID = uuid.New()
	}
	if budget.CreatedAt.IsZero() {
		budget.CreatedAt = now
	}
	if budget.UpdatedAt.IsZero() {
		budget.UpdatedAt = now
	}

	var pb ProjectBudget
	err := r.pool.QueryRow(ctx, query,
		budget.ID,
		budget.ProjectID,
		budget.TotalAmount,
		budget.Currency,
		budget.Version,
		budget.Status,
		budget.CreatedBy,
		budget.CreatedAt,
		budget.UpdatedAt,
	).Scan(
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
		return nil, fmt.Errorf("creating project budget: %w", err)
	}

	return &pb, nil
}

func (r *repository) UpdateBudgetStatus(ctx context.Context, id uuid.UUID, status string, totalAmount float64) (*ProjectBudget, error) {
	query := `
		UPDATE project_budgets
		SET status = $2, total_amount = $3, updated_at = NOW()
		WHERE id = $1
		RETURNING id, project_id, total_amount, currency, version, status, created_by, created_at, updated_at`

	var pb ProjectBudget
	err := r.pool.QueryRow(ctx, query, id, status, totalAmount).Scan(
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
			return nil, ErrProjectBudgetNotFound
		}
		return nil, fmt.Errorf("updating budget status: %w", err)
	}

	return &pb, nil
}

func (r *repository) CreateBudgetVersion(ctx context.Context, version *BudgetVersion) (*BudgetVersion, error) {
	query := `
		INSERT INTO budget_versions (id, project_id, version_number, previous_total, new_total, increase_amount,
			committed_at_change, spent_at_change, remaining_at_change, change_reason, approved_by, effective_date, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, project_id, version_number, previous_total, new_total, increase_amount,
			committed_at_change, spent_at_change, remaining_at_change, change_reason, approved_by, effective_date, created_at`

	now := time.Now()
	if version.ID == uuid.Nil {
		version.ID = uuid.New()
	}
	if version.CreatedAt.IsZero() {
		version.CreatedAt = now
	}
	if version.EffectiveDate.IsZero() {
		version.EffectiveDate = now
	}

	var bv BudgetVersion
	err := r.pool.QueryRow(ctx, query,
		version.ID,
		version.ProjectID,
		version.VersionNumber,
		version.PreviousTotal,
		version.NewTotal,
		version.IncreaseAmount,
		version.CommittedAtChange,
		version.SpentAtChange,
		version.RemainingAtChange,
		version.ChangeReason,
		version.ApprovedBy,
		version.EffectiveDate,
		version.CreatedAt,
	).Scan(
		&bv.ID,
		&bv.ProjectID,
		&bv.VersionNumber,
		&bv.PreviousTotal,
		&bv.NewTotal,
		&bv.IncreaseAmount,
		&bv.CommittedAtChange,
		&bv.SpentAtChange,
		&bv.RemainingAtChange,
		&bv.ChangeReason,
		&bv.ApprovedBy,
		&bv.EffectiveDate,
		&bv.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating budget version: %w", err)
	}

	return &bv, nil
}

func (r *repository) ListBudgetVersions(ctx context.Context, projectID uuid.UUID) ([]BudgetVersion, error) {
	query := `
		SELECT id, project_id, version_number, previous_total, new_total, increase_amount,
			committed_at_change, spent_at_change, remaining_at_change, change_reason, approved_by, effective_date, created_at
		FROM budget_versions
		WHERE project_id = $1
		ORDER BY version_number ASC`

	rows, err := r.pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing budget versions: %w", err)
	}
	defer rows.Close()

	var versions []BudgetVersion
	for rows.Next() {
		var bv BudgetVersion
		err := rows.Scan(
			&bv.ID,
			&bv.ProjectID,
			&bv.VersionNumber,
			&bv.PreviousTotal,
			&bv.NewTotal,
			&bv.IncreaseAmount,
			&bv.CommittedAtChange,
			&bv.SpentAtChange,
			&bv.RemainingAtChange,
			&bv.ChangeReason,
			&bv.ApprovedBy,
			&bv.EffectiveDate,
			&bv.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning budget version: %w", err)
		}
		versions = append(versions, bv)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating budget versions: %w", err)
	}

	return versions, nil
}

func (r *repository) CreateIncreaseRequest(ctx context.Context, req *BudgetIncreaseRequest) (*BudgetIncreaseRequest, error) {
	query := `
		INSERT INTO budget_increase_requests (id, project_id, requested_amount, justification, supporting_documents,
			status, requested_by, approved_by, approved_at, rejected_reason, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING id, project_id, requested_amount, justification, supporting_documents,
			status, requested_by, approved_by, approved_at, rejected_reason, created_at, updated_at`

	now := time.Now()
	if req.ID == uuid.Nil {
		req.ID = uuid.New()
	}
	if req.CreatedAt.IsZero() {
		req.CreatedAt = now
	}
	if req.UpdatedAt.IsZero() {
		req.UpdatedAt = now
	}

	docsJSON, err := json.Marshal(req.SupportingDocuments)
	if err != nil {
		return nil, fmt.Errorf("marshaling supporting documents: %w", err)
	}

	var bir BudgetIncreaseRequest
	var docsBytes []byte
	err = r.pool.QueryRow(ctx, query,
		req.ID,
		req.ProjectID,
		req.RequestedAmount,
		req.Justification,
		docsJSON,
		req.Status,
		req.RequestedBy,
		req.ApprovedBy,
		req.ApprovedAt,
		req.RejectedReason,
		req.CreatedAt,
		req.UpdatedAt,
	).Scan(
		&bir.ID,
		&bir.ProjectID,
		&bir.RequestedAmount,
		&bir.Justification,
		&docsBytes,
		&bir.Status,
		&bir.RequestedBy,
		&bir.ApprovedBy,
		&bir.ApprovedAt,
		&bir.RejectedReason,
		&bir.CreatedAt,
		&bir.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating increase request: %w", err)
	}

	if err := json.Unmarshal(docsBytes, &bir.SupportingDocuments); err != nil {
		bir.SupportingDocuments = []string{}
	}

	return &bir, nil
}

func (r *repository) GetIncreaseRequest(ctx context.Context, id uuid.UUID) (*BudgetIncreaseRequest, error) {
	query := `
		SELECT id, project_id, requested_amount, justification, supporting_documents,
			status, requested_by, approved_by, approved_at, rejected_reason, created_at, updated_at
		FROM budget_increase_requests
		WHERE id = $1`

	var bir BudgetIncreaseRequest
	var docsBytes []byte
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&bir.ID,
		&bir.ProjectID,
		&bir.RequestedAmount,
		&bir.Justification,
		&docsBytes,
		&bir.Status,
		&bir.RequestedBy,
		&bir.ApprovedBy,
		&bir.ApprovedAt,
		&bir.RejectedReason,
		&bir.CreatedAt,
		&bir.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncreaseRequestNotFound
		}
		return nil, fmt.Errorf("getting increase request: %w", err)
	}

	if err := json.Unmarshal(docsBytes, &bir.SupportingDocuments); err != nil {
		bir.SupportingDocuments = []string{}
	}

	return &bir, nil
}

func (r *repository) ListIncreaseRequests(ctx context.Context, projectID uuid.UUID) ([]BudgetIncreaseRequest, error) {
	query := `
		SELECT id, project_id, requested_amount, justification, supporting_documents,
			status, requested_by, approved_by, approved_at, rejected_reason, created_at, updated_at
		FROM budget_increase_requests
		WHERE project_id = $1
		ORDER BY created_at DESC`

	rows, err := r.pool.Query(ctx, query, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing increase requests: %w", err)
	}
	defer rows.Close()

	var requests []BudgetIncreaseRequest
	for rows.Next() {
		var bir BudgetIncreaseRequest
		var docsBytes []byte
		err := rows.Scan(
			&bir.ID,
			&bir.ProjectID,
			&bir.RequestedAmount,
			&bir.Justification,
			&docsBytes,
			&bir.Status,
			&bir.RequestedBy,
			&bir.ApprovedBy,
			&bir.ApprovedAt,
			&bir.RejectedReason,
			&bir.CreatedAt,
			&bir.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning increase request: %w", err)
		}

		if err := json.Unmarshal(docsBytes, &bir.SupportingDocuments); err != nil {
			bir.SupportingDocuments = []string{}
		}

		requests = append(requests, bir)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating increase requests: %w", err)
	}

	return requests, nil
}

func (r *repository) UpdateIncreaseRequest(ctx context.Context, req *BudgetIncreaseRequest) (*BudgetIncreaseRequest, error) {
	query := `
		UPDATE budget_increase_requests
		SET status = $2, approved_by = $3, approved_at = $4, rejected_reason = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING id, project_id, requested_amount, justification, supporting_documents,
			status, requested_by, approved_by, approved_at, rejected_reason, created_at, updated_at`

	var bir BudgetIncreaseRequest
	var docsBytes []byte
	err := r.pool.QueryRow(ctx, query,
		req.ID,
		req.Status,
		req.ApprovedBy,
		req.ApprovedAt,
		req.RejectedReason,
	).Scan(
		&bir.ID,
		&bir.ProjectID,
		&bir.RequestedAmount,
		&bir.Justification,
		&docsBytes,
		&bir.Status,
		&bir.RequestedBy,
		&bir.ApprovedBy,
		&bir.ApprovedAt,
		&bir.RejectedReason,
		&bir.CreatedAt,
		&bir.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrIncreaseRequestNotFound
		}
		return nil, fmt.Errorf("updating increase request: %w", err)
	}

	if err := json.Unmarshal(docsBytes, &bir.SupportingDocuments); err != nil {
		bir.SupportingDocuments = []string{}
	}

	return &bir, nil
}

func (r *repository) GetTotalWBSAllocations(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `SELECT COALESCE(SUM(allocated_budget), 0) FROM wbs_allocations WHERE project_id = $1`

	var total float64
	err := r.pool.QueryRow(ctx, query, projectID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("getting total WBS allocations: %w", err)
	}

	return total, nil
}

func (r *repository) GetWBSUsageSummary(ctx context.Context, projectID uuid.UUID) (committed float64, spent float64, err error) {
	query := `SELECT COALESCE(SUM(committed_amount), 0), COALESCE(SUM(spent_amount), 0) FROM wbs_allocations WHERE project_id = $1`

	err = r.pool.QueryRow(ctx, query, projectID).Scan(&committed, &spent)
	if err != nil {
		return 0, 0, fmt.Errorf("getting WBS usage summary: %w", err)
	}

	return committed, spent, nil
}

func (r *repository) GetPendingPRTotal(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(estimated_value), 0)
		FROM purchase_requests
		WHERE project_id = $1
		  AND status IN ('pending', 'submitted')`

	var total float64
	err := r.pool.QueryRow(ctx, query, projectID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("getting pending PR total: %w", err)
	}

	return total, nil
}
