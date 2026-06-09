package purchaserequests

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/budget"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

const (
	maxLineItems = 200
	minLineItems = 1
)

// Errors
var (
	ErrPRNotFound              = errors.New("purchase request not found")
	ErrProjectNotFound         = errors.New("project not found")
	ErrProjectNotActive        = errors.New("project must be in active status")
	ErrWBSNotFound             = errors.New("WBS not found")
	ErrCostCodeNotFound        = errors.New("cost code not found")
	ErrBudgetLineNotFound      = errors.New("budget line not found for the given project/WBS/cost code")
	ErrPRNotDraft              = errors.New("purchase request must be in draft status")
	ErrPRNotSubmittable        = errors.New("purchase request cannot be submitted in current status")
	ErrNoLineItems             = errors.New("purchase request must have at least 1 line item")
	ErrMaxLineItemsExceeded    = errors.New("purchase request cannot have more than 200 line items")
	ErrBudgetInsufficient      = errors.New("insufficient budget")
	ErrInvalidRejectionRemarks = errors.New("rejection remarks must be between 10 and 1000 characters")
	ErrPRNotApprovable         = errors.New("purchase request is not in a status that can be approved")
	ErrPRNotRejectable         = errors.New("purchase request is not in a status that can be rejected")
	ErrBOQLineNotFound         = errors.New("BOQ line not found")
	ErrBOQQuantityExceeded     = errors.New("requested quantity exceeds remaining BOQ quantity")
	ErrInvalidAddendumLine     = errors.New("invalid PR addendum line")
	ErrInvalidAddendumType     = errors.New("addendum type must be addition or reduction")
)

// BOQProvider defines the interface for accessing BOQ line data.
// This decouples the purchase-requests package from the boq package.
type BOQProvider interface {
	// GetBOQLine returns a BOQ line by ID.
	GetBOQLine(ctx context.Context, id uuid.UUID) (*BOQLineInfo, error)
	// UpdateProcuredQuantity adds to the procured quantity of a BOQ line.
	UpdateProcuredQuantity(ctx context.Context, lineID uuid.UUID, newProcuredQty float64) error
}

// BOQLineInfo contains the BOQ line data needed by the PR service.
type BOQLineInfo struct {
	ID                uuid.UUID
	ProjectID         uuid.UUID
	WbsID             uuid.UUID
	Quantity          float64
	UnitPrice         float64
	ProcuredQuantity  float64
	RemainingQuantity float64
	Status            string
}

// --- Input Types ---

// BOQSelectionItem represents a BOQ line selected for a PR with the quantity to procure.
type BOQSelectionItem struct {
	WbsID     string  `json:"wbs_id" validate:"required,uuid"`
	BOQLineID string  `json:"boq_line_id" validate:"required,uuid"`
	Quantity  float64 `json:"quantity" validate:"required,gt=0"`
}

// PRAddendumInput represents a material or cost addition/reduction entered during PR creation.
type PRAddendumInput struct {
	Type              string   `json:"type" validate:"required,oneof=addition reduction"`
	BOQLineID         string   `json:"boq_line_id,omitempty" validate:"omitempty,uuid"`
	ItemDescription   string   `json:"item_description" validate:"required,max=500"`
	OriginalQuantity  *float64 `json:"original_quantity,omitempty"`
	AdjustedQuantity  float64  `json:"adjusted_quantity" validate:"required,gt=0"`
	OriginalUnitPrice *float64 `json:"original_unit_price,omitempty"`
	AdjustedUnitPrice float64  `json:"adjusted_unit_price" validate:"required,gt=0"`
	Reason            string   `json:"reason" validate:"required,min=10,max=1000"`
}

type CreatePRInput struct {
	ProjectID     string             `json:"project_id" validate:"required,uuid"`
	WbsID         string             `json:"wbs_id" validate:"required,uuid"`
	CostCodeID    string             `json:"cost_code_id" validate:"required,uuid"`
	Title         string             `json:"title" validate:"required,max=200"`
	Description   string             `json:"description,omitempty" validate:"omitempty,max=2000"`
	Priority      string             `json:"priority,omitempty" validate:"omitempty,oneof=low normal high urgent"`
	RequiredDate  string             `json:"required_date,omitempty"`
	WbsItems      []BOQSelectionItem `json:"wbs_items,omitempty" validate:"omitempty,dive"`
	AddendumItems []PRAddendumInput  `json:"addendum_items,omitempty" validate:"omitempty,dive"`
}

type AddLineItemsInput struct {
	Items []LineItemInput `json:"items" validate:"required,min=1,max=200,dive"`
}

