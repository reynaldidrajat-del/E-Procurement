package procurementplan

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/budget"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

const (
	// LongLeadThresholdDays is the default threshold for long-lead items (12 weeks = 84 days).
	LongLeadThresholdDays = 84
	maxPackageCodeLength  = 50
)

var (
	packageCodeWhitespace        = regexp.MustCompile(`\s+`)
	packageCodeInvalidCharacters = regexp.MustCompile(`[^A-Z0-9._-]+`)
)

// Errors
var (
	ErrPlanNotFound          = errors.New("procurement plan not found")
	ErrPackageNotFound       = errors.New("procurement package not found")
	ErrProjectNotFound       = errors.New("project not found")
	ErrProjectNotActive      = errors.New("project must be in active status")
	ErrWBSNotFound           = errors.New("WBS not found")
	ErrCostCodeNotFound      = errors.New("cost code not found")
	ErrInvalidDateOrder      = errors.New("date ordering violated: RFQ date < PO date < delivery date")
	ErrPlanAlreadyApproved   = errors.New("plan is already approved or locked")
	ErrBaselineFieldReadOnly = errors.New("cannot modify baselined field without change approval")
	ErrBudgetOverrun         = errors.New("total package values exceed available budget")
	ErrPlanNotDraft          = errors.New("plan must be in draft status")
	ErrNoPackages            = errors.New("plan must have at least one package")
	ErrWBSBudgetNotFound     = errors.New("WBS budget not found")
)

// --- Input Types ---

type CreatePlanInput struct {
	ProjectID  string `json:"project_id" validate:"required,uuid"`
	PlanName   string `json:"plan_name" validate:"required,max=200"`
	FiscalYear int32  `json:"fiscal_year" validate:"required,min=2000,max=2100"`
}

type AddPackageInput struct {
	PackageCode         string  `json:"package_code,omitempty" validate:"omitempty,max=50"`
	Description         string  `json:"description" validate:"required,max=200"`
	WbsID               string  `json:"wbs_id" validate:"required,uuid"`
	CostCodeID          string  `json:"cost_code_id" validate:"required,uuid"`
	EstimatedValue      float64 `json:"estimated_value,omitempty" validate:"omitempty,gt=0,lte=999999999999.99"`
	ProcurementRoute    string  `json:"procurement_route" validate:"required,procurement_route"`
	RfqLevel            int32   `json:"rfq_level" validate:"min=0,max=5"`
	RiskLevel           string  `json:"risk_level" validate:"required,risk_level"`
	PlannedRfqDate      string  `json:"planned_rfq_date" validate:"required"`
	PlannedPoDate       string  `json:"planned_po_date" validate:"required"`
	PlannedDeliveryDate string  `json:"planned_delivery_date" validate:"required"`
}

type UpdatePackageInput struct {
	Description         *string  `json:"description,omitempty" validate:"omitempty,max=200"`
	WbsID               *string  `json:"wbs_id,omitempty" validate:"omitempty,uuid"`
	CostCodeID          *string  `json:"cost_code_id,omitempty" validate:"omitempty,uuid"`
	EstimatedValue      *float64 `json:"estimated_value,omitempty" validate:"omitempty,gt=0,lte=999999999999.99"`
	ProcurementRoute    *string  `json:"procurement_route,omitempty" validate:"omitempty,procurement_route"`
	RfqLevel            *int32   `json:"rfq_level,omitempty" validate:"omitempty,min=0,max=5"`
	RiskLevel           *string  `json:"risk_level,omitempty" validate:"omitempty,risk_level"`
	PlannedRfqDate      *string  `json:"planned_rfq_date,omitempty"`
	PlannedPoDate       *string  `json:"planned_po_date,omitempty"`
	PlannedDeliveryDate *string  `json:"planned_delivery_date,omitempty"`
}

// --- Response Types ---

