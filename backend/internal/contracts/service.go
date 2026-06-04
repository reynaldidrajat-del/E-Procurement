package contracts

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrContractNotFound    = errors.New("contract not found")
	ErrVONotFound          = errors.New("variation order not found")
	ErrMilestoneNotFound   = errors.New("milestone not found")
	ErrInvalidInput        = errors.New("invalid input")
	ErrContractNotDraft    = errors.New("contract must be in draft status")
	ErrVONotSubmitted      = errors.New("variation order must be in submitted status")
	ErrVOAlreadyProcessed  = errors.New("variation order already processed")
	ErrFraudThreshold      = errors.New("VO threshold fraud flag triggered")
)

// Contract Status constants
const (
	ContractStatusDraft        = "draft"
	ContractStatusPendingLegal = "pending_legal"
	ContractStatusIssued       = "issued"
	ContractStatusActive       = "active"
	ContractStatusCompleted    = "completed"
	ContractStatusTerminated   = "terminated"
	ContractStatusSuspended    = "suspended"
)

// VO Status constants
const (
	VOStatusDraft     = "draft"
	VOStatusSubmitted = "submitted"
	VOStatusApproved  = "approved"
	VOStatusRejected  = "rejected"
)

// Fraud threshold: 15% of original contract value
const DefaultFraudThresholdPercent = 15.0

// --- Input Types ---

type CreateContractInput struct {
	Title                        string           `json:"title" validate:"required,max=200"`
	VendorID                     string           `json:"vendor_id" validate:"required,uuid"`
	ProjectID                    string           `json:"project_id" validate:"required,uuid"`
	Scope                        string           `json:"scope" validate:"required"`
	OriginalValue                float64          `json:"original_value" validate:"required,gt=0"`
	ContractType                 string           `json:"contract_type" validate:"required,max=50"`
	StartDate                    string           `json:"start_date" validate:"required"`
	EndDate                      string           `json:"end_date" validate:"required"`
	PaymentTerms                 string           `json:"payment_terms,omitempty"`
	RetentionPercentage          *float64         `json:"retention_percentage,omitempty" validate:"omitempty,gte=0,lte=100"`
	LiquidatedDamagesRate        *float64         `json:"liquidated_damages_rate,omitempty" validate:"omitempty,gte=0,lte=100"`
	DefectLiabilityDays          *int32           `json:"defect_liability_days,omitempty" validate:"omitempty,gte=0"`
	InsuranceRequirements        string           `json:"insurance_requirements,omitempty"`
	PerformanceBondPercentage    *float64         `json:"performance_bond_percentage,omitempty" validate:"omitempty,gte=0,lte=100"`
	AdvancePaymentBondPercentage *float64         `json:"advance_payment_bond_percentage,omitempty" validate:"omitempty,gte=0,lte=100"`
	ChangeOrderRules             string           `json:"change_order_rules,omitempty"`
	TerminationClause            string           `json:"termination_clause,omitempty"`
	Milestones                   []MilestoneInput `json:"milestones,omitempty" validate:"omitempty,dive"`
}

type MilestoneInput struct {
	Description string `json:"description" validate:"required,max=2000"`
	DueDate     string `json:"due_date" validate:"required"`
	Deliverable string `json:"deliverable,omitempty" validate:"omitempty,max=2000"`
}

type CreateVOInput struct {
	Reason             string  `json:"reason" validate:"required"`
	ScopeChange        string  `json:"scope_change" validate:"required"`
	QuantityChange     float64 `json:"quantity_change,omitempty"`
	PriceChange        float64 `json:"price_change" validate:"required"`
	ScheduleImpactDays *int32  `json:"schedule_impact_days,omitempty" validate:"omitempty,gte=0"`
}

type ApproveVOInput struct {
	// No additional fields needed; approval is an action
}

type RejectVOInput struct {
	Reason string `json:"reason" validate:"required,min=10,max=2000"`
}

// --- Response Types ---