type LineItemInput struct {
	ItemCode           string  `json:"item_code,omitempty" validate:"omitempty,max=50"`
	Description        string  `json:"description" validate:"required,max=500"`
	Specification      string  `json:"specification,omitempty" validate:"omitempty,max=2000"`
	Quantity           float64 `json:"quantity" validate:"required,gt=0,lte=999999999.99"`
	Unit               string  `json:"unit" validate:"required,max=50"`
	EstimatedUnitPrice float64 `json:"estimated_unit_price" validate:"required,gt=0,lte=999999999999.99"`
}

type RejectPRInput struct {
	Remarks string `json:"remarks" validate:"required,min=10,max=1000"`
}

// --- Response Types ---

// PRBOQLineRecord represents a BOQ line selection stored with a PR.
type PRBOQLineRecord struct {
	ID        uuid.UUID `json:"id"`
	PRID      uuid.UUID `json:"pr_id"`
	WbsID     uuid.UUID `json:"wbs_id"`
	BOQLineID uuid.UUID `json:"boq_line_id"`
	Quantity  float64   `json:"quantity"`
	UnitPrice float64   `json:"unit_price"`
	Total     float64   `json:"total"`
	CreatedAt time.Time `json:"created_at"`
}

// PRAddendumLineRecord represents an addendum addition or reduction stored with a PR.
type PRAddendumLineRecord struct {
	ID                uuid.UUID  `json:"id"`
	PRID              uuid.UUID  `json:"pr_id"`
	BOQLineID         *uuid.UUID `json:"boq_line_id,omitempty"`
	Type              string     `json:"type"`
	ItemDescription   string     `json:"item_description"`
	OriginalQuantity  *float64   `json:"original_quantity,omitempty"`
	AdjustedQuantity  float64    `json:"adjusted_quantity"`
	OriginalUnitPrice *float64   `json:"original_unit_price,omitempty"`
	AdjustedUnitPrice float64    `json:"adjusted_unit_price"`
	OriginalValue     *float64   `json:"original_value,omitempty"`
	AdjustedValue     float64    `json:"adjusted_value"`
	Reason            string     `json:"reason"`
	CreatedBy         uuid.UUID  `json:"created_by"`
	CreatedAt         time.Time  `json:"created_at"`
}

type PRResponse struct {
	ID                uuid.UUID              `json:"id"`
	PRNumber          string                 `json:"pr_number"`
	ProjectID         uuid.UUID              `json:"project_id"`
	WbsID             uuid.UUID              `json:"wbs_id"`
	CostCodeID        uuid.UUID              `json:"cost_code_id"`
	BudgetLineID      uuid.UUID              `json:"budget_line_id"`
	Title             string                 `json:"title"`
	Description       *string                `json:"description,omitempty"`
	Priority          string                 `json:"priority"`
	RequiredDate      *string                `json:"required_date,omitempty"`
	EstimatedValue    float64                `json:"estimated_value"`
	Status            string                 `json:"status"`
	BudgetCheckPassed *bool                  `json:"budget_check_passed,omitempty"`
	BudgetCheckAt     *time.Time             `json:"budget_check_at,omitempty"`
	SubmittedBy       *uuid.UUID             `json:"submitted_by,omitempty"`
	SubmittedAt       *time.Time             `json:"submitted_at,omitempty"`
	CreatedBy         uuid.UUID              `json:"created_by"`
	CreatedAt         time.Time              `json:"created_at"`
	UpdatedAt         time.Time              `json:"updated_at"`
	BOQLines          []PRBOQLineRecord      `json:"boq_lines,omitempty"`
	AddendumLines     []PRAddendumLineRecord `json:"addendum_lines,omitempty"`
}

type LineItemResponse struct {
	ID                 uuid.UUID `json:"id"`
	PRID               uuid.UUID `json:"pr_id"`
	ItemCode           *string   `json:"item_code,omitempty"`
	Description        string    `json:"description"`
	Specification      *string   `json:"specification,omitempty"`
	Quantity           float64   `json:"quantity"`
	Unit               string    `json:"unit"`
	EstimatedUnitPrice float64   `json:"estimated_unit_price"`
	EstimatedTotal     float64   `json:"estimated_total"`
	SortOrder          int32     `json:"sort_order"`
	CreatedAt          time.Time `json:"created_at"`
}

type SubmitResult struct {
	PR                    *PRResponse `json:"purchase_request"`
	BudgetCheckPassed     bool        `json:"budget_check_passed"`
	BudgetShortfall       float64     `json:"budget_shortfall,omitempty"`
	ProcurementPlanLinked bool        `json:"procurement_plan_linked"`
	PlanLinkageWarning    string      `json:"plan_linkage_warning,omitempty"`
	ApprovalRouted        bool        `json:"approval_routed"`
}

type QueueResponse struct {
	PurchaseRequests []PRResponse `json:"purchase_requests"`
	Total            int64        `json:"total"`
}

// --- Service Interface ---

