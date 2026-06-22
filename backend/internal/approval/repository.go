package approval

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

type ApprovalDelegateRecord struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	UserName         string
	DelegateUserID   uuid.UUID
	DelegateUserName string
	RoleID           uuid.UUID
	RoleName         string
	StartDate        time.Time
	EndDate          pgtype.Date
	IsActive         bool
	CreatedAt        time.Time
}

type CreateApprovalDelegateParams struct {
	UserID         uuid.UUID
	DelegateUserID uuid.UUID
	RoleID         uuid.UUID
	StartDate      time.Time
	EndDate        pgtype.Date
}

// Repository defines the data access interface for the Approval service.
type Repository interface {
	// Approval Matrix
	ListApprovalMatrices(ctx context.Context) ([]db.ApprovalMatrix, error)
	CreateApprovalMatrix(ctx context.Context, arg db.CreateApprovalMatrixParams) (db.ApprovalMatrix, error)
	GetApprovalMatrixByID(ctx context.Context, id uuid.UUID) (db.ApprovalMatrix, error)
	DeleteApprovalMatrix(ctx context.Context, id uuid.UUID) error
	FindApprovalMatrix(ctx context.Context, arg db.FindApprovalMatrixParams) (db.ApprovalMatrix, error)
	FindDirectAppointmentMatrix(ctx context.Context, objectType string) (db.ApprovalMatrix, error)

	// Approval Matrix Steps
	ListApprovalMatrixSteps(ctx context.Context, matrixID uuid.UUID) ([]db.ApprovalMatrixStep, error)
	CreateApprovalMatrixStep(ctx context.Context, arg db.CreateApprovalMatrixStepParams) (db.ApprovalMatrixStep, error)
	DeleteApprovalMatrixStepsByMatrix(ctx context.Context, matrixID uuid.UUID) error

	// Approval Requests
	CreateApprovalRequest(ctx context.Context, arg db.CreateApprovalRequestParams) (db.ApprovalRequest, error)
	GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (db.ApprovalRequest, error)
	GetApprovalRequestByObject(ctx context.Context, objectType string, objectID uuid.UUID) (db.ApprovalRequest, error)
	UpdateApprovalRequestStatus(ctx context.Context, arg db.UpdateApprovalRequestStatusParams) error
	CompleteApprovalRequest(ctx context.Context, arg db.CompleteApprovalRequestParams) error

	// Approval Steps
	CreateApprovalStep(ctx context.Context, arg db.CreateApprovalStepParams) (db.ApprovalStep, error)
	GetCurrentApprovalStep(ctx context.Context, requestID uuid.UUID) (db.ApprovalStep, error)
	ListApprovalSteps(ctx context.Context, requestID uuid.UUID) ([]db.ApprovalStep, error)
	DecideApprovalStep(ctx context.Context, arg db.DecideApprovalStepParams) error
	ListPendingApprovalStepsByRole(ctx context.Context, roleID uuid.UUID) ([]db.ApprovalStep, error)

	// User/Role checks
	UserHasRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, error)
	IsUserDelegate(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, error)
	GetUserRoleIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error)
	ListApprovalDelegates(ctx context.Context, userID uuid.UUID) ([]ApprovalDelegateRecord, error)
	CreateApprovalDelegate(ctx context.Context, arg CreateApprovalDelegateParams) (ApprovalDelegateRecord, error)
	DeleteApprovalDelegate(ctx context.Context, userID uuid.UUID, delegateID uuid.UUID) error

	// SOD check
	CheckSODViolation(ctx context.Context, userID uuid.UUID, objectType string, objectID uuid.UUID) (bool, error)
}

// repository implements Repository using sqlc queries and raw SQL.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new Approval repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) ListApprovalMatrices(ctx context.Context) ([]db.ApprovalMatrix, error) {
	return r.queries.ListApprovalMatrices(ctx)
}

func (r *repository) CreateApprovalMatrix(ctx context.Context, arg db.CreateApprovalMatrixParams) (db.ApprovalMatrix, error) {
	return r.queries.CreateApprovalMatrix(ctx, arg)
}

func (r *repository) GetApprovalMatrixByID(ctx context.Context, id uuid.UUID) (db.ApprovalMatrix, error) {
	return r.queries.GetApprovalMatrixByID(ctx, id)
}