type ContractResponse struct {
	ID                           uuid.UUID            `json:"id"`
	ContractNumber               string               `json:"contract_number"`
	Title                        string               `json:"title"`
	VendorID                     uuid.UUID            `json:"vendor_id"`
	ProjectID                    uuid.UUID            `json:"project_id"`
	Scope                        string               `json:"scope"`
	OriginalValue                float64              `json:"original_value"`
	CurrentValue                 float64              `json:"current_value"`
	ContractType                 string               `json:"contract_type"`
	StartDate                    string               `json:"start_date"`
	EndDate                      string               `json:"end_date"`
	RevisedEndDate               *string              `json:"revised_end_date,omitempty"`
	PaymentTerms                 *string              `json:"payment_terms,omitempty"`
	RetentionPercentage          *float64             `json:"retention_percentage,omitempty"`
	LiquidatedDamagesRate        *float64             `json:"liquidated_damages_rate,omitempty"`
	DefectLiabilityDays          *int32               `json:"defect_liability_days,omitempty"`
	InsuranceRequirements        *string              `json:"insurance_requirements,omitempty"`
	PerformanceBondPercentage    *float64             `json:"performance_bond_percentage,omitempty"`
	AdvancePaymentBondPercentage *float64             `json:"advance_payment_bond_percentage,omitempty"`
	ChangeOrderRules             *string              `json:"change_order_rules,omitempty"`
	TerminationClause            *string              `json:"termination_clause,omitempty"`
	Status                       string               `json:"status"`
	LegalReviewerID              *uuid.UUID           `json:"legal_reviewer_id,omitempty"`
	CreatedBy                    uuid.UUID            `json:"created_by"`
	CreatedAt                    time.Time            `json:"created_at"`
	UpdatedAt                    time.Time            `json:"updated_at"`
	Milestones                   []MilestoneResponse  `json:"milestones,omitempty"`
}