type Service interface {
	CreatePR(ctx context.Context, userID uuid.UUID, input CreatePRInput) (*PRResponse, error)
	ListPRs(ctx context.Context, limit, offset int32, projectID, status string) ([]PRResponse, error)
	GetPR(ctx context.Context, prID uuid.UUID) (*PRResponse, error)
	GetPRLineItems(ctx context.Context, prID uuid.UUID) ([]LineItemResponse, error)
	AddLineItems(ctx context.Context, prID uuid.UUID, input AddLineItemsInput) ([]LineItemResponse, error)
	SubmitPR(ctx context.Context, prID uuid.UUID, userID uuid.UUID) (*SubmitResult, error)
	ApprovePR(ctx context.Context, prID uuid.UUID) (*PRResponse, error)
	RejectPR(ctx context.Context, prID uuid.UUID, input RejectPRInput) (*PRResponse, error)
	GetQueue(ctx context.Context, limit, offset int32) (*QueueResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo            Repository
	budgetValidator budget.Validator
	boqProvider     BOQProvider
}

// NewService creates a new purchase requests service.
// boqProvider may be nil if BOQ integration is not yet wired; in that case, BOQ selection is skipped.
func NewService(repo Repository, budgetValidator budget.Validator, boqProvider BOQProvider) Service {
	return &service{
		repo:            repo,
		budgetValidator: budgetValidator,
		boqProvider:     boqProvider,
	}
}

func (s *service) ListPRs(ctx context.Context, limit, offset int32, projectID, status string) ([]PRResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var rows []db.PurchaseRequest
	var err error
	switch {
	case projectID != "":
		id, parseErr := uuid.Parse(projectID)
		if parseErr != nil {
			return nil, ErrProjectNotFound
		}
		rows, err = s.repo.ListPurchaseRequestsByProject(ctx, db.ListPurchaseRequestsByProjectParams{ProjectID: id, Limit: limit, Offset: offset})
	case status != "":
		rows, err = s.repo.ListPurchaseRequestsByStatus(ctx, db.ListPurchaseRequestsByStatusParams{Status: status, Limit: limit, Offset: offset})
	default:
		rows, err = s.repo.ListPurchaseRequests(ctx, db.ListPurchaseRequestsParams{Limit: limit, Offset: offset})
	}
	if err != nil {
		return nil, fmt.Errorf("listing purchase requests: %w", err)
	}

	responses := make([]PRResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toPRResponse(row))
	}
	return responses, nil
}

