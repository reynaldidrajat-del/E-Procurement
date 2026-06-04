package clm

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput      = errors.New("invalid contract lifecycle input")
	ErrTemplateNotFound  = errors.New("contract template not found")
	ErrContractNotFound  = errors.New("contract not found")
	ErrDocumentNotFound  = errors.New("contract document not found")
	ErrVariationNotFound = errors.New("variation order not found")
)

type CreateContractRequestInput struct {
	AwardReference  string  `json:"award_reference" validate:"required,max=120"`
	RFQID           string  `json:"rfq_id,omitempty" validate:"omitempty,uuid"`
	SourcingEventID string  `json:"sourcing_event_id,omitempty" validate:"omitempty,uuid"`
	VendorID        string  `json:"vendor_id" validate:"required,uuid"`
	ProjectID       string  `json:"project_id" validate:"required,uuid"`
	ScopeSummary    string  `json:"scope_summary" validate:"required,max=4000"`
	EstimatedValue  float64 `json:"estimated_value" validate:"required,gt=0"`
}

type GenerateDocumentInput struct {
	ContractRequestID string `json:"contract_request_id,omitempty" validate:"omitempty,uuid"`
	TemplateID        string `json:"template_id" validate:"required,uuid"`
	Title             string `json:"title" validate:"required,max=220"`
	DocumentType      string `json:"document_type" validate:"required,oneof=draft_contract final_contract amendment appendix notice"`
}

type SubmitDocumentReviewInput struct {
	ReviewStatus string `json:"review_status" validate:"required,oneof=pending approved changes_requested"`
	Comments     string `json:"comments,omitempty" validate:"omitempty,max=4000"`
	Redline      string `json:"redline,omitempty" validate:"omitempty,max=12000"`
}

type SignatureRequestInput struct {
	Provider string `json:"provider,omitempty" validate:"omitempty,max=80"`
}

type CreateObligationInput struct {
	ObligationType string `json:"obligation_type" validate:"required,max=80"`
	Title          string `json:"title" validate:"required,max=220"`
	OwnerUserID    string `json:"owner_user_id,omitempty" validate:"omitempty,uuid"`
	DueDate        string `json:"due_date" validate:"required"`
}

type CreateGuaranteeInput struct {
	GuaranteeType   string  `json:"guarantee_type" validate:"required,oneof=insurance performance_bond advance_payment_bond retention_bond"`
	ProviderName    string  `json:"provider_name" validate:"required,max=180"`
	ReferenceNumber string  `json:"reference_number" validate:"required,max=120"`
	Amount          float64 `json:"amount" validate:"required,gt=0"`
	ExpiryDate      string  `json:"expiry_date" validate:"required"`
}

type ComplianceCheckInput struct {
	ObjectType  string  `json:"object_type" validate:"required,oneof=pr po invoice"`
	ObjectID    string  `json:"object_id" validate:"required,uuid"`
	VendorID    string  `json:"vendor_id,omitempty" validate:"omitempty,uuid"`
	Amount      float64 `json:"amount,omitempty" validate:"omitempty,gte=0"`
	CheckDate   string  `json:"check_date,omitempty"`
	MilestoneID string  `json:"milestone_id,omitempty" validate:"omitempty,uuid"`
}

