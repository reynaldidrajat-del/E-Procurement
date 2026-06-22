package purchaserequests

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the purchase requests service.
type Repository interface {
	// Purchase Requests
	CreatePurchaseRequest(ctx context.Context, arg db.CreatePurchaseRequestParams) (db.PurchaseRequest, error)
	GetPurchaseRequestByID(ctx context.Context, id uuid.UUID) (db.PurchaseRequest, error)
	ListPurchaseRequests(ctx context.Context, arg db.ListPurchaseRequestsParams) ([]db.PurchaseRequest, error)
	ListPurchaseRequestsByProject(ctx context.Context, arg db.ListPurchaseRequestsByProjectParams) ([]db.PurchaseRequest, error)
	ListPurchaseRequestsByStatus(ctx context.Context, arg db.ListPurchaseRequestsByStatusParams) ([]db.PurchaseRequest, error)
	UpdatePurchaseRequestStatus(ctx context.Context, id uuid.UUID, status string) error
	SubmitPurchaseRequest(ctx context.Context, id uuid.UUID, submittedBy pgtype.UUID) error
	UpdateBudgetCheckResult(ctx context.Context, id uuid.UUID, passed pgtype.Bool) error
	UpdatePurchaseRequestEstimatedValue(ctx context.Context, id uuid.UUID, value pgtype.Numeric) error
	ListApprovedPurchaseRequests(ctx context.Context, limit, offset int32) ([]db.PurchaseRequest, error)
	CountApprovedPurchaseRequests(ctx context.Context) (int64, error)
	GetNextPRSequence(ctx context.Context, year string) (int64, error)

	// Line Items
	CreatePRLineItem(ctx context.Context, arg db.CreatePRLineItemParams) (db.PrLineItem, error)
	ListPRLineItems(ctx context.Context, prID uuid.UUID) ([]db.PrLineItem, error)
	CountPRLineItems(ctx context.Context, prID uuid.UUID) (int64, error)

	// BOQ Line Selections (PR ↔ BOQ integration)
	CreatePRBOQLines(ctx context.Context, records []PRBOQLineRecord) error
	GetPRBOQLines(ctx context.Context, prID uuid.UUID) ([]PRBOQLineRecord, error)

	// PR Addendum Lines
	CreatePRAddendumLines(ctx context.Context, records []PRAddendumLineRecord) error
	GetPRAddendumLines(ctx context.Context, prID uuid.UUID) ([]PRAddendumLineRecord, error)

	// Validation helpers
	GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error)
	GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error)
	GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error)
	GetBudgetLineByKeys(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (db.BudgetLine, error)
	GetWBSRemainingBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error)

	// Procurement plan linkage check
	CheckProcurementPlanLinkage(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (bool, error)
}

// repository implements Repository using sqlc queries.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new purchase requests repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) CreatePurchaseRequest(ctx context.Context, arg db.CreatePurchaseRequestParams) (db.PurchaseRequest, error) {
	return r.queries.CreatePurchaseRequest(ctx, arg)
}

func (r *repository) GetPurchaseRequestByID(ctx context.Context, id uuid.UUID) (db.PurchaseRequest, error) {
	return r.queries.GetPurchaseRequestByID(ctx, id)
}

func (r *repository) ListPurchaseRequests(ctx context.Context, arg db.ListPurchaseRequestsParams) ([]db.PurchaseRequest, error) {
	return r.queries.ListPurchaseRequests(ctx, arg)
}

func (r *repository) ListPurchaseRequestsByProject(ctx context.Context, arg db.ListPurchaseRequestsByProjectParams) ([]db.PurchaseRequest, error) {
	return r.queries.ListPurchaseRequestsByProject(ctx, arg)
}

func (r *repository) ListPurchaseRequestsByStatus(ctx context.Context, arg db.ListPurchaseRequestsByStatusParams) ([]db.PurchaseRequest, error) {
	return r.queries.ListPurchaseRequestsByStatus(ctx, arg)
}

