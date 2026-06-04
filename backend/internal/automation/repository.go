package automation

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateDomainEventParams struct {
	EventType     string
	AggregateType string
	AggregateID   uuid.UUID
	CorrelationID *uuid.UUID
	CausationID   *uuid.UUID
	Payload       json.RawMessage
}

type Repository interface {
	GetDashboard(ctx context.Context) (*AutomationDashboardResponse, error)
	ListRuleSets(ctx context.Context) ([]RuleSetResponse, error)
	UpsertRuleSet(ctx context.Context, actorID uuid.UUID, input RuleSetInput) (*RuleSetResponse, error)
	ListRules(ctx context.Context, ruleSetID *uuid.UUID) ([]RuleResponse, error)
	UpsertRule(ctx context.Context, ruleSetID uuid.UUID, input RuleInput) (*RuleResponse, error)
	ListDomainEvents(ctx context.Context) ([]DomainEventResponse, error)
	CreateDomainEvent(ctx context.Context, params CreateDomainEventParams) (*DomainEventResponse, error)
	ListSubscriptions(ctx context.Context) ([]SubscriptionResponse, error)
	UpsertSubscription(ctx context.Context, input SubscriptionInput) (*SubscriptionResponse, error)
}

type repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) GetDashboard(ctx context.Context) (*AutomationDashboardResponse, error) {
	row := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM workflow_rule_sets WHERE is_active = true),
			(SELECT COUNT(*) FROM workflow_rules WHERE is_active = true),
			(SELECT COUNT(*) FROM domain_events WHERE status = 'pending'),
			(SELECT COUNT(*) FROM domain_events WHERE status = 'failed'),
			(SELECT COUNT(*) FROM domain_event_dead_letters WHERE resolved_at IS NULL),
			(SELECT COUNT(*) FROM domain_event_subscriptions WHERE is_active = true)
	`)
	var result AutomationDashboardResponse
	if err := row.Scan(&result.ActiveRuleSets, &result.ActiveRules, &result.PendingEvents, &result.FailedEvents, &result.DeadLetterEvents, &result.ActiveSubscriptions); err != nil {
		return nil, fmt.Errorf("scan automation dashboard: %w", err)
	}
	return &result, nil
}

func (r *repository) ListRuleSets(ctx context.Context) ([]RuleSetResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, rule_set_key, name, object_type, description, is_active, created_by, created_at, updated_at
		FROM workflow_rule_sets
		ORDER BY object_type, name
	`)
	if err != nil {
		return nil, fmt.Errorf("list rule sets: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanRuleSet)
}

func (r *repository) UpsertRuleSet(ctx context.Context, actorID uuid.UUID, input RuleSetInput) (*RuleSetResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO workflow_rule_sets (rule_set_key, name, object_type, description, created_by)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (rule_set_key)
		DO UPDATE SET name = EXCLUDED.name,
			object_type = EXCLUDED.object_type,
			description = EXCLUDED.description,
			updated_at = NOW()
		RETURNING id, rule_set_key, name, object_type, description, is_active, created_by, created_at, updated_at
	`, input.RuleSetKey, input.Name, input.ObjectType, optionalString(input.Description), actorID)
	result, err := scanRuleSet(row)
	if err != nil {
		return nil, fmt.Errorf("upsert rule set: %w", err)
	}
	return &result, nil
}

func (r *repository) ListRules(ctx context.Context, ruleSetID *uuid.UUID) ([]RuleResponse, error) {
	query := `
		SELECT id, rule_set_id, priority, rule_name, condition_json, action_json, is_active, created_at, updated_at
		FROM workflow_rules
		WHERE ($1::uuid IS NULL OR rule_set_id = $1)
		ORDER BY priority, rule_name
	`
	rows, err := r.db.Query(ctx, query, ruleSetID)
	if err != nil {
		return nil, fmt.Errorf("list workflow rules: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanRule)
}

func (r *repository) UpsertRule(ctx context.Context, ruleSetID uuid.UUID, input RuleInput) (*RuleResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO workflow_rules (rule_set_id, priority, rule_name, condition_json, action_json, is_active)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (rule_set_id, rule_name)
		DO UPDATE SET priority = EXCLUDED.priority,
			condition_json = EXCLUDED.condition_json,
			action_json = EXCLUDED.action_json,
			is_active = EXCLUDED.is_active,
			updated_at = NOW()
		RETURNING id, rule_set_id, priority, rule_name, condition_json, action_json, is_active, created_at, updated_at
	`, ruleSetID, input.Priority, input.RuleName, input.ConditionJSON, input.ActionJSON, input.IsActive)
	result, err := scanRule(row)
	if err != nil {
		return nil, fmt.Errorf("upsert workflow rule: %w", err)
	}
	return &result, nil
}

