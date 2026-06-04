package sourcing

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
)

var (
	ErrSourcingEventNotFound = errors.New("sourcing event not found")
	ErrInvalidInput          = errors.New("invalid sourcing input")
	ErrConflictNotDeclared   = errors.New("evaluator conflict declaration is required")
)

type CreateEventInput struct {
	RFQID              string `json:"rfq_id" validate:"required,uuid"`
	TemplateID         string `json:"template_id,omitempty"`
	Title              string `json:"title" validate:"required,max=250"`
	OpportunitySummary string `json:"opportunity_summary,omitempty" validate:"omitempty,max=4000"`
	EventType          string `json:"event_type" validate:"required,oneof=rfq tender auction"`
	SealedBidding      bool   `json:"sealed_bidding"`
	LateBidPolicy      string `json:"late_bid_policy" validate:"required,oneof=reject allow_with_approval"`
}

type UpdateStageInput struct {
	Stage string `json:"stage" validate:"required,oneof=opportunity planning published bidding opening evaluation negotiation award approval completed cancelled"`
}

type TeamMemberInput struct {
	UserID        string `json:"user_id" validate:"required,uuid"`
	Role          string `json:"role" validate:"required,oneof=owner buyer evaluator observer approver legal finance technical"`
	CommitteeRole string `json:"committee_role,omitempty" validate:"omitempty,max=80"`
}

type CriteriaInput struct {
	CriteriaType string   `json:"criteria_type" validate:"required,oneof=technical commercial"`
	Name         string   `json:"name" validate:"required,max=160"`
	Weight       float64  `json:"weight" validate:"gte=0,lte=100"`
	PassFail     bool     `json:"pass_fail"`
	MinimumScore *float64 `json:"minimum_score,omitempty" validate:"omitempty,gte=0,lte=100"`
	SortOrder    int32    `json:"sort_order"`
}

type AssignmentInput struct {
	EvaluatorID string `json:"evaluator_id" validate:"required,uuid"`
	EvalType    string `json:"eval_type" validate:"required,oneof=technical commercial"`
}

type ConflictDeclarationInput struct {
	HasConflict bool   `json:"has_conflict"`
	Declaration string `json:"declaration" validate:"required,max=2000"`
}

type BidOpeningInput struct {
	Minutes string `json:"minutes" validate:"required,max=8000"`
}

type NegotiationRoundInput struct {
	RoundType    string `json:"round_type" validate:"required,oneof=clarification negotiation bafo"`
	Instructions string `json:"instructions" validate:"required,max=4000"`
	DueAt        string `json:"due_at,omitempty"`
}

type AwardScenarioInput struct {
	Scenario string  `json:"scenario" validate:"required,oneof=lowest_evaluated_price split_award technical_pass_fail weighted_score preferred_vendor budget_constrained"`
	Budget   float64 `json:"budget,omitempty" validate:"omitempty,gte=0"`
}

type TemplateResponse struct {
	ID                      uuid.UUID `json:"id"`
	Code                    string    `json:"code"`
	Name                    string    `json:"name"`
	ProcurementRoute        string    `json:"procurement_route"`
	Description             *string   `json:"description,omitempty"`
	DefaultTechnicalWeight  int32     `json:"default_technical_weight"`
	DefaultCommercialWeight int32     `json:"default_commercial_weight"`
	SealedBiddingDefault    bool      `json:"sealed_bidding_default"`
	CreatedAt               time.Time `json:"created_at"`
}