type PlanResponse struct {
	ID                   uuid.UUID  `json:"id"`
	ProjectID            uuid.UUID  `json:"project_id"`
	ProjectCode          string     `json:"project_code,omitempty"`
	ProjectName          string     `json:"project_name,omitempty"`
	PlanName             string     `json:"plan_name"`
	FiscalYear           int32      `json:"fiscal_year"`
	Status               string     `json:"status"`
	WbsID                *uuid.UUID `json:"wbs_id,omitempty"`
	WbsCode              string     `json:"wbs_code,omitempty"`
	CostCodeID           *uuid.UUID `json:"cost_code_id,omitempty"`
	CostCodeCode         string     `json:"cost_code_code,omitempty"`
	TotalEstimatedBudget float64    `json:"total_estimated_budget"`
	AvailableBudget      float64    `json:"available_budget"`
	PackageCount         int        `json:"package_count"`
	ApprovedBy           *uuid.UUID `json:"approved_by,omitempty"`
	ApprovedAt           *time.Time `json:"approved_at,omitempty"`
	LockedAt             *time.Time `json:"locked_at,omitempty"`
	CreatedBy            uuid.UUID  `json:"created_by"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type PackageResponse struct {
	ID                  uuid.UUID  `json:"id"`
	PlanID              uuid.UUID  `json:"plan_id"`
	PackageCode         string     `json:"package_code"`
	Description         string     `json:"description"`
	WbsID               *uuid.UUID `json:"wbs_id,omitempty"`
	CostCodeID          *uuid.UUID `json:"cost_code_id,omitempty"`
	BudgetLineID        *uuid.UUID `json:"budget_line_id,omitempty"`
	EstimatedValue      float64    `json:"estimated_value"`
	ProcurementRoute    string     `json:"procurement_route"`
	RiskLevel           string     `json:"risk_level"`
	PlannedRfqDate      *string    `json:"planned_rfq_date,omitempty"`
	PlannedPoDate       *string    `json:"planned_po_date,omitempty"`
	PlannedDeliveryDate *string    `json:"planned_delivery_date,omitempty"`
	Status              string     `json:"status"`
	IsLongLead          bool       `json:"is_long_lead"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type RoadmapResponse struct {
	PlanID        uuid.UUID         `json:"plan_id"`
	PlanName      string            `json:"plan_name"`
	Status        string            `json:"status"`
	TotalPackages int               `json:"total_packages"`
	TotalBudget   float64           `json:"total_budget"`
	LongLeadItems []PackageResponse `json:"long_lead_items"`
	Packages      []PackageResponse `json:"packages"`
}

type BudgetCheckResult struct {
	Status               string  `json:"status"`
	TotalEstimatedBudget float64 `json:"total_estimated_budget"`
	AvailableBudget      float64 `json:"available_budget"`
	OverrunAmount        float64 `json:"overrun_amount"`
	IsOverrun            bool    `json:"is_overrun"`
}

type ListPlansResult struct {
	Plans      []PlanResponse
	Total      int64
	Page       int
	PerPage    int
	TotalPages int
}

// --- Service Interface ---

type Service interface {
	CreatePlan(ctx context.Context, userID uuid.UUID, input CreatePlanInput) (*PlanResponse, error)
	ListPlans(ctx context.Context, page, perPage int, search string) (*ListPlansResult, error)
	GetPlan(ctx context.Context, planID uuid.UUID) (*PlanResponse, error)
	ListPackages(ctx context.Context, planID uuid.UUID) ([]PackageResponse, error)
	AddPackage(ctx context.Context, planID uuid.UUID, input AddPackageInput) (*PackageResponse, error)
	UpdatePackage(ctx context.Context, planID, packageID uuid.UUID, input UpdatePackageInput) (*PackageResponse, error)
	ApprovePlan(ctx context.Context, planID uuid.UUID, approverID uuid.UUID) (*PlanResponse, error)
	GetRoadmap(ctx context.Context, planID uuid.UUID) (*RoadmapResponse, error)
	CheckBudgetOverrun(ctx context.Context, planID uuid.UUID) (*BudgetCheckResult, error)
}

// --- Service Implementation ---

type service struct {
	repo            Repository
	budgetValidator budget.Validator
}

func NewService(repo Repository, budgetValidator budget.Validator) Service {
	return &service{
		repo:            repo,
		budgetValidator: budgetValidator,
	}
}

// CreatePlan creates a new procurement plan with project validation.
func (s *service) CreatePlan(ctx context.Context, userID uuid.UUID, input CreatePlanInput) (*PlanResponse, error) {
	projectID, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}

	// Validate project exists and is active
	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProjectNotFound
		}
		return nil, fmt.Errorf("getting project: %w", err)
	}
	if project.Status != "active" {
		return nil, ErrProjectNotActive
	}

	plan, err := s.repo.CreateProcurementPlan(ctx, db.CreateProcurementPlanParams{
		ProjectID:  projectID,
		PlanName:   input.PlanName,
		FiscalYear: input.FiscalYear,
		Status:     "draft",
		CreatedBy:  userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating plan: %w", err)
	}

	log.Info().Str("plan_id", plan.ID.String()).Str("project_id", projectID.String()).Msg("procurement plan created")
	return s.toEnrichedPlanResponse(ctx, plan), nil
}