type MilestoneResponse struct {
	ID                uuid.UUID  `json:"id"`
	ContractID        uuid.UUID  `json:"contract_id"`
	Description       string     `json:"description"`
	DueDate           string     `json:"due_date"`
	Deliverable       *string    `json:"deliverable,omitempty"`
	Status            string     `json:"status"`
	CompletionPercent *float64   `json:"completion_percentage,omitempty"`
	CompletedAt       *time.Time `json:"completed_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type VOResponse struct {
	ID                 uuid.UUID  `json:"id"`
	VONumber           string     `json:"vo_number"`
	ContractID         uuid.UUID  `json:"contract_id"`
	Reason             string     `json:"reason"`
	ScopeChange        string     `json:"scope_change"`
	QuantityChange     float64    `json:"quantity_change"`
	PriceChange        float64    `json:"price_change"`
	ScheduleImpactDays int32      `json:"schedule_impact_days"`
	Status             string     `json:"status"`
	RejectionReason    *string    `json:"rejection_reason,omitempty"`
	FraudFlag          bool       `json:"fraud_flag"`
	CreatedBy          uuid.UUID  `json:"created_by"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type ListContractsResponse struct {
	Contracts []ContractResponse `json:"contracts"`
	Total     int64              `json:"total"`
}

type AuditTrailResponse struct {
	Entries []AuditEntry `json:"entries"`
	Total   int          `json:"total"`
}

// --- Service Interface ---

type Service interface {
	CreateContract(ctx context.Context, userID uuid.UUID, input CreateContractInput) (*ContractResponse, error)
	GetContract(ctx context.Context, contractID uuid.UUID) (*ContractResponse, error)
	ListContracts(ctx context.Context, limit, offset int32) (*ListContractsResponse, error)
	CreateVariationOrder(ctx context.Context, userID uuid.UUID, contractID uuid.UUID, input CreateVOInput) (*VOResponse, error)
	ApproveVO(ctx context.Context, userID uuid.UUID, voID uuid.UUID) (*VOResponse, error)
	RejectVO(ctx context.Context, userID uuid.UUID, voID uuid.UUID, input RejectVOInput) (*VOResponse, error)
	ListMilestones(ctx context.Context, contractID uuid.UUID) ([]MilestoneResponse, error)
	ListVariationOrders(ctx context.Context, contractID uuid.UUID) ([]VOResponse, error)
	GetAuditTrail(ctx context.Context, contractID uuid.UUID, limit, offset int32) (*AuditTrailResponse, error)
	ListMilestonesDueSoon(ctx context.Context, withinDays int) ([]MilestoneResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateContract creates a new contract with auto-numbered CTR-YYYY-NNNN format (Req 13.1).
// Sets status to pending_legal for legal review routing (Req 13.2).
func (s *service) CreateContract(ctx context.Context, userID uuid.UUID, input CreateContractInput) (*ContractResponse, error) {
	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	projectID, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return nil, ErrInvalidInput
	}

	startDate, err := time.Parse("2006-01-02", input.StartDate)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid start_date format", ErrInvalidInput)
	}
	endDate, err := time.Parse("2006-01-02", input.EndDate)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid end_date format", ErrInvalidInput)
	}

	// Generate contract number: CTR-YYYY-NNNN
	year := fmt.Sprintf("%d", time.Now().Year())
	seq, err := s.repo.GetNextContractSequence(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("getting next contract sequence: %w", err)
	}
	contractNumber := fmt.Sprintf("CTR-%s-%04d", year, seq)

	// Build params
	params := db.CreateContractParams{
		ContractNumber: contractNumber,
		Title:          input.Title,
		VendorID:       vendorID,
		ProjectID:      projectID,
		Scope:          input.Scope,
		OriginalValue:  float64ToNumeric(input.OriginalValue),
		CurrentValue:   float64ToNumeric(input.OriginalValue),
		ContractType:   input.ContractType,
		StartDate:      pgtype.Date{Time: startDate, Valid: true},
		EndDate:        pgtype.Date{Time: endDate, Valid: true},
		PaymentTerms:   toPgText(input.PaymentTerms),
		Status:         ContractStatusPendingLegal, // Route to legal review (Req 13.2)
		CreatedBy:      userID,
	}

	// Optional fields
	if input.RetentionPercentage != nil {
		params.RetentionPercentage = float64ToNumeric(*input.RetentionPercentage)
	}
	if input.LiquidatedDamagesRate != nil {
		params.LiquidatedDamagesRate = float64ToNumeric(*input.LiquidatedDamagesRate)
	}
	if input.DefectLiabilityDays != nil {
		params.DefectLiabilityDays = pgtype.Int4{Int32: *input.DefectLiabilityDays, Valid: true}
	}
	if input.InsuranceRequirements != "" {
		params.InsuranceRequirements = pgtype.Text{String: input.InsuranceRequirements, Valid: true}
	}
	if input.PerformanceBondPercentage != nil {
		params.PerformanceBondPercentage = float64ToNumeric(*input.PerformanceBondPercentage)
	}
	if input.AdvancePaymentBondPercentage != nil {
		params.AdvancePaymentBondPercentage = float64ToNumeric(*input.AdvancePaymentBondPercentage)
	}
	if input.ChangeOrderRules != "" {
		params.ChangeOrderRules = pgtype.Text{String: input.ChangeOrderRules, Valid: true}
	}
	if input.TerminationClause != "" {
		params.TerminationClause = pgtype.Text{String: input.TerminationClause, Valid: true}
	}

	contract, err := s.repo.CreateContract(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating contract: %w", err)
	}

	// Create milestones if provided
	for _, m := range input.Milestones {
		dueDate, err := time.Parse("2006-01-02", m.DueDate)
		if err != nil {
			continue
		}
		_, err = s.repo.CreateContractMilestone(ctx, db.CreateContractMilestoneParams{
			ContractID:  contract.ID,
			Description: m.Description,
			DueDate:     pgtype.Date{Time: dueDate, Valid: true},
			Deliverable: toPgText(m.Deliverable),
			Status:      "pending",
		})
		if err != nil {
			log.Error().Err(err).Str("contract_id", contract.ID.String()).Msg("failed to create milestone")
		}
	}

	// Record audit entry
	s.recordAudit(ctx, contract.ID, userID, "contract_created", "", contractNumber, "")

	log.Info().
		Str("contract_id", contract.ID.String()).
		Str("contract_number", contractNumber).
		Float64("original_value", input.OriginalValue).
		Msg("contract created, pending legal review")

	return s.GetContract(ctx, contract.ID)
}

