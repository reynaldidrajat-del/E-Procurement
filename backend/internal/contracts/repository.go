package contracts

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the contracts service.
type Repository interface {
	// Contracts
	CreateContract(ctx context.Context, arg db.CreateContractParams) (db.Contract, error)
	GetContractByID(ctx context.Context, id uuid.UUID) (db.Contract, error)
	GetContractByNumber(ctx context.Context, contractNumber string) (db.Contract, error)
	UpdateContractStatus(ctx context.Context, arg db.UpdateContractStatusParams) error
	UpdateContractValue(ctx context.Context, arg db.UpdateContractValueParams) error
	UpdateContractEndDate(ctx context.Context, arg db.UpdateContractEndDateParams) error
	ListContracts(ctx context.Context, limit, offset int32) ([]db.Contract, error)
	ListContractsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int32) ([]db.Contract, error)
	ListContractsByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.Contract, error)
	CountContracts(ctx context.Context) (int64, error)
	GetNextContractSequence(ctx context.Context, year string) (int64, error)

	// Milestones
	CreateContractMilestone(ctx context.Context, arg db.CreateContractMilestoneParams) (db.ContractMilestone, error)
	ListContractMilestones(ctx context.Context, contractID uuid.UUID) ([]db.ContractMilestone, error)
	GetContractMilestoneByID(ctx context.Context, id uuid.UUID) (db.ContractMilestone, error)
	UpdateMilestoneStatus(ctx context.Context, arg db.UpdateMilestoneStatusParams) error
	ListMilestonesDueSoon(ctx context.Context, withinDays int) ([]db.ContractMilestone, error)

	// Variation Orders
	CreateVariationOrder(ctx context.Context, arg db.CreateVariationOrderParams) (db.VariationOrder, error)
	GetVariationOrderByID(ctx context.Context, id uuid.UUID) (db.VariationOrder, error)
	ListVariationOrdersByContract(ctx context.Context, contractID uuid.UUID) ([]db.VariationOrder, error)
	UpdateVariationOrderStatus(ctx context.Context, arg db.UpdateVariationOrderStatusParams) error
	RejectVariationOrder(ctx context.Context, arg db.RejectVariationOrderParams) error
	SumApprovedVOPriceChanges(ctx context.Context, contractID uuid.UUID) (pgtype.Numeric, error)
	GetNextVOSequence(ctx context.Context, contractID uuid.UUID) (int64, error)

	// Audit trail
	ListContractAuditTrail(ctx context.Context, contractID uuid.UUID, limit, offset int32) ([]AuditEntry, error)
	CreateAuditEntry(ctx context.Context, entry AuditEntry) error
}