// ListPlans retrieves procurement plans with pagination and search.
func (s *service) ListPlans(ctx context.Context, page, perPage int, search string) (*ListPlansResult, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 25
	}
	if perPage > 100 {
		perPage = 100
	}

	offset := int32((page - 1) * perPage)
	total, err := s.repo.CountProcurementPlans(ctx, search)
	if err != nil {
		return nil, fmt.Errorf("counting plans: %w", err)
	}

	plans, err := s.repo.ListProcurementPlans(ctx, int32(perPage), offset, search)
	if err != nil {
		return nil, fmt.Errorf("listing plans: %w", err)
	}

	responses := make([]PlanResponse, 0, len(plans))
	for _, plan := range plans {
		responses = append(responses, *s.toEnrichedPlanResponse(ctx, plan))
	}

	totalPages := int(total) / perPage
	if int(total)%perPage > 0 {
		totalPages++
	}

	return &ListPlansResult{
		Plans:      responses,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// GetPlan retrieves a procurement plan by ID.
func (s *service) GetPlan(ctx context.Context, planID uuid.UUID) (*PlanResponse, error) {
	plan, err := s.repo.GetProcurementPlanByID(ctx, planID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("getting plan: %w", err)
	}
	return s.toEnrichedPlanResponse(ctx, plan), nil
}

// ListPackages retrieves procurement packages for a plan.
func (s *service) ListPackages(ctx context.Context, planID uuid.UUID) ([]PackageResponse, error) {
	if _, err := s.repo.GetProcurementPlanByID(ctx, planID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("getting plan: %w", err)
	}

	packages, err := s.repo.ListProcurementPackagesByPlan(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("listing packages: %w", err)
	}

	responses := make([]PackageResponse, 0, len(packages))
	for _, pkg := range packages {
		responses = append(responses, *toPackageResponse(pkg))
	}

	return responses, nil
}

// AddPackage adds a procurement package to a plan with date ordering validation.
func (s *service) AddPackage(ctx context.Context, planID uuid.UUID, input AddPackageInput) (*PackageResponse, error) {
	// Verify plan exists and is in draft status
	plan, err := s.repo.GetProcurementPlanByID(ctx, planID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("getting plan: %w", err)
	}
	if plan.Status != "draft" {
		return nil, ErrPlanNotDraft
	}

	packageContext, err := s.resolvePackageBudgetContext(ctx, plan.ProjectID, input.WbsID, input.CostCodeID)
	if err != nil {
		return nil, err
	}

	// Parse and validate dates with ordering: RFQ < PO < Delivery
	rfqDate, err := time.Parse("2006-01-02", input.PlannedRfqDate)
	if err != nil {
		return nil, fmt.Errorf("invalid planned_rfq_date format: %w", err)
	}
	poDate, err := time.Parse("2006-01-02", input.PlannedPoDate)
	if err != nil {
		return nil, fmt.Errorf("invalid planned_po_date format: %w", err)
	}
	deliveryDate, err := time.Parse("2006-01-02", input.PlannedDeliveryDate)
	if err != nil {
		return nil, fmt.Errorf("invalid planned_delivery_date format: %w", err)
	}

	if !rfqDate.Before(poDate) || !poDate.Before(deliveryDate) {
		return nil, ErrInvalidDateOrder
	}

	for attempt := 0; attempt < 3; attempt++ {
		existingPackages, err := s.repo.ListProcurementPackagesByPlan(ctx, planID)
		if err != nil {
			return nil, fmt.Errorf("listing packages for code generation: %w", err)
		}
		packageCode := nextPackageCode(packageContext.WBS.Code, packageContext.CostCode.Code, existingPackages)

		pkg, err := s.repo.CreateProcurementPackage(ctx, db.CreateProcurementPackageParams{
			PlanID:              planID,
			PackageCode:         packageCode,
			Description:         input.Description,
			WbsID:               pgtype.UUID{Bytes: packageContext.WBS.ID, Valid: true},
			CostCodeID:          pgtype.UUID{Bytes: packageContext.CostCode.ID, Valid: true},
			BudgetLineID:        packageContext.BudgetLineID,
			EstimatedValue:      float64ToNumeric(packageContext.EstimatedValue),
			ProcurementRoute:    input.ProcurementRoute,
			RiskLevel:           input.RiskLevel,
			PlannedRfqDate:      pgtype.Date{Time: rfqDate, Valid: true},
			PlannedPoDate:       pgtype.Date{Time: poDate, Valid: true},
			PlannedDeliveryDate: pgtype.Date{Time: deliveryDate, Valid: true},
			Status:              "planned",
		})
		if err == nil {
			log.Info().Str("package_id", pkg.ID.String()).Str("plan_id", planID.String()).Msg("procurement package added")
			return toPackageResponse(pkg), nil
		}
		if !isUniqueViolation(err) {
			return nil, fmt.Errorf("creating package: %w", err)
		}
	}

	return nil, errors.New("creating package: generated package code collision")
}

// UpdatePackage updates a package. If plan is baselined, rejects changes to read-only fields.
func (s *service) UpdatePackage(ctx context.Context, planID, packageID uuid.UUID, input UpdatePackageInput) (*PackageResponse, error) {
	plan, err := s.repo.GetProcurementPlanByID(ctx, planID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("getting plan: %w", err)
	}

	pkg, err := s.repo.GetProcurementPackageByID(ctx, packageID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPackageNotFound
		}
		return nil, fmt.Errorf("getting package: %w", err)
	}
	if pkg.PlanID != planID {
		return nil, ErrPackageNotFound
	}

	// If plan is approved/locked, baselined fields are read-only (Req 5.4, 5.5)
	isBaselined := plan.Status == "approved" || plan.Status == "locked"
	if isBaselined {
		if input.Description != nil || input.WbsID != nil || input.CostCodeID != nil ||
			input.EstimatedValue != nil ||
			input.ProcurementRoute != nil || input.RfqLevel != nil || input.RiskLevel != nil ||
			input.PlannedRfqDate != nil || input.PlannedPoDate != nil ||
			input.PlannedDeliveryDate != nil {
			return nil, ErrBaselineFieldReadOnly
		}
	}

	// Build update params from existing + changes
	desc := pkg.Description
	if input.Description != nil {
		desc = *input.Description
	}
	route := pkg.ProcurementRoute
	if input.ProcurementRoute != nil {
		route = *input.ProcurementRoute
	}
	risk := pkg.RiskLevel
	if input.RiskLevel != nil {
		risk = *input.RiskLevel
	}

	rfqDate := pkg.PlannedRfqDate
	if input.PlannedRfqDate != nil {
		t, err := time.Parse("2006-01-02", *input.PlannedRfqDate)
		if err != nil {
			return nil, fmt.Errorf("invalid planned_rfq_date format: %w", err)
		}
		rfqDate = pgtype.Date{Time: t, Valid: true}
	}
	poDate := pkg.PlannedPoDate
	if input.PlannedPoDate != nil {
		t, err := time.Parse("2006-01-02", *input.PlannedPoDate)
		if err != nil {
			return nil, fmt.Errorf("invalid planned_po_date format: %w", err)
		}
		poDate = pgtype.Date{Time: t, Valid: true}
	}
	delDate := pkg.PlannedDeliveryDate
	if input.PlannedDeliveryDate != nil {
		t, err := time.Parse("2006-01-02", *input.PlannedDeliveryDate)
		if err != nil {
			return nil, fmt.Errorf("invalid planned_delivery_date format: %w", err)
		}
		delDate = pgtype.Date{Time: t, Valid: true}
	}

	// Validate date ordering if any date changed
	if rfqDate.Valid && poDate.Valid && delDate.Valid {
		if !rfqDate.Time.Before(poDate.Time) || !poDate.Time.Before(delDate.Time) {
			return nil, ErrInvalidDateOrder
		}
	}

	wbsIDValue := pgUUIDString(pkg.WbsID)
	if input.WbsID != nil {
		wbsIDValue = *input.WbsID
	}
	costCodeIDValue := pgUUIDString(pkg.CostCodeID)
	if input.CostCodeID != nil {
		costCodeIDValue = *input.CostCodeID
	}

	packageContext, err := s.resolvePackageBudgetContext(ctx, plan.ProjectID, wbsIDValue, costCodeIDValue)
	if err != nil {
		return nil, err
	}

	updated, err := s.repo.UpdateProcurementPackage(ctx, db.UpdateProcurementPackageParams{
		ID:                  packageID,
		Description:         desc,
		WbsID:               pgtype.UUID{Bytes: packageContext.WBS.ID, Valid: true},
		CostCodeID:          pgtype.UUID{Bytes: packageContext.CostCode.ID, Valid: true},
		BudgetLineID:        packageContext.BudgetLineID,
		EstimatedValue:      float64ToNumeric(packageContext.EstimatedValue),
		ProcurementRoute:    route,
		RiskLevel:           risk,
		PlannedRfqDate:      rfqDate,
		PlannedPoDate:       poDate,
		PlannedDeliveryDate: delDate,
		Status:              pkg.Status,
	})
	if err != nil {
		return nil, fmt.Errorf("updating package: %w", err)
	}

	return toPackageResponse(updated), nil
}