// GetContract retrieves a contract by ID with its milestones.
func (s *service) GetContract(ctx context.Context, contractID uuid.UUID) (*ContractResponse, error) {
	contract, err := s.repo.GetContractByID(ctx, contractID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContractNotFound
		}
		return nil, fmt.Errorf("getting contract: %w", err)
	}

	milestones, err := s.repo.ListContractMilestones(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("listing milestones: %w", err)
	}

	resp := toContractResponse(contract)
	resp.Milestones = toMilestoneResponses(milestones)
	return resp, nil
}

// ListContracts returns paginated contracts.
func (s *service) ListContracts(ctx context.Context, limit, offset int32) (*ListContractsResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	contracts, err := s.repo.ListContracts(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing contracts: %w", err)
	}

	total, err := s.repo.CountContracts(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting contracts: %w", err)
	}

	var responses []ContractResponse
	for _, c := range contracts {
		responses = append(responses, *toContractResponse(c))
	}

	return &ListContractsResponse{
		Contracts: responses,
		Total:     total,
	}, nil
}

// CreateVariationOrder creates a VO with approval workflow flag (Req 13.3, 13.4).
// Checks fraud threshold (>15% of original value) (Req 13.8).
func (s *service) CreateVariationOrder(ctx context.Context, userID uuid.UUID, contractID uuid.UUID, input CreateVOInput) (*VOResponse, error) {
	// Verify contract exists
	contract, err := s.repo.GetContractByID(ctx, contractID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContractNotFound
		}
		return nil, fmt.Errorf("getting contract: %w", err)
	}

	// Generate VO number: VO-{contract_number}-NNN
	seq, err := s.repo.GetNextVOSequence(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("getting next VO sequence: %w", err)
	}
	voNumber := fmt.Sprintf("VO-%s-%03d", contract.ContractNumber, seq)

	// Build params
	params := db.CreateVariationOrderParams{
		VoNumber:    voNumber,
		ContractID:  contractID,
		Reason:      input.Reason,
		ScopeChange: input.ScopeChange,
		PriceChange: float64ToNumeric(input.PriceChange),
		Status:      VOStatusSubmitted, // Submit for approval workflow (Req 13.4)
		CreatedBy:   userID,
	}

	if input.QuantityChange != 0 {
		params.QuantityChange = float64ToNumeric(input.QuantityChange)
	}
	if input.ScheduleImpactDays != nil {
		params.ScheduleImpactDays = pgtype.Int4{Int32: *input.ScheduleImpactDays, Valid: true}
	}

	vo, err := s.repo.CreateVariationOrder(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("creating variation order: %w", err)
	}

	// Check fraud threshold (Req 13.8)
	fraudFlag := s.checkFraudThreshold(ctx, contractID, contract, input.PriceChange)

	// Record audit entry
	s.recordAudit(ctx, contractID, userID, "vo_created", "", voNumber,
		fmt.Sprintf("price_change=%.2f, schedule_impact=%d", input.PriceChange, derefInt32(input.ScheduleImpactDays)))

	log.Info().
		Str("vo_id", vo.ID.String()).
		Str("vo_number", voNumber).
		Str("contract_id", contractID.String()).
		Float64("price_change", input.PriceChange).
		Bool("fraud_flag", fraudFlag).
		Msg("variation order created")

	return toVOResponse(vo, fraudFlag), nil
}