func (r *repository) DeleteApprovalMatrix(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteApprovalMatrix(ctx, id)
}

func (r *repository) FindApprovalMatrix(ctx context.Context, arg db.FindApprovalMatrixParams) (db.ApprovalMatrix, error) {
	return r.queries.FindApprovalMatrix(ctx, arg)
}

// FindDirectAppointmentMatrix finds a matrix configured for direct_appointment route.
func (r *repository) FindDirectAppointmentMatrix(ctx context.Context, objectType string) (db.ApprovalMatrix, error) {
	query := `
		SELECT id, object_type, min_value, max_value, risk_level, procurement_route, project_id, is_active, created_at
		FROM approval_matrix
		WHERE object_type = $1 AND procurement_route = 'direct_appointment' AND is_active = true
		LIMIT 1
	`
	row := r.dbtx.QueryRow(ctx, query, objectType)
	var m db.ApprovalMatrix
	err := row.Scan(&m.ID, &m.ObjectType, &m.MinValue, &m.MaxValue, &m.RiskLevel, &m.ProcurementRoute, &m.ProjectID, &m.IsActive, &m.CreatedAt)
	return m, err
}

func (r *repository) ListApprovalMatrixSteps(ctx context.Context, matrixID uuid.UUID) ([]db.ApprovalMatrixStep, error) {
	return r.queries.ListApprovalMatrixSteps(ctx, matrixID)
}

func (r *repository) CreateApprovalMatrixStep(ctx context.Context, arg db.CreateApprovalMatrixStepParams) (db.ApprovalMatrixStep, error) {
	return r.queries.CreateApprovalMatrixStep(ctx, arg)
}

func (r *repository) DeleteApprovalMatrixStepsByMatrix(ctx context.Context, matrixID uuid.UUID) error {
	return r.queries.DeleteApprovalMatrixStepsByMatrix(ctx, matrixID)
}

func (r *repository) CreateApprovalRequest(ctx context.Context, arg db.CreateApprovalRequestParams) (db.ApprovalRequest, error) {
	return r.queries.CreateApprovalRequest(ctx, arg)
}

func (r *repository) GetApprovalRequestByID(ctx context.Context, id uuid.UUID) (db.ApprovalRequest, error) {
	return r.queries.GetApprovalRequestByID(ctx, id)
}

func (r *repository) GetApprovalRequestByObject(ctx context.Context, objectType string, objectID uuid.UUID) (db.ApprovalRequest, error) {
	return r.queries.GetApprovalRequestByObject(ctx, db.GetApprovalRequestByObjectParams{
		ObjectType: objectType,
		ObjectID:   objectID,
	})
}

func (r *repository) UpdateApprovalRequestStatus(ctx context.Context, arg db.UpdateApprovalRequestStatusParams) error {
	return r.queries.UpdateApprovalRequestStatus(ctx, arg)
}

func (r *repository) CompleteApprovalRequest(ctx context.Context, arg db.CompleteApprovalRequestParams) error {
	return r.queries.CompleteApprovalRequest(ctx, arg)
}

func (r *repository) CreateApprovalStep(ctx context.Context, arg db.CreateApprovalStepParams) (db.ApprovalStep, error) {
	return r.queries.CreateApprovalStep(ctx, arg)
}

func (r *repository) GetCurrentApprovalStep(ctx context.Context, requestID uuid.UUID) (db.ApprovalStep, error) {
	return r.queries.GetCurrentApprovalStep(ctx, requestID)
}

func (r *repository) ListApprovalSteps(ctx context.Context, requestID uuid.UUID) ([]db.ApprovalStep, error) {
	return r.queries.ListApprovalSteps(ctx, requestID)
}

func (r *repository) DecideApprovalStep(ctx context.Context, arg db.DecideApprovalStepParams) error {
	return r.queries.DecideApprovalStep(ctx, arg)
}

func (r *repository) ListPendingApprovalStepsByRole(ctx context.Context, roleID uuid.UUID) ([]db.ApprovalStep, error) {
	return r.queries.ListPendingApprovalStepsByRole(ctx, roleID)
}