// ApprovePlan approves a plan and locks the baseline (Req 5.4).
func (s *service) ApprovePlan(ctx context.Context, planID uuid.UUID, approverID uuid.UUID) (*PlanResponse, error) {
	plan, err := s.repo.GetProcurementPlanByID(ctx, planID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("getting plan: %w", err)
	}

	if plan.Status != "draft" && plan.Status != "submitted" {
		return nil, ErrPlanAlreadyApproved
	}

	// Ensure plan has at least one package
	packages, err := s.repo.ListProcurementPackagesByPlan(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("listing packages: %w", err)
	}
	if len(packages) == 0 {
		return nil, ErrNoPackages
	}

	// Check budget overrun before approval (Req 5.7)
	check, err := s.CheckBudgetOverrun(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("checking budget: %w", err)
	}
	if check.IsOverrun {
		return nil, fmt.Errorf("%w: overrun of %.2f", ErrBudgetOverrun, check.OverrunAmount)
	}

	// Approve and lock
	err = s.repo.ApproveProcurementPlan(ctx, db.ApproveProcurementPlanParams{
		ID:         planID,
		ApprovedBy: pgtype.UUID{Bytes: approverID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("approving plan: %w", err)
	}

	err = s.repo.LockProcurementPlan(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("locking plan: %w", err)
	}

	updated, err := s.repo.GetProcurementPlanByID(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("getting updated plan: %w", err)
	}

	log.Info().Str("plan_id", planID.String()).Str("approver_id", approverID.String()).Msg("procurement plan approved and locked")
	return s.toEnrichedPlanResponse(ctx, updated), nil
}

// GetRoadmap generates a procurement roadmap with long-lead items (Req 5.6).
func (s *service) GetRoadmap(ctx context.Context, planID uuid.UUID) (*RoadmapResponse, error) {
	plan, err := s.repo.GetProcurementPlanByID(ctx, planID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("getting plan: %w", err)
	}

	packages, err := s.repo.ListProcurementPackagesByPlan(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("listing packages: %w", err)
	}

	totalSum, err := s.repo.SumPackageEstimatedValueByPlan(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("summing packages: %w", err)
	}

	var allPackages []PackageResponse
	var longLeadItems []PackageResponse

	for _, pkg := range packages {
		resp := toPackageResponse(pkg)
		allPackages = append(allPackages, *resp)
		if resp.IsLongLead {
			longLeadItems = append(longLeadItems, *resp)
		}
	}

	return &RoadmapResponse{
		PlanID:        plan.ID,
		PlanName:      plan.PlanName,
		Status:        plan.Status,
		TotalPackages: len(packages),
		TotalBudget:   numericToFloat64(totalSum),
		LongLeadItems: longLeadItems,
		Packages:      allPackages,
	}, nil
}

// CheckBudgetOverrun checks if total packages exceed available budget (Req 5.7).
func (s *service) CheckBudgetOverrun(ctx context.Context, planID uuid.UUID) (*BudgetCheckResult, error) {
	plan, err := s.repo.GetProcurementPlanByID(ctx, planID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPlanNotFound
		}
		return nil, fmt.Errorf("getting plan: %w", err)
	}

	packages, err := s.repo.ListProcurementPackagesByPlan(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("listing packages: %w", err)
	}

	// Sum estimated values
	totalSum, err := s.repo.SumPackageEstimatedValueByPlan(ctx, planID)
	if err != nil {
		return nil, fmt.Errorf("summing packages: %w", err)
	}
	totalEstimated := numericToFloat64(totalSum)

	totalAvailable, err := s.getAvailableBudgetForPlan(ctx, plan.ProjectID, packages)
	if err != nil {
		return nil, fmt.Errorf("getting available project budget: %w", err)
	}

	result := &BudgetCheckResult{
		Status:               "within_budget",
		TotalEstimatedBudget: totalEstimated,
		AvailableBudget:      totalAvailable,
	}

	if totalEstimated > totalAvailable {
		result.Status = "overrun"
		result.OverrunAmount = totalEstimated - totalAvailable
		result.IsOverrun = true
	}

	return result, nil
}

func (s *service) getAvailableBudgetForPlan(ctx context.Context, projectID uuid.UUID, packages []db.ProcurementPackage) (float64, error) {
	total, err := s.repo.GetActiveProjectBudgetTotal(ctx, projectID)
	if err == nil {
		return total, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return 0, err
	}

	return s.getBudgetLineAvailableBudget(ctx, projectID, packages), nil
}

func (s *service) getBudgetLineAvailableBudget(ctx context.Context, projectID uuid.UUID, packages []db.ProcurementPackage) float64 {
	totalAvailable := 0.0
	seenBudgetLines := make(map[uuid.UUID]bool)

	for _, pkg := range packages {
		if !pkg.CostCodeID.Valid || !pkg.WbsID.Valid {
			continue
		}

		budgetLine, err := s.repo.GetBudgetLineByProjectWBSCostCode(
			ctx, projectID, pkg.WbsID.Bytes, pkg.CostCodeID.Bytes,
		)
		if err != nil {
			continue
		}
		if seenBudgetLines[budgetLine.ID] {
			continue
		}
		seenBudgetLines[budgetLine.ID] = true

		approved := numericToFloat64(budgetLine.ApprovedBudget)
		committed := numericToFloat64(budgetLine.CommittedCost)
		totalAvailable += approved - committed
	}

	return totalAvailable
}

type packageBudgetContext struct {
	WBS            db.Wb
	CostCode       db.CostCode
	BudgetLineID   pgtype.UUID
	EstimatedValue float64
}

func (s *service) resolvePackageBudgetContext(ctx context.Context, projectID uuid.UUID, wbsIDValue, costCodeIDValue string) (*packageBudgetContext, error) {
	wbsID, err := uuid.Parse(strings.TrimSpace(wbsIDValue))
	if err != nil {
		return nil, ErrWBSNotFound
	}
	wbs, err := s.repo.GetWBSByID(ctx, wbsID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrWBSNotFound
		}
		return nil, fmt.Errorf("getting WBS: %w", err)
	}
	if wbs.ProjectID != projectID {
		return nil, ErrWBSNotFound
	}

	costCodeID, err := uuid.Parse(strings.TrimSpace(costCodeIDValue))
	if err != nil {
		return nil, ErrCostCodeNotFound
	}
	costCode, err := s.repo.GetCostCodeByID(ctx, costCodeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrCostCodeNotFound
		}
		return nil, fmt.Errorf("getting cost code: %w", err)
	}
	if costCode.ProjectID != projectID {
		return nil, ErrCostCodeNotFound
	}

	estimatedValue, err := s.repo.GetWBSAllocatedBudget(ctx, projectID, wbsID)
	if err != nil {
		return nil, fmt.Errorf("getting WBS allocated budget: %w", err)
	}
	if estimatedValue <= 0 {
		return nil, ErrWBSBudgetNotFound
	}

	context := &packageBudgetContext{
		WBS:            wbs,
		CostCode:       costCode,
		EstimatedValue: estimatedValue,
	}

	budgetLine, err := s.repo.GetBudgetLineByProjectWBSCostCode(ctx, projectID, wbsID, costCodeID)
	if err == nil {
		context.BudgetLineID = pgtype.UUID{Bytes: budgetLine.ID, Valid: true}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("getting budget line: %w", err)
	}

	return context, nil
}

