package budgets

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// BudgetTransferItemDraft is the repository input for a transfer item.
type BudgetTransferItemDraft struct {
	FromBudgetLineID uuid.UUID
	ToBudgetLineID   uuid.UUID
	Amount           pgtype.Numeric
	Notes            pgtype.Text
}

// Repository defines the data access interface for budget management.
type Repository interface {
	// Budget line CRUD
	CreateBudgetLine(ctx context.Context, arg db.CreateBudgetLineParams) (db.BudgetLine, error)
	CreateBudgetLineWithFlags(ctx context.Context, arg db.CreateBudgetLineWithFlagsParams) (db.BudgetLine, error)
	GetBudgetLineByID(ctx context.Context, id uuid.UUID) (db.BudgetLine, error)
	GetBudgetLineByKeys(ctx context.Context, arg db.GetBudgetLineByKeysParams) (db.BudgetLine, error)
	GetBudgetLineByKeysForUpdate(ctx context.Context, arg db.GetBudgetLineByKeysForUpdateParams) (db.BudgetLine, error)
	ListBudgetLinesByProject(ctx context.Context, projectID uuid.UUID) ([]db.BudgetLine, error)
	CountBudgetLinesByProject(ctx context.Context, projectID uuid.UUID) (int64, error)
	UpdateBudgetLine(ctx context.Context, arg db.UpdateBudgetLineParams) (db.BudgetLine, error)
	DeleteBudgetLine(ctx context.Context, id uuid.UUID) error

	// Budget lock/unlock
	LockBudgetLine(ctx context.Context, id uuid.UUID) error
	UnlockBudgetLine(ctx context.Context, id uuid.UUID) error

	// Cost tracking
	AddCommittedCost(ctx context.Context, arg db.AddCommittedCostParams) error
	ReleaseCommittedCost(ctx context.Context, arg db.ReleaseCommittedCostParams) error
	AddActualCost(ctx context.Context, arg db.AddActualCostParams) error

	// Project/WBS/CostCode validation
	GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error)
	GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error)
	GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error)
	ListWBSByProject(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error)
	ListCostCodesByProject(ctx context.Context, projectID uuid.UUID) ([]db.CostCode, error)

	// Approval engine
	FindApprovalMatrix(ctx context.Context, arg db.FindApprovalMatrixParams) (db.ApprovalMatrix, error)
	CreateApprovalRequest(ctx context.Context, arg db.CreateApprovalRequestParams) (db.ApprovalRequest, error)
	ListApprovalMatrixSteps(ctx context.Context, matrixID uuid.UUID) ([]db.ApprovalMatrixStep, error)
	CreateApprovalStep(ctx context.Context, arg db.CreateApprovalStepParams) (db.ApprovalStep, error)

	// Budget transfers
	GetBudgetTransferByID(ctx context.Context, id uuid.UUID) (db.BudgetTransfer, error)
	ListBudgetTransfersByProject(ctx context.Context, projectID uuid.UUID) ([]db.BudgetTransfer, error)
	ListBudgetTransferItemsByTransfer(ctx context.Context, transferID uuid.UUID) ([]db.BudgetTransferItem, error)
	CreateBudgetTransferWithItems(ctx context.Context, arg db.CreateBudgetTransferParams, items []BudgetTransferItemDraft) (db.BudgetTransfer, []db.BudgetTransferItem, error)
	ApproveBudgetTransferAndApply(ctx context.Context, transferID, approvedBy uuid.UUID) (db.BudgetTransfer, error)
	RejectBudgetTransfer(ctx context.Context, arg db.RejectBudgetTransferParams) (db.BudgetTransfer, error)
}

// repository implements Repository using sqlc queries.
type repository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

// NewRepository creates a new budget repository.
func NewRepository(queries *db.Queries, pool *pgxpool.Pool) Repository {
	return &repository{queries: queries, pool: pool}
}

func (r *repository) CreateBudgetLine(ctx context.Context, arg db.CreateBudgetLineParams) (db.BudgetLine, error) {
	return r.queries.CreateBudgetLine(ctx, arg)
}

func (r *repository) CreateBudgetLineWithFlags(ctx context.Context, arg db.CreateBudgetLineWithFlagsParams) (db.BudgetLine, error) {
	return r.queries.CreateBudgetLineWithFlags(ctx, arg)
}

func (r *repository) GetBudgetLineByID(ctx context.Context, id uuid.UUID) (db.BudgetLine, error) {
	return r.queries.GetBudgetLineByID(ctx, id)
}

func (r *repository) GetBudgetLineByKeys(ctx context.Context, arg db.GetBudgetLineByKeysParams) (db.BudgetLine, error) {
	return r.queries.GetBudgetLineByKeys(ctx, arg)
}