// UserHasRole checks if a user has a specific role assigned.
func (r *repository) UserHasRole(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM user_roles WHERE user_id = $1 AND role_id = $2)`
	row := r.dbtx.QueryRow(ctx, query, userID, roleID)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}

// IsUserDelegate checks if a user is configured as an active delegate for a role.
func (r *repository) IsUserDelegate(ctx context.Context, userID uuid.UUID, roleID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(
		SELECT 1 FROM approval_delegates
		WHERE delegate_user_id = $1
			AND role_id = $2
			AND is_active = true
			AND start_date <= CURRENT_DATE
			AND (end_date IS NULL OR end_date >= CURRENT_DATE)
	)`
	row := r.dbtx.QueryRow(ctx, query, userID, roleID)
	var exists bool
	if err := row.Scan(&exists); err == nil {
		return exists, nil
	}

	// Fallback for databases that have not applied the delegates migration yet.
	return r.UserHasRole(ctx, userID, roleID)
}

// GetUserRoleIDs returns all role IDs assigned to a user.
func (r *repository) GetUserRoleIDs(ctx context.Context, userID uuid.UUID) ([]uuid.UUID, error) {
	query := `SELECT role_id FROM user_roles WHERE user_id = $1`
	rows, err := r.dbtx.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var roleIDs []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		roleIDs = append(roleIDs, id)
	}
	return roleIDs, rows.Err()
}

func (r *repository) ListApprovalDelegates(ctx context.Context, userID uuid.UUID) ([]ApprovalDelegateRecord, error) {
	query := `
		SELECT
			ad.id,
			ad.user_id,
			COALESCE(NULLIF(TRIM(owner.first_name || ' ' || owner.last_name), ''), owner.email) AS user_name,
			ad.delegate_user_id,
			COALESCE(NULLIF(TRIM(delegate.first_name || ' ' || delegate.last_name), ''), delegate.email) AS delegate_user_name,
			ad.role_id,
			role.name AS role_name,
			ad.start_date,
			ad.end_date,
			ad.is_active,
			ad.created_at
		FROM approval_delegates ad
		JOIN users owner ON owner.id = ad.user_id
		JOIN users delegate ON delegate.id = ad.delegate_user_id
		JOIN roles role ON role.id = ad.role_id
		WHERE ad.user_id = $1
		ORDER BY ad.created_at DESC
	`
	rows, err := r.dbtx.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := []ApprovalDelegateRecord{}
	for rows.Next() {
		var record ApprovalDelegateRecord
		if err := rows.Scan(
			&record.ID,
			&record.UserID,
			&record.UserName,
			&record.DelegateUserID,
			&record.DelegateUserName,
			&record.RoleID,
			&record.RoleName,
			&record.StartDate,
			&record.EndDate,
			&record.IsActive,
			&record.CreatedAt,
		); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (r *repository) CreateApprovalDelegate(ctx context.Context, arg CreateApprovalDelegateParams) (ApprovalDelegateRecord, error) {
	query := `
		INSERT INTO approval_delegates (user_id, delegate_user_id, role_id, start_date, end_date)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id
	`
	var id uuid.UUID
	if err := r.dbtx.QueryRow(ctx, query, arg.UserID, arg.DelegateUserID, arg.RoleID, arg.StartDate, arg.EndDate).Scan(&id); err != nil {
		return ApprovalDelegateRecord{}, err
	}

	records, err := r.ListApprovalDelegates(ctx, arg.UserID)
	if err != nil {
		return ApprovalDelegateRecord{}, err
	}
	for _, record := range records {
		if record.ID == id {
			return record, nil
		}
	}
	return ApprovalDelegateRecord{}, nil
}

func (r *repository) DeleteApprovalDelegate(ctx context.Context, userID uuid.UUID, delegateID uuid.UUID) error {
	_, err := r.dbtx.Exec(ctx, `DELETE FROM approval_delegates WHERE id = $1 AND user_id = $2`, delegateID, userID)
	return err
}

// CheckSODViolation checks if the user created the object (segregation of duties).
func (r *repository) CheckSODViolation(ctx context.Context, userID uuid.UUID, objectType string, objectID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(
		SELECT 1 FROM sod_actions
		WHERE user_id = $1 AND object_type = $2 AND object_id = $3 AND action_type = 'create'
	)`
	row := r.dbtx.QueryRow(ctx, query, userID, objectType, objectID)
	var exists bool
	err := row.Scan(&exists)
	return exists, err
}
