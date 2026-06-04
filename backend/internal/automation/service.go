package automation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidInput = errors.New("invalid automation input")

type RuleSetInput struct {
	RuleSetKey  string `json:"rule_set_key" validate:"required,max=100"`
	Name        string `json:"name" validate:"required,max=180"`
	ObjectType  string `json:"object_type" validate:"required,max=80"`
	Description string `json:"description,omitempty" validate:"omitempty,max=4000"`
}

type RuleInput struct {
	RuleSetID     string          `json:"rule_set_id" validate:"required,uuid"`
	Priority      int32           `json:"priority" validate:"gte=0"`
	RuleName      string          `json:"rule_name" validate:"required,max=180"`
	ConditionJSON json.RawMessage `json:"condition_json" validate:"required"`
	ActionJSON    json.RawMessage `json:"action_json" validate:"required"`
	IsActive      bool            `json:"is_active"`
}

type DomainEventInput struct {
	EventType     string          `json:"event_type" validate:"required,max=120"`
	AggregateType string          `json:"aggregate_type" validate:"required,max=80"`
	AggregateID   string          `json:"aggregate_id" validate:"required,uuid"`
	CorrelationID string          `json:"correlation_id,omitempty" validate:"omitempty,uuid"`
	CausationID   string          `json:"causation_id,omitempty" validate:"omitempty,uuid"`
	Payload       json.RawMessage `json:"payload" validate:"required"`
}

type SubscriptionInput struct {
	SubscriptionKey     string `json:"subscription_key" validate:"required,max=120"`
	EventType           string `json:"event_type" validate:"required,max=120"`
	HandlerName         string `json:"handler_name" validate:"required,max=120"`
	MaxAttempts         int32  `json:"max_attempts" validate:"gte=1"`
	RetryBackoffSeconds int32  `json:"retry_backoff_seconds" validate:"gte=0"`
}