func (r *repository) ListDomainEvents(ctx context.Context) ([]DomainEventResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, payload,
			status, attempts, next_attempt_at, last_error, occurred_at, processed_at
		FROM domain_events
		ORDER BY occurred_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("list domain events: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanDomainEvent)
}

func (r *repository) CreateDomainEvent(ctx context.Context, params CreateDomainEventParams) (*DomainEventResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO domain_events (event_type, aggregate_type, aggregate_id, correlation_id, causation_id, payload)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, event_type, aggregate_type, aggregate_id, correlation_id, causation_id, payload,
			status, attempts, next_attempt_at, last_error, occurred_at, processed_at
	`, params.EventType, params.AggregateType, params.AggregateID, params.CorrelationID, params.CausationID, params.Payload)
	result, err := scanDomainEvent(row)
	if err != nil {
		return nil, fmt.Errorf("create domain event: %w", err)
	}
	return &result, nil
}

func (r *repository) ListSubscriptions(ctx context.Context) ([]SubscriptionResponse, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, subscription_key, event_type, handler_name, max_attempts, retry_backoff_seconds, is_active, created_at
		FROM domain_event_subscriptions
		ORDER BY event_type, handler_name
	`)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanSubscription)
}

func (r *repository) UpsertSubscription(ctx context.Context, input SubscriptionInput) (*SubscriptionResponse, error) {
	row := r.db.QueryRow(ctx, `
		INSERT INTO domain_event_subscriptions (subscription_key, event_type, handler_name, max_attempts, retry_backoff_seconds)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (subscription_key)
		DO UPDATE SET event_type = EXCLUDED.event_type,
			handler_name = EXCLUDED.handler_name,
			max_attempts = EXCLUDED.max_attempts,
			retry_backoff_seconds = EXCLUDED.retry_backoff_seconds
		RETURNING id, subscription_key, event_type, handler_name, max_attempts, retry_backoff_seconds, is_active, created_at
	`, input.SubscriptionKey, input.EventType, input.HandlerName, input.MaxAttempts, input.RetryBackoffSeconds)
	result, err := scanSubscription(row)
	if err != nil {
		return nil, fmt.Errorf("upsert subscription: %w", err)
	}
	return &result, nil
}

type rowScanner interface {
	Scan(dest ...interface{}) error
}

func scanRows[T interface{}](rows pgx.Rows, scan func(rowScanner) (T, error)) ([]T, error) {
	items := []T{}
	for rows.Next() {
		item, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanRuleSet(row rowScanner) (RuleSetResponse, error) {
	var item RuleSetResponse
	err := row.Scan(&item.ID, &item.RuleSetKey, &item.Name, &item.ObjectType, &item.Description, &item.IsActive, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanRule(row rowScanner) (RuleResponse, error) {
	var item RuleResponse
	err := row.Scan(&item.ID, &item.RuleSetID, &item.Priority, &item.RuleName, &item.ConditionJSON, &item.ActionJSON, &item.IsActive, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanDomainEvent(row rowScanner) (DomainEventResponse, error) {
	var item DomainEventResponse
	err := row.Scan(&item.ID, &item.EventType, &item.AggregateType, &item.AggregateID, &item.CorrelationID, &item.CausationID, &item.Payload, &item.Status, &item.Attempts, &item.NextAttemptAt, &item.LastError, &item.OccurredAt, &item.ProcessedAt)
	return item, err
}

func scanSubscription(row rowScanner) (SubscriptionResponse, error) {
	var item SubscriptionResponse
	err := row.Scan(&item.ID, &item.SubscriptionKey, &item.EventType, &item.HandlerName, &item.MaxAttempts, &item.RetryBackoffSeconds, &item.IsActive, &item.CreatedAt)
	return item, err
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