// CreatePR creates a new purchase request with project/WBS/cost code validation.
// If WbsItems are provided, validates BOQ line availability and stores selections.
func (s *service) CreatePR(ctx context.Context, userID uuid.UUID, input CreatePRInput) (*PRResponse, error) {
	projectID, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return nil, ErrProjectNotFound
	}
	wbsID, err := uuid.Parse(input.WbsID)
	if err != nil {
		return nil, ErrWBSNotFound
	}
	costCodeID, err := uuid.Parse(input.CostCodeID)
	if err != nil {
		return nil, ErrCostCodeNotFound
	}

	// Validate project exists and is active (Req 1.1, 1.2)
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

	// Validate WBS belongs to project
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

	// Validate cost code belongs to project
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

	// Get budget line for this combination
	budgetLine, err := s.repo.GetBudgetLineByKeys(ctx, projectID, wbsID, costCodeID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBudgetLineNotFound
		}
		return nil, fmt.Errorf("getting budget line: %w", err)
	}

	// Validate BOQ selections if provided (Req 5.1, 5.2, 5.3)
	var boqRecords []PRBOQLineRecord
	if len(input.WbsItems) > 0 && s.boqProvider != nil {
		for _, item := range input.WbsItems {
			itemWbsID, parseErr := uuid.Parse(item.WbsID)
			if parseErr != nil {
				return nil, ErrWBSNotFound
			}

			boqLineID, parseErr := uuid.Parse(item.BOQLineID)
			if parseErr != nil {
				return nil, ErrBOQLineNotFound
			}

			// Validate that the referenced WBS belongs to the same project
			if itemWbsID != wbsID {
				// Check if this WBS also belongs to the project (multi-WBS PR support)
				itemWbs, wbsErr := s.repo.GetWBSByID(ctx, itemWbsID)
				if wbsErr != nil {
					return nil, ErrWBSNotFound
				}
				if itemWbs.ProjectID != projectID {
					return nil, ErrWBSNotFound
				}
			}

			// Validate BOQ line exists and belongs to the correct project/WBS
			boqLine, boqErr := s.boqProvider.GetBOQLine(ctx, boqLineID)
			if boqErr != nil {
				return nil, ErrBOQLineNotFound
			}
			if boqLine.ProjectID != projectID || boqLine.WbsID != itemWbsID {
				return nil, ErrBOQLineNotFound
			}
			if boqLine.Status != "active" {
				return nil, ErrBOQLineNotFound
			}

			// Validate quantity does not exceed remaining (Req 5.3)
			if item.Quantity > boqLine.RemainingQuantity {
				return nil, fmt.Errorf("%w: requested %.4f but only %.4f remaining for BOQ line %s",
					ErrBOQQuantityExceeded, item.Quantity, boqLine.RemainingQuantity, boqLineID.String())
			}

			boqRecords = append(boqRecords, PRBOQLineRecord{
				ID:        uuid.New(),
				WbsID:     itemWbsID,
				BOQLineID: boqLineID,
				Quantity:  item.Quantity,
				UnitPrice: boqLine.UnitPrice,
				Total:     item.Quantity * boqLine.UnitPrice,
			})
		}
	}

	addendumRecords, addendumTotal, err := s.buildAddendumRecords(ctx, projectID, userID, input.AddendumItems)
	if err != nil {
		return nil, err
	}

	// Generate PR number: PR-YYYY-NNNN
	year := fmt.Sprintf("%d", time.Now().Year())
	seq, err := s.repo.GetNextPRSequence(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("getting next PR sequence: %w", err)
	}
	prNumber := fmt.Sprintf("PR-%s-%04d", year, seq)

	// Set defaults
	priority := input.Priority
	if priority == "" {
		priority = "normal"
	}

	var requiredDate pgtype.Date
	if input.RequiredDate != "" {
		t, err := time.Parse("2006-01-02", input.RequiredDate)
		if err == nil {
			requiredDate = pgtype.Date{Time: t, Valid: true}
		}
	}

	// Calculate initial estimated value from BOQ selections
	var initialEstimatedValue float64
	for _, rec := range boqRecords {
		initialEstimatedValue += rec.Total
	}
	initialEstimatedValue += addendumTotal
	if initialEstimatedValue < 0 {
		return nil, ErrInvalidAddendumLine
	}

	pr, err := s.repo.CreatePurchaseRequest(ctx, db.CreatePurchaseRequestParams{
		PrNumber:       prNumber,
		ProjectID:      projectID,
		WbsID:          wbsID,
		CostCodeID:     costCodeID,
		BudgetLineID:   budgetLine.ID,
		Title:          input.Title,
		Description:    toPgText(input.Description),
		Priority:       priority,
		RequiredDate:   requiredDate,
		EstimatedValue: float64ToNumeric(initialEstimatedValue),
		Status:         "draft",
		CreatedBy:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating purchase request: %w", err)
	}

	// Store BOQ line selections
	if len(boqRecords) > 0 {
		for i := range boqRecords {
			boqRecords[i].PRID = pr.ID
			boqRecords[i].CreatedAt = pr.CreatedAt
		}
		if err := s.repo.CreatePRBOQLines(ctx, boqRecords); err != nil {
			return nil, fmt.Errorf("storing BOQ line selections: %w", err)
		}
	}

	// Store PR addendum lines
	if len(addendumRecords) > 0 {
		for i := range addendumRecords {
			addendumRecords[i].PRID = pr.ID
			addendumRecords[i].CreatedAt = pr.CreatedAt
		}
		if err := s.repo.CreatePRAddendumLines(ctx, addendumRecords); err != nil {
			return nil, fmt.Errorf("storing PR addendum lines: %w", err)
		}
	}

	log.Info().
		Str("pr_id", pr.ID.String()).
		Str("pr_number", prNumber).
		Int("boq_lines", len(boqRecords)).
		Int("addendum_lines", len(addendumRecords)).
		Msg("purchase request created")

	resp := toPRResponse(pr)
	resp.BOQLines = boqRecords
	resp.AddendumLines = addendumRecords
	return resp, nil
}

