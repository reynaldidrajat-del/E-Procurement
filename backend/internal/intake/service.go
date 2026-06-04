package intake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	purchaserequests "github.com/nicofx/e-procurement/backend/internal/purchase-requests"
)

const (
	maxListLimit = 100
)

var (
	ErrRequestNotFound             = errors.New("intake request not found")
	ErrInvalidRequestType          = errors.New("invalid intake request type")
	ErrInvalidRequestState         = errors.New("invalid intake request state")
	ErrInvalidRequiredDate         = errors.New("invalid required_date format, use YYYY-MM-DD")
	ErrConverterUnavailable        = errors.New("intake to purchase request converter is not configured")
	ErrConversionBlocked           = errors.New("intake request must pass policy checks before conversion")
	ErrConversionMissingContext    = errors.New("intake request requires project, WBS, and cost code before conversion")
	ErrConversionRequiresLineItems = errors.New("line items are required when intake estimated amount is zero")
)

type RequestType string

const (
	RequestTypeMaterialPurchase              RequestType = "material_purchase"
	RequestTypeServiceSubcontract            RequestType = "service_subcontract"
	RequestTypeConsultantProfessionalService RequestType = "consultant_professional_service"
	RequestTypeEmergencyProcurement          RequestType = "emergency_procurement"
	RequestTypeVariationRelatedPurchase      RequestType = "variation_related_purchase"
	RequestTypeContractCallOff               RequestType = "contract_call_off"
	RequestTypeNonCatalogRequest             RequestType = "non_catalog_request"
)

type PolicyStatus string

const (
	PolicyStatusNotChecked PolicyStatus = "not_checked"
	PolicyStatusPassed     PolicyStatus = "passed"
	PolicyStatusWarning    PolicyStatus = "warning"
	PolicyStatusBlocked    PolicyStatus = "blocked"
)

type QuestionType string

const (
	QuestionTypeText     QuestionType = "text"
	QuestionTypeTextarea QuestionType = "textarea"
	QuestionTypeSelect   QuestionType = "select"
	QuestionTypeNumber   QuestionType = "number"
)

type CreateRequestInput struct {
	RequestType     string                 `json:"request_type" validate:"required,oneof=material_purchase service_subcontract consultant_professional_service emergency_procurement variation_related_purchase contract_call_off non_catalog_request"`
	ProjectID       string                 `json:"project_id,omitempty" validate:"omitempty,uuid"`
	WbsID           string                 `json:"wbs_id,omitempty" validate:"omitempty,uuid"`
	CostCodeID      string                 `json:"cost_code_id,omitempty" validate:"omitempty,uuid"`
	Category        string                 `json:"category,omitempty" validate:"omitempty,max=200"`
	Title           string                 `json:"title" validate:"required,max=200"`
	Description     string                 `json:"description,omitempty" validate:"omitempty,max=2000"`
	RequiredDate    string                 `json:"required_date,omitempty"`
	EstimatedAmount float64                `json:"estimated_amount,omitempty" validate:"omitempty,gte=0,lte=999999999999.99"`
	Urgency         string                 `json:"urgency,omitempty" validate:"omitempty,oneof=low normal high urgent"`
	Answers         map[string]interface{} `json:"answers,omitempty"`
}

type PolicyCheckInput struct {
	RequestType     string                 `json:"request_type" validate:"required,oneof=material_purchase service_subcontract consultant_professional_service emergency_procurement variation_related_purchase contract_call_off non_catalog_request"`
	ProjectID       string                 `json:"project_id,omitempty" validate:"omitempty,uuid"`
	WbsID           string                 `json:"wbs_id,omitempty" validate:"omitempty,uuid"`
	CostCodeID      string                 `json:"cost_code_id,omitempty" validate:"omitempty,uuid"`
	Category        string                 `json:"category,omitempty" validate:"omitempty,max=200"`
	Title           string                 `json:"title,omitempty" validate:"omitempty,max=200"`
	Description     string                 `json:"description,omitempty" validate:"omitempty,max=2000"`
	RequiredDate    string                 `json:"required_date,omitempty"`
	EstimatedAmount float64                `json:"estimated_amount,omitempty" validate:"omitempty,gte=0,lte=999999999999.99"`
	Urgency         string                 `json:"urgency,omitempty" validate:"omitempty,oneof=low normal high urgent"`
	Answers         map[string]interface{} `json:"answers,omitempty"`
}

type RecommendationInput struct {
	RequestType string
	Category    string
	Query       string
	ProjectID   string
	Limit       int32
}

type ListInput struct {
	Status string
	Limit  int32
	Offset int32
}

type ConvertToPRInput struct {
	Submit    bool                             `json:"submit,omitempty"`
	LineItems []purchaserequests.LineItemInput `json:"line_items,omitempty" validate:"omitempty,max=200,dive"`
}