// ApproveVO approves a variation order (Req 13.5).
// Adds price change to current contract value and updates revised end date.
func (s *service) ApproveVO(ctx context.Context, userID uuid.UUID, voID uuid.UUID) (*VOResponse, error) {
	vo, err := s.repo.GetVariationOrderByID(ctx, voID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVONotFound
		}
		return nil, fmt.Errorf("getting variation order: %w", err)
	}

	if vo.Status != VOStatusSubmitted {
		return nil, ErrVONotSubmitted
	}

	// Get the contract
	contract, err := s.repo.GetContractByID(ctx, vo.ContractID)
	if err != nil {
		return nil, fmt.Errorf("getting contract: %w", err)
	}

	// Approve the VO
	err = s.repo.UpdateVariationOrderStatus(ctx, db.UpdateVariationOrderStatusParams{
		ID:     voID,
		Status: VOStatusApproved,
	})
	if err != nil {
		return nil, fmt.Errorf("approving variation order: %w", err)
	}

	// Update contract current value: current_value + price_change (Req 13.5)
	currentValue := numericToFloat64(contract.CurrentValue)
	priceChange := numericToFloat64(vo.PriceChange)
	newValue := currentValue + priceChange

	err = s.repo.UpdateContractValue(ctx, db.UpdateContractValueParams{
		ID:           vo.ContractID,
		CurrentValue: float64ToNumeric(newValue),
	})
	if err != nil {
		return nil, fmt.Errorf("updating contract value: %w", err)
	}

	// Update revised end date if schedule impact (Req 13.5)
	if vo.ScheduleImpactDays.Valid && vo.ScheduleImpactDays.Int32 > 0 {
		baseDate := contract.EndDate.Time
		if contract.RevisedEndDate.Valid {
			baseDate = contract.RevisedEndDate.Time
		}
		newEndDate := baseDate.AddDate(0, 0, int(vo.ScheduleImpactDays.Int32))
		err = s.repo.UpdateContractEndDate(ctx, db.UpdateContractEndDateParams{
			ID:             vo.ContractID,
			RevisedEndDate: pgtype.Date{Time: newEndDate, Valid: true},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to update contract end date")
		}
	}

	// Record audit
	s.recordAudit(ctx, vo.ContractID, userID, "vo_approved", fmt.Sprintf("%.2f", currentValue),
		fmt.Sprintf("%.2f", newValue), fmt.Sprintf("vo=%s, price_change=%.2f", vo.VoNumber, priceChange))

	log.Info().
		Str("vo_id", voID.String()).
		Float64("price_change", priceChange).
		Float64("new_contract_value", newValue).
		Msg("variation order approved, contract value updated")

	// Check fraud threshold after approval
	fraudFlag := s.checkFraudThreshold(ctx, vo.ContractID, contract, 0)

	// Re-fetch the VO
	updatedVO, err := s.repo.GetVariationOrderByID(ctx, voID)
	if err != nil {
		return nil, fmt.Errorf("getting updated VO: %w", err)
	}
	return toVOResponse(updatedVO, fraudFlag), nil
}

// RejectVO rejects a variation order (Req 13.6).
// Retains record with status Rejected, leaves contract value unchanged.
func (s *service) RejectVO(ctx context.Context, userID uuid.UUID, voID uuid.UUID, input RejectVOInput) (*VOResponse, error) {
	vo, err := s.repo.GetVariationOrderByID(ctx, voID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVONotFound
		}
		return nil, fmt.Errorf("getting variation order: %w", err)
	}

	if vo.Status != VOStatusSubmitted {
		return nil, ErrVONotSubmitted
	}

	// Reject the VO - contract value remains unchanged (Req 13.6)
	err = s.repo.RejectVariationOrder(ctx, db.RejectVariationOrderParams{
		ID:              voID,
		RejectionReason: pgtype.Text{String: input.Reason, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("rejecting variation order: %w", err)
	}

	// Record audit
	s.recordAudit(ctx, vo.ContractID, userID, "vo_rejected", "", "",
		fmt.Sprintf("vo=%s, reason=%s", vo.VoNumber, input.Reason))

	log.Info().
		Str("vo_id", voID.String()).
		Str("reason", input.Reason).
		Msg("variation order rejected, contract value unchanged")

	updatedVO, err := s.repo.GetVariationOrderByID(ctx, voID)
	if err != nil {
		return nil, fmt.Errorf("getting updated VO: %w", err)
	}
	return toVOResponse(updatedVO, false), nil
}

// ListMilestones returns milestones for a contract (Req 13.7).
func (s *service) ListMilestones(ctx context.Context, contractID uuid.UUID) ([]MilestoneResponse, error) {
	// Verify contract exists
	_, err := s.repo.GetContractByID(ctx, contractID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContractNotFound
		}
		return nil, fmt.Errorf("getting contract: %w", err)
	}

	milestones, err := s.repo.ListContractMilestones(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("listing milestones: %w", err)
	}

	return toMilestoneResponses(milestones), nil
}