func (s *service) buildAddendumRecords(ctx context.Context, projectID, userID uuid.UUID, items []PRAddendumInput) ([]PRAddendumLineRecord, float64, error) {
	if len(items) == 0 {
		return nil, 0, nil
	}

	records := make([]PRAddendumLineRecord, 0, len(items))
	var total float64

	for _, item := range items {
		addendumType := strings.TrimSpace(item.Type)
		if addendumType != "addition" && addendumType != "reduction" {
			return nil, 0, ErrInvalidAddendumType
		}

		description := strings.TrimSpace(item.ItemDescription)
		reason := strings.TrimSpace(item.Reason)
		if description == "" || len(reason) < 10 || item.AdjustedQuantity <= 0 || item.AdjustedUnitPrice <= 0 {
			return nil, 0, ErrInvalidAddendumLine
		}

		originalQuantity := item.OriginalQuantity
		originalUnitPrice := item.OriginalUnitPrice
		var boqLineID *uuid.UUID

		if item.BOQLineID != "" {
			parsedBOQLineID, err := uuid.Parse(item.BOQLineID)
			if err != nil {
				return nil, 0, ErrBOQLineNotFound
			}
			if s.boqProvider == nil {
				return nil, 0, ErrBOQLineNotFound
			}

			boqLine, err := s.boqProvider.GetBOQLine(ctx, parsedBOQLineID)
			if err != nil {
				return nil, 0, ErrBOQLineNotFound
			}
			if boqLine.ProjectID != projectID || boqLine.Status != "active" {
				return nil, 0, ErrBOQLineNotFound
			}

			boqLineID = &parsedBOQLineID
			if originalQuantity == nil {
				value := boqLine.Quantity
				originalQuantity = &value
			}
			if originalUnitPrice == nil {
				value := boqLine.UnitPrice
				originalUnitPrice = &value
			}
		}

		if originalQuantity != nil && *originalQuantity < 0 {
			return nil, 0, ErrInvalidAddendumLine
		}
		if originalUnitPrice != nil && *originalUnitPrice < 0 {
			return nil, 0, ErrInvalidAddendumLine
		}
		if addendumType == "reduction" && originalQuantity != nil && item.AdjustedQuantity > *originalQuantity {
			return nil, 0, ErrInvalidAddendumLine
		}

		var originalValue *float64
		if originalQuantity != nil && originalUnitPrice != nil {
			value := *originalQuantity * *originalUnitPrice
			originalValue = &value
		}

		adjustedValue := item.AdjustedQuantity * item.AdjustedUnitPrice
		if addendumType == "reduction" {
			adjustedValue = -adjustedValue
		}
		total += adjustedValue

		records = append(records, PRAddendumLineRecord{
			ID:                uuid.New(),
			BOQLineID:         boqLineID,
			Type:              addendumType,
			ItemDescription:   description,
			OriginalQuantity:  originalQuantity,
			AdjustedQuantity:  item.AdjustedQuantity,
			OriginalUnitPrice: originalUnitPrice,
			AdjustedUnitPrice: item.AdjustedUnitPrice,
			OriginalValue:     originalValue,
			AdjustedValue:     adjustedValue,
			Reason:            reason,
			CreatedBy:         userID,
		})
	}

	return records, total, nil
}

// GetPR retrieves a purchase request by ID.
func (s *service) GetPR(ctx context.Context, prID uuid.UUID) (*PRResponse, error) {
	pr, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPRNotFound
		}
		return nil, fmt.Errorf("getting purchase request: %w", err)
	}
	resp := toPRResponse(pr)
	boqLines, err := s.repo.GetPRBOQLines(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("listing PR BOQ lines: %w", err)
	}
	resp.BOQLines = boqLines
	addendumLines, err := s.repo.GetPRAddendumLines(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("listing PR addendum lines: %w", err)
	}
	resp.AddendumLines = addendumLines
	return resp, nil
}

func (s *service) GetPRLineItems(ctx context.Context, prID uuid.UUID) ([]LineItemResponse, error) {
	if _, err := s.GetPR(ctx, prID); err != nil {
		return nil, err
	}
	items, err := s.repo.ListPRLineItems(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("listing PR line items: %w", err)
	}
	responses := make([]LineItemResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, *toLineItemResponse(item))
	}
	return responses, nil
}

// AddLineItems adds line items to a purchase request (1-200 items).
func (s *service) AddLineItems(ctx context.Context, prID uuid.UUID, input AddLineItemsInput) ([]LineItemResponse, error) {
	// Verify PR exists and is in draft status
	pr, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPRNotFound
		}
		return nil, fmt.Errorf("getting purchase request: %w", err)
	}
	if pr.Status != "draft" {
		return nil, ErrPRNotDraft
	}

	// Check current line item count + new items doesn't exceed max
	currentCount, err := s.repo.CountPRLineItems(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("counting line items: %w", err)
	}
	totalAfterAdd := currentCount + int64(len(input.Items))
	if totalAfterAdd > maxLineItems {
		return nil, ErrMaxLineItemsExceeded
	}

	var responses []LineItemResponse

	for i, item := range input.Items {
		estimatedTotal := item.Quantity * item.EstimatedUnitPrice

		lineItem, err := s.repo.CreatePRLineItem(ctx, db.CreatePRLineItemParams{
			PrID:               prID,
			ItemCode:           toPgText(item.ItemCode),
			Description:        item.Description,
			Specification:      toPgText(item.Specification),
			Quantity:           float64ToNumeric(item.Quantity),
			Unit:               item.Unit,
			EstimatedUnitPrice: float64ToNumeric(item.EstimatedUnitPrice),
			EstimatedTotal:     float64ToNumeric(estimatedTotal),
			SortOrder:          int32(currentCount) + int32(i) + 1,
		})
		if err != nil {
			return nil, fmt.Errorf("creating line item %d: %w", i+1, err)
		}

		responses = append(responses, *toLineItemResponse(lineItem))
	}

	// Update PR estimated value from both manual product lines and BOQ selections.
	totalValue, _, _, _, err := s.calculatePRTotalValue(ctx, prID)
	if err != nil {
		return nil, err
	}

	err = s.repo.UpdatePurchaseRequestEstimatedValue(ctx, prID, float64ToNumeric(totalValue))
	if err != nil {
		return nil, fmt.Errorf("updating estimated value: %w", err)
	}

	log.Info().Str("pr_id", prID.String()).Int("items_added", len(input.Items)).Float64("total_value", totalValue).Msg("line items added to PR")
	return responses, nil
}

