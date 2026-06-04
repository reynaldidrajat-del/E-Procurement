-- Migration 029: Enterprise platform hardening

CREATE TABLE enterprise_organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    parent_id UUID REFERENCES enterprise_organizations(id) ON DELETE SET NULL,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    org_type VARCHAR(40) NOT NULL CHECK (org_type IN ('holding', 'company', 'business_unit', 'project_office', 'department')),
    tax_identifier VARCHAR(80),
    country_code CHAR(2) NOT NULL DEFAULT 'ID',
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE user_organization_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    organization_id UUID NOT NULL REFERENCES enterprise_organizations(id) ON DELETE CASCADE,
    assignment_type VARCHAR(40) NOT NULL DEFAULT 'member' CHECK (assignment_type IN ('member', 'manager', 'approver', 'auditor')),
    starts_on DATE NOT NULL DEFAULT CURRENT_DATE,
    ends_on DATE,
    is_primary BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT user_org_assignment_date_order CHECK (ends_on IS NULL OR ends_on >= starts_on),
    UNIQUE(user_id, organization_id, assignment_type)
);

CREATE TABLE platform_settings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    setting_key VARCHAR(120) NOT NULL,
    setting_scope VARCHAR(40) NOT NULL CHECK (setting_scope IN ('global', 'security', 'integration', 'notification', 'analytics')),
    setting_value JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_sensitive BOOLEAN NOT NULL DEFAULT false,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(setting_key, setting_scope)
);

CREATE TABLE identity_providers (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider_key VARCHAR(80) NOT NULL UNIQUE,
    display_name VARCHAR(160) NOT NULL,
    protocol VARCHAR(20) NOT NULL CHECK (protocol IN ('oidc', 'saml')),
    issuer_url TEXT NOT NULL,
    client_id VARCHAR(255),
    metadata_url TEXT,
    jit_provisioning_enabled BOOLEAN NOT NULL DEFAULT false,
    default_role_id UUID REFERENCES roles(id) ON DELETE SET NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active', 'disabled')),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE siem_audit_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_type VARCHAR(100) NOT NULL,
    severity VARCHAR(20) NOT NULL CHECK (severity IN ('info', 'warning', 'critical')),
    source VARCHAR(80) NOT NULL,
    payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    delivery_status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (delivery_status IN ('pending', 'sent', 'failed')),
    attempts INT NOT NULL DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    delivered_at TIMESTAMPTZ
);

CREATE TABLE audit_hash_anchors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    anchor_scope VARCHAR(80) NOT NULL,
    anchor_date DATE NOT NULL,
    previous_anchor_hash VARCHAR(128),
    anchor_hash VARCHAR(128) NOT NULL,
    entry_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(anchor_scope, anchor_date)
);

CREATE TABLE backup_restore_runbooks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    runbook_key VARCHAR(100) NOT NULL UNIQUE,
    title VARCHAR(200) NOT NULL,
    environment VARCHAR(40) NOT NULL CHECK (environment IN ('development', 'staging', 'production')),
    rpo_minutes INT NOT NULL CHECK (rpo_minutes >= 0),
    rto_minutes INT NOT NULL CHECK (rto_minutes >= 0),
    storage_location TEXT NOT NULL,
    verification_status VARCHAR(30) NOT NULL DEFAULT 'not_verified'
        CHECK (verification_status IN ('not_verified', 'scheduled', 'verified', 'failed')),
    last_verified_at TIMESTAMPTZ,
    owner_user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE disaster_recovery_exercises (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    runbook_id UUID NOT NULL REFERENCES backup_restore_runbooks(id) ON DELETE CASCADE,
    exercise_date DATE NOT NULL,
    outcome VARCHAR(30) NOT NULL CHECK (outcome IN ('planned', 'passed', 'failed', 'partial')),
    notes TEXT,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_enterprise_organizations_parent ON enterprise_organizations(parent_id);
CREATE INDEX idx_user_org_assignments_user ON user_organization_assignments(user_id);
CREATE INDEX idx_user_org_assignments_org ON user_organization_assignments(organization_id);
CREATE INDEX idx_platform_settings_scope ON platform_settings(setting_scope);
CREATE INDEX idx_identity_providers_status ON identity_providers(status);
CREATE INDEX idx_siem_audit_events_status ON siem_audit_events(delivery_status, created_at);
CREATE INDEX idx_audit_hash_anchors_date ON audit_hash_anchors(anchor_date);
CREATE INDEX idx_backup_restore_runbooks_environment ON backup_restore_runbooks(environment);
CREATE INDEX idx_disaster_recovery_exercises_runbook ON disaster_recovery_exercises(runbook_id, exercise_date);

INSERT INTO enterprise_organizations (code, name, org_type, country_code)
VALUES ('DEFAULT', 'Default Enterprise', 'holding', 'ID')
ON CONFLICT (code) DO NOTHING;

INSERT INTO platform_settings (setting_key, setting_scope, setting_value)
VALUES
    ('rate_limit.general', 'security', '{"requests_per_minute": 100}'::jsonb),
    ('session.mfa_required_for_admins', 'security', '{"enabled": false}'::jsonb),
    ('siem.delivery', 'integration', '{"provider": "manual", "enabled": false}'::jsonb),
    ('backup.policy', 'global', '{"frequency": "daily", "retention_days": 30}'::jsonb)
ON CONFLICT (setting_key, setting_scope) DO NOTHING;

INSERT INTO backup_restore_runbooks (
    runbook_key, title, environment, rpo_minutes, rto_minutes, storage_location, verification_status
)
VALUES (
    'postgres-primary-restore',
    'PostgreSQL primary restore',
    'production',
    60,
    240,
    'documented in operations backup storage',
    'not_verified'
)
ON CONFLICT (runbook_key) DO NOTHING;