type QuestionDefinition struct {
	Key         string       `json:"key"`
	Label       string       `json:"label"`
	Type        QuestionType `json:"type"`
	Required    bool         `json:"required"`
	HelpText    string       `json:"help_text,omitempty"`
	Options     []string     `json:"options,omitempty"`
	Placeholder string       `json:"placeholder,omitempty"`
}

type RequestTypeDefinition struct {
	Type        RequestType          `json:"type"`
	Label       string               `json:"label"`
	Description string               `json:"description"`
	RouteHint   string               `json:"route_hint"`
	Questions   []QuestionDefinition `json:"questions"`
}

type PolicyMessage struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type PolicyResult struct {
	Status             PolicyStatus     `json:"status"`
	Warnings           []PolicyMessage  `json:"warnings"`
	Blockers           []PolicyMessage  `json:"blockers"`
	Budget             *BudgetSnapshot  `json:"budget,omitempty"`
	MatchedPackage     *PackageMatch    `json:"matched_package,omitempty"`
	DuplicateMatches   []DuplicateMatch `json:"duplicate_matches"`
	RecommendedRoute   string           `json:"recommended_route,omitempty"`
	RequiredApprover   string           `json:"required_approver,omitempty"`
	RecommendedActions []string         `json:"recommended_actions"`
}

type BudgetSnapshot struct {
	BudgetLineID    *uuid.UUID `json:"budget_line_id,omitempty"`
	ApprovedBudget  float64    `json:"approved_budget"`
	CommittedCost   float64    `json:"committed_cost"`
	ActualCost      float64    `json:"actual_cost"`
	AvailableBudget float64    `json:"available_budget"`
	RequestedAmount float64    `json:"requested_amount"`
	Shortfall       float64    `json:"shortfall"`
	IsSufficient    bool       `json:"is_sufficient"`
}

type PackageMatch struct {
	ID               uuid.UUID `json:"id"`
	PackageCode      string    `json:"package_code"`
	Description      string    `json:"description"`
	ProcurementRoute string    `json:"procurement_route"`
	EstimatedValue   float64   `json:"estimated_value"`
}

type DuplicateMatch struct {
	ID               uuid.UUID `json:"id"`
	SourceType       string    `json:"source_type"`
	ReferenceNumber  string    `json:"reference_number"`
	Title            string    `json:"title"`
	Status           string    `json:"status"`
	SimilarityReason string    `json:"similarity_reason"`
	CreatedAt        time.Time `json:"created_at"`
}

type RecommendationsResponse struct {
	CatalogItems []CatalogRecommendation  `json:"catalog_items"`
	Suppliers    []SupplierRecommendation `json:"suppliers"`
}

type CatalogRecommendation struct {
	ID              uuid.UUID `json:"id"`
	ItemType        string    `json:"item_type"`
	Name            string    `json:"name"`
	Category        string    `json:"category"`
	VendorID        uuid.UUID `json:"vendor_id"`
	VendorName      string    `json:"vendor_name"`
	Unit            *string   `json:"unit,omitempty"`
	IndicativePrice *float64  `json:"indicative_price,omitempty"`
	Currency        *string   `json:"currency,omitempty"`
	MatchReason     string    `json:"match_reason"`
}

type SupplierRecommendation struct {
	ID          uuid.UUID `json:"id"`
	VendorName  string    `json:"vendor_name"`
	Status      string    `json:"status"`
	RiskScore   *float64  `json:"risk_score,omitempty"`
	RiskLevel   *string   `json:"risk_level,omitempty"`
	MatchReason string    `json:"match_reason"`
}