// SubmitPR submits a purchase request with budget check and procurement plan linkage check.
func (s *service) SubmitPR(ctx context.Context, prID uuid.UUID, userID uuid.UUID) (*SubmitResult, error) {
	// Get PR
	pr, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPRNotFound
		}
		return nil, fmt.Errorf("getting purchase request: %w", err)
	}

	// Only draft PRs can be submitted. Rejected documents are final for this workflow.
	if pr.Status != "draft" {
		return nil, ErrPRNotSubmittable
	}

	// Verify at least 1 manual product line or BOQ selection exists.
	totalValue, itemCount, boqLines, addendumLines, err := s.calculatePRTotalValue(ctx, prID)
	if err != nil {
		return nil, err
	}
	if itemCount < minLineItems && len(boqLines) == 0 && len(addendumLines) == 0 {
		return nil, ErrNoLineItems
	}
	if totalValue <= 0 {
		return nil, ErrInvalidAddendumLine
	}

	if err := s.repo.UpdatePurchaseRequestEstimatedValue(ctx, prID, float64ToNumeric(totalValue)); err != nil {
		return nil, fmt.Errorf("updating estimated value: %w", err)
	}

	// Budget check (Req 6.4, 6.5)
	budgetResult, err := s.budgetValidator.CheckBudgetAvailability(
		ctx, pr.ProjectID, pr.WbsID, pr.CostCodeID, totalValue,
	)
	if err != nil {
		return nil, fmt.Errorf("checking budget availability: %w", err)
	}

	wbsShortfall, err := s.calculateWBSBudgetShortfall(ctx, pr, totalValue, boqLines)
	if err != nil {
		return nil, err
	}
	if wbsShortfall > 0 {
		budgetResult.Available = false
		if wbsShortfall > budgetResult.Shortfall {
			budgetResult.Shortfall = wbsShortfall
		}
	}

	// Record budget check result
	budgetPassed := pgtype.Bool{Bool: budgetResult.Available, Valid: true}
	err = s.repo.UpdateBudgetCheckResult(ctx, prID, budgetPassed)
	if err != nil {
		return nil, fmt.Errorf("updating budget check result: %w", err)
	}

	// If budget insufficient, block submission (Req 6.5)
	if !budgetResult.Available {
		log.Warn().
			Str("pr_id", prID.String()).
			Float64("requested", totalValue).
			Float64("available", budgetResult.AvailableBudget).
			Float64("shortfall", budgetResult.Shortfall).
			Msg("PR submission blocked: insufficient budget")

		// Return the PR in draft status with shortfall info
		prResp := toPRResponse(pr)
		prResp.BOQLines = boqLines
		prResp.AddendumLines = addendumLines
		return &SubmitResult{
				PR:                prResp,
				BudgetCheckPassed: false,
				BudgetShortfall:   budgetResult.Shortfall,
			}, fmt.Errorf("%w: shortfall of %.2f (requested: %.2f, available: %.2f)",
				ErrBudgetInsufficient, budgetResult.Shortfall, totalValue, budgetResult.AvailableBudget)
	}

	// Budget check passed - submit the PR
	err = s.repo.SubmitPurchaseRequest(ctx, prID, pgtype.UUID{Bytes: userID, Valid: true})
	if err != nil {
		return nil, fmt.Errorf("submitting purchase request: %w", err)
	}

	// Procurement plan linkage check (Req 6.6) - warning only, not blocking
	planLinked := s.checkProcurementPlanLinkage(ctx, pr.ProjectID, pr.WbsID, pr.CostCodeID)
	var planWarning string
	if !planLinked {
		planWarning = "Warning: This purchase request is not linked to an approved procurement plan package. Submission is allowed but items are flagged as unlinked."
	}

	// Approval workflow routing (Req 6.7)
	// In a full implementation, this would route through the Approval Engine
	// based on total estimated PR value and package risk level.
	// For now, we mark it as routed for approval.
	approvalRouted := true

	// Get updated PR
	updatedPR, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("getting updated PR: %w", err)
	}
	prResp := toPRResponse(updatedPR)
	prResp.BOQLines = boqLines
	prResp.AddendumLines = addendumLines

	log.Info().
		Str("pr_id", prID.String()).
		Float64("total_value", totalValue).
		Bool("plan_linked", planLinked).
		Msg("purchase request submitted successfully")

	return &SubmitResult{
		PR:                    prResp,
		BudgetCheckPassed:     true,
		ProcurementPlanLinked: planLinked,
		PlanLinkageWarning:    planWarning,
		ApprovalRouted:        approvalRouted,
	}, nil
}