func (r *repository) UpdatePurchaseRequestStatus(ctx context.Context, id uuid.UUID, status string) error {
	return r.queries.UpdatePurchaseRequestStatus(ctx, db.UpdatePurchaseRequestStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *repository) SubmitPurchaseRequest(ctx context.Context, id uuid.UUID, submittedBy pgtype.UUID) error {
	return r.queries.SubmitPurchaseRequest(ctx, db.SubmitPurchaseRequestParams{
		ID:          id,
		SubmittedBy: submittedBy,
	})
}

func (r *repository) UpdateBudgetCheckResult(ctx context.Context, id uuid.UUID, passed pgtype.Bool) error {
	return r.queries.UpdateBudgetCheckResult(ctx, db.UpdateBudgetCheckResultParams{
		ID:                id,
		BudgetCheckPassed: passed,
	})
}

func (r *repository) UpdatePurchaseRequestEstimatedValue(ctx context.Context, id uuid.UUID, value pgtype.Numeric) error {
	return r.queries.UpdatePurchaseRequestEstimatedValue(ctx, db.UpdatePurchaseRequestEstimatedValueParams{
		ID:             id,
		EstimatedValue: value,
	})
}

func (r *repository) ListApprovedPurchaseRequests(ctx context.Context, limit, offset int32) ([]db.PurchaseRequest, error) {
	return r.queries.ListApprovedPurchaseRequests(ctx, db.ListApprovedPurchaseRequestsParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *repository) CountApprovedPurchaseRequests(ctx context.Context) (int64, error) {
	return r.queries.CountApprovedPurchaseRequests(ctx)
}

func (r *repository) GetNextPRSequence(ctx context.Context, year string) (int64, error) {
	seq, err := r.queries.GetNextPRSequence(ctx, pgtype.Text{String: year, Valid: true})
	return int64(seq), err
}
func (r *repository) CreatePRLineItem(ctx context.Context, arg db.CreatePRLineItemParams) (db.PrLineItem, error) {
	return r.queries.CreatePRLineItem(ctx, arg)
}

func (r *repository) ListPRLineItems(ctx context.Context, prID uuid.UUID) ([]db.PrLineItem, error) {
	return r.queries.ListPRLineItems(ctx, prID)
}

func (r *repository) CountPRLineItems(ctx context.Context, prID uuid.UUID) (int64, error) {
	return r.queries.CountPRLineItems(ctx, prID)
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

func (r *repository) GetBudgetLineByKeys(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (db.BudgetLine, error) {
	return r.queries.GetBudgetLineByKeys(ctx, db.GetBudgetLineByKeysParams{
		ProjectID:  projectID,
		WbsID:      wbsID,
		CostCodeID: costCodeID,
	})
}

func (r *repository) GetWBSRemainingBudget(ctx context.Context, projectID, wbsID uuid.UUID) (float64, error) {
	query := `
		WITH budget_line_totals AS (
			SELECT
				COUNT(*) AS line_count,
				COALESCE(SUM(approved_budget - committed_cost - actual_cost), 0) AS remaining_budget
			FROM budget_lines
			WHERE project_id = $1
			  AND wbs_id = $2
			  AND is_unbudgeted IS NOT TRUE
		),
		boq_totals AS (
			SELECT
				COUNT(*) AS line_count,
				COALESCE(SUM(total_price), 0) AS remaining_budget
			FROM boq_lines
			WHERE project_id = $1
			  AND wbs_id = $2
			  AND status = 'active'
		)
		SELECT
			CASE
				WHEN boq_totals.line_count > 0 THEN boq_totals.remaining_budget
				ELSE budget_line_totals.remaining_budget
			END AS remaining_budget,
			budget_line_totals.line_count > 0 OR boq_totals.line_count > 0 AS has_budget_source
		FROM budget_line_totals
		CROSS JOIN boq_totals`

	var remaining float64
	var hasBudgetSource bool
	if err := r.dbtx.QueryRow(ctx, query, projectID, wbsID).Scan(&remaining, &hasBudgetSource); err != nil {
		return 0, fmt.Errorf("getting WBS remaining budget: %w", err)
	}
	if !hasBudgetSource {
		return 0, fmt.Errorf("getting WBS remaining budget: %w", pgx.ErrNoRows)
	}
	return remaining, nil
}

// CheckProcurementPlanLinkage checks if there's an approved procurement plan package
// linked to the given project/WBS/cost code combination.
func (r *repository) CheckProcurementPlanLinkage(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (bool, error) {
	query := `
		SELECT EXISTS(
			SELECT 1 FROM procurement_packages pp
			JOIN procurement_plans pl ON pp.plan_id = pl.id
			WHERE pl.project_id = $1
			AND pp.wbs_id = $2
			AND pp.cost_code_id = $3
			AND pl.status IN ('approved', 'locked')
		)
	`
	row := r.dbtx.QueryRow(ctx, query, projectID, wbsID, costCodeID)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}

// CreatePRBOQLines stores BOQ line selections for a purchase request.
func (r *repository) CreatePRBOQLines(ctx context.Context, records []PRBOQLineRecord) error {
	if len(records) == 0 {
		return nil
	}
	query := `
		INSERT INTO pr_boq_lines (id, pr_id, wbs_id, boq_line_id, quantity, unit_price, total, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	for _, rec := range records {
		_, err := r.dbtx.Exec(ctx, query,
			rec.ID,
			rec.PRID,
			rec.WbsID,
			rec.BOQLineID,
			rec.Quantity,
			rec.UnitPrice,
			rec.Total,
			rec.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("inserting PR BOQ line: %w", err)
		}
	}
	return nil
}

// GetPRBOQLines retrieves all BOQ line selections for a purchase request.
func (r *repository) GetPRBOQLines(ctx context.Context, prID uuid.UUID) ([]PRBOQLineRecord, error) {
	query := `
		SELECT id, pr_id, wbs_id, boq_line_id, quantity, unit_price, total, created_at
		FROM pr_boq_lines
		WHERE pr_id = $1
		ORDER BY created_at ASC`

	rows, err := r.dbtx.Query(ctx, query, prID)
	if err != nil {
		return nil, fmt.Errorf("querying PR BOQ lines: %w", err)
	}
	defer rows.Close()

	var records []PRBOQLineRecord
	for rows.Next() {
		var rec PRBOQLineRecord
		if err := rows.Scan(
			&rec.ID,
			&rec.PRID,
			&rec.WbsID,
			&rec.BOQLineID,
			&rec.Quantity,
			&rec.UnitPrice,
			&rec.Total,
			&rec.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning PR BOQ line: %w", err)
		}
		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating PR BOQ lines: %w", err)
	}

	return records, nil
}

// CreatePRAddendumLines stores PR addendum additions and reductions.
func (r *repository) CreatePRAddendumLines(ctx context.Context, records []PRAddendumLineRecord) error {
	if len(records) == 0 {
		return nil
	}
	query := `
		INSERT INTO pr_addendum_lines (
			id, pr_id, boq_line_id, type, item_description,
			original_quantity, adjusted_quantity, original_unit_price, adjusted_unit_price,
			original_value, adjusted_value, reason, created_by, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)`

	for _, rec := range records {
		var boqLineID any
		if rec.BOQLineID != nil {
			boqLineID = *rec.BOQLineID
		}

		_, err := r.dbtx.Exec(ctx, query,
			rec.ID,
			rec.PRID,
			boqLineID,
			rec.Type,
			rec.ItemDescription,
			nullableFloat64ToNumeric(rec.OriginalQuantity),
			float64ToNumeric(rec.AdjustedQuantity),
			nullableFloat64ToNumeric(rec.OriginalUnitPrice),
			float64ToNumeric(rec.AdjustedUnitPrice),
			nullableFloat64ToNumeric(rec.OriginalValue),
			float64ToNumeric(rec.AdjustedValue),
			rec.Reason,
			rec.CreatedBy,
			rec.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("inserting PR addendum line: %w", err)
		}
	}
	return nil
}

// GetPRAddendumLines retrieves all addendum lines for a purchase request.
func (r *repository) GetPRAddendumLines(ctx context.Context, prID uuid.UUID) ([]PRAddendumLineRecord, error) {
	query := `
		SELECT id, pr_id, boq_line_id, type, item_description,
			original_quantity, adjusted_quantity, original_unit_price, adjusted_unit_price,
			original_value, adjusted_value, reason, created_by, created_at
		FROM pr_addendum_lines
		WHERE pr_id = $1
		ORDER BY created_at ASC`

	rows, err := r.dbtx.Query(ctx, query, prID)
	if err != nil {
		return nil, fmt.Errorf("querying PR addendum lines: %w", err)
	}
	defer rows.Close()

	var records []PRAddendumLineRecord
	for rows.Next() {
		var rec PRAddendumLineRecord
		var boqLineID pgtype.UUID
		var originalQuantity pgtype.Numeric
		var adjustedQuantity pgtype.Numeric
		var originalUnitPrice pgtype.Numeric
		var adjustedUnitPrice pgtype.Numeric
		var originalValue pgtype.Numeric
		var adjustedValue pgtype.Numeric

		if err := rows.Scan(
			&rec.ID,
			&rec.PRID,
			&boqLineID,
			&rec.Type,
			&rec.ItemDescription,
			&originalQuantity,
			&adjustedQuantity,
			&originalUnitPrice,
			&adjustedUnitPrice,
			&originalValue,
			&adjustedValue,
			&rec.Reason,
			&rec.CreatedBy,
			&rec.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scanning PR addendum line: %w", err)
		}

		if boqLineID.Valid {
			id := uuid.UUID(boqLineID.Bytes)
			rec.BOQLineID = &id
		}
		rec.OriginalQuantity = numericToFloat64Ptr(originalQuantity)
		rec.AdjustedQuantity = numericToFloat64(adjustedQuantity)
		rec.OriginalUnitPrice = numericToFloat64Ptr(originalUnitPrice)
		rec.AdjustedUnitPrice = numericToFloat64(adjustedUnitPrice)
		rec.OriginalValue = numericToFloat64Ptr(originalValue)
		rec.AdjustedValue = numericToFloat64(adjustedValue)

		records = append(records, rec)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating PR addendum lines: %w", err)
	}

	return records, nil
}
