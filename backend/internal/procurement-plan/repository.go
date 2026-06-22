package procurementplan

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the procurement plan service.
type Repository interface {
	// Plans
	CreateProcurementPlan(ctx context.Context, arg db.CreateProcurementPlanParams) (db.ProcurementPlan, error)
	GetProcurementPlanByID(ctx context.Context, id uuid.UUID) (db.ProcurementPlan, error)
	ListProcurementPlans(ctx context.Context, limit, offset int32, search string) ([]db.ProcurementPlan, error)
	CountProcurementPlans(ctx context.Context, search string) (int64, error)
	ListProcurementPlansByProject(ctx context.Context, arg db.ListProcurementPlansByProjectParams) ([]db.ProcurementPlan, error)
	UpdateProcurementPlan(ctx context.Context, arg db.UpdateProcurementPlanParams) (db.ProcurementPlan, error)
	ApproveProcurementPlan(ctx context.Context, arg db.ApproveProcurementPlanParams) error
	LockProcurementPlan(ctx context.Context, id uuid.UUID) error

	// Packages
	CreateProcurementPackage(ctx context.Context, arg db.CreateProcurementPackageParams) (db.ProcurementPackage, error)
	GetProcurementPackageByID(ctx context.Context, id uuid.UUID) (db.ProcurementPackage, error)
	ListProcurementPackagesByPlan(ctx context.Context, planID uuid.UUID) ([]db.ProcurementPackage, error)
	UpdateProcurementPackage(ctx context.Context, arg db.UpdateProcurementPackageParams) (db.ProcurementPackage, error)
	SumPackageEstimatedValueByPlan(ctx context.Context, planID uuid.UUID) (pgtype.Numeric, error)

	// Validation helpers
	GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error)
	GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error)
	GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error)
	GetActiveProjectBudgetTotal(ctx context.Context, projectID uuid.UUID) (float64, error)
	GetBudgetLineByProjectWBSCostCode(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (db.BudgetLine, error)
	GetWBSAllocatedBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error)
}

// repository implements Repository using sqlc queries.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new procurement plan repository.
func NewRepository(queries *db.Queries, dbtx ...db.DBTX) Repository {
	var queryable db.DBTX
	if len(dbtx) > 0 {
		queryable = dbtx[0]
	}

	return &repository{queries: queries, dbtx: queryable}
}

func (r *repository) CreateProcurementPlan(ctx context.Context, arg db.CreateProcurementPlanParams) (db.ProcurementPlan, error) {
	return r.queries.CreateProcurementPlan(ctx, arg)
}

func (r *repository) GetProcurementPlanByID(ctx context.Context, id uuid.UUID) (db.ProcurementPlan, error) {
	return r.queries.GetProcurementPlanByID(ctx, id)
}

func (r *repository) ListProcurementPlans(ctx context.Context, limit, offset int32, search string) ([]db.ProcurementPlan, error) {
	if r.dbtx == nil {
		return nil, errors.New("database connection not configured")
	}

	const query = `
		SELECT pl.id, pl.project_id, pl.plan_name, pl.fiscal_year, pl.status,
		       pl.approved_by, pl.approved_at, pl.locked_at, pl.created_by,
		       pl.created_at, pl.updated_at
		FROM procurement_plans pl
		JOIN projects p ON p.id = pl.project_id
		WHERE ($3 = '' OR pl.plan_name ILIKE '%' || $3 || '%' OR p.project_code ILIKE '%' || $3 || '%' OR p.name ILIKE '%' || $3 || '%')
		ORDER BY pl.created_at DESC
		LIMIT $1 OFFSET $2`

	rows, err := r.dbtx.Query(ctx, query, limit, offset, search)
	if err != nil {
		return nil, fmt.Errorf("list procurement plans: %w", err)
	}
	defer rows.Close()

	plans := []db.ProcurementPlan{}
	for rows.Next() {
		var plan db.ProcurementPlan
		if err := rows.Scan(
			&plan.ID,
			&plan.ProjectID,
			&plan.PlanName,
			&plan.FiscalYear,
			&plan.Status,
			&plan.ApprovedBy,
			&plan.ApprovedAt,
			&plan.LockedAt,
			&plan.CreatedBy,
			&plan.CreatedAt,
			&plan.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan procurement plan: %w", err)
		}
		plans = append(plans, plan)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate procurement plans: %w", err)
	}

	return plans, nil
}

func (r *repository) CountProcurementPlans(ctx context.Context, search string) (int64, error) {
	if r.dbtx == nil {
		return 0, errors.New("database connection not configured")
	}

	const query = `
		SELECT COUNT(*)
		FROM procurement_plans pl
		JOIN projects p ON p.id = pl.project_id
		WHERE ($1 = '' OR pl.plan_name ILIKE '%' || $1 || '%' OR p.project_code ILIKE '%' || $1 || '%' OR p.name ILIKE '%' || $1 || '%')`

	var total int64
	if err := r.dbtx.QueryRow(ctx, query, search).Scan(&total); err != nil {
		return 0, fmt.Errorf("count procurement plans: %w", err)
	}

	return total, nil
}