func (s *service) calculatePRTotalValue(ctx context.Context, prID uuid.UUID) (float64, int64, []PRBOQLineRecord, []PRAddendumLineRecord, error) {
	items, err := s.repo.ListPRLineItems(ctx, prID)
	if err != nil {
		return 0, 0, nil, nil, fmt.Errorf("listing line items: %w", err)
	}
	var totalValue float64
	for _, item := range items {
		totalValue += numericToFloat64(item.EstimatedTotal)
	}

	boqLines, err := s.repo.GetPRBOQLines(ctx, prID)
	if err != nil {
		return 0, 0, nil, nil, fmt.Errorf("listing PR BOQ lines: %w", err)
	}

	for _, line := range boqLines {
		totalValue += line.Total
	}

	addendumLines, err := s.repo.GetPRAddendumLines(ctx, prID)
	if err != nil {
		return 0, 0, nil, nil, fmt.Errorf("listing PR addendum lines: %w", err)
	}
	for _, line := range addendumLines {
		totalValue += line.AdjustedValue
	}

	return totalValue, int64(len(items)), boqLines, addendumLines, nil
}

func (s *service) calculateWBSBudgetShortfall(ctx context.Context, pr db.PurchaseRequest, totalValue float64, boqLines []PRBOQLineRecord) (float64, error) {
	requiredByWBS := make(map[uuid.UUID]float64)
	var boqTotal float64
	for _, line := range boqLines {
		requiredByWBS[line.WbsID] += line.Total
		boqTotal += line.Total
	}

	headerAmount := totalValue - boqTotal
	if headerAmount > 0 {
		requiredByWBS[pr.WbsID] += headerAmount
	}

	var totalShortfall float64
	for wbsID, requiredAmount := range requiredByWBS {
		if requiredAmount <= 0 {
			continue
		}

		remaining, err := s.repo.GetWBSRemainingBudget(ctx, pr.ProjectID, wbsID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, ErrBudgetLineNotFound
			}
			return 0, fmt.Errorf("checking WBS remaining budget: %w", err)
		}
		if requiredAmount > remaining {
			totalShortfall += requiredAmount - remaining
		}
	}

	return totalShortfall, nil
}

// ApprovePR approves a purchase request (Req 6.8).
// On approval, updates BOQ procured_quantity for all linked BOQ lines (Req 5.6).
func (s *service) ApprovePR(ctx context.Context, prID uuid.UUID) (*PRResponse, error) {
	pr, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPRNotFound
		}
		return nil, fmt.Errorf("getting purchase request: %w", err)
	}

	// Pending PRs can be approved until every required approver has completed.
	if pr.Status != "submitted" && pr.Status != "partially_approved" && pr.Status != "budget_checked" {
		return nil, ErrPRNotApprovable
	}

	err = s.repo.UpdatePurchaseRequestStatus(ctx, prID, "approved")
	if err != nil {
		return nil, fmt.Errorf("approving purchase request: %w", err)
	}

	// Update BOQ procured_quantity for all linked BOQ lines (Req 5.6)
	if s.boqProvider != nil {
		boqLines, boqErr := s.repo.GetPRBOQLines(ctx, prID)
		if boqErr == nil && len(boqLines) > 0 {
			for _, boqRec := range boqLines {
				// Get current BOQ line to calculate new procured quantity
				boqLine, getErr := s.boqProvider.GetBOQLine(ctx, boqRec.BOQLineID)
				if getErr != nil {
					log.Warn().Err(getErr).Str("boq_line_id", boqRec.BOQLineID.String()).Msg("failed to get BOQ line for procurement update")
					continue
				}

				newProcuredQty := boqLine.ProcuredQuantity + boqRec.Quantity
				if updateErr := s.boqProvider.UpdateProcuredQuantity(ctx, boqRec.BOQLineID, newProcuredQty); updateErr != nil {
					log.Error().Err(updateErr).Str("boq_line_id", boqRec.BOQLineID.String()).Msg("failed to update BOQ procured quantity on PR approval")
				}
			}
		}
	}

	updated, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("getting updated PR: %w", err)
	}

	log.Info().Str("pr_id", prID.String()).Msg("purchase request approved")
	resp := toPRResponse(updated)
	if boqLines, err := s.repo.GetPRBOQLines(ctx, prID); err == nil {
		resp.BOQLines = boqLines
	}
	if addendumLines, err := s.repo.GetPRAddendumLines(ctx, prID); err == nil {
		resp.AddendumLines = addendumLines
	}
	return resp, nil
}

