package boq

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Common errors for the BOQ repository.
var (
	ErrBOQLineNotFound = errors.New("boq line not found")
)

// Repository defines the data access interface for BOQ management.
type Repository interface {
	// GetWBSLineTargetStatus returns whether a WBS exists in the project and has child nodes.
	GetWBSLineTargetStatus(ctx context.Context, projectID, wbsID uuid.UUID) (wbsLineTargetStatus, error)

	// CreateBOQLine inserts a new BOQ line item.
	CreateBOQLine(ctx context.Context, line *BOQLine) (*BOQLine, error)

	// UpdateBOQLine updates an existing BOQ line item.
	// Only non-nil fields in the update request are applied.
	UpdateBOQLine(ctx context.Context, line *BOQLine) (*BOQLine, error)

	// DeleteBOQLine removes a BOQ line item by ID.
	DeleteBOQLine(ctx context.Context, id uuid.UUID) error

	// ListBOQLines returns all BOQ lines for a given project and WBS.
	ListBOQLines(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLine, error)

	// GetBOQLine returns a single BOQ line by ID.
	GetBOQLine(ctx context.Context, id uuid.UUID) (*BOQLine, error)

	// GetBOQTotalForWBS returns the sum of total_price for all active BOQ lines in a WBS.
	// Uses SELECT FOR UPDATE when forUpdate is true for concurrent safety.
	GetBOQTotalForWBS(ctx context.Context, projectID, wbsID uuid.UUID, forUpdate bool) (float64, error)

	// UpdateProcuredQuantity updates the procured_quantity for a BOQ line.
	// Uses SELECT FOR UPDATE for concurrent safety.
	UpdateProcuredQuantity(ctx context.Context, lineID uuid.UUID, procuredQuantity float64) (*BOQLine, error)

	// ListAvailableForPR returns BOQ lines with remaining_quantity > 0 for PR selection.
	ListAvailableForPR(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLine, error)
}

// repository implements Repository using pgx pool.
type repository struct {
	pool *pgxpool.Pool
}

type wbsLineTargetStatus struct {
	Exists      bool
	HasChildren bool
}

// NewRepository creates a new BOQ repository.
func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) GetWBSLineTargetStatus(ctx context.Context, projectID, wbsID uuid.UUID) (wbsLineTargetStatus, error) {
	query := `
		SELECT
			EXISTS (
				SELECT 1
				FROM wbs
				WHERE id = $2 AND project_id = $1
			) AS exists,
			EXISTS (
				SELECT 1
				FROM wbs
				WHERE project_id = $1 AND parent_id = $2
			) AS has_children`

	var status wbsLineTargetStatus
	if err := r.pool.QueryRow(ctx, query, projectID, wbsID).Scan(&status.Exists, &status.HasChildren); err != nil {
		return wbsLineTargetStatus{}, fmt.Errorf("getting WBS line target status: %w", err)
	}

	return status, nil
}

func (r *repository) CreateBOQLine(ctx context.Context, line *BOQLine) (*BOQLine, error) {
	query := `
		INSERT INTO boq_lines (id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, procured_quantity, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, total_price, procured_quantity, remaining_quantity, status, created_at, updated_at`

	now := time.Now()
	if line.ID == uuid.Nil {
		line.ID = uuid.New()
	}
	if line.CreatedAt.IsZero() {
		line.CreatedAt = now
	}
	if line.UpdatedAt.IsZero() {
		line.UpdatedAt = now
	}
	if line.Status == "" {
		line.Status = "active"
	}

	var result BOQLine
	err := r.pool.QueryRow(ctx, query,
		line.ID,
		line.ProjectID,
		line.WbsID,
		nullableUUIDValue(line.MasterMaterialID),
		line.ItemDescription,
		line.Category,
		line.Quantity,
		line.Unit,
		line.UnitPrice,
		line.ProcuredQuantity,
		line.Status,
		line.CreatedAt,
		line.UpdatedAt,
	).Scan(
		&result.ID,
		&result.ProjectID,
		&result.WbsID,
		&result.MasterMaterialID,
		&result.ItemDescription,
		&result.Category,
		&result.Quantity,
		&result.Unit,
		&result.UnitPrice,
		&result.TotalPrice,
		&result.ProcuredQuantity,
		&result.RemainingQuantity,
		&result.Status,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("creating boq line: %w", err)
	}

	return &result, nil
}