func (r *repository) GetBudgetLineByKeysForUpdate(ctx context.Context, arg db.GetBudgetLineByKeysForUpdateParams) (db.BudgetLine, error) {
	return r.queries.GetBudgetLineByKeysForUpdate(ctx, arg)
}

func (r *repository) ListBudgetLinesByProject(ctx context.Context, projectID uuid.UUID) ([]db.BudgetLine, error) {
	return r.queries.ListBudgetLinesByProject(ctx, projectID)
}

func (r *repository) CountBudgetLinesByProject(ctx context.Context, projectID uuid.UUID) (int64, error) {
	return r.queries.CountBudgetLinesByProject(ctx, projectID)
}

func (r *repository) UpdateBudgetLine(ctx context.Context, arg db.UpdateBudgetLineParams) (db.BudgetLine, error) {
	return r.queries.UpdateBudgetLine(ctx, arg)
}

func (r *repository) DeleteBudgetLine(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteBudgetLine(ctx, id)
}

func (r *repository) LockBudgetLine(ctx context.Context, id uuid.UUID) error {
	return r.queries.LockBudgetLine(ctx, id)
}

func (r *repository) UnlockBudgetLine(ctx context.Context, id uuid.UUID) error {
	return r.queries.UnlockBudgetLine(ctx, id)
}

func (r *repository) AddCommittedCost(ctx context.Context, arg db.AddCommittedCostParams) error {
	return r.queries.AddCommittedCost(ctx, arg)
}

func (r *repository) ReleaseCommittedCost(ctx context.Context, arg db.ReleaseCommittedCostParams) error {
	return r.queries.ReleaseCommittedCost(ctx, arg)
}

func (r *repository) AddActualCost(ctx context.Context, arg db.AddActualCostParams) error {
	return r.queries.AddActualCost(ctx, arg)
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

func (r *repository) ListWBSByProject(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error) {
	return r.queries.ListWBSByProject(ctx, projectID)
}

func (r *repository) ListCostCodesByProject(ctx context.Context, projectID uuid.UUID) ([]db.CostCode, error) {
	return r.queries.ListCostCodesByProject(ctx, projectID)
}

func (r *repository) FindApprovalMatrix(ctx context.Context, arg db.FindApprovalMatrixParams) (db.ApprovalMatrix, error) {
	return r.queries.FindApprovalMatrix(ctx, arg)
}

func (r *repository) CreateApprovalRequest(ctx context.Context, arg db.CreateApprovalRequestParams) (db.ApprovalRequest, error) {
	return r.queries.CreateApprovalRequest(ctx, arg)
}

func (r *repository) ListApprovalMatrixSteps(ctx context.Context, matrixID uuid.UUID) ([]db.ApprovalMatrixStep, error) {
	return r.queries.ListApprovalMatrixSteps(ctx, matrixID)
}

func (r *repository) CreateApprovalStep(ctx context.Context, arg db.CreateApprovalStepParams) (db.ApprovalStep, error) {
	return r.queries.CreateApprovalStep(ctx, arg)
}

func (r *repository) ListBudgetTransfersByProject(ctx context.Context, projectID uuid.UUID) ([]db.BudgetTransfer, error) {
	return r.queries.ListBudgetTransfersByProject(ctx, projectID)
}

func (r *repository) GetBudgetTransferByID(ctx context.Context, id uuid.UUID) (db.BudgetTransfer, error) {
	return r.queries.GetBudgetTransferByID(ctx, id)
}

func (r *repository) ListBudgetTransferItemsByTransfer(ctx context.Context, transferID uuid.UUID) ([]db.BudgetTransferItem, error) {
	return r.queries.ListBudgetTransferItemsByTransfer(ctx, transferID)
}

func (r *repository) CreateBudgetTransferWithItems(ctx context.Context, arg db.CreateBudgetTransferParams, items []BudgetTransferItemDraft) (db.BudgetTransfer, []db.BudgetTransferItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.BudgetTransfer{}, nil, err
	}
	defer rollbackUnlessClosed(ctx, tx)

	txQueries := r.queries.WithTx(tx)
	transfer, err := txQueries.CreateBudgetTransfer(ctx, arg)
	if err != nil {
		return db.BudgetTransfer{}, nil, err
	}

	createdItems := make([]db.BudgetTransferItem, 0, len(items))
	for _, item := range items {
		createdItem, err := txQueries.CreateBudgetTransferItem(ctx, db.CreateBudgetTransferItemParams{
			TransferID:       transfer.ID,
			FromBudgetLineID: item.FromBudgetLineID,
			ToBudgetLineID:   item.ToBudgetLineID,
			Amount:           item.Amount,
			Notes:            item.Notes,
		})
		if err != nil {
			return db.BudgetTransfer{}, nil, err
		}
		createdItems = append(createdItems, createdItem)
	}

	if err := tx.Commit(ctx); err != nil {
		return db.BudgetTransfer{}, nil, err
	}

	return transfer, createdItems, nil
}