func (r *repository) ListProcurementPlansByProject(ctx context.Context, arg db.ListProcurementPlansByProjectParams) ([]db.ProcurementPlan, error) {
	return r.queries.ListProcurementPlansByProject(ctx, arg)
}

func (r *repository) UpdateProcurementPlan(ctx context.Context, arg db.UpdateProcurementPlanParams) (db.ProcurementPlan, error) {
	return r.queries.UpdateProcurementPlan(ctx, arg)
}

func (r *repository) ApproveProcurementPlan(ctx context.Context, arg db.ApproveProcurementPlanParams) error {
	return r.queries.ApproveProcurementPlan(ctx, arg)
}

func (r *repository) LockProcurementPlan(ctx context.Context, id uuid.UUID) error {
	return r.queries.LockProcurementPlan(ctx, id)
}

func (r *repository) CreateProcurementPackage(ctx context.Context, arg db.CreateProcurementPackageParams) (db.ProcurementPackage, error) {
	return r.queries.CreateProcurementPackage(ctx, arg)
}

func (r *repository) GetProcurementPackageByID(ctx context.Context, id uuid.UUID) (db.ProcurementPackage, error) {
	return r.queries.GetProcurementPackageByID(ctx, id)
}

func (r *repository) ListProcurementPackagesByPlan(ctx context.Context, planID uuid.UUID) ([]db.ProcurementPackage, error) {
	return r.queries.ListProcurementPackagesByPlan(ctx, planID)
}

func (r *repository) UpdateProcurementPackage(ctx context.Context, arg db.UpdateProcurementPackageParams) (db.ProcurementPackage, error) {
	return r.queries.UpdateProcurementPackage(ctx, arg)
}

func (r *repository) SumPackageEstimatedValueByPlan(ctx context.Context, planID uuid.UUID) (pgtype.Numeric, error) {
	return r.queries.SumPackageEstimatedValueByPlan(ctx, planID)
}

func (r *repository) GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error) {
	return r.queries.GetProjectByID(ctx, id)
}

func (r *repository) GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error) {
	return r.queries.GetWBSByID(ctx, id)
}

func (r *repository) GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error) {
	return r.queries.GetCostCodeByID(ctx, id)
}

func (r *repository) GetActiveProjectBudgetTotal(ctx context.Context, projectID uuid.UUID) (float64, error) {
	if r.dbtx == nil {
		return 0, errors.New("database connection not configured")
	}

	const query = `
		SELECT COALESCE(total_amount, 0)
		FROM project_budgets
		WHERE project_id = $1
		  AND status IN ('active', 'revised')
		ORDER BY version DESC
		LIMIT 1`

	var total float64
	if err := r.dbtx.QueryRow(ctx, query, projectID).Scan(&total); err != nil {
		return 0, fmt.Errorf("get active project budget total: %w", err)
	}

	return total, nil
}

func (r *repository) GetBudgetLineByProjectWBSCostCode(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (db.BudgetLine, error) {
	return r.queries.GetBudgetLineByKeys(ctx, db.GetBudgetLineByKeysParams{
		ProjectID:  projectID,
		WbsID:      wbsID,
		CostCodeID: costCodeID,
	})
}

func (r *repository) GetWBSAllocatedBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error) {
	if r.dbtx == nil {
		return 0, errors.New("database connection not configured")
	}

	const query = `
		WITH RECURSIVE descendants AS (
			SELECT id
			FROM wbs
			WHERE project_id = $1 AND id = $2

			UNION ALL

			SELECT child.id
			FROM wbs child
			JOIN descendants parent ON child.parent_id = parent.id
			WHERE child.project_id = $1
		),
		line_totals AS (
			SELECT
				wbs_id,
				COUNT(*) AS line_count,
				COALESCE(SUM(approved_budget), 0) AS allocated_budget
			FROM budget_lines
			WHERE project_id = $1
			  AND wbs_id IN (SELECT id FROM descendants)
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
			  AND wbs_id IN (SELECT id FROM descendants)
			  AND status = 'active'
			GROUP BY wbs_id
		),
		source_totals AS (
			SELECT
				descendants.id AS wbs_id,
				CASE
					WHEN boq_totals.line_count > 0 THEN boq_totals.boq_total
					ELSE COALESCE(line_totals.allocated_budget, 0)
				END AS allocated_budget
			FROM descendants
			LEFT JOIN line_totals ON line_totals.wbs_id = descendants.id
			LEFT JOIN boq_totals ON boq_totals.wbs_id = descendants.id
		)
		SELECT COALESCE(SUM(allocated_budget), 0)
		FROM source_totals`

	var allocatedBudget float64
	if err := r.dbtx.QueryRow(ctx, query, projectID, wbsID).Scan(&allocatedBudget); err != nil {
		return 0, fmt.Errorf("get WBS allocated budget: %w", err)
	}

	return allocatedBudget, nil
}