type RequestResponse struct {
	ID               uuid.UUID              `json:"id"`
	RequestNumber    string                 `json:"request_number"`
	RequestType      string                 `json:"request_type"`
	ProjectID        *uuid.UUID             `json:"project_id,omitempty"`
	WbsID            *uuid.UUID             `json:"wbs_id,omitempty"`
	CostCodeID       *uuid.UUID             `json:"cost_code_id,omitempty"`
	BudgetLineID     *uuid.UUID             `json:"budget_line_id,omitempty"`
	Category         *string                `json:"category,omitempty"`
	Title            string                 `json:"title"`
	Description      *string                `json:"description,omitempty"`
	RequiredDate     *string                `json:"required_date,omitempty"`
	EstimatedAmount  float64                `json:"estimated_amount"`
	Urgency          string                 `json:"urgency"`
	Answers          map[string]interface{} `json:"answers"`
	Status           string                 `json:"status"`
	PolicyStatus     string                 `json:"policy_status"`
	PolicyResult     PolicyResult           `json:"policy_result"`
	MatchedPackageID *uuid.UUID             `json:"matched_package_id,omitempty"`
	DuplicateOf      *uuid.UUID             `json:"duplicate_of,omitempty"`
	CreatedBy        uuid.UUID              `json:"created_by"`
	SubmittedAt      *time.Time             `json:"submitted_at,omitempty"`
	ConvertedPRID    *uuid.UUID             `json:"converted_pr_id,omitempty"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}

type DashboardResponse struct {
	Total           int64             `json:"total"`
	Draft           int64             `json:"draft"`
	Submitted       int64             `json:"submitted"`
	NeedsRevision   int64             `json:"needs_revision"`
	ConvertedToPR   int64             `json:"converted_to_pr"`
	Blocked         int64             `json:"blocked"`
	Warnings        int64             `json:"warnings"`
	RecentRequests  []RequestResponse `json:"recent_requests"`
	NextActionItems []NextActionItem  `json:"next_action_items"`
}

type ConvertToPRResponse struct {
	IntakeRequest   *RequestResponse             `json:"intake_request"`
	PurchaseRequest *purchaserequests.PRResponse `json:"purchase_request"`
	Submitted       bool                         `json:"submitted"`
}

type NextActionItem struct {
	RequestID     uuid.UUID `json:"request_id"`
	RequestNumber string    `json:"request_number"`
	Title         string    `json:"title"`
	Action        string    `json:"action"`
	Severity      string    `json:"severity"`
}

type RoutingRule struct {
	PreferredRoute string
	RequiredRole   string
}

type createRecord struct {
	RequestNumber    string
	RequestType      string
	ProjectID        *uuid.UUID
	WbsID            *uuid.UUID
	CostCodeID       *uuid.UUID
	BudgetLineID     *uuid.UUID
	Category         string
	Title            string
	Description      string
	RequiredDate     pgtype.Date
	EstimatedAmount  float64
	Urgency          string
	AnswersJSON      []byte
	Status           string
	PolicyStatus     string
	PolicyResult     []byte
	MatchedPackageID *uuid.UUID
	DuplicateOf      *uuid.UUID
	CreatedBy        uuid.UUID
	SubmittedAt      pgtype.Timestamptz
}

type requestRecord struct {
	ID               uuid.UUID
	RequestNumber    string
	RequestType      string
	ProjectID        *uuid.UUID
	WbsID            *uuid.UUID
	CostCodeID       *uuid.UUID
	BudgetLineID     *uuid.UUID
	Category         *string
	Title            string
	Description      *string
	RequiredDate     pgtype.Date
	EstimatedAmount  float64
	Urgency          string
	AnswersJSON      []byte
	Status           string
	PolicyStatus     string
	PolicyResult     []byte
	MatchedPackageID *uuid.UUID
	DuplicateOf      *uuid.UUID
	CreatedBy        uuid.UUID
	SubmittedAt      *time.Time
	ConvertedPRID    *uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type Service interface {
	GetRequestTypes(ctx context.Context) []RequestTypeDefinition
	CreateRequest(ctx context.Context, userID uuid.UUID, input CreateRequestInput) (*RequestResponse, error)
	ListRequests(ctx context.Context, userID uuid.UUID, input ListInput) ([]RequestResponse, error)
	GetDashboard(ctx context.Context, userID uuid.UUID) (*DashboardResponse, error)
	CheckPolicy(ctx context.Context, userID uuid.UUID, input PolicyCheckInput) (*PolicyResult, error)
	GetRecommendations(ctx context.Context, input RecommendationInput) (*RecommendationsResponse, error)
	ConvertToPR(ctx context.Context, userID uuid.UUID, intakeID uuid.UUID, input ConvertToPRInput) (*ConvertToPRResponse, error)
}

type Repository interface {
	GetNextRequestSequence(ctx context.Context) (int64, error)
	CreateRequest(ctx context.Context, input createRecord) (*requestRecord, error)
	GetRequestByID(ctx context.Context, id uuid.UUID) (*requestRecord, error)
	ListRequestTypeDefinitions(ctx context.Context) ([]RequestTypeDefinition, error)
	ListRequests(ctx context.Context, userID uuid.UUID, input ListInput) ([]requestRecord, error)
	MarkConvertedToPR(ctx context.Context, id uuid.UUID, prID uuid.UUID) (*requestRecord, error)
	CountRequestsByStatus(ctx context.Context, userID uuid.UUID) (map[string]int64, error)
	FindBudget(ctx context.Context, projectID uuid.UUID, wbsID uuid.UUID, costCodeID uuid.UUID) (*BudgetSnapshot, error)
	FindPackageMatch(ctx context.Context, projectID uuid.UUID, wbsID uuid.UUID, costCodeID uuid.UUID) (*PackageMatch, error)
	FindDuplicateRequests(ctx context.Context, userID uuid.UUID, input PolicyCheckInput) ([]DuplicateMatch, error)
	FindRoutingRule(ctx context.Context, input PolicyCheckInput) (*RoutingRule, error)
	FindCatalogRecommendations(ctx context.Context, input RecommendationInput) ([]CatalogRecommendation, error)
	FindSupplierRecommendations(ctx context.Context, input RecommendationInput) ([]SupplierRecommendation, error)
}

type service struct {
	repo      Repository
	prService purchaserequests.Service
}

func NewService(repo Repository, prService ...purchaserequests.Service) Service {
	var converter purchaserequests.Service
	if len(prService) > 0 {
		converter = prService[0]
	}
	return &service{repo: repo, prService: converter}
}

func (s *service) GetRequestTypes(ctx context.Context) []RequestTypeDefinition {
	definitions, err := s.repo.ListRequestTypeDefinitions(ctx)
	if err == nil && len(definitions) > 0 {
		return definitions
	}
	return requestTypeDefinitions()
}

func (s *service) CreateRequest(ctx context.Context, userID uuid.UUID, input CreateRequestInput) (*RequestResponse, error) {
	policyInput := PolicyCheckInput{
		RequestType:     input.RequestType,
		ProjectID:       input.ProjectID,
		WbsID:           input.WbsID,
		CostCodeID:      input.CostCodeID,
		Category:        input.Category,
		Title:           input.Title,
		Description:     input.Description,
		RequiredDate:    input.RequiredDate,
		EstimatedAmount: input.EstimatedAmount,
		Urgency:         input.Urgency,
		Answers:         input.Answers,
	}

	policy, err := s.CheckPolicy(ctx, userID, policyInput)
	if err != nil {
		return nil, err
	}

	seq, err := s.repo.GetNextRequestSequence(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting intake request sequence: %w", err)
	}

	answersJSON, err := json.Marshal(normalizeAnswers(input.Answers))
	if err != nil {
		return nil, fmt.Errorf("marshalling answers: %w", err)
	}
	policyJSON, err := json.Marshal(policy)
	if err != nil {
		return nil, fmt.Errorf("marshalling policy result: %w", err)
	}

	status := "submitted"
	var submittedAt pgtype.Timestamptz
	if policy.Status == PolicyStatusBlocked {
		status = "draft"
	} else {
		submittedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	}

	requiredDate, err := parseDate(input.RequiredDate)
	if err != nil {
		return nil, err
	}

	urgency := input.Urgency
	if urgency == "" {
		urgency = "normal"
	}

	record, err := s.repo.CreateRequest(ctx, createRecord{
		RequestNumber:    fmt.Sprintf("IR-%d-%06d", time.Now().Year(), seq),
		RequestType:      input.RequestType,
		ProjectID:        parseOptionalUUID(input.ProjectID),
		WbsID:            parseOptionalUUID(input.WbsID),
		CostCodeID:       parseOptionalUUID(input.CostCodeID),
		BudgetLineID:     policyBudgetLineID(policy),
		Category:         strings.TrimSpace(input.Category),
		Title:            strings.TrimSpace(input.Title),
		Description:      strings.TrimSpace(input.Description),
		RequiredDate:     requiredDate,
		EstimatedAmount:  input.EstimatedAmount,
		Urgency:          urgency,
		AnswersJSON:      answersJSON,
		Status:           status,
		PolicyStatus:     string(policy.Status),
		PolicyResult:     policyJSON,
		MatchedPackageID: policyPackageID(policy),
		DuplicateOf:      policyDuplicateID(policy),
		CreatedBy:        userID,
		SubmittedAt:      submittedAt,
	})
	if err != nil {
		return nil, fmt.Errorf("creating intake request: %w", err)
	}

	return toResponse(*record), nil
}

func (s *service) ListRequests(ctx context.Context, userID uuid.UUID, input ListInput) ([]RequestResponse, error) {
	if input.Limit <= 0 {
		input.Limit = 20
	}
	if input.Limit > maxListLimit {
		input.Limit = maxListLimit
	}

	rows, err := s.repo.ListRequests(ctx, userID, input)
	if err != nil {
		return nil, fmt.Errorf("listing intake requests: %w", err)
	}

	responses := make([]RequestResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toResponse(row))
	}
	return responses, nil
}

func (s *service) GetDashboard(ctx context.Context, userID uuid.UUID) (*DashboardResponse, error) {
	counts, err := s.repo.CountRequestsByStatus(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("counting intake requests: %w", err)
	}

	recent, err := s.ListRequests(ctx, userID, ListInput{Limit: 8})
	if err != nil {
		return nil, err
	}

	nextActions := make([]NextActionItem, 0)
	for _, request := range recent {
		action, severity := nextActionFor(request)
		if action == "" {
			continue
		}
		nextActions = append(nextActions, NextActionItem{
			RequestID:     request.ID,
			RequestNumber: request.RequestNumber,
			Title:         request.Title,
			Action:        action,
			Severity:      severity,
		})
	}

	return &DashboardResponse{
		Total:           counts["total"],
		Draft:           counts["draft"],
		Submitted:       counts["submitted"],
		NeedsRevision:   counts["needs_revision"],
		ConvertedToPR:   counts["converted_to_pr"],
		Blocked:         counts["blocked"],
		Warnings:        counts["warning"],
		RecentRequests:  recent,
		NextActionItems: nextActions,
	}, nil
}

func (s *service) CheckPolicy(ctx context.Context, userID uuid.UUID, input PolicyCheckInput) (*PolicyResult, error) {
	_ = userID
	if !isValidRequestType(input.RequestType) {
		return nil, ErrInvalidRequestType
	}

	result := &PolicyResult{
		Status:             PolicyStatusPassed,
		Warnings:           []PolicyMessage{},
		Blockers:           []PolicyMessage{},
		DuplicateMatches:   []DuplicateMatch{},
		RecommendedActions: []string{},
	}

	if input.RequiredDate == "" {
		addWarning(result, "REQUIRED_DATE_MISSING", "Add a required date so procurement can prioritize the request.")
	}

	if input.EstimatedAmount <= 0 {
		addWarning(result, "ESTIMATE_MISSING", "Add an estimated amount to enable route, budget, and approval checks.")
	}

	if input.RequestType == string(RequestTypeEmergencyProcurement) {
		if !hasAnswer(input.Answers, "emergency_justification") {
			addBlocker(result, "EMERGENCY_JUSTIFICATION_REQUIRED", "Emergency procurement requires a clear justification before submission.")
		}
	}

	if input.RequestType == string(RequestTypeVariationRelatedPurchase) && !hasAnswer(input.Answers, "variation_reference") {
		addWarning(result, "VARIATION_REFERENCE_MISSING", "Link the variation order or instruction reference before conversion to PR.")
	}

	projectID := parseOptionalUUID(input.ProjectID)
	wbsID := parseOptionalUUID(input.WbsID)
	costCodeID := parseOptionalUUID(input.CostCodeID)
	if projectID == nil || wbsID == nil || costCodeID == nil {
		addWarning(result, "BUDGET_KEYS_INCOMPLETE", "Select project, WBS, and cost code to run a full budget check.")
	} else {
		budget, err := s.repo.FindBudget(ctx, *projectID, *wbsID, *costCodeID)
		if err != nil {
			addBlocker(result, "BUDGET_LINE_NOT_FOUND", "No budget line exists for the selected project, WBS, and cost code.")
		} else {
			budget.RequestedAmount = input.EstimatedAmount
			if input.EstimatedAmount > budget.AvailableBudget {
				budget.Shortfall = input.EstimatedAmount - budget.AvailableBudget
				budget.IsSufficient = false
				addBlocker(result, "BUDGET_INSUFFICIENT", "Estimated amount exceeds available budget for the selected cost line.")
			} else {
				budget.IsSufficient = true
			}
			result.Budget = budget
		}

		pkg, err := s.repo.FindPackageMatch(ctx, *projectID, *wbsID, *costCodeID)
		if err != nil || pkg == nil {
			addWarning(result, "PACKAGE_NOT_MATCHED", "No approved procurement package currently matches this request.")
		} else {
			result.MatchedPackage = pkg
		}
	}

	rule, err := s.repo.FindRoutingRule(ctx, input)
	if err == nil && rule != nil {
		result.RecommendedRoute = rule.PreferredRoute
		result.RequiredApprover = rule.RequiredRole
	}

	duplicates, err := s.repo.FindDuplicateRequests(ctx, userID, input)
	if err == nil && len(duplicates) > 0 {
		result.DuplicateMatches = duplicates
		addWarning(result, "SIMILAR_REQUEST_FOUND", "Similar request history exists. Review it before submitting a new request.")
	}

	result.RecommendedActions = recommendedActions(result)
	result.Status = resolvePolicyStatus(result)
	return result, nil
}

func (s *service) GetRecommendations(ctx context.Context, input RecommendationInput) (*RecommendationsResponse, error) {
	if input.Limit <= 0 {
		input.Limit = 5
	}
	if input.Limit > 20 {
		input.Limit = 20
	}

	catalogItems, err := s.repo.FindCatalogRecommendations(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("finding catalog recommendations: %w", err)
	}

	suppliers, err := s.repo.FindSupplierRecommendations(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("finding supplier recommendations: %w", err)
	}

	return &RecommendationsResponse{
		CatalogItems: catalogItems,
		Suppliers:    suppliers,
	}, nil
}

func (s *service) ConvertToPR(ctx context.Context, userID uuid.UUID, intakeID uuid.UUID, input ConvertToPRInput) (*ConvertToPRResponse, error) {
	if s.prService == nil {
		return nil, ErrConverterUnavailable
	}

	record, err := s.repo.GetRequestByID(ctx, intakeID)
	if err != nil {
		return nil, err
	}
	request := toResponse(*record)
	if request.CreatedBy != userID {
		return nil, ErrRequestNotFound
	}
	if request.Status == "converted_to_pr" || request.ConvertedPRID != nil {
		return nil, ErrInvalidRequestState
	}
	if request.Status != "submitted" {
		return nil, ErrInvalidRequestState
	}
	if request.PolicyStatus == string(PolicyStatusBlocked) {
		return nil, ErrConversionBlocked
	}
	if request.ProjectID == nil || request.WbsID == nil || request.CostCodeID == nil {
		return nil, ErrConversionMissingContext
	}

	lineItems := input.LineItems
	if len(lineItems) == 0 {
		if request.EstimatedAmount <= 0 {
			return nil, ErrConversionRequiresLineItems
		}
		lineItems = []purchaserequests.LineItemInput{
			{
				Description:        request.Title,
				Specification:      defaultSpecification(request),
				Quantity:           1,
				Unit:               "lot",
				EstimatedUnitPrice: request.EstimatedAmount,
			},
		}
	}

	pr, err := s.prService.CreatePR(ctx, userID, purchaserequests.CreatePRInput{
		ProjectID:    request.ProjectID.String(),
		WbsID:        request.WbsID.String(),
		CostCodeID:   request.CostCodeID.String(),
		Title:        request.Title,
		Description:  conversionDescription(request),
		Priority:     urgencyToPriority(request.Urgency),
		RequiredDate: optionalString(request.RequiredDate),
	})
	if err != nil {
		return nil, fmt.Errorf("creating purchase request from intake: %w", err)
	}

	if _, err := s.prService.AddLineItems(ctx, pr.ID, purchaserequests.AddLineItemsInput{Items: lineItems}); err != nil {
		return nil, fmt.Errorf("adding converted purchase request line items: %w", err)
	}

	if input.Submit {
		result, err := s.prService.SubmitPR(ctx, pr.ID, userID)
		if err != nil {
			return nil, fmt.Errorf("submitting converted purchase request: %w", err)
		}
		pr = result.PR
	} else {
		pr, err = s.prService.GetPR(ctx, pr.ID)
		if err != nil {
			return nil, fmt.Errorf("loading converted purchase request: %w", err)
		}
	}

	updated, err := s.repo.MarkConvertedToPR(ctx, intakeID, pr.ID)
	if err != nil {
		return nil, fmt.Errorf("marking intake converted: %w", err)
	}

	return &ConvertToPRResponse{
		IntakeRequest:   toResponse(*updated),
		PurchaseRequest: pr,
		Submitted:       input.Submit,
	}, nil
}

func addWarning(result *PolicyResult, code string, message string) {
	result.Warnings = append(result.Warnings, PolicyMessage{Code: code, Message: message})
}

func addBlocker(result *PolicyResult, code string, message string) {
	result.Blockers = append(result.Blockers, PolicyMessage{Code: code, Message: message})
}

func resolvePolicyStatus(result *PolicyResult) PolicyStatus {
	if len(result.Blockers) > 0 {
		return PolicyStatusBlocked
	}
	if len(result.Warnings) > 0 {
		return PolicyStatusWarning
	}
	return PolicyStatusPassed
}

func recommendedActions(result *PolicyResult) []string {
	actions := make([]string, 0)
	if len(result.Blockers) > 0 {
		actions = append(actions, "Resolve blocker items before converting this intake into a purchase request.")
	}
	if result.Budget != nil && !result.Budget.IsSufficient {
		actions = append(actions, "Request budget revision or reduce request scope.")
	}
	if result.MatchedPackage == nil {
		actions = append(actions, "Confirm whether this request should be linked to an approved procurement package.")
	}
	if len(result.DuplicateMatches) > 0 {
		actions = append(actions, "Review similar requests to avoid duplicate procurement.")
	}
	if len(actions) == 0 {
		actions = append(actions, "Proceed with PR conversion using the recommended route.")
	}
	return actions
}

func nextActionFor(request RequestResponse) (string, string) {
	switch request.PolicyStatus {
	case string(PolicyStatusBlocked):
		return "Resolve policy blockers", "high"
	case string(PolicyStatusWarning):
		return "Review warnings before PR conversion", "medium"
	}
	if request.Status == "submitted" {
		return "Convert intake to PR", "low"
	}
	if request.Status == "draft" {
		return "Complete missing intake information", "medium"
	}
	return "", ""
}

func defaultSpecification(request *RequestResponse) string {
	parts := []string{"Converted from guided intake " + request.RequestNumber}
	if request.Description != nil && strings.TrimSpace(*request.Description) != "" {
		parts = append(parts, strings.TrimSpace(*request.Description))
	}
	if request.PolicyResult.RecommendedRoute != "" {
		parts = append(parts, "Recommended route: "+request.PolicyResult.RecommendedRoute)
	}
	return strings.Join(parts, "\n")
}

func conversionDescription(request *RequestResponse) string {
	parts := []string{"Converted from guided intake " + request.RequestNumber + "."}
	if request.Description != nil && strings.TrimSpace(*request.Description) != "" {
		parts = append(parts, strings.TrimSpace(*request.Description))
	}
	if len(request.PolicyResult.RecommendedActions) > 0 {
		parts = append(parts, "Policy actions: "+strings.Join(request.PolicyResult.RecommendedActions, "; "))
	}
	return strings.Join(parts, "\n")
}

func urgencyToPriority(urgency string) string {
	switch urgency {
	case "low", "normal", "high", "urgent":
		return urgency
	default:
		return "normal"
	}
}

func optionalString(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func isValidRequestType(value string) bool {
	switch RequestType(value) {
	case RequestTypeMaterialPurchase,
		RequestTypeServiceSubcontract,
		RequestTypeConsultantProfessionalService,
		RequestTypeEmergencyProcurement,
		RequestTypeVariationRelatedPurchase,
		RequestTypeContractCallOff,
		RequestTypeNonCatalogRequest:
		return true
	default:
		return false
	}
}

func normalizeAnswers(answers map[string]interface{}) map[string]interface{} {
	if answers == nil {
		return map[string]interface{}{}
	}
	return answers
}

func hasAnswer(answers map[string]interface{}, key string) bool {
	if answers == nil {
		return false
	}
	value, ok := answers[key]
	if !ok || value == nil {
		return false
	}
	if str, ok := value.(string); ok {
		return strings.TrimSpace(str) != ""
	}
	return true
}

func parseOptionalUUID(value string) *uuid.UUID {
	if value == "" {
		return nil
	}
	id, err := uuid.Parse(value)
	if err != nil {
		return nil
	}
	return &id
}

func parseDate(value string) (pgtype.Date, error) {
	if value == "" {
		return pgtype.Date{}, nil
	}
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return pgtype.Date{}, ErrInvalidRequiredDate
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

func policyBudgetLineID(policy *PolicyResult) *uuid.UUID {
	if policy == nil || policy.Budget == nil {
		return nil
	}
	return policy.Budget.BudgetLineID
}

func policyPackageID(policy *PolicyResult) *uuid.UUID {
	if policy == nil || policy.MatchedPackage == nil {
		return nil
	}
	return &policy.MatchedPackage.ID
}

func policyDuplicateID(policy *PolicyResult) *uuid.UUID {
	if policy == nil || len(policy.DuplicateMatches) == 0 {
		return nil
	}
	return &policy.DuplicateMatches[0].ID
}

func toResponse(record requestRecord) *RequestResponse {
	var answers map[string]interface{}
	if len(record.AnswersJSON) > 0 {
		_ = json.Unmarshal(record.AnswersJSON, &answers)
	}
	if answers == nil {
		answers = map[string]interface{}{}
	}

	var policy PolicyResult
	if len(record.PolicyResult) > 0 {
		_ = json.Unmarshal(record.PolicyResult, &policy)
	}
	if policy.Status == "" {
		policy.Status = PolicyStatus(record.PolicyStatus)
	}
	if policy.Warnings == nil {
		policy.Warnings = []PolicyMessage{}
	}
	if policy.Blockers == nil {
		policy.Blockers = []PolicyMessage{}
	}
	if policy.DuplicateMatches == nil {
		policy.DuplicateMatches = []DuplicateMatch{}
	}
	if policy.RecommendedActions == nil {
		policy.RecommendedActions = []string{}
	}

	var requiredDate *string
	if record.RequiredDate.Valid {
		formatted := record.RequiredDate.Time.Format("2006-01-02")
		requiredDate = &formatted
	}

	return &RequestResponse{
		ID:               record.ID,
		RequestNumber:    record.RequestNumber,
		RequestType:      record.RequestType,
		ProjectID:        record.ProjectID,
		WbsID:            record.WbsID,
		CostCodeID:       record.CostCodeID,
		BudgetLineID:     record.BudgetLineID,
		Category:         record.Category,
		Title:            record.Title,
		Description:      record.Description,
		RequiredDate:     requiredDate,
		EstimatedAmount:  record.EstimatedAmount,
		Urgency:          record.Urgency,
		Answers:          answers,
		Status:           record.Status,
		PolicyStatus:     record.PolicyStatus,
		PolicyResult:     policy,
		MatchedPackageID: record.MatchedPackageID,
		DuplicateOf:      record.DuplicateOf,
		CreatedBy:        record.CreatedBy,
		SubmittedAt:      record.SubmittedAt,
		ConvertedPRID:    record.ConvertedPRID,
		CreatedAt:        record.CreatedAt,
		UpdatedAt:        record.UpdatedAt,
	}
}

func requestTypeDefinitions() []RequestTypeDefinition {
	return []RequestTypeDefinition{
		{
			Type:        RequestTypeMaterialPurchase,
			Label:       "Material Purchase",
			Description: "Catalog or non-catalog materials required by a project WBS/cost code.",
			RouteHint:   "Catalog first, then RFQ if no preferred source exists.",
			Questions: []QuestionDefinition{
				{Key: "material_specification", Label: "Material specification", Type: QuestionTypeTextarea, Required: true, HelpText: "Include grade, standard, dimensions, brand preference, or performance requirements."},
				{Key: "delivery_location", Label: "Delivery location", Type: QuestionTypeText, Required: true},
				{Key: "preferred_brand", Label: "Preferred brand", Type: QuestionTypeText, Required: false},
			},
		},
		{
			Type:        RequestTypeServiceSubcontract,
			Label:       "Service / Subcontract",
			Description: "Subcontracted site work, installation, maintenance, or specialist trade service.",
			RouteHint:   "Technical/commercial RFQ or tender based on risk and amount.",
			Questions: []QuestionDefinition{
				{Key: "scope_of_work", Label: "Scope of work", Type: QuestionTypeTextarea, Required: true},
				{Key: "site_access_constraints", Label: "Site access constraints", Type: QuestionTypeTextarea, Required: false},
				{Key: "target_start_date", Label: "Target start date", Type: QuestionTypeText, Required: false, Placeholder: "YYYY-MM-DD"},
			},
		},
		{
			Type:        RequestTypeConsultantProfessionalService,
			Label:       "Consultant / Professional Service",
			Description: "Design, engineering, legal, QS, project management, or other professional service.",
			RouteHint:   "Weighted technical/commercial evaluation.",
			Questions: []QuestionDefinition{
				{Key: "deliverables", Label: "Deliverables", Type: QuestionTypeTextarea, Required: true},
				{Key: "required_credentials", Label: "Required credentials", Type: QuestionTypeTextarea, Required: false},
			},
		},
		{
			Type:        RequestTypeEmergencyProcurement,
			Label:       "Emergency Procurement",
			Description: "Urgent procurement needed to protect safety, site continuity, or compliance.",
			RouteHint:   "Emergency purchase with director-level justification.",
			Questions: []QuestionDefinition{
				{Key: "emergency_justification", Label: "Emergency justification", Type: QuestionTypeTextarea, Required: true, HelpText: "State the incident, impact, and why normal procurement lead time cannot be used."},
				{Key: "risk_if_delayed", Label: "Risk if delayed", Type: QuestionTypeTextarea, Required: true},
			},
		},
		{
			Type:        RequestTypeVariationRelatedPurchase,
			Label:       "Variation-Related Purchase",
			Description: "Purchase triggered by approved or pending variation/change instruction.",
			RouteHint:   "Route depends on contract linkage and approved VO value.",
			Questions: []QuestionDefinition{
				{Key: "variation_reference", Label: "Variation reference", Type: QuestionTypeText, Required: true},
				{Key: "change_reason", Label: "Change reason", Type: QuestionTypeTextarea, Required: true},
			},
		},
		{
			Type:        RequestTypeContractCallOff,
			Label:       "Contract Call-Off",
			Description: "Release against an existing contract, framework, or standing agreement.",
			RouteHint:   "Direct call-off after contract compliance check.",
			Questions: []QuestionDefinition{
				{Key: "contract_reference", Label: "Contract reference", Type: QuestionTypeText, Required: true},
				{Key: "call_off_scope", Label: "Call-off scope", Type: QuestionTypeTextarea, Required: true},
			},
		},
		{
			Type:        RequestTypeNonCatalogRequest,
			Label:       "Non-Catalog Request",
			Description: "Request that is not covered by current approved catalog materials or services.",
			RouteHint:   "Buyer triage required before RFQ/tender creation.",
			Questions: []QuestionDefinition{
				{Key: "why_catalog_not_suitable", Label: "Why catalog is not suitable", Type: QuestionTypeTextarea, Required: true},
				{Key: "suggested_supplier", Label: "Suggested supplier", Type: QuestionTypeText, Required: false},
			},
		},
	}
}
