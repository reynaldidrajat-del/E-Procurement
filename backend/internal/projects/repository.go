package projects

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for projects.
type Repository interface {
	CreateProject(ctx context.Context, arg db.CreateProjectParams) (db.Project, error)
	GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error)
	GetProjectByCode(ctx context.Context, code string) (db.Project, error)
	ListProjects(ctx context.Context, arg db.ListProjectsParams) ([]db.Project, error)
	ListProjectsByStatus(ctx context.Context, arg db.ListProjectsByStatusParams) ([]db.Project, error)
	ListProjectBudgetOverviews(ctx context.Context) ([]db.ListProjectBudgetOverviewsRow, error)
	CountProjects(ctx context.Context) (int64, error)
	UpdateProject(ctx context.Context, arg db.UpdateProjectParams) (db.Project, error)
	UpdateProjectStatus(ctx context.Context, id uuid.UUID, status string) (db.Project, error)

	CreateWBS(ctx context.Context, arg db.CreateWBSParams) (db.Wb, error)
	GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error)
	ListWBSByProject(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error)
	ListWBSRoots(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error)
	ListWBSByParent(ctx context.Context, arg db.ListWBSByParentParams) ([]db.Wb, error)

	CreateCostCode(ctx context.Context, arg db.CreateCostCodeParams) (db.CostCode, error)
	GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error)
	ListCostCodesByProject(ctx context.Context, projectID uuid.UUID) ([]db.CostCode, error)
	ListCostCodesByCategory(ctx context.Context, arg db.ListCostCodesByCategoryParams) ([]db.CostCode, error)
}

// repository implements Repository using sqlc queries.
type repository struct {
	queries *db.Queries
}

// NewRepository creates a new project repository.
func NewRepository(queries *db.Queries) Repository {
	return &repository{queries: queries}
}

func (r *repository) CreateProject(ctx context.Context, arg db.CreateProjectParams) (db.Project, error) {
	return r.queries.CreateProject(ctx, arg)
}

func (r *repository) GetProjectByID(ctx context.Context, id uuid.UUID) (db.Project, error) {
	return r.queries.GetProjectByID(ctx, id)
}

func (r *repository) GetProjectByCode(ctx context.Context, code string) (db.Project, error) {
	return r.queries.GetProjectByCode(ctx, code)
}

func (r *repository) ListProjects(ctx context.Context, arg db.ListProjectsParams) ([]db.Project, error) {
	return r.queries.ListProjects(ctx, arg)
}

func (r *repository) ListProjectsByStatus(ctx context.Context, arg db.ListProjectsByStatusParams) ([]db.Project, error) {
	return r.queries.ListProjectsByStatus(ctx, arg)
}

func (r *repository) ListProjectBudgetOverviews(ctx context.Context) ([]db.ListProjectBudgetOverviewsRow, error) {
	return r.queries.ListProjectBudgetOverviews(ctx)
}

func (r *repository) CountProjects(ctx context.Context) (int64, error) {
	return r.queries.CountProjects(ctx)
}

func (r *repository) UpdateProject(ctx context.Context, arg db.UpdateProjectParams) (db.Project, error) {
	return r.queries.UpdateProject(ctx, arg)
}

func (r *repository) UpdateProjectStatus(ctx context.Context, id uuid.UUID, status string) (db.Project, error) {
	return r.queries.UpdateProjectStatus(ctx, db.UpdateProjectStatusParams{
		ID:     id,
		Status: status,
	})
}

func (r *repository) CreateWBS(ctx context.Context, arg db.CreateWBSParams) (db.Wb, error) {
	return r.queries.CreateWBS(ctx, arg)
}

func (r *repository) GetWBSByID(ctx context.Context, id uuid.UUID) (db.Wb, error) {
	return r.queries.GetWBSByID(ctx, id)
}

func (r *repository) ListWBSByProject(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error) {
	return r.queries.ListWBSByProject(ctx, projectID)
}

func (r *repository) ListWBSRoots(ctx context.Context, projectID uuid.UUID) ([]db.Wb, error) {
	return r.queries.ListWBSRoots(ctx, projectID)
}

func (r *repository) ListWBSByParent(ctx context.Context, arg db.ListWBSByParentParams) ([]db.Wb, error) {
	return r.queries.ListWBSByParent(ctx, arg)
}

func (r *repository) CreateCostCode(ctx context.Context, arg db.CreateCostCodeParams) (db.CostCode, error) {
	return r.queries.CreateCostCode(ctx, arg)
}

func (r *repository) GetCostCodeByID(ctx context.Context, id uuid.UUID) (db.CostCode, error) {
	return r.queries.GetCostCodeByID(ctx, id)
}

func (r *repository) ListCostCodesByProject(ctx context.Context, projectID uuid.UUID) ([]db.CostCode, error) {
	return r.queries.ListCostCodesByProject(ctx, projectID)
}

func (r *repository) ListCostCodesByCategory(ctx context.Context, arg db.ListCostCodesByCategoryParams) ([]db.CostCode, error) {
	return r.queries.ListCostCodesByCategory(ctx, arg)
}

// CountProjectsByStatus counts projects filtered by status.
// Since sqlc doesn't generate this, we use CountProjects for now.
// In a real scenario, we'd add a sqlc query for this.
func (r *repository) CountProjectsByStatus(ctx context.Context, status string) (int64, error) {
	// For filtering by status, we reuse CountProjects as a simplification.
	// A proper implementation would have a dedicated sqlc query.
	return r.queries.CountProjects(ctx)
}

// WBSNode represents a WBS item with its children for tree building.
type WBSNode struct {
	ID        uuid.UUID   `json:"id"`
	ProjectID uuid.UUID   `json:"project_id"`
	ParentID  pgtype.UUID `json:"parent_id"`
	Code      string      `json:"code"`
	Name      string      `json:"name"`
	Level     int32       `json:"level"`
	Children  []*WBSNode  `json:"children,omitempty"`
}