func nextPackageCode(wbsCode, costCode string, packages []db.ProcurementPackage) string {
	prefix := packageCodePrefix(wbsCode, costCode)
	usedCodes := make(map[string]struct{}, len(packages))
	for _, pkg := range packages {
		usedCodes[pkg.PackageCode] = struct{}{}
	}

	for sequence := 1; sequence <= 9999; sequence++ {
		candidate := packageCodeWithSequence(prefix, sequence)
		if _, exists := usedCodes[candidate]; !exists {
			return candidate
		}
	}

	return packageCodeWithSequence(prefix, len(packages)+1)
}

func packageCodePrefix(wbsCode, costCode string) string {
	segments := []string{"PKG"}
	if segment := packageCodeSegment(wbsCode); segment != "" {
		segments = append(segments, segment)
	}
	if segment := packageCodeSegment(costCode); segment != "" {
		segments = append(segments, segment)
	}
	return strings.Join(segments, "-")
}

func packageCodeSegment(value string) string {
	segment := strings.ToUpper(strings.TrimSpace(value))
	segment = packageCodeWhitespace.ReplaceAllString(segment, "-")
	segment = packageCodeInvalidCharacters.ReplaceAllString(segment, "")
	return strings.Trim(segment, "-._")
}

func packageCodeWithSequence(prefix string, sequence int) string {
	suffix := fmt.Sprintf("-%03d", sequence)
	if len(prefix)+len(suffix) <= maxPackageCodeLength {
		return prefix + suffix
	}

	maxPrefixLength := maxPackageCodeLength - len(suffix)
	if maxPrefixLength < len("PKG") {
		return "PKG" + suffix
	}

	truncatedPrefix := strings.Trim(prefix[:maxPrefixLength], "-._")
	if truncatedPrefix == "" {
		truncatedPrefix = "PKG"
	}
	return truncatedPrefix + suffix
}