type TemplateResponse struct {
	ID               uuid.UUID `json:"id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	ProcurementRoute string    `json:"procurement_route"`
	Category         string    `json:"category"`
	ContractType     string    `json:"contract_type"`
	ContentTemplate  string    `json:"content_template"`
	CreatedAt        time.Time `json:"created_at"`
}

type ClauseResponse struct {
	ID                  uuid.UUID                `json:"id"`
	ClauseCode          string                   `json:"clause_code"`
	Title               string                   `json:"title"`
	ClauseType          string                   `json:"clause_type"`
	RiskLevel           string                   `json:"risk_level"`
	Body                string                   `json:"body"`
	RequiresLegalReview bool                     `json:"requires_legal_review"`
	ApprovalHistory     []map[string]interface{} `json:"approval_history"`
	CreatedAt           time.Time                `json:"created_at"`
}

type ContractRequestResponse struct {
	ID              uuid.UUID  `json:"id"`
	AwardReference  string     `json:"award_reference"`
	RFQID           *uuid.UUID `json:"rfq_id,omitempty"`
	SourcingEventID *uuid.UUID `json:"sourcing_event_id,omitempty"`
	VendorID        uuid.UUID  `json:"vendor_id"`
	ProjectID       uuid.UUID  `json:"project_id"`
	RequestedBy     uuid.UUID  `json:"requested_by"`
	Status          string     `json:"status"`
	ScopeSummary    string     `json:"scope_summary"`
	EstimatedValue  float64    `json:"estimated_value"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type DocumentResponse struct {
	ID                      uuid.UUID  `json:"id"`
	ContractID              *uuid.UUID `json:"contract_id,omitempty"`
	ContractRequestID       *uuid.UUID `json:"contract_request_id,omitempty"`
	Title                   string     `json:"title"`
	DocumentType            string     `json:"document_type"`
	Version                 int32      `json:"version"`
	Content                 string     `json:"content"`
	Status                  string     `json:"status"`
	GeneratedFromTemplateID uuid.UUID  `json:"generated_from_template_id"`
	CreatedBy               uuid.UUID  `json:"created_by"`
	CreatedAt               time.Time  `json:"created_at"`
	UpdatedAt               time.Time  `json:"updated_at"`
}

type ReviewResponse struct {
	ID           uuid.UUID `json:"id"`
	DocumentID   uuid.UUID `json:"document_id"`
	ReviewerID   uuid.UUID `json:"reviewer_id"`
	ReviewStatus string    `json:"review_status"`
	Comments     *string   `json:"comments,omitempty"`
	Redline      *string   `json:"redline,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type SignatureRequestResponse struct {
	ID                 uuid.UUID  `json:"id"`
	DocumentID         uuid.UUID  `json:"document_id"`
	Provider           string     `json:"provider"`
	ExternalEnvelopeID string     `json:"external_envelope_id"`
	Status             string     `json:"status"`
	RequestedBy        uuid.UUID  `json:"requested_by"`
	RequestedAt        time.Time  `json:"requested_at"`
	SignedAt           *time.Time `json:"signed_at,omitempty"`
}

type ObligationResponse struct {
	ID             uuid.UUID  `json:"id"`
	ContractID     uuid.UUID  `json:"contract_id"`
	ObligationType string     `json:"obligation_type"`
	Title          string     `json:"title"`
	OwnerUserID    *uuid.UUID `json:"owner_user_id,omitempty"`
	DueDate        string     `json:"due_date"`
	Status         string     `json:"status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type GuaranteeResponse struct {
	ID              uuid.UUID `json:"id"`
	ContractID      uuid.UUID `json:"contract_id"`
	GuaranteeType   string    `json:"guarantee_type"`
	ProviderName    string    `json:"provider_name"`
	ReferenceNumber string    `json:"reference_number"`
	Amount          float64   `json:"amount"`
	ExpiryDate      string    `json:"expiry_date"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"created_at"`
}

type ComplianceCheckResponse struct {
	ID         uuid.UUID              `json:"id"`
	ContractID uuid.UUID              `json:"contract_id"`
	ObjectType string                 `json:"object_type"`
	ObjectID   uuid.UUID              `json:"object_id"`
	Status     string                 `json:"status"`
	Checks     map[string]CheckResult `json:"checks"`
	CreatedAt  time.Time              `json:"created_at"`
}

type CheckResult struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

type VariationImpactResponse struct {
	ID                     uuid.UUID `json:"id"`
	VariationOrderID       uuid.UUID `json:"variation_order_id"`
	ContractID             uuid.UUID `json:"contract_id"`
	BudgetImpact           float64   `json:"budget_impact"`
	ScheduleImpactDays     int32     `json:"schedule_impact_days"`
	CumulativeVOPercentage float64   `json:"cumulative_vo_percentage"`
	ApprovalThreshold      string    `json:"approval_threshold"`
	RiskLevel              string    `json:"risk_level"`
	CreatedAt              time.Time `json:"created_at"`
}

type DashboardResponse struct {
	PendingRequests      int `json:"pending_requests"`
	PendingReviews       int `json:"pending_reviews"`
	OverdueObligations   int `json:"overdue_obligations"`
	ExpiringContracts30  int `json:"expiring_contracts_30"`
	ExpiringGuarantees30 int `json:"expiring_guarantees_30"`
	UnsignedDocuments    int `json:"unsigned_documents"`
}

type SignatureProvider interface {
	RequestSignature(ctx context.Context, document DocumentResponse, provider string) (string, error)
}

type noopSignatureProvider struct{}

func NewNoopSignatureProvider() SignatureProvider {
	return noopSignatureProvider{}
}

func (noopSignatureProvider) RequestSignature(_ context.Context, document DocumentResponse, provider string) (string, error) {
	return fmt.Sprintf("%s-%s", provider, document.ID.String()), nil
}

type Service interface {
	ListTemplates(ctx context.Context) ([]TemplateResponse, error)
	ListClauses(ctx context.Context) ([]ClauseResponse, error)
	CreateContractRequest(ctx context.Context, userID uuid.UUID, input CreateContractRequestInput) (*ContractRequestResponse, error)
	ListContractRequests(ctx context.Context) ([]ContractRequestResponse, error)
	GenerateDocument(ctx context.Context, userID uuid.UUID, contractID uuid.UUID, input GenerateDocumentInput) (*DocumentResponse, error)
	ListDocuments(ctx context.Context, contractID uuid.UUID) ([]DocumentResponse, error)
	SubmitDocumentReview(ctx context.Context, documentID uuid.UUID, reviewerID uuid.UUID, input SubmitDocumentReviewInput) (*ReviewResponse, error)
	RequestSignature(ctx context.Context, documentID uuid.UUID, userID uuid.UUID, input SignatureRequestInput) (*SignatureRequestResponse, error)
	CreateObligation(ctx context.Context, contractID uuid.UUID, input CreateObligationInput) (*ObligationResponse, error)
	ListObligations(ctx context.Context, contractID uuid.UUID) ([]ObligationResponse, error)
	CreateGuarantee(ctx context.Context, contractID uuid.UUID, input CreateGuaranteeInput) (*GuaranteeResponse, error)
	ListExpiringGuarantees(ctx context.Context, days int) ([]GuaranteeResponse, error)
	CheckCompliance(ctx context.Context, contractID uuid.UUID, input ComplianceCheckInput) (*ComplianceCheckResponse, error)
	AnalyzeVariationImpact(ctx context.Context, variationID uuid.UUID) (*VariationImpactResponse, error)
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
}

type service struct {
	repo      Repository
	signature SignatureProvider
}

func NewService(repo Repository, signature SignatureProvider) Service {
	return &service{repo: repo, signature: signature}
}

func (s *service) ListTemplates(ctx context.Context) ([]TemplateResponse, error) {
	rows, err := s.repo.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	return mapTemplates(rows), nil
}

func (s *service) ListClauses(ctx context.Context) ([]ClauseResponse, error) {
	rows, err := s.repo.ListClauses(ctx)
	if err != nil {
		return nil, err
	}
	return mapClauses(rows), nil
}

func (s *service) CreateContractRequest(ctx context.Context, userID uuid.UUID, input CreateContractRequestInput) (*ContractRequestResponse, error) {
	record, err := contractRequestRecordFromInput(userID, input)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateContractRequest(ctx, record)
	if err != nil {
		return nil, err
	}
	return toContractRequestResponse(*created), nil
}

func (s *service) ListContractRequests(ctx context.Context) ([]ContractRequestResponse, error) {
	rows, err := s.repo.ListContractRequests(ctx)
	if err != nil {
		return nil, err
	}
	return mapContractRequests(rows), nil
}

func (s *service) GenerateDocument(ctx context.Context, userID uuid.UUID, contractID uuid.UUID, input GenerateDocumentInput) (*DocumentResponse, error) {
	templateID, err := uuid.Parse(input.TemplateID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	template, err := s.repo.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, mapRepositoryError(err, ErrTemplateNotFound)
	}

	var requestID *uuid.UUID
	if input.ContractRequestID != "" {
		parsed, err := uuid.Parse(input.ContractRequestID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		requestID = &parsed
	}

	version, err := s.repo.NextDocumentVersion(ctx, contractID, requestID, input.Title)
	if err != nil {
		return nil, err
	}
	content := renderTemplate(template.ContentTemplate, map[string]string{
		"contract_id": contractID.String(),
		"title":       input.Title,
		"date":        time.Now().Format("2006-01-02"),
	})
	created, err := s.repo.CreateDocument(ctx, documentRecord{
		ContractID:              &contractID,
		ContractRequestID:       requestID,
		Title:                   input.Title,
		DocumentType:            input.DocumentType,
		Version:                 version,
		Content:                 content,
		Status:                  "review",
		GeneratedFromTemplateID: template.ID,
		CreatedBy:               userID,
	})
	if err != nil {
		return nil, err
	}
	return toDocumentResponse(*created), nil
}

func (s *service) ListDocuments(ctx context.Context, contractID uuid.UUID) ([]DocumentResponse, error) {
	rows, err := s.repo.ListDocuments(ctx, contractID)
	if err != nil {
		return nil, err
	}
	return mapDocuments(rows), nil
}

func (s *service) SubmitDocumentReview(ctx context.Context, documentID uuid.UUID, reviewerID uuid.UUID, input SubmitDocumentReviewInput) (*ReviewResponse, error) {
	review, err := s.repo.CreateReview(ctx, reviewRecord{
		DocumentID:   documentID,
		ReviewerID:   reviewerID,
		ReviewStatus: input.ReviewStatus,
		Comments:     optionalString(input.Comments),
		Redline:      optionalString(input.Redline),
	})
	if err != nil {
		return nil, mapRepositoryError(err, ErrDocumentNotFound)
	}
	status := "review"
	if input.ReviewStatus == "approved" {
		status = "approved"
	}
	if input.ReviewStatus == "changes_requested" {
		status = "changes_requested"
	}
	if err := s.repo.UpdateDocumentStatus(ctx, documentID, status); err != nil {
		return nil, err
	}
	return toReviewResponse(*review), nil
}

func (s *service) RequestSignature(ctx context.Context, documentID uuid.UUID, userID uuid.UUID, input SignatureRequestInput) (*SignatureRequestResponse, error) {
	document, err := s.repo.GetDocument(ctx, documentID)
	if err != nil {
		return nil, mapRepositoryError(err, ErrDocumentNotFound)
	}
	provider := input.Provider
	if provider == "" {
		provider = "noop"
	}
	documentResponse := *toDocumentResponse(*document)
	envelopeID, err := s.signature.RequestSignature(ctx, documentResponse, provider)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateSignatureRequest(ctx, signatureRequestRecord{
		DocumentID:         documentID,
		Provider:           provider,
		ExternalEnvelopeID: envelopeID,
		Status:             "requested",
		RequestedBy:        userID,
	})
	if err != nil {
		return nil, err
	}
	if err := s.repo.UpdateDocumentStatus(ctx, documentID, "signature_requested"); err != nil {
		return nil, err
	}
	return toSignatureRequestResponse(*created), nil
}

func (s *service) CreateObligation(ctx context.Context, contractID uuid.UUID, input CreateObligationInput) (*ObligationResponse, error) {
	dueDate, err := parseDate(input.DueDate)
	if err != nil {
		return nil, err
	}
	var ownerID *uuid.UUID
	if input.OwnerUserID != "" {
		parsed, err := uuid.Parse(input.OwnerUserID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		ownerID = &parsed
	}
	created, err := s.repo.CreateObligation(ctx, obligationRecord{
		ContractID:     contractID,
		ObligationType: input.ObligationType,
		Title:          input.Title,
		OwnerUserID:    ownerID,
		DueDate:        dueDate,
		Status:         "pending",
	})
	if err != nil {
		return nil, err
	}
	return toObligationResponse(*created), nil
}

func (s *service) ListObligations(ctx context.Context, contractID uuid.UUID) ([]ObligationResponse, error) {
	rows, err := s.repo.ListObligations(ctx, contractID)
	if err != nil {
		return nil, err
	}
	return mapObligations(rows), nil
}

func (s *service) CreateGuarantee(ctx context.Context, contractID uuid.UUID, input CreateGuaranteeInput) (*GuaranteeResponse, error) {
	expiryDate, err := parseDate(input.ExpiryDate)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateGuarantee(ctx, guaranteeRecord{
		ContractID:      contractID,
		GuaranteeType:   input.GuaranteeType,
		ProviderName:    input.ProviderName,
		ReferenceNumber: input.ReferenceNumber,
		Amount:          input.Amount,
		ExpiryDate:      expiryDate,
		Status:          "active",
	})
	if err != nil {
		return nil, err
	}
	return toGuaranteeResponse(*created), nil
}

func (s *service) ListExpiringGuarantees(ctx context.Context, days int) ([]GuaranteeResponse, error) {
	if days <= 0 {
		days = 30
	}
	rows, err := s.repo.ListExpiringGuarantees(ctx, days)
	if err != nil {
		return nil, err
	}
	return mapGuarantees(rows), nil
}

func (s *service) CheckCompliance(ctx context.Context, contractID uuid.UUID, input ComplianceCheckInput) (*ComplianceCheckResponse, error) {
	contract, err := s.repo.GetContract(ctx, contractID)
	if err != nil {
		return nil, mapRepositoryError(err, ErrContractNotFound)
	}
	objectID, err := uuid.Parse(input.ObjectID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	checkDate := time.Now()
	if input.CheckDate != "" {
		checkDate, err = parseDate(input.CheckDate)
		if err != nil {
			return nil, err
		}
	}
	checks := buildComplianceChecks(*contract, input, checkDate)
	status := overallComplianceStatus(checks)
	created, err := s.repo.CreateComplianceCheck(ctx, complianceCheckRecord{
		ContractID: contractID,
		ObjectType: input.ObjectType,
		ObjectID:   objectID,
		Status:     status,
		Checks:     checks,
	})
	if err != nil {
		return nil, err
	}
	return toComplianceCheckResponse(*created), nil
}

func (s *service) AnalyzeVariationImpact(ctx context.Context, variationID uuid.UUID) (*VariationImpactResponse, error) {
	variation, err := s.repo.GetVariation(ctx, variationID)
	if err != nil {
		return nil, mapRepositoryError(err, ErrVariationNotFound)
	}
	contract, err := s.repo.GetContract(ctx, variation.ContractID)
	if err != nil {
		return nil, mapRepositoryError(err, ErrContractNotFound)
	}
	approvedTotal, err := s.repo.SumApprovedVariationValue(ctx, variation.ContractID)
	if err != nil {
		return nil, err
	}
	assessment := buildVariationImpact(*variation, contract.OriginalValue, approvedTotal)
	created, err := s.repo.CreateVariationImpact(ctx, assessment)
	if err != nil {
		return nil, err
	}
	return toVariationImpactResponse(*created), nil
}

func (s *service) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	result, err := s.repo.GetDashboard(ctx)
	if err != nil {
		return nil, err
	}
	return &DashboardResponse{
		PendingRequests:      result.PendingRequests,
		PendingReviews:       result.PendingReviews,
		OverdueObligations:   result.OverdueObligations,
		ExpiringContracts30:  result.ExpiringContracts30,
		ExpiringGuarantees30: result.ExpiringGuarantees30,
		UnsignedDocuments:    result.UnsignedDocuments,
	}, nil
}

func contractRequestRecordFromInput(userID uuid.UUID, input CreateContractRequestInput) (contractRequestRecord, error) {
	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return contractRequestRecord{}, ErrInvalidInput
	}
	projectID, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return contractRequestRecord{}, ErrInvalidInput
	}
	record := contractRequestRecord{
		AwardReference: input.AwardReference,
		VendorID:       vendorID,
		ProjectID:      projectID,
		RequestedBy:    userID,
		Status:         "submitted",
		ScopeSummary:   input.ScopeSummary,
		EstimatedValue: input.EstimatedValue,
	}
	if input.RFQID != "" {
		parsed, err := uuid.Parse(input.RFQID)
		if err != nil {
			return contractRequestRecord{}, ErrInvalidInput
		}
		record.RFQID = &parsed
	}
	if input.SourcingEventID != "" {
		parsed, err := uuid.Parse(input.SourcingEventID)
		if err != nil {
			return contractRequestRecord{}, ErrInvalidInput
		}
		record.SourcingEventID = &parsed
	}
	return record, nil
}

func buildComplianceChecks(contract contractRecord, input ComplianceCheckInput, checkDate time.Time) map[string]CheckResult {
	checks := map[string]CheckResult{
		"validity": checkValidity(contract, checkDate),
		"amount":   checkAmount(contract, input.Amount),
	}
	if input.VendorID != "" {
		checks["supplier"] = checkSupplier(contract, input.VendorID)
	}
	if input.MilestoneID != "" {
		checks["milestone"] = CheckResult{Status: "warning", Message: "milestone linkage supplied; downstream milestone completion should be verified before payment"}
	}
	return checks
}

func checkValidity(contract contractRecord, checkDate time.Time) CheckResult {
	endDate := contract.EndDate
	if contract.RevisedEndDate != nil {
		endDate = *contract.RevisedEndDate
	}
	if checkDate.Before(contract.StartDate) || checkDate.After(endDate) {
		return CheckResult{Status: "failed", Message: "transaction date is outside contract validity"}
	}
	return CheckResult{Status: "passed", Message: "transaction date is within contract validity"}
}

func checkAmount(contract contractRecord, amount float64) CheckResult {
	if amount <= 0 {
		return CheckResult{Status: "warning", Message: "amount was not provided for price compliance"}
	}
	if amount > contract.CurrentValue {
		return CheckResult{Status: "failed", Message: "amount exceeds current contract value"}
	}
	return CheckResult{Status: "passed", Message: "amount is within current contract value"}
}

func checkSupplier(contract contractRecord, vendorID string) CheckResult {
	if contract.VendorID.String() != vendorID {
		return CheckResult{Status: "failed", Message: "supplier does not match contract supplier"}
	}
	return CheckResult{Status: "passed", Message: "supplier matches contract supplier"}
}

func overallComplianceStatus(checks map[string]CheckResult) string {
	status := "passed"
	for _, check := range checks {
		if check.Status == "failed" {
			return "failed"
		}
		if check.Status == "warning" {
			status = "warning"
		}
	}
	return status
}

func buildVariationImpact(variation variationRecord, originalValue float64, approvedTotal float64) variationImpactRecord {
	cumulativePercentage := 0.0
	if originalValue > 0 {
		cumulativePercentage = math.Round(((approvedTotal+variation.PriceChange)/originalValue)*10000) / 100
	}
	threshold := "standard"
	risk := "low"
	if cumulativePercentage > 15 {
		threshold = "executive"
		risk = "high"
	} else if cumulativePercentage > 10 {
		threshold = "management"
		risk = "medium"
	}
	return variationImpactRecord{
		VariationOrderID:       variation.ID,
		ContractID:             variation.ContractID,
		BudgetImpact:           variation.PriceChange,
		ScheduleImpactDays:     variation.ScheduleImpactDays,
		CumulativeVOPercentage: cumulativePercentage,
		ApprovalThreshold:      threshold,
		RiskLevel:              risk,
	}
}

func renderTemplate(template string, replacements map[string]string) string {
	result := template
	for key, value := range replacements {
		result = strings.ReplaceAll(result, "{{"+key+"}}", value)
	}
	return result
}

func parseDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: expected YYYY-MM-DD", ErrInvalidInput)
	}
	return parsed, nil
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func mapRepositoryError(err error, notFound error) error {
	if errors.Is(err, ErrRecordNotFound) {
		return notFound
	}
	return err
}
