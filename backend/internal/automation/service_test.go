package automation

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestCreateDomainEventRejectsInvalidPayload(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.CreateDomainEvent(context.Background(), DomainEventInput{
		EventType:     "procurement.changed",
		AggregateType: "purchase_request",
		AggregateID:   uuid.New().String(),
		Payload:       json.RawMessage(`{"broken"`),
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestUpsertRulePreservesJSONContracts(t *testing.T) {
	ruleSetID := uuid.New()
	svc := NewService(&mockRepository{})

	result, err := svc.UpsertRule(context.Background(), RuleInput{
		RuleSetID:     ruleSetID.String(),
		Priority:      10,
		RuleName:      "High value",
		ConditionJSON: json.RawMessage(`{"amount_gte":100}`),
		ActionJSON:    json.RawMessage(`{"route_to_role":"manager"}`),
		IsActive:      true,
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.RuleSetID != ruleSetID {
		t.Fatalf("expected rule set ID to be preserved")
	}
}

type mockRepository struct{}

func (m *mockRepository) GetDashboard(ctx context.Context) (*AutomationDashboardResponse, error) {
	return &AutomationDashboardResponse{}, nil
}

func (m *mockRepository) ListRuleSets(ctx context.Context) ([]RuleSetResponse, error) {
	return []RuleSetResponse{}, nil
}

func (m *mockRepository) UpsertRuleSet(ctx context.Context, actorID uuid.UUID, input RuleSetInput) (*RuleSetResponse, error) {
	return &RuleSetResponse{ID: uuid.New(), RuleSetKey: input.RuleSetKey}, nil
}

func (m *mockRepository) ListRules(ctx context.Context, ruleSetID *uuid.UUID) ([]RuleResponse, error) {
	return []RuleResponse{}, nil
}

func (m *mockRepository) UpsertRule(ctx context.Context, ruleSetID uuid.UUID, input RuleInput) (*RuleResponse, error) {
	now := time.Now()
	return &RuleResponse{
		ID:            uuid.New(),
		RuleSetID:     ruleSetID,
		Priority:      input.Priority,
		RuleName:      input.RuleName,
		ConditionJSON: input.ConditionJSON,
		ActionJSON:    input.ActionJSON,
		IsActive:      input.IsActive,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}

func (m *mockRepository) ListDomainEvents(ctx context.Context) ([]DomainEventResponse, error) {
	return []DomainEventResponse{}, nil
}

func (m *mockRepository) CreateDomainEvent(ctx context.Context, params CreateDomainEventParams) (*DomainEventResponse, error) {
	return &DomainEventResponse{ID: uuid.New(), EventType: params.EventType, Payload: params.Payload}, nil
}

func (m *mockRepository) ListSubscriptions(ctx context.Context) ([]SubscriptionResponse, error) {
	return []SubscriptionResponse{}, nil
}

func (m *mockRepository) UpsertSubscription(ctx context.Context, input SubscriptionInput) (*SubscriptionResponse, error) {
	return &SubscriptionResponse{ID: uuid.New(), SubscriptionKey: input.SubscriptionKey}, nil
}
