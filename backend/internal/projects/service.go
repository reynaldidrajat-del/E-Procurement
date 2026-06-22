package projects

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/nicofx/e-procurement/backend/internal/approval"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Common errors for the projects service.
var (
	ErrProjectNotFound    = errors.New("project not found")
	ErrProjectCodeExists  = errors.New("project code already exists")
	ErrInvalidStatus      = errors.New("invalid project status")
	ErrBudgetRequired     = errors.New("cannot submit project without an active project budget. Please create and activate a project budget first")
	ErrApprovalRequired   = errors.New("project approval workflow is not configured")
	ErrApprovalInProgress = errors.New("project already has an approval request in progress")
	ErrProjectNotReady    = errors.New("project can only be submitted from draft, need_revision, or rejected status")
	ErrManualStatusChange = errors.New("project status cannot be changed from edit form; submit and approval workflow must be used")
	ErrWBSNotFound        = errors.New("WBS not found")
	ErrWBSMaxDepth        = errors.New("WBS maximum depth of 5 levels exceeded")
	ErrWBSParentNotFound  = errors.New("WBS parent not found")
	ErrWBSProjectMismatch = errors.New("WBS parent belongs to a different project")
	ErrCostCodeNotFound   = errors.New("cost code not found")
)

// BudgetChecker is an interface to check whether a project has a defined budget.
// This is used during project activation to enforce the budget requirement.
type BudgetChecker interface {
	HasProjectBudget(ctx context.Context, projectID uuid.UUID) (bool, error)
}

// BudgetValueProvider supplies the budget value used for project approval routing.
type BudgetValueProvider interface {
	GetProjectApprovalValue(ctx context.Context, projectID uuid.UUID) (float64, error)
}

// ApprovalRequester is the subset of the approval service needed by projects.
type ApprovalRequester interface {
	SubmitForApproval(ctx context.Context, userID uuid.UUID, input approval.SubmitApprovalInput) (*approval.ApprovalRequestResponse, error)
	GetLatestRequestByObject(ctx context.Context, objectType string, objectID uuid.UUID) (*approval.ApprovalRequestResponse, error)
}

// Valid project statuses.
var validStatuses = map[string]bool{
	"draft":         true,
	"submitted":     true,
	"in_review":     true,
	"need_revision": true,
	"rejected":      true,
	"active":        true,
	"on_hold":       true,
	"completed":     true,
	"cancelled":     true,
}

var submittableStatuses = map[string]bool{
	"draft":         true,
	"need_revision": true,
	"rejected":      true,
}

var pendingApprovalStatuses = map[string]bool{
	"submitted": true,
	"in_review": true,
}

// CreateProjectInput represents the input for creating a project.
type CreateProjectInput struct {
	ProjectCode string `json:"project_code" validate:"required,max=20,project_code"`
	Name        string `json:"name" validate:"required,max=100"`
	Location    string `json:"location,omitempty"`
	StartDate   string `json:"start_date,omitempty"`
	EndDate     string `json:"end_date,omitempty"`
	Status      string `json:"status" validate:"required,project_status"`
	CreatedBy   uuid.UUID
}

// UpdateProjectInput represents the input for updating a project.
type UpdateProjectInput struct {
	Name      string `json:"name" validate:"required,max=100"`
	Location  string `json:"location,omitempty"`
	StartDate string `json:"start_date,omitempty"`
	EndDate   string `json:"end_date,omitempty"`
	Status    string `json:"status,omitempty" validate:"omitempty,project_status"`
}

// ProjectSubmissionResponse represents project submit workflow output.
type ProjectSubmissionResponse struct {
	Project         *ProjectResponse                  `json:"project"`
	ApprovalRequest *approval.ApprovalRequestResponse `json:"approval_request"`
}

// CreateWBSInput represents the input for creating a WBS node.
type CreateWBSInput struct {
	ParentID string `json:"parent_id,omitempty" validate:"omitempty,uuid"`
	Code     string `json:"code" validate:"required,max=50"`
	Name     string `json:"name" validate:"required,max=200"`
}

// CreateCostCodeInput represents the input for creating a cost code.
type CreateCostCodeInput struct {
	Code     string `json:"code" validate:"required,max=50"`
	Name     string `json:"name" validate:"required,max=200"`
	Category string `json:"category" validate:"required,max=100"`
}