func (r *repository) ApproveBudgetTransferAndApply(ctx context.Context, transferID, approvedBy uuid.UUID) (db.BudgetTransfer, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return db.BudgetTransfer{}, err
	}
	defer rollbackUnlessClosed(ctx, tx)

	txQueries := r.queries.WithTx(tx)
	transfer, err := txQueries.GetBudgetTransferByID(ctx, transferID)
	if err != nil {
		return db.BudgetTransfer{}, err
	}
	if transfer.Status != "submitted" {
		return db.BudgetTransfer{}, ErrBudgetTransferNotSubmitted
	}

	items, err := txQueries.ListBudgetTransferItemsByTransfer(ctx, transferID)
	if err != nil {
		return db.BudgetTransfer{}, err
	}
	if len(items) == 0 {
		return db.BudgetTransfer{}, ErrBudgetTransferInvalidLine
	}

	for _, item := range items {
		source, destination, err := getLockedBudgetLinePair(ctx, txQueries, item.FromBudgetLineID, item.ToBudgetLineID)
		if err != nil {
			return db.BudgetTransfer{}, err
		}
		if source.ProjectID != transfer.ProjectID || destination.ProjectID != transfer.ProjectID {
			return db.BudgetTransfer{}, ErrBudgetTransferInvalidLine
		}

		amount := numericToFloat64(item.Amount)
		available := numericToFloat64(source.ApprovedBudget) - numericToFloat64(source.CommittedCost)
		if amount > available {
			return db.BudgetTransfer{}, ErrBudgetTransferInsufficientSource
		}

		if err := txQueries.DecreaseBudgetLineAllocation(ctx, db.DecreaseBudgetLineAllocationParams{
			ID:             source.ID,
			ApprovedBudget: item.Amount,
		}); err != nil {
			return db.BudgetTransfer{}, err
		}
		if err := txQueries.IncreaseBudgetLineAllocation(ctx, db.IncreaseBudgetLineAllocationParams{
			ID:             destination.ID,
			ApprovedBudget: item.Amount,
		}); err != nil {
			return db.BudgetTransfer{}, err
		}
	}

	approvedTransfer, err := txQueries.ApproveBudgetTransfer(ctx, db.ApproveBudgetTransferParams{
		ID:         transferID,
		ApprovedBy: pgtype.UUID{Bytes: approvedBy, Valid: true},
	})
	if err != nil {
		return db.BudgetTransfer{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return db.BudgetTransfer{}, err
	}

	return approvedTransfer, nil
}

func (r *repository) RejectBudgetTransfer(ctx context.Context, arg db.RejectBudgetTransferParams) (db.BudgetTransfer, error) {
	return r.queries.RejectBudgetTransfer(ctx, arg)
}

func getLockedBudgetLinePair(ctx context.Context, queries *db.Queries, firstID, secondID uuid.UUID) (db.BudgetLine, db.BudgetLine, error) {
	if firstID == secondID {
		return db.BudgetLine{}, db.BudgetLine{}, ErrBudgetTransferInvalidLine
	}

	var firstLine db.BudgetLine
	var secondLine db.BudgetLine
	var err error

	if firstID.String() < secondID.String() {
		firstLine, err = queries.GetBudgetLineForUpdate(ctx, firstID)
		if err != nil {
			return db.BudgetLine{}, db.BudgetLine{}, err
		}
		secondLine, err = queries.GetBudgetLineForUpdate(ctx, secondID)
		if err != nil {
			return db.BudgetLine{}, db.BudgetLine{}, err
		}
	} else {
		secondLine, err = queries.GetBudgetLineForUpdate(ctx, secondID)
		if err != nil {
			return db.BudgetLine{}, db.BudgetLine{}, err
		}
		firstLine, err = queries.GetBudgetLineForUpdate(ctx, firstID)
		if err != nil {
			return db.BudgetLine{}, db.BudgetLine{}, err
		}
	}

	return firstLine, secondLine, nil
}

func rollbackUnlessClosed(ctx context.Context, tx pgx.Tx) {
	if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		// The caller will return the original operation error; rollback failure is non-actionable here.
		return
	}
}

// numericToFloat64 converts pgtype.Numeric to float64 for response serialization.
func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}
