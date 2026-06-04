package budget

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Common errors for the budget validator service.
var (
	ErrBudgetLineNotFound    = errors.New("budget line not found for the given project/WBS/cost code combination")
	ErrInsufficientBudget    = errors.New("insufficient budget: requested amount exceeds available budget")
	ErrInvalidAmount         = errors.New("amount must be greater than zero")
	ErrNegativeCommittedCost = errors.New("release amount would result in negative committed cost")
)

// CheckResult represents the result of a budget availability check.
type CheckResult struct {
	Available       bool      `json:"available"`
	BudgetLineID    uuid.UUID `json:"budget_line_id"`
	ApprovedBudget  float64   `json:"approved_budget"`
	CommittedCost   float64   `json:"committed_cost"`
	AvailableBudget float64   `json:"available_budget"`
	RequestedAmount float64   `json:"requested_amount"`
	Shortfall       float64   `json:"shortfall,omitempty"`
}

// TxBeginner defines the interface for beginning database transactions.
// This is satisfied by pgx.Pool and pgx.Conn.
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Validator provides budget validation operations with row-level locking
// to ensure concurrent budget checks on the same budget line are processed
// sequentially via SELECT FOR UPDATE.
type Validator interface {
	// CheckBudgetAvailability checks if the requested amount is within the available
	// budget for the given project/WBS/cost code combination.
	// Uses SELECT FOR UPDATE for row-level locking within a transaction.
	CheckBudgetAvailability(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID, amount float64) (*CheckResult, error)

	// AddCommittedCost increases the committed cost for a budget line.
	// Used when a PO is issued or a PR is approved.
	AddCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error

	// ReleaseCommittedCost decreases the committed cost for a budget line.
	// Used when a PO is cancelled.
	ReleaseCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error
}

// validator implements the Validator interface.
type validator struct {
	txBeginner TxBeginner
	queries    *db.Queries

	// mu provides sequential processing for concurrent budget checks
	// on the same budget line. The database-level SELECT FOR UPDATE handles
	// the actual locking, but this mutex serializes access at the application
	// level to prevent connection pool exhaustion under high contention.
	mu sync.Mutex
}

// NewValidator creates a new budget validator service.
// txBeginner should be a *pgxpool.Pool or *pgx.Conn that can begin transactions.
// queries is the sqlc-generated Queries instance for non-transactional reads.
func NewValidator(txBeginner TxBeginner, queries *db.Queries) Validator {
	return &validator{
		txBeginner: txBeginner,
		queries:    queries,
	}
}

func (v *validator) CheckBudgetAvailability(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID, amount float64) (*CheckResult, error) {
	if amount <= 0 {
		return nil, ErrInvalidAmount
	}

	// Serialize concurrent budget checks at the application level.
	// The database SELECT FOR UPDATE provides the actual row-level lock,
	// but this prevents excessive blocked connections under high contention.
	v.mu.Lock()
	defer v.mu.Unlock()

	// Begin a transaction to use SELECT FOR UPDATE
	tx, err := v.txBeginner.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Error().Err(err).Msg("failed to rollback budget check transaction")
		}
	}()

	// Use the transaction-scoped queries with SELECT FOR UPDATE
	txQueries := v.queries.WithTx(tx)

	// Acquire row-level lock on the budget line
	budgetLine, err := txQueries.GetBudgetLineByKeysForUpdate(ctx, db.GetBudgetLineByKeysForUpdateParams{
		ProjectID:  projectID,
		WbsID:      wbsID,
		CostCodeID: costCodeID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBudgetLineNotFound
		}
		return nil, fmt.Errorf("getting budget line for update: %w", err)
	}

	// Calculate available budget = approved_budget - committed_cost
	approved := numericToFloat64(budgetLine.ApprovedBudget)
	committed := numericToFloat64(budgetLine.CommittedCost)
	available := approved - committed

	result := &CheckResult{
		BudgetLineID:    budgetLine.ID,
		ApprovedBudget:  approved,
		CommittedCost:   committed,
		AvailableBudget: available,
		RequestedAmount: amount,
	}

	if amount > available {
		result.Available = false
		result.Shortfall = amount - available
	} else {
		result.Available = true
	}

	// Commit the transaction (releases the row lock)
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing budget check transaction: %w", err)
	}

	log.Debug().
		Str("project_id", projectID.String()).
		Str("wbs_id", wbsID.String()).
		Str("cost_code_id", costCodeID.String()).
		Float64("requested", amount).
		Float64("available", available).
		Bool("sufficient", result.Available).
		Msg("budget availability checked")

	return result, nil
}

func (v *validator) AddCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	// Use a transaction with SELECT FOR UPDATE to ensure atomicity
	tx, err := v.txBeginner.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Error().Err(err).Msg("failed to rollback add committed cost transaction")
		}
	}()

	txQueries := v.queries.WithTx(tx)

	// Lock the row first to prevent concurrent modifications
	_, err = txQueries.GetBudgetLineForUpdate(ctx, budgetLineID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBudgetLineNotFound
		}
		return fmt.Errorf("locking budget line: %w", err)
	}

	// Add committed cost
	err = txQueries.AddCommittedCost(ctx, db.AddCommittedCostParams{
		ID:            budgetLineID,
		CommittedCost: float64ToNumeric(amount),
	})
	if err != nil {
		return fmt.Errorf("adding committed cost: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing add committed cost: %w", err)
	}

	log.Info().
		Str("budget_line_id", budgetLineID.String()).
		Float64("amount", amount).
		Msg("committed cost added")

	return nil
}

func (v *validator) ReleaseCommittedCost(ctx context.Context, budgetLineID uuid.UUID, amount float64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}

	// Use a transaction with SELECT FOR UPDATE to ensure atomicity
	tx, err := v.txBeginner.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Error().Err(err).Msg("failed to rollback release committed cost transaction")
		}
	}()

	txQueries := v.queries.WithTx(tx)

	// Lock the row and check current committed cost
	budgetLine, err := txQueries.GetBudgetLineForUpdate(ctx, budgetLineID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrBudgetLineNotFound
		}
		return fmt.Errorf("locking budget line: %w", err)
	}

	// Verify release won't result in negative committed cost
	currentCommitted := numericToFloat64(budgetLine.CommittedCost)
	if amount > currentCommitted {
		return ErrNegativeCommittedCost
	}

	// Release committed cost
	err = txQueries.ReleaseCommittedCost(ctx, db.ReleaseCommittedCostParams{
		ID:            budgetLineID,
		CommittedCost: float64ToNumeric(amount),
	})
	if err != nil {
		return fmt.Errorf("releasing committed cost: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing release committed cost: %w", err)
	}

	log.Info().
		Str("budget_line_id", budgetLineID.String()).
		Float64("amount", amount).
		Msg("committed cost released")

	return nil
}

// numericToFloat64 converts pgtype.Numeric to float64.
func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

// float64ToNumeric converts float64 to pgtype.Numeric.
func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}
