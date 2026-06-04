package platform

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput = errors.New("invalid platform input")
	ErrNotFound     = errors.New("platform record not found")
)

type OrganizationInput struct {
	ParentID      string `json:"parent_id,omitempty" validate:"omitempty,uuid"`
	Code          string `json:"code" validate:"required,max=50"`
	Name          string `json:"name" validate:"required,max=255"`
	OrgType       string `json:"org_type" validate:"required,oneof=holding company business_unit project_office department"`
	TaxIdentifier string `json:"tax_identifier,omitempty" validate:"omitempty,max=80"`
	CountryCode   string `json:"country_code" validate:"required,len=2"`
}

type PlatformSettingInput struct {
	SettingKey   string          `json:"setting_key" validate:"required,max=120"`
	SettingScope string          `json:"setting_scope" validate:"required,oneof=global security integration notification analytics"`
	SettingValue json.RawMessage `json:"setting_value" validate:"required"`
	IsSensitive  bool            `json:"is_sensitive"`
}

type IdentityProviderInput struct {
	ProviderKey            string `json:"provider_key" validate:"required,max=80"`
	DisplayName            string `json:"display_name" validate:"required,max=160"`
	Protocol               string `json:"protocol" validate:"required,oneof=oidc saml"`
	IssuerURL              string `json:"issuer_url" validate:"required,url"`
	ClientID               string `json:"client_id,omitempty" validate:"omitempty,max=255"`
	MetadataURL            string `json:"metadata_url,omitempty" validate:"omitempty,url"`
	JITProvisioningEnabled bool   `json:"jit_provisioning_enabled"`
	DefaultRoleID          string `json:"default_role_id,omitempty" validate:"omitempty,uuid"`
	Status                 string `json:"status" validate:"required,oneof=draft active disabled"`
}

type SIEMEventInput struct {
	EventType string          `json:"event_type" validate:"required,max=100"`
	Severity  string          `json:"severity" validate:"required,oneof=info warning critical"`
	Source    string          `json:"source" validate:"required,max=80"`
	Payload   json.RawMessage `json:"payload" validate:"required"`
}

type RunbookInput struct {
	RunbookKey         string `json:"runbook_key" validate:"required,max=100"`
	Title              string `json:"title" validate:"required,max=200"`
	Environment        string `json:"environment" validate:"required,oneof=development staging production"`
	RPOMinutes         int32  `json:"rpo_minutes" validate:"gte=0"`
	RTOMinutes         int32  `json:"rto_minutes" validate:"gte=0"`
	StorageLocation    string `json:"storage_location" validate:"required,max=2000"`
	VerificationStatus string `json:"verification_status" validate:"required,oneof=not_verified scheduled verified failed"`
}