type RuleSetResponse struct {
	ID          uuid.UUID  `json:"id"`
	RuleSetKey  string     `json:"rule_set_key"`
	Name        string     `json:"name"`
	ObjectType  string     `json:"object_type"`
	Description *string    `json:"description,omitempty"`
	IsActive    bool       `json:"is_active"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type RuleResponse struct {
	ID            uuid.UUID       `json:"id"`
	RuleSetID     uuid.UUID       `json:"rule_set_id"`
	Priority      int32           `json:"priority"`
	RuleName      string          `json:"rule_name"`
	ConditionJSON json.RawMessage `json:"condition_json"`
	ActionJSON    json.RawMessage `json:"action_json"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type DomainEventResponse struct {
	ID            uuid.UUID       `json:"id"`
	EventType     string          `json:"event_type"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   uuid.UUID       `json:"aggregate_id"`
	CorrelationID *uuid.UUID      `json:"correlation_id,omitempty"`
	CausationID   *uuid.UUID      `json:"causation_id,omitempty"`
	Payload       json.RawMessage `json:"payload"`
	Status        string          `json:"status"`
	Attempts      int32           `json:"attempts"`
	NextAttemptAt time.Time       `json:"next_attempt_at"`
	LastError     *string         `json:"last_error,omitempty"`
	OccurredAt    time.Time       `json:"occurred_at"`
	ProcessedAt   *time.Time      `json:"processed_at,omitempty"`
}

type SubscriptionResponse struct {
	ID                  uuid.UUID `json:"id"`
	SubscriptionKey     string    `json:"subscription_key"`
	EventType           string    `json:"event_type"`
	HandlerName         string    `json:"handler_name"`
	MaxAttempts         int32     `json:"max_attempts"`
	RetryBackoffSeconds int32     `json:"retry_backoff_seconds"`
	IsActive            bool      `json:"is_active"`
	CreatedAt           time.Time `json:"created_at"`
}

type AutomationDashboardResponse struct {
	ActiveRuleSets      int64 `json:"active_rule_sets"`
	ActiveRules         int64 `json:"active_rules"`
	PendingEvents       int64 `json:"pending_events"`
	FailedEvents        int64 `json:"failed_events"`
	DeadLetterEvents    int64 `json:"dead_letter_events"`
	ActiveSubscriptions int64 `json:"active_subscriptions"`
}

type Service interface {
	GetDashboard(ctx context.Context) (*AutomationDashboardResponse, error)
	ListRuleSets(ctx context.Context) ([]RuleSetResponse, error)
	UpsertRuleSet(ctx context.Context, actorID uuid.UUID, input RuleSetInput) (*RuleSetResponse, error)
	ListRules(ctx context.Context, ruleSetID *uuid.UUID) ([]RuleResponse, error)
	UpsertRule(ctx context.Context, input RuleInput) (*RuleResponse, error)
	ListDomainEvents(ctx context.Context) ([]DomainEventResponse, error)
	CreateDomainEvent(ctx context.Context, input DomainEventInput) (*DomainEventResponse, error)
	ListSubscriptions(ctx context.Context) ([]SubscriptionResponse, error)
	UpsertSubscription(ctx context.Context, input SubscriptionInput) (*SubscriptionResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetDashboard(ctx context.Context) (*AutomationDashboardResponse, error) {
	return s.repo.GetDashboard(ctx)
}

func (s *service) ListRuleSets(ctx context.Context) ([]RuleSetResponse, error) {
	return s.repo.ListRuleSets(ctx)
}

func (s *service) UpsertRuleSet(ctx context.Context, actorID uuid.UUID, input RuleSetInput) (*RuleSetResponse, error) {
	return s.repo.UpsertRuleSet(ctx, actorID, input)
}

func (s *service) ListRules(ctx context.Context, ruleSetID *uuid.UUID) ([]RuleResponse, error) {
	return s.repo.ListRules(ctx, ruleSetID)
}

func (s *service) UpsertRule(ctx context.Context, input RuleInput) (*RuleResponse, error) {
	ruleSetID, err := uuid.Parse(input.RuleSetID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid rule_set_id", ErrInvalidInput)
	}
	if !json.Valid(input.ConditionJSON) || !json.Valid(input.ActionJSON) {
		return nil, fmt.Errorf("%w: rule JSON must be valid", ErrInvalidInput)
	}
	return s.repo.UpsertRule(ctx, ruleSetID, input)
}

func (s *service) ListDomainEvents(ctx context.Context) ([]DomainEventResponse, error) {
	return s.repo.ListDomainEvents(ctx)
}

func (s *service) CreateDomainEvent(ctx context.Context, input DomainEventInput) (*DomainEventResponse, error) {
	aggregateID, err := uuid.Parse(input.AggregateID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid aggregate_id", ErrInvalidInput)
	}
	correlationID, err := parseOptionalUUID(input.CorrelationID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid correlation_id", ErrInvalidInput)
	}
	causationID, err := parseOptionalUUID(input.CausationID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid causation_id", ErrInvalidInput)
	}
	if !json.Valid(input.Payload) {
		return nil, fmt.Errorf("%w: payload must be valid JSON", ErrInvalidInput)
	}
	return s.repo.CreateDomainEvent(ctx, CreateDomainEventParams{
		EventType:     input.EventType,
		AggregateType: input.AggregateType,
		AggregateID:   aggregateID,
		CorrelationID: correlationID,
		CausationID:   causationID,
		Payload:       input.Payload,
	})
}

func (s *service) ListSubscriptions(ctx context.Context) ([]SubscriptionResponse, error) {
	return s.repo.ListSubscriptions(ctx)
}

func (s *service) UpsertSubscription(ctx context.Context, input SubscriptionInput) (*SubscriptionResponse, error) {
	return s.repo.UpsertSubscription(ctx, input)
}

func parseOptionalUUID(value string) (*uuid.UUID, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := uuid.Parse(value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