func pgUUIDString(value pgtype.UUID) string {
	if !value.Valid {
		return ""
	}
	return uuid.UUID(value.Bytes).String()
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// --- Conversion Helpers ---

func toPlanResponse(p db.ProcurementPlan) *PlanResponse {
	resp := &PlanResponse{
		ID:         p.ID,
		ProjectID:  p.ProjectID,
		PlanName:   p.PlanName,
		FiscalYear: p.FiscalYear,
		Status:     p.Status,
		CreatedBy:  p.CreatedBy,
		CreatedAt:  p.CreatedAt,
		UpdatedAt:  p.UpdatedAt,
	}
	if p.ApprovedBy.Valid {
		id := uuid.UUID(p.ApprovedBy.Bytes)
		resp.ApprovedBy = &id
	}
	if p.ApprovedAt.Valid {
		t := p.ApprovedAt.Time
		resp.ApprovedAt = &t
	}
	if p.LockedAt.Valid {
		t := p.LockedAt.Time
		resp.LockedAt = &t
	}
	return resp
}

func (s *service) toEnrichedPlanResponse(ctx context.Context, p db.ProcurementPlan) *PlanResponse {
	resp := toPlanResponse(p)

	if project, err := s.repo.GetProjectByID(ctx, p.ProjectID); err == nil {
		resp.ProjectCode = project.ProjectCode
		resp.ProjectName = project.Name
	}

	packages, err := s.repo.ListProcurementPackagesByPlan(ctx, p.ID)
	if err != nil {
		return resp
	}

	resp.PackageCount = len(packages)

	for _, pkg := range packages {
		resp.TotalEstimatedBudget += numericToFloat64(pkg.EstimatedValue)

		if resp.WbsID == nil && pkg.WbsID.Valid {
			id := uuid.UUID(pkg.WbsID.Bytes)
			resp.WbsID = &id
			if wbs, err := s.repo.GetWBSByID(ctx, id); err == nil {
				resp.WbsCode = wbs.Code
			}
		}

		if resp.CostCodeID == nil && pkg.CostCodeID.Valid {
			id := uuid.UUID(pkg.CostCodeID.Bytes)
			resp.CostCodeID = &id
			if costCode, err := s.repo.GetCostCodeByID(ctx, id); err == nil {
				resp.CostCodeCode = costCode.Code
			}
		}

	}

	availableBudget, err := s.getAvailableBudgetForPlan(ctx, p.ProjectID, packages)
	if err == nil {
		resp.AvailableBudget = availableBudget
	}

	return resp
}

func toPackageResponse(p db.ProcurementPackage) *PackageResponse {
	resp := &PackageResponse{
		ID:               p.ID,
		PlanID:           p.PlanID,
		PackageCode:      p.PackageCode,
		Description:      p.Description,
		EstimatedValue:   numericToFloat64(p.EstimatedValue),
		ProcurementRoute: p.ProcurementRoute,
		RiskLevel:        p.RiskLevel,
		Status:           p.Status,
		CreatedAt:        p.CreatedAt,
		UpdatedAt:        p.UpdatedAt,
	}
	if p.WbsID.Valid {
		id := uuid.UUID(p.WbsID.Bytes)
		resp.WbsID = &id
	}
	if p.CostCodeID.Valid {
		id := uuid.UUID(p.CostCodeID.Bytes)
		resp.CostCodeID = &id
	}
	if p.BudgetLineID.Valid {
		id := uuid.UUID(p.BudgetLineID.Bytes)
		resp.BudgetLineID = &id
	}
	if p.PlannedRfqDate.Valid {
		s := p.PlannedRfqDate.Time.Format("2006-01-02")
		resp.PlannedRfqDate = &s
	}
	if p.PlannedPoDate.Valid {
		s := p.PlannedPoDate.Time.Format("2006-01-02")
		resp.PlannedPoDate = &s
	}
	if p.PlannedDeliveryDate.Valid {
		s := p.PlannedDeliveryDate.Time.Format("2006-01-02")
		resp.PlannedDeliveryDate = &s
	}

	// Determine if long-lead item (delivery - PO > 84 days / 12 weeks)
	if p.PlannedPoDate.Valid && p.PlannedDeliveryDate.Valid {
		leadDays := p.PlannedDeliveryDate.Time.Sub(p.PlannedPoDate.Time).Hours() / 24
		resp.IsLongLead = leadDays > float64(LongLeadThresholdDays)
	}

	return resp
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