type EventResponse struct {
	ID                 uuid.UUID  `json:"id"`
	RFQID              uuid.UUID  `json:"rfq_id"`
	TemplateID         *uuid.UUID `json:"template_id,omitempty"`
	Title              string     `json:"title"`
	Stage              string     `json:"stage"`
	OpportunitySummary *string    `json:"opportunity_summary,omitempty"`
	EventType          string     `json:"event_type"`
	SealedBidding      bool       `json:"sealed_bidding"`
	LateBidPolicy      string     `json:"late_bid_policy"`
	Status             string     `json:"status"`
	CreatedBy          *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type TeamMemberResponse struct {
	ID              uuid.UUID `json:"id"`
	SourcingEventID uuid.UUID `json:"sourcing_event_id"`
	UserID          uuid.UUID `json:"user_id"`
	Role            string    `json:"role"`
	CommitteeRole   *string   `json:"committee_role,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

type CriteriaResponse struct {
	ID              uuid.UUID `json:"id"`
	SourcingEventID uuid.UUID `json:"sourcing_event_id"`
	CriteriaType    string    `json:"criteria_type"`
	Name            string    `json:"name"`
	Weight          float64   `json:"weight"`
	PassFail        bool      `json:"pass_fail"`
	MinimumScore    *float64  `json:"minimum_score,omitempty"`
	SortOrder       int32     `json:"sort_order"`
	CreatedAt       time.Time `json:"created_at"`
}

type AssignmentResponse struct {
	ID              uuid.UUID `json:"id"`
	SourcingEventID uuid.UUID `json:"sourcing_event_id"`
	EvaluatorID     uuid.UUID `json:"evaluator_id"`
	EvalType        string    `json:"eval_type"`
	AssignedBy      uuid.UUID `json:"assigned_by"`
	AssignedAt      time.Time `json:"assigned_at"`
}

type ConflictDeclarationResponse struct {
	ID              uuid.UUID `json:"id"`
	SourcingEventID uuid.UUID `json:"sourcing_event_id"`
	EvaluatorID     uuid.UUID `json:"evaluator_id"`
	HasConflict     bool      `json:"has_conflict"`
	Declaration     string    `json:"declaration"`
	DeclaredAt      time.Time `json:"declared_at"`
}

type BidOpeningResponse struct {
	ID              uuid.UUID `json:"id"`
	SourcingEventID uuid.UUID `json:"sourcing_event_id"`
	OpenedBy        uuid.UUID `json:"opened_by"`
	OpenedAt        time.Time `json:"opened_at"`
	Minutes         string    `json:"minutes"`
	BidCount        int32     `json:"bid_count"`
	AuditHash       string    `json:"audit_hash"`
}

type NegotiationRoundResponse struct {
	ID              uuid.UUID  `json:"id"`
	SourcingEventID uuid.UUID  `json:"sourcing_event_id"`
	RoundNumber     int32      `json:"round_number"`
	RoundType       string     `json:"round_type"`
	Status          string     `json:"status"`
	Instructions    string     `json:"instructions"`
	DueAt           *time.Time `json:"due_at,omitempty"`
	CreatedBy       *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type AwardRecommendationResponse struct {
	ID                  uuid.UUID              `json:"id"`
	SourcingEventID     uuid.UUID              `json:"sourcing_event_id"`
	Scenario            string                 `json:"scenario"`
	RecommendedVendorID *uuid.UUID             `json:"recommended_vendor_id,omitempty"`
	Recommendation      map[string]interface{} `json:"recommendation"`
	Status              string                 `json:"status"`
	CreatedBy           *uuid.UUID             `json:"created_by,omitempty"`
	CreatedAt           time.Time              `json:"created_at"`
}

type DashboardResponse struct {
	EventsByStage         map[string]int `json:"events_by_stage"`
	OpenNegotiationRounds int            `json:"open_negotiation_rounds"`
	PendingAwards         int            `json:"pending_awards"`
}

type Service interface {
	ListTemplates(ctx context.Context) ([]TemplateResponse, error)
	CreateEvent(ctx context.Context, userID uuid.UUID, input CreateEventInput) (*EventResponse, error)
	ListEvents(ctx context.Context, stage string) ([]EventResponse, error)
	UpdateStage(ctx context.Context, eventID uuid.UUID, input UpdateStageInput) (*EventResponse, error)
	AddTeamMember(ctx context.Context, eventID uuid.UUID, input TeamMemberInput) (*TeamMemberResponse, error)
	ListTeamMembers(ctx context.Context, eventID uuid.UUID) ([]TeamMemberResponse, error)
	AddCriteria(ctx context.Context, eventID uuid.UUID, input CriteriaInput) (*CriteriaResponse, error)
	ListCriteria(ctx context.Context, eventID uuid.UUID) ([]CriteriaResponse, error)
	AssignEvaluator(ctx context.Context, eventID uuid.UUID, assignedBy uuid.UUID, input AssignmentInput) (*AssignmentResponse, error)
	DeclareConflict(ctx context.Context, eventID uuid.UUID, evaluatorID uuid.UUID, input ConflictDeclarationInput) (*ConflictDeclarationResponse, error)
	OpenBids(ctx context.Context, eventID uuid.UUID, openedBy uuid.UUID, input BidOpeningInput) (*BidOpeningResponse, error)
	CreateNegotiationRound(ctx context.Context, eventID uuid.UUID, userID uuid.UUID, input NegotiationRoundInput) (*NegotiationRoundResponse, error)
	ComputeAwardScenario(ctx context.Context, eventID uuid.UUID, userID uuid.UUID, input AwardScenarioInput) (*AwardRecommendationResponse, error)
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) ListTemplates(ctx context.Context) ([]TemplateResponse, error) {
	rows, err := s.repo.ListTemplates(ctx)
	if err != nil {
		return nil, err
	}
	return mapTemplates(rows), nil
}

func (s *service) CreateEvent(ctx context.Context, userID uuid.UUID, input CreateEventInput) (*EventResponse, error) {
	rfqID, err := uuid.Parse(input.RFQID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	var templateID *uuid.UUID
	if input.TemplateID != "" {
		id, err := uuid.Parse(input.TemplateID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		templateID = &id
	}
	record, err := s.repo.CreateEvent(ctx, eventRecord{
		RFQID: rfqID, TemplateID: templateID, Title: input.Title, Stage: "opportunity",
		OpportunitySummary: emptyToNil(input.OpportunitySummary), EventType: input.EventType,
		SealedBidding: input.SealedBidding, LateBidPolicy: input.LateBidPolicy, Status: "draft", CreatedBy: &userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating sourcing event: %w", err)
	}
	return toEventResponse(*record), nil
}

func (s *service) ListEvents(ctx context.Context, stage string) ([]EventResponse, error) {
	rows, err := s.repo.ListEvents(ctx, stage)
	if err != nil {
		return nil, err
	}
	responses := make([]EventResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toEventResponse(row))
	}
	return responses, nil
}

func (s *service) UpdateStage(ctx context.Context, eventID uuid.UUID, input UpdateStageInput) (*EventResponse, error) {
	record, err := s.repo.UpdateStage(ctx, eventID, input.Stage)
	if err != nil {
		return nil, ErrSourcingEventNotFound
	}
	return toEventResponse(*record), nil
}

func (s *service) AddTeamMember(ctx context.Context, eventID uuid.UUID, input TeamMemberInput) (*TeamMemberResponse, error) {
	userID, err := uuid.Parse(input.UserID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	record, err := s.repo.AddTeamMember(ctx, teamMemberRecord{SourcingEventID: eventID, UserID: userID, Role: input.Role, CommitteeRole: emptyToNil(input.CommitteeRole)})
	if err != nil {
		return nil, fmt.Errorf("adding team member: %w", err)
	}
	return toTeamMemberResponse(*record), nil
}

func (s *service) ListTeamMembers(ctx context.Context, eventID uuid.UUID) ([]TeamMemberResponse, error) {
	rows, err := s.repo.ListTeamMembers(ctx, eventID)
	if err != nil {
		return nil, err
	}
	responses := make([]TeamMemberResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toTeamMemberResponse(row))
	}
	return responses, nil
}

func (s *service) AddCriteria(ctx context.Context, eventID uuid.UUID, input CriteriaInput) (*CriteriaResponse, error) {
	record, err := s.repo.AddCriteria(ctx, criteriaRecord{
		SourcingEventID: eventID, CriteriaType: input.CriteriaType, Name: input.Name, Weight: input.Weight,
		PassFail: input.PassFail, MinimumScore: input.MinimumScore, SortOrder: input.SortOrder,
	})
	if err != nil {
		return nil, fmt.Errorf("adding criteria: %w", err)
	}
	return toCriteriaResponse(*record), nil
}

func (s *service) ListCriteria(ctx context.Context, eventID uuid.UUID) ([]CriteriaResponse, error) {
	rows, err := s.repo.ListCriteria(ctx, eventID)
	if err != nil {
		return nil, err
	}
	responses := make([]CriteriaResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toCriteriaResponse(row))
	}
	return responses, nil
}

func (s *service) AssignEvaluator(ctx context.Context, eventID uuid.UUID, assignedBy uuid.UUID, input AssignmentInput) (*AssignmentResponse, error) {
	evaluatorID, err := uuid.Parse(input.EvaluatorID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	record, err := s.repo.AssignEvaluator(ctx, assignmentRecord{SourcingEventID: eventID, EvaluatorID: evaluatorID, EvalType: input.EvalType, AssignedBy: assignedBy})
	if err != nil {
		return nil, fmt.Errorf("assigning evaluator: %w", err)
	}
	return toAssignmentResponse(*record), nil
}

func (s *service) DeclareConflict(ctx context.Context, eventID uuid.UUID, evaluatorID uuid.UUID, input ConflictDeclarationInput) (*ConflictDeclarationResponse, error) {
	record, err := s.repo.DeclareConflict(ctx, conflictRecord{SourcingEventID: eventID, EvaluatorID: evaluatorID, HasConflict: input.HasConflict, Declaration: input.Declaration})
	if err != nil {
		return nil, fmt.Errorf("declaring conflict: %w", err)
	}
	return toConflictResponse(*record), nil
}

func (s *service) OpenBids(ctx context.Context, eventID uuid.UUID, openedBy uuid.UUID, input BidOpeningInput) (*BidOpeningResponse, error) {
	event, err := s.repo.GetEvent(ctx, eventID)
	if err != nil {
		return nil, ErrSourcingEventNotFound
	}
	count, err := s.repo.CountSubmittedBids(ctx, event.RFQID)
	if err != nil {
		return nil, fmt.Errorf("counting submitted bids: %w", err)
	}
	auditHash := hashOpening(eventID, openedBy, count, input.Minutes)
	record, err := s.repo.OpenBids(ctx, bidOpeningRecord{SourcingEventID: eventID, OpenedBy: openedBy, Minutes: input.Minutes, BidCount: count, AuditHash: auditHash})
	if err != nil {
		return nil, fmt.Errorf("opening bids: %w", err)
	}
	_, _ = s.repo.UpdateStage(ctx, eventID, "opening")
	return toBidOpeningResponse(*record), nil
}

func (s *service) CreateNegotiationRound(ctx context.Context, eventID uuid.UUID, userID uuid.UUID, input NegotiationRoundInput) (*NegotiationRoundResponse, error) {
	dueAt, err := parseOptionalTime(input.DueAt)
	if err != nil {
		return nil, ErrInvalidInput
	}
	nextRound, err := s.repo.NextRoundNumber(ctx, eventID)
	if err != nil {
		return nil, err
	}
	record, err := s.repo.CreateNegotiationRound(ctx, negotiationRoundRecord{SourcingEventID: eventID, RoundNumber: nextRound, RoundType: input.RoundType, Status: "open", Instructions: input.Instructions, DueAt: dueAt, CreatedBy: &userID})
	if err != nil {
		return nil, fmt.Errorf("creating negotiation round: %w", err)
	}
	_, _ = s.repo.UpdateStage(ctx, eventID, "negotiation")
	return toNegotiationRoundResponse(*record), nil
}

func (s *service) ComputeAwardScenario(ctx context.Context, eventID uuid.UUID, userID uuid.UUID, input AwardScenarioInput) (*AwardRecommendationResponse, error) {
	event, err := s.repo.GetEvent(ctx, eventID)
	if err != nil {
		return nil, ErrSourcingEventNotFound
	}
	bids, err := s.repo.ListSubmittedBids(ctx, event.RFQID)
	if err != nil {
		return nil, fmt.Errorf("listing bids: %w", err)
	}
	if len(bids) == 0 {
		return nil, ErrInvalidInput
	}
	recommendation, vendorID := computeScenario(input, bids)
	record, err := s.repo.CreateAwardRecommendation(ctx, awardRecommendationRecord{SourcingEventID: eventID, Scenario: input.Scenario, RecommendedVendorID: vendorID, Recommendation: recommendation, Status: "draft", CreatedBy: &userID})
	if err != nil {
		return nil, fmt.Errorf("creating award recommendation: %w", err)
	}
	_, _ = s.repo.UpdateStage(ctx, eventID, "award")
	return toAwardRecommendationResponse(*record), nil
}

func (s *service) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	stages, err := s.repo.CountEventsByStage(ctx)
	if err != nil {
		return nil, err
	}
	rounds, err := s.repo.CountOpenNegotiationRounds(ctx)
	if err != nil {
		return nil, err
	}
	awards, err := s.repo.CountPendingAwards(ctx)
	if err != nil {
		return nil, err
	}
	return &DashboardResponse{EventsByStage: stages, OpenNegotiationRounds: rounds, PendingAwards: awards}, nil
}

func computeScenario(input AwardScenarioInput, bids []bidSummary) (map[string]interface{}, *uuid.UUID) {
	sort.Slice(bids, func(i, j int) bool {
		if bids[i].TotalPrice == nil {
			return false
		}
		if bids[j].TotalPrice == nil {
			return true
		}
		return *bids[i].TotalPrice < *bids[j].TotalPrice
	})
	selected := bids[0]
	if input.Scenario == "budget_constrained" && input.Budget > 0 {
		for _, bid := range bids {
			if bid.TotalPrice != nil && *bid.TotalPrice <= input.Budget {
				selected = bid
				break
			}
		}
	}
	return map[string]interface{}{
		"scenario":              input.Scenario,
		"basis":                 "current submitted bid commercial values",
		"recommended_vendor_id": selected.VendorID.String(),
		"recommended_bid_id":    selected.BidID.String(),
		"total_price":           selected.TotalPrice,
		"bid_count":             len(bids),
		"budget":                input.Budget,
	}, &selected.VendorID
}

func hashOpening(eventID uuid.UUID, openedBy uuid.UUID, bidCount int32, minutes string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%s:%d:%s", eventID, openedBy, bidCount, minutes)))
	return hex.EncodeToString(sum[:])
}

func parseOptionalTime(value string) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}

func emptyToNil(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func mapFromJSON(raw []byte) map[string]interface{} {
	if len(raw) == 0 {
		return map[string]interface{}{}
	}
	var value map[string]interface{}
	if err := json.Unmarshal(raw, &value); err != nil || value == nil {
		return map[string]interface{}{}
	}
	return value
}
