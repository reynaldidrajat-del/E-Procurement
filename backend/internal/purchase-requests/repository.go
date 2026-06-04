package purchaserequests

import (
	"context"

	"github.com/google/uuid"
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

	// Validation helpers
	GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error)
	GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error)
	GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error)
	GetBudgetLineByKeys(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) (db.BudgetLine, error)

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
