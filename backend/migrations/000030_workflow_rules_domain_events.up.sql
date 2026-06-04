-- Migration 030: Workflow rules and domain event backbone

CREATE TABLE workflow_rule_sets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rule_set_key VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(180) NOT NULL,
    object_type VARCHAR(80) NOT NULL,
    description TEXT,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE workflow_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rule_set_id UUID NOT NULL REFERENCES workflow_rule_sets(id) ON DELETE CASCADE,
    priority INT NOT NULL DEFAULT 100,
    rule_name VARCHAR(180) NOT NULL,
    condition_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    action_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(rule_set_id, rule_name)
);

CREATE TABLE domain_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type VARCHAR(120) NOT NULL,
    aggregate_type VARCHAR(80) NOT NULL,
    aggregate_id UUID NOT NULL,
    correlation_id UUID,
    causation_id UUID,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'processing', 'processed', 'failed', 'dead_letter')),
    attempts INT NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_error TEXT,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processed_at TIMESTAMPTZ
);

CREATE TABLE domain_event_subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    subscription_key VARCHAR(120) NOT NULL UNIQUE,
    event_type VARCHAR(120) NOT NULL,
    handler_name VARCHAR(120) NOT NULL,
    max_attempts INT NOT NULL DEFAULT 5 CHECK (max_attempts > 0),
    retry_backoff_seconds INT NOT NULL DEFAULT 300 CHECK (retry_backoff_seconds >= 0),
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE domain_event_attempts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_event_id UUID NOT NULL REFERENCES domain_events(id) ON DELETE CASCADE,
    subscription_id UUID REFERENCES domain_event_subscriptions(id) ON DELETE SET NULL,
    attempt_number INT NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('processing', 'processed', 'failed')),
    error_message TEXT,
    started_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);

CREATE TABLE domain_event_dead_letters (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    domain_event_id UUID NOT NULL REFERENCES domain_events(id) ON DELETE CASCADE,
    reason TEXT NOT NULL,
    payload_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    resolved_at TIMESTAMPTZ,
    resolved_by UUID REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_workflow_rule_sets_object ON workflow_rule_sets(object_type, is_active);
CREATE INDEX idx_workflow_rules_set_priority ON workflow_rules(rule_set_id, is_active, priority);
CREATE INDEX idx_domain_events_status_next ON domain_events(status, next_attempt_at);
CREATE INDEX idx_domain_events_aggregate ON domain_events(aggregate_type, aggregate_id);
CREATE INDEX idx_domain_events_type ON domain_events(event_type, occurred_at);
CREATE INDEX idx_domain_event_subscriptions_type ON domain_event_subscriptions(event_type, is_active);
CREATE INDEX idx_domain_event_attempts_event ON domain_event_attempts(domain_event_id, attempt_number);
CREATE INDEX idx_domain_event_dead_letters_event ON domain_event_dead_letters(domain_event_id);

INSERT INTO workflow_rule_sets (rule_set_key, name, object_type, description)
VALUES
    ('approval-routing-default', 'Default Approval Routing', 'approval_request', 'Configurable routing rules by object, value, risk, project, category, and vendor.'),
    ('integrity-screening-default', 'Default Integrity Screening', 'procurement_event', 'Configurable integrity rules for SoD, conflicts, single-bid events, overrides, and suspicious supplier concentration.')
ON CONFLICT (rule_set_key) DO NOTHING;

INSERT INTO workflow_rules (rule_set_id, priority, rule_name, condition_json, action_json)
SELECT id, 10, 'High value procurement requires manager approval',
    '{"estimated_value_gte": 100000000}'::jsonb,
    '{"route_to_role": "procurement_manager", "sla_hours": 24}'::jsonb
FROM workflow_rule_sets
WHERE rule_set_key = 'approval-routing-default'
ON CONFLICT (rule_set_id, rule_name) DO NOTHING;

INSERT INTO domain_event_subscriptions (subscription_key, event_type, handler_name)
VALUES
    ('notification-procurement-submitted', 'procurement.submitted', 'notification.dispatch'),
    ('fraud-award-created', 'award.created', 'fraud.screening'),
    ('analytics-refresh-procurement', 'procurement.changed', 'analytics.refresh')
ON CONFLICT (subscription_key) DO NOTHING;