// ListVariationOrders returns VOs for a contract.
func (s *service) ListVariationOrders(ctx context.Context, contractID uuid.UUID) ([]VOResponse, error) {
	_, err := s.repo.GetContractByID(ctx, contractID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContractNotFound
		}
		return nil, fmt.Errorf("getting contract: %w", err)
	}

	contract, _ := s.repo.GetContractByID(ctx, contractID)
	vos, err := s.repo.ListVariationOrdersByContract(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("listing variation orders: %w", err)
	}

	var responses []VOResponse
	for _, vo := range vos {
		fraudFlag := false
		if vo.Status == VOStatusApproved {
			fraudFlag = s.checkFraudThreshold(ctx, contractID, contract, 0)
		}
		responses = append(responses, *toVOResponse(vo, fraudFlag))
	}
	return responses, nil
}

// GetAuditTrail returns the contract audit trail (Req 13.9).
func (s *service) GetAuditTrail(ctx context.Context, contractID uuid.UUID, limit, offset int32) (*AuditTrailResponse, error) {
	_, err := s.repo.GetContractByID(ctx, contractID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContractNotFound
		}
		return nil, fmt.Errorf("getting contract: %w", err)
	}

	if limit <= 0 {
		limit = 50
	}
	if limit > 100 {
		limit = 100
	}

	entries, err := s.repo.ListContractAuditTrail(ctx, contractID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing audit trail: %w", err)
	}

	return &AuditTrailResponse{
		Entries: entries,
		Total:   len(entries),
	}, nil
}

// ListMilestonesDueSoon returns milestones due within N days (Req 13.7).
// Used by background worker for 14-day notification.
func (s *service) ListMilestonesDueSoon(ctx context.Context, withinDays int) ([]MilestoneResponse, error) {
	if withinDays <= 0 {
		withinDays = 14
	}
	milestones, err := s.repo.ListMilestonesDueSoon(ctx, withinDays)
	if err != nil {
		return nil, fmt.Errorf("listing milestones due soon: %w", err)
	}
	return toMilestoneResponses(milestones), nil
}

// --- Private Helpers ---

// checkFraudThreshold checks if cumulative approved VOs exceed 15% of original value (Req 13.8).
func (s *service) checkFraudThreshold(ctx context.Context, contractID uuid.UUID, contract db.Contract, additionalChange float64) bool {
	sumNumeric, err := s.repo.SumApprovedVOPriceChanges(ctx, contractID)
	if err != nil {
		log.Error().Err(err).Msg("failed to sum approved VO price changes")
		return false
	}

	approvedTotal := numericToFloat64(sumNumeric) + additionalChange
	originalValue := numericToFloat64(contract.OriginalValue)

	if originalValue <= 0 {
		return false
	}

	threshold := originalValue * (DefaultFraudThresholdPercent / 100.0)
	if approvedTotal > threshold {
		log.Warn().
			Str("contract_id", contractID.String()).
			Float64("approved_vo_total", approvedTotal).
			Float64("original_value", originalValue).
			Float64("threshold", threshold).
			Msg("VO fraud threshold exceeded (>15% of original contract value)")
		return true
	}
	return false
}