// RejectPR rejects a purchase request with mandatory remarks (Req 6.9).
func (s *service) RejectPR(ctx context.Context, prID uuid.UUID, input RejectPRInput) (*PRResponse, error) {
	pr, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPRNotFound
		}
		return nil, fmt.Errorf("getting purchase request: %w", err)
	}

	// Any pending approver may reject before the PR is fully approved.
	if pr.Status != "submitted" && pr.Status != "partially_approved" && pr.Status != "budget_checked" {
		return nil, ErrPRNotRejectable
	}

	// Validate remarks length (10-1000 chars)
	if len(input.Remarks) < 10 || len(input.Remarks) > 1000 {
		return nil, ErrInvalidRejectionRemarks
	}

	err = s.repo.UpdatePurchaseRequestStatus(ctx, prID, "rejected")
	if err != nil {
		return nil, fmt.Errorf("rejecting purchase request: %w", err)
	}

	updated, err := s.repo.GetPurchaseRequestByID(ctx, prID)
	if err != nil {
		return nil, fmt.Errorf("getting updated PR: %w", err)
	}

	log.Info().Str("pr_id", prID.String()).Str("remarks", input.Remarks).Msg("purchase request rejected")
	return toPRResponse(updated), nil
}

// GetQueue returns approved PRs available for procurement (Req 6.8).
func (s *service) GetQueue(ctx context.Context, limit, offset int32) (*QueueResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	prs, err := s.repo.ListApprovedPurchaseRequests(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing approved PRs: %w", err)
	}

	total, err := s.repo.CountApprovedPurchaseRequests(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting approved PRs: %w", err)
	}

	var responses []PRResponse
	for _, pr := range prs {
		responses = append(responses, *toPRResponse(pr))
	}

	return &QueueResponse{
		PurchaseRequests: responses,
		Total:            total,
	}, nil
}

// checkProcurementPlanLinkage checks if the PR's project/WBS/cost code is linked
// to an approved procurement plan package (Req 6.6).
func (s *service) checkProcurementPlanLinkage(ctx context.Context, projectID, wbsID, costCodeID uuid.UUID) bool {
	linked, err := s.repo.CheckProcurementPlanLinkage(ctx, projectID, wbsID, costCodeID)
	if err != nil {
		log.Warn().Err(err).Msg("failed to check procurement plan linkage")
		return false
	}
	return linked
}

// --- Conversion Helpers ---

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

func numericToFloat64Ptr(n pgtype.Numeric) *float64 {
	if !n.Valid {
		return nil
	}
	value := numericToFloat64(n)
	return &value
}

func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func nullableFloat64ToNumeric(value *float64) any {
	if value == nil {
		return nil
	}
	return float64ToNumeric(*value)
}

func toPRResponse(pr db.PurchaseRequest) *PRResponse {
	resp := &PRResponse{
		ID:             pr.ID,
		PRNumber:       pr.PrNumber,
		ProjectID:      pr.ProjectID,
		WbsID:          pr.WbsID,
		CostCodeID:     pr.CostCodeID,
		BudgetLineID:   pr.BudgetLineID,
		Title:          pr.Title,
		Description:    fromPgText(pr.Description),
		Priority:       pr.Priority,
		EstimatedValue: numericToFloat64(pr.EstimatedValue),
		Status:         pr.Status,
		CreatedBy:      pr.CreatedBy,
		CreatedAt:      pr.CreatedAt,
		UpdatedAt:      pr.UpdatedAt,
	}
	if pr.RequiredDate.Valid {
		s := pr.RequiredDate.Time.Format("2006-01-02")
		resp.RequiredDate = &s
	}
	if pr.BudgetCheckPassed.Valid {
		resp.BudgetCheckPassed = &pr.BudgetCheckPassed.Bool
	}
	if pr.BudgetCheckAt.Valid {
		t := pr.BudgetCheckAt.Time
		resp.BudgetCheckAt = &t
	}
	if pr.SubmittedBy.Valid {
		id := uuid.UUID(pr.SubmittedBy.Bytes)
		resp.SubmittedBy = &id
	}
	if pr.SubmittedAt.Valid {
		t := pr.SubmittedAt.Time
		resp.SubmittedAt = &t
	}
	return resp
}

func toLineItemResponse(item db.PrLineItem) *LineItemResponse {
	return &LineItemResponse{
		ID:                 item.ID,
		PRID:               item.PrID,
		ItemCode:           fromPgText(item.ItemCode),
		Description:        item.Description,
		Specification:      fromPgText(item.Specification),
		Quantity:           numericToFloat64(item.Quantity),
		Unit:               item.Unit,
		EstimatedUnitPrice: numericToFloat64(item.EstimatedUnitPrice),
		EstimatedTotal:     numericToFloat64(item.EstimatedTotal),
		SortOrder:          item.SortOrder,
		CreatedAt:          item.CreatedAt,
	}
}
