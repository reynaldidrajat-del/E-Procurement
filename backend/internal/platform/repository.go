package platform

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CreateOrganizationParams struct {
	ParentID      *uuid.UUID
	Code          string
	Name          string
	OrgType       string
	TaxIdentifier *string
	CountryCode   string
}

type UpsertIdentityProviderParams struct {
	Input         IdentityProviderInput
	DefaultRoleID *uuid.UUID
}

type Repository interface {
	GetDashboard(ctx context.Context) (*HardeningDashboardResponse, error)
	ListOrganizations(ctx context.Context) ([]OrganizationResponse, error)
	CreateOrganization(ctx context.Context, params CreateOrganizationParams) (*OrganizationResponse, error)
	ListSettings(ctx context.Context) ([]PlatformSettingResponse, error)
	UpsertSetting(ctx context.Context, actorID uuid.UUID, input PlatformSettingInput) (*PlatformSettingResponse, error)
	ListIdentityProviders(ctx context.Context) ([]IdentityProviderResponse, error)
	UpsertIdentityProvider(ctx context.Context, actorID uuid.UUID, params UpsertIdentityProviderParams) (*IdentityProviderResponse, error)
	ListSIEMEvents(ctx context.Context) ([]SIEMEventResponse, error)
	CreateSIEMEvent(ctx context.Context, input SIEMEventInput) (*SIEMEventResponse, error)
	ListRunbooks(ctx context.Context) ([]RunbookResponse, error)
	UpsertRunbook(ctx context.Context, actorID uuid.UUID, input RunbookInput) (*RunbookResponse, error)
}

type repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &repository{pool: pool}
}