// recordAudit creates an audit trail entry for contract changes.
func (s *service) recordAudit(ctx context.Context, contractID, actor uuid.UUID, action, prevValue, newValue, details string) {
	entry := AuditEntry{
		ID:            uuid.New(),
		ContractID:    contractID,
		Action:        action,
		Actor:         actor,
		PreviousValue: prevValue,
		NewValue:      newValue,
		Details:       details,
		CreatedAt:     time.Now(),
	}
	if err := s.repo.CreateAuditEntry(ctx, entry); err != nil {
		log.Error().Err(err).Str("action", action).Msg("failed to create audit entry")
	}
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

func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func derefInt32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

func toContractResponse(c db.Contract) *ContractResponse {
	resp := &ContractResponse{
		ID:             c.ID,
		ContractNumber: c.ContractNumber,
		Title:          c.Title,
		VendorID:       c.VendorID,
		ProjectID:      c.ProjectID,
		Scope:          c.Scope,
		OriginalValue:  numericToFloat64(c.OriginalValue),
		CurrentValue:   numericToFloat64(c.CurrentValue),
		ContractType:   c.ContractType,
		StartDate:      c.StartDate.Time.Format("2006-01-02"),
		EndDate:        c.EndDate.Time.Format("2006-01-02"),
		PaymentTerms:   fromPgText(c.PaymentTerms),
		Status:         c.Status,
		CreatedBy:      c.CreatedBy,
		CreatedAt:      c.CreatedAt,
		UpdatedAt:      c.UpdatedAt,
	}

	if c.RevisedEndDate.Valid {
		s := c.RevisedEndDate.Time.Format("2006-01-02")
		resp.RevisedEndDate = &s
	}
	if c.RetentionPercentage.Valid {
		v := numericToFloat64(c.RetentionPercentage)
		resp.RetentionPercentage = &v
	}
	if c.LiquidatedDamagesRate.Valid {
		v := numericToFloat64(c.LiquidatedDamagesRate)
		resp.LiquidatedDamagesRate = &v
	}
	if c.DefectLiabilityDays.Valid {
		resp.DefectLiabilityDays = &c.DefectLiabilityDays.Int32
	}
	resp.InsuranceRequirements = fromPgText(c.InsuranceRequirements)
	if c.PerformanceBondPercentage.Valid {
		v := numericToFloat64(c.PerformanceBondPercentage)
		resp.PerformanceBondPercentage = &v
	}
	if c.AdvancePaymentBondPercentage.Valid {
		v := numericToFloat64(c.AdvancePaymentBondPercentage)
		resp.AdvancePaymentBondPercentage = &v
	}
	resp.ChangeOrderRules = fromPgText(c.ChangeOrderRules)
	resp.TerminationClause = fromPgText(c.TerminationClause)
	if c.LegalReviewerID.Valid {
		id := uuid.UUID(c.LegalReviewerID.Bytes)
		resp.LegalReviewerID = &id
	}
	return resp
}

func toMilestoneResponses(milestones []db.ContractMilestone) []MilestoneResponse {
	responses := make([]MilestoneResponse, 0, len(milestones))
	for _, m := range milestones {
		responses = append(responses, *toMilestoneResponse(m))
	}
	return responses
}

func toMilestoneResponse(m db.ContractMilestone) *MilestoneResponse {
	resp := &MilestoneResponse{
		ID:          m.ID,
		ContractID:  m.ContractID,
		Description: m.Description,
		DueDate:     m.DueDate.Time.Format("2006-01-02"),
		Deliverable: fromPgText(m.Deliverable),
		Status:      m.Status,
		CreatedAt:   m.CreatedAt,
	}
	if m.CompletedAt.Valid {
		t := m.CompletedAt.Time
		resp.CompletedAt = &t
	}
	return resp
}

func toVOResponse(vo db.VariationOrder, fraudFlag bool) *VOResponse {
	resp := &VOResponse{
		ID:              vo.ID,
		VONumber:        vo.VoNumber,
		ContractID:      vo.ContractID,
		Reason:          vo.Reason,
		ScopeChange:     vo.ScopeChange,
		QuantityChange:  numericToFloat64(vo.QuantityChange),
		PriceChange:     numericToFloat64(vo.PriceChange),
		Status:          vo.Status,
		RejectionReason: fromPgText(vo.RejectionReason),
		FraudFlag:       fraudFlag,
		CreatedBy:       vo.CreatedBy,
		CreatedAt:       vo.CreatedAt,
		UpdatedAt:       vo.UpdatedAt,
	}
	if vo.ScheduleImpactDays.Valid {
		resp.ScheduleImpactDays = vo.ScheduleImpactDays.Int32
	}
	return resp
}