type OrganizationResponse struct {
	ID            uuid.UUID  `json:"id"`
	ParentID      *uuid.UUID `json:"parent_id,omitempty"`
	Code          string     `json:"code"`
	Name          string     `json:"name"`
	OrgType       string     `json:"org_type"`
	TaxIdentifier *string    `json:"tax_identifier,omitempty"`
	CountryCode   string     `json:"country_code"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type PlatformSettingResponse struct {
	ID           uuid.UUID       `json:"id"`
	SettingKey   string          `json:"setting_key"`
	SettingScope string          `json:"setting_scope"`
	SettingValue json.RawMessage `json:"setting_value"`
	IsSensitive  bool            `json:"is_sensitive"`
	UpdatedBy    *uuid.UUID      `json:"updated_by,omitempty"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type IdentityProviderResponse struct {
	ID                     uuid.UUID  `json:"id"`
	ProviderKey            string     `json:"provider_key"`
	DisplayName            string     `json:"display_name"`
	Protocol               string     `json:"protocol"`
	IssuerURL              string     `json:"issuer_url"`
	ClientID               *string    `json:"client_id,omitempty"`
	MetadataURL            *string    `json:"metadata_url,omitempty"`
	JITProvisioningEnabled bool       `json:"jit_provisioning_enabled"`
	DefaultRoleID          *uuid.UUID `json:"default_role_id,omitempty"`
	Status                 string     `json:"status"`
	CreatedBy              *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

type SIEMEventResponse struct {
	ID             uuid.UUID       `json:"id"`
	EventType      string          `json:"event_type"`
	Severity       string          `json:"severity"`
	Source         string          `json:"source"`
	Payload        json.RawMessage `json:"payload"`
	DeliveryStatus string          `json:"delivery_status"`
	Attempts       int32           `json:"attempts"`
	LastError      *string         `json:"last_error,omitempty"`
	CreatedAt      time.Time       `json:"created_at"`
	DeliveredAt    *time.Time      `json:"delivered_at,omitempty"`
}

type RunbookResponse struct {
	ID                 uuid.UUID  `json:"id"`
	RunbookKey         string     `json:"runbook_key"`
	Title              string     `json:"title"`
	Environment        string     `json:"environment"`
	RPOMinutes         int32      `json:"rpo_minutes"`
	RTOMinutes         int32      `json:"rto_minutes"`
	StorageLocation    string     `json:"storage_location"`
	VerificationStatus string     `json:"verification_status"`
	LastVerifiedAt     *time.Time `json:"last_verified_at,omitempty"`
	OwnerUserID        *uuid.UUID `json:"owner_user_id,omitempty"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type HardeningDashboardResponse struct {
	OrganizationCount       int64 `json:"organization_count"`
	ActiveIdentityProviders int64 `json:"active_identity_providers"`
	PendingSIEMEvents       int64 `json:"pending_siem_events"`
	VerifiedRunbooks        int64 `json:"verified_runbooks"`
	AuditAnchors            int64 `json:"audit_anchors"`
	SecuritySettings        int64 `json:"security_settings"`
}

type Service interface {
	GetDashboard(ctx context.Context) (*HardeningDashboardResponse, error)
	ListOrganizations(ctx context.Context) ([]OrganizationResponse, error)
	CreateOrganization(ctx context.Context, input OrganizationInput) (*OrganizationResponse, error)
	ListSettings(ctx context.Context) ([]PlatformSettingResponse, error)
	UpsertSetting(ctx context.Context, actorID uuid.UUID, input PlatformSettingInput) (*PlatformSettingResponse, error)
	ListIdentityProviders(ctx context.Context) ([]IdentityProviderResponse, error)
	UpsertIdentityProvider(ctx context.Context, actorID uuid.UUID, input IdentityProviderInput) (*IdentityProviderResponse, error)
	ListSIEMEvents(ctx context.Context) ([]SIEMEventResponse, error)
	CreateSIEMEvent(ctx context.Context, input SIEMEventInput) (*SIEMEventResponse, error)
	ListRunbooks(ctx context.Context) ([]RunbookResponse, error)
	UpsertRunbook(ctx context.Context, actorID uuid.UUID, input RunbookInput) (*RunbookResponse, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) GetDashboard(ctx context.Context) (*HardeningDashboardResponse, error) {
	result, err := s.repo.GetDashboard(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting platform hardening dashboard: %w", err)
	}
	return result, nil
}

func (s *service) ListOrganizations(ctx context.Context) ([]OrganizationResponse, error) {
	return s.repo.ListOrganizations(ctx)
}

func (s *service) CreateOrganization(ctx context.Context, input OrganizationInput) (*OrganizationResponse, error) {
	parentID, err := parseOptionalUUID(input.ParentID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid parent_id", ErrInvalidInput)
	}
	return s.repo.CreateOrganization(ctx, CreateOrganizationParams{
		ParentID:      parentID,
		Code:          input.Code,
		Name:          input.Name,
		OrgType:       input.OrgType,
		TaxIdentifier: optionalString(input.TaxIdentifier),
		CountryCode:   input.CountryCode,
	})
}

func (s *service) ListSettings(ctx context.Context) ([]PlatformSettingResponse, error) {
	return s.repo.ListSettings(ctx)
}

func (s *service) UpsertSetting(ctx context.Context, actorID uuid.UUID, input PlatformSettingInput) (*PlatformSettingResponse, error) {
	if !json.Valid(input.SettingValue) {
		return nil, fmt.Errorf("%w: setting_value must be valid JSON", ErrInvalidInput)
	}
	return s.repo.UpsertSetting(ctx, actorID, input)
}

func (s *service) ListIdentityProviders(ctx context.Context) ([]IdentityProviderResponse, error) {
	return s.repo.ListIdentityProviders(ctx)
}

func (s *service) UpsertIdentityProvider(ctx context.Context, actorID uuid.UUID, input IdentityProviderInput) (*IdentityProviderResponse, error) {
	defaultRoleID, err := parseOptionalUUID(input.DefaultRoleID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid default_role_id", ErrInvalidInput)
	}
	return s.repo.UpsertIdentityProvider(ctx, actorID, UpsertIdentityProviderParams{
		Input:         input,
		DefaultRoleID: defaultRoleID,
	})
}

func (s *service) ListSIEMEvents(ctx context.Context) ([]SIEMEventResponse, error) {
	return s.repo.ListSIEMEvents(ctx)
}

func (s *service) CreateSIEMEvent(ctx context.Context, input SIEMEventInput) (*SIEMEventResponse, error) {
	if !json.Valid(input.Payload) {
		return nil, fmt.Errorf("%w: payload must be valid JSON", ErrInvalidInput)
	}
	return s.repo.CreateSIEMEvent(ctx, input)
}

func (s *service) ListRunbooks(ctx context.Context) ([]RunbookResponse, error) {
	return s.repo.ListRunbooks(ctx)
}

func (s *service) UpsertRunbook(ctx context.Context, actorID uuid.UUID, input RunbookInput) (*RunbookResponse, error) {
	return s.repo.UpsertRunbook(ctx, actorID, input)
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

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
