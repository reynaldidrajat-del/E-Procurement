package files

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for file operations.
type Repository interface {
	CreateFile(ctx context.Context, params generated.CreateFileParams) (generated.File, error)
	GetFileByID(ctx context.Context, id uuid.UUID) (generated.File, error)
	ListFileVersions(ctx context.Context, id uuid.UUID) ([]generated.File, error)
	UpdateFileScanStatus(ctx context.Context, params generated.UpdateFileScanStatusParams) error
	DeleteFile(ctx context.Context, id uuid.UUID) error
	ListFilesByUploader(ctx context.Context, params generated.ListFilesByUploaderParams) ([]generated.File, error)
	CountFilesByUploader(ctx context.Context, uploadedBy uuid.UUID) (int64, error)
	ListFilesPendingScan(ctx context.Context, limit int32) ([]generated.File, error)
}

// PostgresRepository implements Repository using sqlc-generated queries.
type PostgresRepository struct {
	queries *generated.Queries
}

// NewPostgresRepository creates a new PostgresRepository.
func NewPostgresRepository(queries *generated.Queries) *PostgresRepository {
	return &PostgresRepository{queries: queries}
}

func (r *PostgresRepository) CreateFile(ctx context.Context, params generated.CreateFileParams) (generated.File, error) {
	return r.queries.CreateFile(ctx, params)
}

func (r *PostgresRepository) GetFileByID(ctx context.Context, id uuid.UUID) (generated.File, error) {
	return r.queries.GetFileByID(ctx, id)
}

func (r *PostgresRepository) ListFileVersions(ctx context.Context, id uuid.UUID) ([]generated.File, error) {
	return r.queries.ListFileVersions(ctx, id)
}

func (r *PostgresRepository) UpdateFileScanStatus(ctx context.Context, params generated.UpdateFileScanStatusParams) error {
	return r.queries.UpdateFileScanStatus(ctx, params)
}

func (r *PostgresRepository) DeleteFile(ctx context.Context, id uuid.UUID) error {
	return r.queries.DeleteFile(ctx, id)
}

func (r *PostgresRepository) ListFilesByUploader(ctx context.Context, params generated.ListFilesByUploaderParams) ([]generated.File, error) {
	return r.queries.ListFilesByUploader(ctx, params)
}

func (r *PostgresRepository) CountFilesByUploader(ctx context.Context, uploadedBy uuid.UUID) (int64, error) {
	return r.queries.CountFilesByUploader(ctx, uploadedBy)
}

func (r *PostgresRepository) ListFilesPendingScan(ctx context.Context, limit int32) ([]generated.File, error) {
	return r.queries.ListFilesPendingScan(ctx, limit)
}

// GetParentFileID returns the root file ID for versioning.
// If the file has a parent, it returns the parent. Otherwise, it returns the file's own ID.
func GetParentFileID(file generated.File) uuid.UUID {
	if file.ParentFileID.Valid {
		return file.ParentFileID.Bytes
	}
	return file.ID
}

// ToParentFileUUID converts a uuid.UUID to a pgtype.UUID for use as parent_file_id.
func ToParentFileUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: true}
}