// ProjectResponse represents the API response for a project.
type ProjectResponse struct {
	ID                    uuid.UUID `json:"id"`
	ProjectCode           string    `json:"project_code"`
	Name                  string    `json:"name"`
	Location              *string   `json:"location,omitempty"`
	StartDate             *string   `json:"start_date,omitempty"`
	EndDate               *string   `json:"end_date,omitempty"`
	Status                string    `json:"status"`
	CreatedBy             uuid.UUID `json:"created_by"`
	TotalBudget           float64   `json:"total_budget"`
	ContingencyPercentage float64   `json:"contingency_percentage"`
	Currency              string    `json:"currency"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

// ProjectBudgetPortfolioResponse represents executive budget overview across projects.
type ProjectBudgetPortfolioResponse struct {
	TotalProjects           int                             `json:"total_projects"`
	ActiveProjects          int                             `json:"active_projects"`
	DraftProjects           int                             `json:"draft_projects"`
	OnHoldProjects          int                             `json:"on_hold_projects"`
	CompletedProjects       int                             `json:"completed_projects"`
	ProjectsWithoutBudget   int                             `json:"projects_without_budget"`
	ProjectsEndingSoon      int                             `json:"projects_ending_soon"`
	CriticalProjects        int                             `json:"critical_projects"`
	WatchProjects           int                             `json:"watch_projects"`
	TotalOriginalBudget     float64                         `json:"total_original_budget"`
	TotalApprovedBudget     float64                         `json:"total_approved_budget"`
	TotalRevisedBudget      float64                         `json:"total_revised_budget"`
	TotalCommittedCost      float64                         `json:"total_committed_cost"`
	TotalActualCost         float64                         `json:"total_actual_cost"`
	TotalForecastFinalCost  float64                         `json:"total_forecast_final_cost"`
	TotalAvailableBudget    float64                         `json:"total_available_budget"`
	TotalForecastVariance   float64                         `json:"total_forecast_variance"`
	TotalUnbudgetedExposure float64                         `json:"total_unbudgeted_exposure"`
	TotalContingencyBudget  float64                         `json:"total_contingency_budget"`
	BudgetUtilization       float64                         `json:"budget_utilization"`
	ContingencyReserveRatio float64                         `json:"contingency_reserve_ratio"`
	UnbudgetedExposureRatio float64                         `json:"unbudgeted_exposure_ratio"`
	Projects                []ProjectBudgetOverviewResponse `json:"projects"`
}

// ProjectBudgetOverviewResponse represents project-level budget overview for the portfolio page.
type ProjectBudgetOverviewResponse struct {
	ProjectID               uuid.UUID `json:"project_id"`
	ProjectCode             string    `json:"project_code"`
	Name                    string    `json:"name"`
	Location                *string   `json:"location,omitempty"`
	StartDate               *string   `json:"start_date,omitempty"`
	EndDate                 *string   `json:"end_date,omitempty"`
	Status                  string    `json:"status"`
	Currency                string    `json:"currency"`
	TotalOriginalBudget     float64   `json:"total_original_budget"`
	TotalApprovedBudget     float64   `json:"total_approved_budget"`
	TotalRevisedBudget      float64   `json:"total_revised_budget"`
	TotalCommittedCost      float64   `json:"total_committed_cost"`
	TotalActualCost         float64   `json:"total_actual_cost"`
	TotalForecastFinalCost  float64   `json:"total_forecast_final_cost"`
	TotalAvailableBudget    float64   `json:"total_available_budget"`
	TotalForecastVariance   float64   `json:"total_forecast_variance"`
	TotalContingencyBudget  float64   `json:"total_contingency_budget"`
	TotalUnbudgetedExposure float64   `json:"total_unbudgeted_exposure"`
	BudgetUtilization       float64   `json:"budget_utilization"`
	ContingencyReserveRatio float64   `json:"contingency_reserve_ratio"`
	BudgetLineCount         int64     `json:"budget_line_count"`
	UnbudgetedLineCount     int64     `json:"unbudgeted_line_count"`
	IsEndingSoon            bool      `json:"is_ending_soon"`
	AttentionLevel          string    `json:"attention_level"`
	AttentionReason         string    `json:"attention_reason"`
}

// WBSResponse represents the API response for a WBS node.
type WBSResponse struct {
	ID        uuid.UUID      `json:"id"`
	ProjectID uuid.UUID      `json:"project_id"`
	ParentID  *uuid.UUID     `json:"parent_id,omitempty"`
	Code      string         `json:"code"`
	Name      string         `json:"name"`
	Level     int32          `json:"level"`
	Children  []*WBSResponse `json:"children,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// CostCodeResponse represents the API response for a cost code.
type CostCodeResponse struct {
	ID        uuid.UUID `json:"id"`
	ProjectID uuid.UUID `json:"project_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	CreatedAt time.Time `json:"created_at"`
}

// Service defines the business logic interface for projects.
type Service interface {
	CreateProject(ctx context.Context, input CreateProjectInput) (*ProjectResponse, error)
	GetProject(ctx context.Context, id uuid.UUID) (*ProjectResponse, error)
	ListProjects(ctx context.Context, page, perPage int, status string) ([]ProjectResponse, int64, error)
	GetProjectBudgetOverview(ctx context.Context) (*ProjectBudgetPortfolioResponse, error)
	UpdateProject(ctx context.Context, id uuid.UUID, input UpdateProjectInput) (*ProjectResponse, error)
	SubmitProject(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*ProjectSubmissionResponse, error)
	ApplyApprovalStatus(ctx context.Context, id uuid.UUID, approvalStatus string) error
	SetBudgetChecker(bc BudgetChecker)
	SetBudgetValueProvider(provider BudgetValueProvider)
	SetApprovalRequester(requester ApprovalRequester)

	CreateWBS(ctx context.Context, projectID uuid.UUID, input CreateWBSInput) (*WBSResponse, error)
	GetWBSTree(ctx context.Context, projectID uuid.UUID) ([]*WBSResponse, error)

	CreateCostCode(ctx context.Context, projectID uuid.UUID, input CreateCostCodeInput) (*CostCodeResponse, error)
	ListCostCodes(ctx context.Context, projectID uuid.UUID, category string) ([]CostCodeResponse, error)
}

// service implements Service.
type service struct {
	repo                Repository
	budgetChecker       BudgetChecker
	budgetValueProvider BudgetValueProvider
	approvalRequester   ApprovalRequester
}

// NewService creates a new project service.
// Optional BudgetChecker can be set via SetBudgetChecker after construction.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// SetBudgetChecker sets the budget checker for project activation validation.
// This allows wiring the dependency after construction to avoid circular imports.
func (s *service) SetBudgetChecker(bc BudgetChecker) {
	s.budgetChecker = bc
}

// SetBudgetValueProvider sets the source for approval routing value.
func (s *service) SetBudgetValueProvider(provider BudgetValueProvider) {
	s.budgetValueProvider = provider
}

// SetApprovalRequester sets the approval workflow dependency.
func (s *service) SetApprovalRequester(requester ApprovalRequester) {
	s.approvalRequester = requester
}

func (s *service) CreateProject(ctx context.Context, input CreateProjectInput) (*ProjectResponse, error) {
	// Check if project code already exists
	_, err := s.repo.GetProjectByCode(ctx, input.ProjectCode)
	if err == nil {
		return nil, ErrProjectCodeExists
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("checking project code: %w", err)
	}

	if input.Status == "" {
		input.Status = "draft"
	}
	if input.Status != "draft" {
		return nil, ErrManualStatusChange
	}

	// Parse dates
	startDate := parseDateToPgtype(input.StartDate)
	endDate := parseDateToPgtype(input.EndDate)

	project, err := s.repo.CreateProject(ctx, db.CreateProjectParams{
		ProjectCode: input.ProjectCode,
		Name:        input.Name,
		Location:    textToPgtype(input.Location),
		StartDate:   startDate,
		EndDate:     endDate,
		Status:      input.Status,
		CreatedBy:   input.CreatedBy,
	})
	if err != nil {
		return nil, fmt.Errorf("creating project: %w", err)
	}

	return toProjectResponse(project), nil
}

func (s *service) GetProject(ctx context.Context, id uuid.UUID) (*ProjectResponse, error) {
	project, err := s.repo.GetProjectByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	return toProjectResponse(project), nil
}

func (s *service) ListProjects(ctx context.Context, page, perPage int, status string) ([]ProjectResponse, int64, error) {
	offset := (page - 1) * perPage

	var projects []db.Project
	var err error

	if status != "" {
		if !validStatuses[status] {
			return nil, 0, ErrInvalidStatus
		}
		projects, err = s.repo.ListProjectsByStatus(ctx, db.ListProjectsByStatusParams{
			Status: status,
			Limit:  int32(perPage),
			Offset: int32(offset),
		})
	} else {
		projects, err = s.repo.ListProjects(ctx, db.ListProjectsParams{
			Limit:  int32(perPage),
			Offset: int32(offset),
		})
	}
	if err != nil {
		return nil, 0, fmt.Errorf("listing projects: %w", err)
	}

	total, err := s.repo.CountProjects(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("counting projects: %w", err)
	}

	results := make([]ProjectResponse, 0, len(projects))
	for _, p := range projects {
		results = append(results, *toProjectResponse(p))
	}

	return results, total, nil
}

func (s *service) GetProjectBudgetOverview(ctx context.Context) (*ProjectBudgetPortfolioResponse, error) {
	rows, err := s.repo.ListProjectBudgetOverviews(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing project budget overviews: %w", err)
	}

	portfolio := &ProjectBudgetPortfolioResponse{
		TotalProjects: len(rows),
		Projects:      make([]ProjectBudgetOverviewResponse, 0, len(rows)),
	}

	for _, row := range rows {
		projectOverview := toProjectBudgetOverviewResponse(row)
		portfolio.Projects = append(portfolio.Projects, projectOverview)

		switch projectOverview.Status {
		case "active":
			portfolio.ActiveProjects++
		case "draft":
			portfolio.DraftProjects++
		case "on_hold":
			portfolio.OnHoldProjects++
		case "completed":
			portfolio.CompletedProjects++
		}

		if projectOverview.BudgetLineCount == 0 {
			portfolio.ProjectsWithoutBudget++
		}
		if projectOverview.IsEndingSoon {
			portfolio.ProjectsEndingSoon++
		}
		switch projectOverview.AttentionLevel {
		case "critical":
			portfolio.CriticalProjects++
		case "watch":
			portfolio.WatchProjects++
		}

		portfolio.TotalOriginalBudget += projectOverview.TotalOriginalBudget
		portfolio.TotalApprovedBudget += projectOverview.TotalApprovedBudget
		portfolio.TotalRevisedBudget += projectOverview.TotalRevisedBudget
		portfolio.TotalCommittedCost += projectOverview.TotalCommittedCost
		portfolio.TotalActualCost += projectOverview.TotalActualCost
		portfolio.TotalForecastFinalCost += projectOverview.TotalForecastFinalCost
		portfolio.TotalAvailableBudget += projectOverview.TotalAvailableBudget
		portfolio.TotalUnbudgetedExposure += projectOverview.TotalUnbudgetedExposure
		portfolio.TotalContingencyBudget += projectOverview.TotalContingencyBudget
	}

	portfolio.TotalForecastVariance = portfolio.TotalApprovedBudget - portfolio.TotalForecastFinalCost
	if portfolio.TotalApprovedBudget > 0 {
		portfolio.BudgetUtilization = (portfolio.TotalCommittedCost + portfolio.TotalActualCost) / portfolio.TotalApprovedBudget * 100
		portfolio.ContingencyReserveRatio = portfolio.TotalContingencyBudget / portfolio.TotalApprovedBudget * 100
		portfolio.UnbudgetedExposureRatio = portfolio.TotalUnbudgetedExposure / portfolio.TotalApprovedBudget * 100
	}

	return portfolio, nil
}

func (s *service) UpdateProject(ctx context.Context, id uuid.UUID, input UpdateProjectInput) (*ProjectResponse, error) {
	// Verify project exists
	existing, err := s.repo.GetProjectByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	if input.Status != "" && input.Status != existing.Status {
		return nil, ErrManualStatusChange
	}

	startDate := parseDateToPgtype(input.StartDate)
	endDate := parseDateToPgtype(input.EndDate)

	project, err := s.repo.UpdateProject(ctx, db.UpdateProjectParams{
		ID:        id,
		Name:      input.Name,
		Location:  textToPgtype(input.Location),
		StartDate: startDate,
		EndDate:   endDate,
		Status:    existing.Status,
	})
	if err != nil {
		return nil, fmt.Errorf("updating project: %w", err)
	}

	return toProjectResponse(project), nil
}

func (s *service) SubmitProject(ctx context.Context, id uuid.UUID, userID uuid.UUID) (*ProjectSubmissionResponse, error) {
	if s.approvalRequester == nil {
		return nil, ErrApprovalRequired
	}

	project, err := s.repo.GetProjectByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	if !submittableStatuses[project.Status] {
		return nil, ErrProjectNotReady
	}

	if s.budgetChecker != nil {
		hasBudget, err := s.budgetChecker.HasProjectBudget(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("checking project budget: %w", err)
		}
		if !hasBudget {
			return nil, ErrBudgetRequired
		}
	}

	if latest, err := s.approvalRequester.GetLatestRequestByObject(ctx, "project", id); err == nil {
		if pendingApprovalStatuses[latest.Status] {
			return nil, ErrApprovalInProgress
		}
	} else if !errors.Is(err, approval.ErrRequestNotFound) {
		return nil, fmt.Errorf("checking project approval request: %w", err)
	}

	approvalValue := numericToFloat64(project.TotalBudget)
	if s.budgetValueProvider != nil {
		value, err := s.budgetValueProvider.GetProjectApprovalValue(ctx, id)
		if err != nil {
			return nil, fmt.Errorf("getting project budget value: %w", err)
		}
		approvalValue = value
	}

	request, err := s.approvalRequester.SubmitForApproval(ctx, userID, approval.SubmitApprovalInput{
		ObjectType: "project",
		ObjectID:   id.String(),
		Value:      approvalValue,
	})
	if err != nil {
		if errors.Is(err, approval.ErrNoMatchingMatrix) {
			return nil, ErrApprovalRequired
		}
		return nil, fmt.Errorf("submitting project approval: %w", err)
	}

	updated, err := s.repo.UpdateProjectStatus(ctx, id, "submitted")
	if err != nil {
		return nil, fmt.Errorf("updating project status: %w", err)
	}

	return &ProjectSubmissionResponse{
		Project:         toProjectResponse(updated),
		ApprovalRequest: request,
	}, nil
}

func (s *service) ApplyApprovalStatus(ctx context.Context, id uuid.UUID, approvalStatus string) error {
	project, err := s.repo.GetProjectByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrProjectNotFound
		}
		return fmt.Errorf("getting project: %w", err)
	}

	if project.Status == "completed" || project.Status == "cancelled" {
		return ErrProjectNotReady
	}

	targetStatus := ""
	switch approvalStatus {
	case "submitted":
		targetStatus = "submitted"
	case "in_review":
		targetStatus = "in_review"
	case "approved":
		targetStatus = "active"
	case "rejected":
		targetStatus = "rejected"
	case "need_revision":
		targetStatus = "need_revision"
	default:
		return ErrInvalidStatus
	}

	if project.Status == targetStatus {
		return nil
	}

	if _, err := s.repo.UpdateProjectStatus(ctx, id, targetStatus); err != nil {
		return fmt.Errorf("updating project status: %w", err)
	}
	return nil
}

func (s *service) CreateWBS(ctx context.Context, projectID uuid.UUID, input CreateWBSInput) (*WBSResponse, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	var parentID pgtype.UUID
	var level int32 = 1

	if input.ParentID != "" {
		parentUUID, err := uuid.Parse(input.ParentID)
		if err != nil {
			return nil, ErrWBSParentNotFound
		}

		parent, err := s.repo.GetWBSByID(ctx, parentUUID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrWBSParentNotFound
			}
			return nil, fmt.Errorf("getting parent WBS: %w", err)
		}

		// Verify parent belongs to the same project
		if parent.ProjectID != projectID {
			return nil, ErrWBSProjectMismatch
		}

		// Check max depth (parent level + 1 must be <= 5)
		if parent.Level >= 5 {
			return nil, ErrWBSMaxDepth
		}

		level = parent.Level + 1
		parentID = pgtype.UUID{Bytes: parentUUID, Valid: true}
	}

	wbs, err := s.repo.CreateWBS(ctx, db.CreateWBSParams{
		ProjectID: projectID,
		ParentID:  parentID,
		Code:      input.Code,
		Name:      input.Name,
		Level:     level,
	})
	if err != nil {
		return nil, fmt.Errorf("creating WBS: %w", err)
	}

	return toWBSResponse(wbs), nil
}

func (s *service) GetWBSTree(ctx context.Context, projectID uuid.UUID) ([]*WBSResponse, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	// Get all WBS nodes for the project
	allNodes, err := s.repo.ListWBSByProject(ctx, projectID)
	if err != nil {
		return nil, fmt.Errorf("listing WBS: %w", err)
	}

	// Build tree structure
	return buildWBSTree(allNodes), nil
}

func (s *service) CreateCostCode(ctx context.Context, projectID uuid.UUID, input CreateCostCodeInput) (*CostCodeResponse, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	costCode, err := s.repo.CreateCostCode(ctx, db.CreateCostCodeParams{
		ProjectID: projectID,
		Code:      input.Code,
		Name:      input.Name,
		Category:  input.Category,
	})
	if err != nil {
		return nil, fmt.Errorf("creating cost code: %w", err)
	}

	return toCostCodeResponse(costCode), nil
}

func (s *service) ListCostCodes(ctx context.Context, projectID uuid.UUID, category string) ([]CostCodeResponse, error) {
	// Verify project exists
	_, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}

	var costCodes []db.CostCode

	if category != "" {
		costCodes, err = s.repo.ListCostCodesByCategory(ctx, db.ListCostCodesByCategoryParams{
			ProjectID: projectID,
			Category:  category,
		})
	} else {
		costCodes, err = s.repo.ListCostCodesByProject(ctx, projectID)
	}
	if err != nil {
		return nil, fmt.Errorf("listing cost codes: %w", err)
	}

	results := make([]CostCodeResponse, 0, len(costCodes))
	for _, cc := range costCodes {
		results = append(results, *toCostCodeResponse(cc))
	}

	return results, nil
}

// Helper functions

func toProjectResponse(p db.Project) *ProjectResponse {
	currency := p.Currency
	if currency == "" {
		currency = "IDR"
	}

	resp := &ProjectResponse{
		ID:                    p.ID,
		ProjectCode:           p.ProjectCode,
		Name:                  p.Name,
		Status:                p.Status,
		CreatedBy:             p.CreatedBy,
		TotalBudget:           numericToFloat64(p.TotalBudget),
		ContingencyPercentage: numericToFloat64(p.ContingencyPercentage),
		Currency:              currency,
		CreatedAt:             p.CreatedAt,
		UpdatedAt:             p.UpdatedAt,
	}

	if p.Location.Valid {
		resp.Location = &p.Location.String
	}
	if p.StartDate.Valid {
		s := p.StartDate.Time.Format("2006-01-02")
		resp.StartDate = &s
	}
	if p.EndDate.Valid {
		s := p.EndDate.Time.Format("2006-01-02")
		resp.EndDate = &s
	}

	return resp
}

func toProjectBudgetOverviewResponse(row db.ListProjectBudgetOverviewsRow) ProjectBudgetOverviewResponse {
	approvedBudget := numericToFloat64(row.TotalApprovedBudget)
	committedCost := numericToFloat64(row.TotalCommittedCost)
	actualCost := numericToFloat64(row.TotalActualCost)
	forecastFinalCost := numericToFloat64(row.TotalForecastFinalCost)
	availableBudget := numericToFloat64(row.TotalAvailableBudget)
	contingencyBudget := numericToFloat64(row.TotalContingencyBudget)
	unbudgetedExposure := numericToFloat64(row.TotalUnbudgetedExposure)
	forecastVariance := approvedBudget - forecastFinalCost

	budgetUtilization := 0.0
	contingencyReserveRatio := 0.0
	if approvedBudget > 0 {
		budgetUtilization = (committedCost + actualCost) / approvedBudget * 100
		contingencyReserveRatio = contingencyBudget / approvedBudget * 100
	}

	isEndingSoon := isProjectEndingSoon(row.EndDate, row.Status)
	attentionLevel, attentionReason := resolveBudgetAttention(
		row.Status,
		row.BudgetLineCount,
		approvedBudget,
		availableBudget,
		forecastVariance,
		unbudgetedExposure,
		budgetUtilization,
		isEndingSoon,
	)

	currency := row.Currency
	if currency == "" {
		currency = "IDR"
	}

	resp := ProjectBudgetOverviewResponse{
		ProjectID:               row.ProjectID,
		ProjectCode:             row.ProjectCode,
		Name:                    row.Name,
		Status:                  row.Status,
		Currency:                currency,
		TotalOriginalBudget:     numericToFloat64(row.TotalOriginalBudget),
		TotalApprovedBudget:     approvedBudget,
		TotalRevisedBudget:      numericToFloat64(row.TotalRevisedBudget),
		TotalCommittedCost:      committedCost,
		TotalActualCost:         actualCost,
		TotalForecastFinalCost:  forecastFinalCost,
		TotalAvailableBudget:    availableBudget,
		TotalForecastVariance:   forecastVariance,
		TotalContingencyBudget:  contingencyBudget,
		TotalUnbudgetedExposure: unbudgetedExposure,
		BudgetUtilization:       budgetUtilization,
		ContingencyReserveRatio: contingencyReserveRatio,
		BudgetLineCount:         row.BudgetLineCount,
		UnbudgetedLineCount:     row.UnbudgetedLineCount,
		IsEndingSoon:            isEndingSoon,
		AttentionLevel:          attentionLevel,
		AttentionReason:         attentionReason,
	}

	if row.Location.Valid {
		resp.Location = &row.Location.String
	}
	if row.StartDate.Valid {
		s := row.StartDate.Time.Format("2006-01-02")
		resp.StartDate = &s
	}
	if row.EndDate.Valid {
		s := row.EndDate.Time.Format("2006-01-02")
		resp.EndDate = &s
	}

	return resp
}

func resolveBudgetAttention(
	status string,
	budgetLineCount int64,
	approvedBudget float64,
	availableBudget float64,
	forecastVariance float64,
	unbudgetedExposure float64,
	budgetUtilization float64,
	isEndingSoon bool,
) (string, string) {
	if status == "completed" || status == "cancelled" {
		return "normal", "Closed project"
	}
	if budgetLineCount == 0 {
		return "watch", "Budget baseline has not been loaded"
	}
	if forecastVariance < 0 {
		return "critical", "Forecast exceeds approved budget"
	}
	if approvedBudget > 0 && availableBudget <= 0 {
		return "critical", "No available budget remains"
	}
	if unbudgetedExposure > 0 {
		return "watch", "Unbudgeted exposure requires approval decision"
	}
	if budgetUtilization >= 90 {
		return "watch", "Budget utilization is above 90 percent"
	}
	if isEndingSoon {
		return "watch", "Project is approaching end date"
	}
	return "normal", "Within budget control thresholds"
}

func isProjectEndingSoon(endDate pgtype.Date, status string) bool {
	if !endDate.Valid || status != "active" {
		return false
	}
	now := time.Now()
	remaining := endDate.Time.Sub(now)
	return remaining >= 0 && remaining <= 45*24*time.Hour
}

func toWBSResponse(w db.Wb) *WBSResponse {
	resp := &WBSResponse{
		ID:        w.ID,
		ProjectID: w.ProjectID,
		Code:      w.Code,
		Name:      w.Name,
		Level:     w.Level,
		CreatedAt: w.CreatedAt,
	}

	if w.ParentID.Valid {
		id := uuid.UUID(w.ParentID.Bytes)
		resp.ParentID = &id
	}

	return resp
}

func toCostCodeResponse(cc db.CostCode) *CostCodeResponse {
	return &CostCodeResponse{
		ID:        cc.ID,
		ProjectID: cc.ProjectID,
		Code:      cc.Code,
		Name:      cc.Name,
		Category:  cc.Category,
		CreatedAt: cc.CreatedAt,
	}
}

func buildWBSTree(nodes []db.Wb) []*WBSResponse {
	// Create a map of all nodes
	nodeMap := make(map[uuid.UUID]*WBSResponse)
	for _, n := range nodes {
		nodeMap[n.ID] = toWBSResponse(n)
	}

	// Build tree by assigning children to parents
	var roots []*WBSResponse
	for _, n := range nodes {
		resp := nodeMap[n.ID]
		if n.ParentID.Valid {
			parent, ok := nodeMap[n.ParentID.Bytes]
			if ok {
				if parent.Children == nil {
					parent.Children = make([]*WBSResponse, 0)
				}
				parent.Children = append(parent.Children, resp)
			}
		} else {
			roots = append(roots, resp)
		}
	}

	return roots
}

func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

func textToPgtype(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{Valid: false}
	}
	return pgtype.Text{String: s, Valid: true}
}

func parseDateToPgtype(s string) pgtype.Date {
	if s == "" {
		return pgtype.Date{Valid: false}
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return pgtype.Date{Valid: false}
	}
	return pgtype.Date{Time: t, Valid: true}
}