func (r *repository) UpdateBOQLine(ctx context.Context, line *BOQLine) (*BOQLine, error) {
	query := `
		UPDATE boq_lines
		SET master_material_id = $2, item_description = $3, category = $4, quantity = $5, unit = $6, unit_price = $7, status = $8, updated_at = NOW()
		WHERE id = $1
		RETURNING id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, total_price, procured_quantity, remaining_quantity, status, created_at, updated_at`

	var result BOQLine
	err := r.pool.QueryRow(ctx, query,
		line.ID,
		nullableUUIDValue(line.MasterMaterialID),
		line.ItemDescription,
		line.Category,
		line.Quantity,
		line.Unit,
		line.UnitPrice,
		line.Status,
	).Scan(
		&result.ID,
		&result.ProjectID,
		&result.WbsID,
		&result.MasterMaterialID,
		&result.ItemDescription,
		&result.Category,
		&result.Quantity,
		&result.Unit,
		&result.UnitPrice,
		&result.TotalPrice,
		&result.ProcuredQuantity,
		&result.RemainingQuantity,
		&result.Status,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBOQLineNotFound
		}
		return nil, fmt.Errorf("updating boq line: %w", err)
	}

	return &result, nil
}

func (r *repository) DeleteBOQLine(ctx context.Context, id uuid.UUID) error {
	query := `DELETE FROM boq_lines WHERE id = $1`

	tag, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deleting boq line: %w", err)
	}

	if tag.RowsAffected() == 0 {
		return ErrBOQLineNotFound
	}

	return nil
}

func (r *repository) ListBOQLines(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLine, error) {
	query := `
		SELECT id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, total_price, procured_quantity, remaining_quantity, status, created_at, updated_at
		FROM boq_lines
		WHERE project_id = $1 AND wbs_id = $2
		ORDER BY created_at ASC`

	rows, err := r.pool.Query(ctx, query, projectID, wbsID)
	if err != nil {
		return nil, fmt.Errorf("listing boq lines: %w", err)
	}
	defer rows.Close()

	var lines []BOQLine
	for rows.Next() {
		var line BOQLine
		err := rows.Scan(
			&line.ID,
			&line.ProjectID,
			&line.WbsID,
			&line.MasterMaterialID,
			&line.ItemDescription,
			&line.Category,
			&line.Quantity,
			&line.Unit,
			&line.UnitPrice,
			&line.TotalPrice,
			&line.ProcuredQuantity,
			&line.RemainingQuantity,
			&line.Status,
			&line.CreatedAt,
			&line.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning boq line: %w", err)
		}
		lines = append(lines, line)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating boq lines: %w", err)
	}

	return lines, nil
}

func (r *repository) GetBOQLine(ctx context.Context, id uuid.UUID) (*BOQLine, error) {
	query := `
		SELECT id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, total_price, procured_quantity, remaining_quantity, status, created_at, updated_at
		FROM boq_lines
		WHERE id = $1`

	var line BOQLine
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&line.ID,
		&line.ProjectID,
		&line.WbsID,
		&line.MasterMaterialID,
		&line.ItemDescription,
		&line.Category,
		&line.Quantity,
		&line.Unit,
		&line.UnitPrice,
		&line.TotalPrice,
		&line.ProcuredQuantity,
		&line.RemainingQuantity,
		&line.Status,
		&line.CreatedAt,
		&line.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBOQLineNotFound
		}
		return nil, fmt.Errorf("getting boq line: %w", err)
	}

	return &line, nil
}