// AuditEntry represents a contract audit trail entry.
type AuditEntry struct {
	ID            uuid.UUID `json:"id"`
	ContractID    uuid.UUID `json:"contract_id"`
	Action        string    `json:"action"`
	Actor         uuid.UUID `json:"actor"`
	PreviousValue string    `json:"previous_value,omitempty"`
	NewValue      string    `json:"new_value,omitempty"`
	Details       string    `json:"details,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

// repository implements Repository using sqlc queries and raw queries.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new contracts repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) CreateContract(ctx context.Context, arg db.CreateContractParams) (db.Contract, error) {
	return r.queries.CreateContract(ctx, arg)
}

func (r *repository) GetContractByID(ctx context.Context, id uuid.UUID) (db.Contract, error) {
	return r.queries.GetContractByID(ctx, id)
}

func (r *repository) GetContractByNumber(ctx context.Context, contractNumber string) (db.Contract, error) {
	return r.queries.GetContractByNumber(ctx, contractNumber)
}

func (r *repository) UpdateContractStatus(ctx context.Context, arg db.UpdateContractStatusParams) error {
	return r.queries.UpdateContractStatus(ctx, arg)
}

func (r *repository) UpdateContractValue(ctx context.Context, arg db.UpdateContractValueParams) error {
	return r.queries.UpdateContractValue(ctx, arg)
}

func (r *repository) UpdateContractEndDate(ctx context.Context, arg db.UpdateContractEndDateParams) error {
	return r.queries.UpdateContractEndDate(ctx, arg)
}

func (r *repository) ListContracts(ctx context.Context, limit, offset int32) ([]db.Contract, error) {
	return r.queries.ListContracts(ctx, db.ListContractsParams{
		Limit:  limit,
		Offset: offset,
	})
}

func (r *repository) ListContractsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int32) ([]db.Contract, error) {
	return r.queries.ListContractsByProject(ctx, db.ListContractsByProjectParams{
		ProjectID: projectID,
		Limit:     limit,
		Offset:    offset,
	})
}

func (r *repository) ListContractsByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) ([]db.Contract, error) {
	return r.queries.ListContractsByVendor(ctx, db.ListContractsByVendorParams{
		VendorID: vendorID,
		Limit:    limit,
		Offset:   offset,
	})
}

func (r *repository) CountContracts(ctx context.Context) (int64, error) {
	query := `SELECT COUNT(*) FROM contracts`
	row := r.dbtx.QueryRow(ctx, query)
	var count int64
	err := row.Scan(&count)
	return count, err
}

func (r *repository) GetNextContractSequence(ctx context.Context, year string) (int64, error) {
	query := `SELECT COUNT(*) + 1 FROM contracts WHERE contract_number LIKE 'CTR-' || $1 || '-%'`
	row := r.dbtx.QueryRow(ctx, query, year)
	var seq int64
	err := row.Scan(&seq)
	return seq, err
}

// Milestones

func (r *repository) CreateContractMilestone(ctx context.Context, arg db.CreateContractMilestoneParams) (db.ContractMilestone, error) {
	return r.queries.CreateContractMilestone(ctx, arg)
}

func (r *repository) ListContractMilestones(ctx context.Context, contractID uuid.UUID) ([]db.ContractMilestone, error) {
	return r.queries.ListContractMilestones(ctx, contractID)
}

func (r *repository) GetContractMilestoneByID(ctx context.Context, id uuid.UUID) (db.ContractMilestone, error) {
	return r.queries.GetContractMilestoneByID(ctx, id)
}

func (r *repository) UpdateMilestoneStatus(ctx context.Context, arg db.UpdateMilestoneStatusParams) error {
	return r.queries.UpdateMilestoneStatus(ctx, arg)
}

func (r *repository) ListMilestonesDueSoon(ctx context.Context, withinDays int) ([]db.ContractMilestone, error) {
	query := `
		SELECT id, contract_id, description, due_date, deliverable, status, completed_at, created_at
		FROM contract_milestones
		WHERE status IN ('pending', 'in_progress')
		AND due_date BETWEEN CURRENT_DATE AND CURRENT_DATE + $1 * INTERVAL '1 day'
		ORDER BY due_date ASC
	`
	rows, err := r.dbtx.Query(ctx, query, withinDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []db.ContractMilestone
	for rows.Next() {
		var i db.ContractMilestone
		if err := rows.Scan(
			&i.ID, &i.ContractID, &i.Description, &i.DueDate,
			&i.Deliverable, &i.Status, &i.CompletedAt, &i.CreatedAt,
		); err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

// Variation Orders

func (r *repository) CreateVariationOrder(ctx context.Context, arg db.CreateVariationOrderParams) (db.VariationOrder, error) {
	return r.queries.CreateVariationOrder(ctx, arg)
}

func (r *repository) GetVariationOrderByID(ctx context.Context, id uuid.UUID) (db.VariationOrder, error) {
	return r.queries.GetVariationOrderByID(ctx, id)
}

func (r *repository) ListVariationOrdersByContract(ctx context.Context, contractID uuid.UUID) ([]db.VariationOrder, error) {
	return r.queries.ListVariationOrdersByContract(ctx, contractID)
}

func (r *repository) UpdateVariationOrderStatus(ctx context.Context, arg db.UpdateVariationOrderStatusParams) error {
	return r.queries.UpdateVariationOrderStatus(ctx, arg)
}

func (r *repository) RejectVariationOrder(ctx context.Context, arg db.RejectVariationOrderParams) error {
	return r.queries.RejectVariationOrder(ctx, arg)
}

func (r *repository) SumApprovedVOPriceChanges(ctx context.Context, contractID uuid.UUID) (pgtype.Numeric, error) {
	return r.queries.SumApprovedVOPriceChanges(ctx, contractID)
}

func (r *repository) GetNextVOSequence(ctx context.Context, contractID uuid.UUID) (int64, error) {
	query := `SELECT COUNT(*) + 1 FROM variation_orders WHERE contract_id = $1`
	row := r.dbtx.QueryRow(ctx, query, contractID)
	var seq int64
	err := row.Scan(&seq)
	return seq, err
}

// Audit Trail

func (r *repository) ListContractAuditTrail(ctx context.Context, contractID uuid.UUID, limit, offset int32) ([]AuditEntry, error) {
	query := `
		SELECT id, contract_id, action, actor, previous_value, new_value, details, created_at
		FROM contract_audit_trail
		WHERE contract_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`
	rows, err := r.dbtx.Query(ctx, query, contractID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []AuditEntry
	for rows.Next() {
		var i AuditEntry
		var prevVal, newVal, details *string
		if err := rows.Scan(
			&i.ID, &i.ContractID, &i.Action, &i.Actor,
			&prevVal, &newVal, &details, &i.CreatedAt,
		); err != nil {
			return nil, err
		}
		if prevVal != nil {
			i.PreviousValue = *prevVal
		}
		if newVal != nil {
			i.NewValue = *newVal
		}
		if details != nil {
			i.Details = *details
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func (r *repository) CreateAuditEntry(ctx context.Context, entry AuditEntry) error {
	query := `
		INSERT INTO contract_audit_trail (id, contract_id, action, actor, previous_value, new_value, details, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`
	_, err := r.dbtx.Exec(ctx, query,
		entry.ID, entry.ContractID, entry.Action, entry.Actor,
		nullableString(entry.PreviousValue), nullableString(entry.NewValue),
		nullableString(entry.Details), entry.CreatedAt,
	)
	return err
}

func nullableString(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

// ensureAuditTable creates the contract_audit_trail table if it doesn't exist.
// This is called during repository initialization.
func ensureAuditTable(ctx context.Context, dbtx db.DBTX) error {
	query := `
		CREATE TABLE IF NOT EXISTS contract_audit_trail (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			contract_id UUID NOT NULL REFERENCES contracts(id),
			action VARCHAR(100) NOT NULL,
			actor UUID NOT NULL,
			previous_value TEXT,
			new_value TEXT,
			details TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_contract_audit_trail_contract_id ON contract_audit_trail(contract_id);
		CREATE INDEX IF NOT EXISTS idx_contract_audit_trail_created_at ON contract_audit_trail(created_at);
	`
	_, err := dbtx.Exec(ctx, query)
	return err
}

// NewRepositoryWithAuditTable creates a new contracts repository and ensures the audit table exists.
func NewRepositoryWithAuditTable(ctx context.Context, queries *db.Queries, dbtx db.DBTX) (Repository, error) {
	if err := ensureAuditTable(ctx, dbtx); err != nil {
		return nil, fmt.Errorf("ensuring contract audit table: %w", err)
	}
	return &repository{queries: queries, dbtx: dbtx}, nil
}
