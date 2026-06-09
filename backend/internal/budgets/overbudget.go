package budgets

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// OverbudgetStatus contains the result of an overbudget detection check for a project.
type OverbudgetStatus struct {
	IsOverBudget       bool    `json:"is_overbudget"`
	OverbudgetAmount   float64 `json:"overbudget_amount"`
	TotalCommitted     float64 `json:"total_committed"`
	TotalPending       float64 `json:"total_pending"`
	ProjectBudgetTotal float64 `json:"project_budget_total"`
	RemainingBudget    float64 `json:"remaining_budget"`
}

// OverbudgetDetector provides overbudget detection for projects by comparing
// committed WBS amounts plus pending PR values against the project budget total.
type OverbudgetDetector interface {
	// CheckOverbudget calculates whether a project's committed + pending amounts
	// exceed its total budget and returns a detailed status.
	CheckOverbudget(ctx context.Context, projectID uuid.UUID) (*OverbudgetStatus, error)

	// GetPendingPRTotal returns the sum of estimated_value for PRs in pending/submitted status
	// for a given project.
	GetPendingPRTotal(ctx context.Context, projectID uuid.UUID) (float64, error)
}

// overbudgetDetector implements OverbudgetDetector using direct database queries.
type overbudgetDetector struct {
	pool *pgxpool.Pool
}

// NewOverbudgetDetector creates a new OverbudgetDetector.
func NewOverbudgetDetector(pool *pgxpool.Pool) OverbudgetDetector {
	return &overbudgetDetector{pool: pool}
}

// CheckOverbudget performs the overbudget detection logic:
//   - Gets the project budget total (latest active version from project_budgets)
//   - Gets the sum of all WBS committed_amount from wbs_allocations
//   - Gets the sum of pending PR values (status = 'pending' or 'submitted') from purchase_requests
//   - Flags overbudget when (totalCommitted + totalPending) > projectBudgetTotal
func (d *overbudgetDetector) CheckOverbudget(ctx context.Context, projectID uuid.UUID) (*OverbudgetStatus, error) {
	// 1. Get project budget total from latest active/revised version
	projectBudgetTotal, err := d.getProjectBudgetTotal(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("getting project budget total: %w", err)
	}

	// 2. Get sum of all WBS committed amounts
	totalCommitted, err := d.getTotalWBSCommitted(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("getting total WBS committed: %w", err)
	}

	// 3. Get sum of pending PR values
	totalPending, err := d.GetPendingPRTotal(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("getting pending PR total: %w", err)
	}

	// 4. Calculate overbudget status
	totalUsage := totalCommitted + totalPending
	remainingBudget := projectBudgetTotal - totalUsage
	isOverBudget := totalUsage > projectBudgetTotal

	overbudgetAmount := 0.0
	if isOverBudget {
		overbudgetAmount = totalUsage - projectBudgetTotal
	}

	return &OverbudgetStatus{
		IsOverBudget:       isOverBudget,
		OverbudgetAmount:   overbudgetAmount,
		TotalCommitted:     totalCommitted,
		TotalPending:       totalPending,
		ProjectBudgetTotal: projectBudgetTotal,
		RemainingBudget:    remainingBudget,
	}, nil
}

// GetPendingPRTotal returns the sum of estimated_value for purchase requests
// with status 'pending' or 'submitted' for the given project.
func (d *overbudgetDetector) GetPendingPRTotal(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(estimated_value), 0)
		FROM purchase_requests
		WHERE project_id = $1
		  AND status IN ('pending', 'submitted')`

	var total float64
	err := d.pool.QueryRow(ctx, query, projectID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("querying pending PR total: %w", err)
	}

	return total, nil
}

// getProjectBudgetTotal returns the total_amount from the latest project budget version.
func (d *overbudgetDetector) getProjectBudgetTotal(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(total_amount, 0)
		FROM project_budgets
		WHERE project_id = $1
		ORDER BY version DESC
		LIMIT 1`

	var total float64
	err := d.pool.QueryRow(ctx, query, projectID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("querying project budget total: %w", err)
	}

	return total, nil
}

// getTotalWBSCommitted returns the sum of committed_amount from all WBS allocations for a project.
func (d *overbudgetDetector) getTotalWBSCommitted(ctx context.Context, projectID uuid.UUID) (float64, error) {
	query := `
		SELECT COALESCE(SUM(committed_amount), 0)
		FROM wbs_allocations
		WHERE project_id = $1`

	var total float64
	err := d.pool.QueryRow(ctx, query, projectID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("querying total WBS committed: %w", err)
	}

	return total, nil
}