func (r *repository) GetBOQTotalForWBS(ctx context.Context, projectID, wbsID uuid.UUID, forUpdate bool) (float64, error) {
	if forUpdate {
		lockQuery := `
			SELECT id
			FROM boq_lines
			WHERE project_id = $1 AND wbs_id = $2 AND status = 'active'
			FOR UPDATE`
		rows, err := r.pool.Query(ctx, lockQuery, projectID, wbsID)
		if err != nil {
			return 0, fmt.Errorf("locking boq lines for wbs total: %w", err)
		}
		rows.Close()
	}

	query := `
		SELECT COALESCE(SUM(total_price), 0)
		FROM boq_lines
		WHERE project_id = $1 AND wbs_id = $2 AND status = 'active'`

	var total float64
	err := r.pool.QueryRow(ctx, query, projectID, wbsID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("getting boq total for wbs: %w", err)
	}

	return total, nil
}

func (r *repository) UpdateProcuredQuantity(ctx context.Context, lineID uuid.UUID, procuredQuantity float64) (*BOQLine, error) {
	// Use SELECT FOR UPDATE to prevent concurrent procurement updates.
	selectQuery := `
		SELECT id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, total_price, procured_quantity, remaining_quantity, status, created_at, updated_at
		FROM boq_lines
		WHERE id = $1
		FOR UPDATE`

	var line BOQLine
	err := r.pool.QueryRow(ctx, selectQuery, lineID).Scan(
		&line.ID,
		&line.ProjectID,
		&line.WbsID,
		&line.MasterMaterialID,
		&line.ItemDescription,
		&line.Category,
		&line.Quantity,
		&line.Unit,
		&line.UnitPrice,
		&line.TotalPrice,
		&line.ProcuredQuantity,
		&line.RemainingQuantity,
		&line.Status,
		&line.CreatedAt,
		&line.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBOQLineNotFound
		}
		return nil, fmt.Errorf("locking boq line for update: %w", err)
	}

	// Validate that procured_quantity does not exceed quantity.
	if procuredQuantity > line.Quantity {
		return nil, fmt.Errorf("procured quantity (%.4f) exceeds original quantity (%.4f)", procuredQuantity, line.Quantity)
	}

	updateQuery := `
		UPDATE boq_lines
		SET procured_quantity = $2, updated_at = NOW()
		WHERE id = $1
		RETURNING id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, total_price, procured_quantity, remaining_quantity, status, created_at, updated_at`

	var result BOQLine
	err = r.pool.QueryRow(ctx, updateQuery, lineID, procuredQuantity).Scan(
		&result.ID,
		&result.ProjectID,
		&result.WbsID,
		&result.MasterMaterialID,
		&result.ItemDescription,
		&result.Category,
		&result.Quantity,
		&result.Unit,
		&result.UnitPrice,
		&result.TotalPrice,
		&result.ProcuredQuantity,
		&result.RemainingQuantity,
		&result.Status,
		&result.CreatedAt,
		&result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("updating procured quantity: %w", err)
	}

	return &result, nil
}

func (r *repository) ListAvailableForPR(ctx context.Context, projectID, wbsID uuid.UUID) ([]BOQLine, error) {
	query := `
		SELECT id, project_id, wbs_id, master_material_id, item_description, category, quantity, unit, unit_price, total_price, procured_quantity, remaining_quantity, status, created_at, updated_at
		FROM boq_lines
		WHERE project_id = $1 AND wbs_id = $2 AND status = 'active' AND remaining_quantity > 0
		ORDER BY created_at ASC`

	rows, err := r.pool.Query(ctx, query, projectID, wbsID)
	if err != nil {
		return nil, fmt.Errorf("listing available boq lines for pr: %w", err)
	}
	defer rows.Close()

	var lines []BOQLine
	for rows.Next() {
		var line BOQLine
		err := rows.Scan(
			&line.ID,
			&line.ProjectID,
			&line.WbsID,
			&line.MasterMaterialID,
			&line.ItemDescription,
			&line.Category,
			&line.Quantity,
			&line.Unit,
			&line.UnitPrice,
			&line.TotalPrice,
			&line.ProcuredQuantity,
			&line.RemainingQuantity,
			&line.Status,
			&line.CreatedAt,
			&line.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scanning available boq line: %w", err)
		}
		lines = append(lines, line)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating available boq lines: %w", err)
	}

	return lines, nil
}

func nullableUUIDValue(value uuid.NullUUID) interface{} {
	if !value.Valid {
		return nil
	}

	return value.UUID
}