func (r *repository) GetDashboard(ctx context.Context) (*HardeningDashboardResponse, error) {
	row := r.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM enterprise_organizations WHERE is_active = true),
			(SELECT COUNT(*) FROM identity_providers WHERE status = 'active'),
			(SELECT COUNT(*) FROM siem_audit_events WHERE delivery_status = 'pending'),
			(SELECT COUNT(*) FROM backup_restore_runbooks WHERE verification_status = 'verified'),
			(SELECT COUNT(*) FROM audit_hash_anchors),
			(SELECT COUNT(*) FROM platform_settings WHERE setting_scope = 'security')
	`)
	var result HardeningDashboardResponse
	if err := row.Scan(
		&result.OrganizationCount,
		&result.ActiveIdentityProviders,
		&result.PendingSIEMEvents,
		&result.VerifiedRunbooks,
		&result.AuditAnchors,
		&result.SecuritySettings,
	); err != nil {
		return nil, fmt.Errorf("scan hardening dashboard: %w", err)
	}
	return &result, nil
}

func (r *repository) ListOrganizations(ctx context.Context) ([]OrganizationResponse, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, parent_id, code, name, org_type, tax_identifier, country_code, is_active, created_at, updated_at
		FROM enterprise_organizations
		ORDER BY parent_id NULLS FIRST, code
	`)
	if err != nil {
		return nil, fmt.Errorf("list organizations: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanOrganization)
}

func (r *repository) CreateOrganization(ctx context.Context, params CreateOrganizationParams) (*OrganizationResponse, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO enterprise_organizations (parent_id, code, name, org_type, tax_identifier, country_code)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, parent_id, code, name, org_type, tax_identifier, country_code, is_active, created_at, updated_at
	`, params.ParentID, params.Code, params.Name, params.OrgType, params.TaxIdentifier, params.CountryCode)
	result, err := scanOrganization(row)
	if err != nil {
		return nil, fmt.Errorf("create organization: %w", err)
	}
	return &result, nil
}

func (r *repository) ListSettings(ctx context.Context) ([]PlatformSettingResponse, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, setting_key, setting_scope, setting_value, is_sensitive, updated_by, updated_at
		FROM platform_settings
		ORDER BY setting_scope, setting_key
	`)
	if err != nil {
		return nil, fmt.Errorf("list platform settings: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanSetting)
}

func (r *repository) UpsertSetting(ctx context.Context, actorID uuid.UUID, input PlatformSettingInput) (*PlatformSettingResponse, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO platform_settings (setting_key, setting_scope, setting_value, is_sensitive, updated_by)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (setting_key, setting_scope)
		DO UPDATE SET setting_value = EXCLUDED.setting_value,
			is_sensitive = EXCLUDED.is_sensitive,
			updated_by = EXCLUDED.updated_by,
			updated_at = NOW()
		RETURNING id, setting_key, setting_scope, setting_value, is_sensitive, updated_by, updated_at
	`, input.SettingKey, input.SettingScope, input.SettingValue, input.IsSensitive, actorID)
	result, err := scanSetting(row)
	if err != nil {
		return nil, fmt.Errorf("upsert platform setting: %w", err)
	}
	return &result, nil
}

func (r *repository) ListIdentityProviders(ctx context.Context) ([]IdentityProviderResponse, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, provider_key, display_name, protocol, issuer_url, client_id, metadata_url,
			jit_provisioning_enabled, default_role_id, status, created_by, created_at, updated_at
		FROM identity_providers
		ORDER BY display_name
	`)
	if err != nil {
		return nil, fmt.Errorf("list identity providers: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanIdentityProvider)
}

func (r *repository) UpsertIdentityProvider(ctx context.Context, actorID uuid.UUID, params UpsertIdentityProviderParams) (*IdentityProviderResponse, error) {
	input := params.Input
	row := r.pool.QueryRow(ctx, `
		INSERT INTO identity_providers (
			provider_key, display_name, protocol, issuer_url, client_id, metadata_url,
			jit_provisioning_enabled, default_role_id, status, created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (provider_key)
		DO UPDATE SET display_name = EXCLUDED.display_name,
			protocol = EXCLUDED.protocol,
			issuer_url = EXCLUDED.issuer_url,
			client_id = EXCLUDED.client_id,
			metadata_url = EXCLUDED.metadata_url,
			jit_provisioning_enabled = EXCLUDED.jit_provisioning_enabled,
			default_role_id = EXCLUDED.default_role_id,
			status = EXCLUDED.status,
			updated_at = NOW()
		RETURNING id, provider_key, display_name, protocol, issuer_url, client_id, metadata_url,
			jit_provisioning_enabled, default_role_id, status, created_by, created_at, updated_at
	`, input.ProviderKey, input.DisplayName, input.Protocol, input.IssuerURL, optionalString(input.ClientID),
		optionalString(input.MetadataURL), input.JITProvisioningEnabled, params.DefaultRoleID, input.Status, actorID)
	result, err := scanIdentityProvider(row)
	if err != nil {
		return nil, fmt.Errorf("upsert identity provider: %w", err)
	}
	return &result, nil
}

func (r *repository) ListSIEMEvents(ctx context.Context) ([]SIEMEventResponse, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, event_type, severity, source, payload, delivery_status, attempts, last_error, created_at, delivered_at
		FROM siem_audit_events
		ORDER BY created_at DESC
		LIMIT 100
	`)
	if err != nil {
		return nil, fmt.Errorf("list SIEM events: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanSIEMEvent)
}

func (r *repository) CreateSIEMEvent(ctx context.Context, input SIEMEventInput) (*SIEMEventResponse, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO siem_audit_events (event_type, severity, source, payload)
		VALUES ($1, $2, $3, $4)
		RETURNING id, event_type, severity, source, payload, delivery_status, attempts, last_error, created_at, delivered_at
	`, input.EventType, input.Severity, input.Source, input.Payload)
	result, err := scanSIEMEvent(row)
	if err != nil {
		return nil, fmt.Errorf("create SIEM event: %w", err)
	}
	return &result, nil
}

func (r *repository) ListRunbooks(ctx context.Context) ([]RunbookResponse, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, runbook_key, title, environment, rpo_minutes, rto_minutes, storage_location,
			verification_status, last_verified_at, owner_user_id, updated_at
		FROM backup_restore_runbooks
		ORDER BY environment, runbook_key
	`)
	if err != nil {
		return nil, fmt.Errorf("list runbooks: %w", err)
	}
	defer rows.Close()
	return scanRows(rows, scanRunbook)
}

func (r *repository) UpsertRunbook(ctx context.Context, actorID uuid.UUID, input RunbookInput) (*RunbookResponse, error) {
	row := r.pool.QueryRow(ctx, `
		INSERT INTO backup_restore_runbooks (
			runbook_key, title, environment, rpo_minutes, rto_minutes, storage_location,
			verification_status, owner_user_id
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (runbook_key)
		DO UPDATE SET title = EXCLUDED.title,
			environment = EXCLUDED.environment,
			rpo_minutes = EXCLUDED.rpo_minutes,
			rto_minutes = EXCLUDED.rto_minutes,
			storage_location = EXCLUDED.storage_location,
			verification_status = EXCLUDED.verification_status,
			owner_user_id = EXCLUDED.owner_user_id,
			updated_at = NOW()
		RETURNING id, runbook_key, title, environment, rpo_minutes, rto_minutes, storage_location,
			verification_status, last_verified_at, owner_user_id, updated_at
	`, input.RunbookKey, input.Title, input.Environment, input.RPOMinutes, input.RTOMinutes,
		input.StorageLocation, input.VerificationStatus, actorID)
	result, err := scanRunbook(row)
	if err != nil {
		return nil, fmt.Errorf("upsert runbook: %w", err)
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
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func scanOrganization(row rowScanner) (OrganizationResponse, error) {
	var item OrganizationResponse
	err := row.Scan(&item.ID, &item.ParentID, &item.Code, &item.Name, &item.OrgType, &item.TaxIdentifier, &item.CountryCode, &item.IsActive, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanSetting(row rowScanner) (PlatformSettingResponse, error) {
	var item PlatformSettingResponse
	err := row.Scan(&item.ID, &item.SettingKey, &item.SettingScope, &item.SettingValue, &item.IsSensitive, &item.UpdatedBy, &item.UpdatedAt)
	if item.IsSensitive {
		item.SettingValue = json.RawMessage(`{"redacted":true}`)
	}
	return item, err
}

func scanIdentityProvider(row rowScanner) (IdentityProviderResponse, error) {
	var item IdentityProviderResponse
	err := row.Scan(&item.ID, &item.ProviderKey, &item.DisplayName, &item.Protocol, &item.IssuerURL, &item.ClientID, &item.MetadataURL, &item.JITProvisioningEnabled, &item.DefaultRoleID, &item.Status, &item.CreatedBy, &item.CreatedAt, &item.UpdatedAt)
	return item, err
}

func scanSIEMEvent(row rowScanner) (SIEMEventResponse, error) {
	var item SIEMEventResponse
	err := row.Scan(&item.ID, &item.EventType, &item.Severity, &item.Source, &item.Payload, &item.DeliveryStatus, &item.Attempts, &item.LastError, &item.CreatedAt, &item.DeliveredAt)
	return item, err
}

func scanRunbook(row rowScanner) (RunbookResponse, error) {
	var item RunbookResponse
	err := row.Scan(&item.ID, &item.RunbookKey, &item.Title, &item.Environment, &item.RPOMinutes, &item.RTOMinutes, &item.StorageLocation, &item.VerificationStatus, &item.LastVerifiedAt, &item.OwnerUserID, &item.UpdatedAt)
	return item, err
}
