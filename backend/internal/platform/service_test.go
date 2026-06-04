package platform

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestServiceRejectsInvalidJSONSetting(t *testing.T) {
	svc := NewService(&mockRepository{})

	_, err := svc.UpsertSetting(context.Background(), uuid.New(), PlatformSettingInput{
		SettingKey:   "security.test",
		SettingScope: "security",
		SettingValue: json.RawMessage(`{"broken"`),
	})
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceCreatesOrganizationWithOptionalParent(t *testing.T) {
	repo := &mockRepository{}
	svc := NewService(repo)
	parentID := uuid.New()

	result, err := svc.CreateOrganization(context.Background(), OrganizationInput{
		ParentID:    parentID.String(),
		Code:        "BU-01",
		Name:        "Business Unit 01",
		OrgType:     "business_unit",
		CountryCode: "ID",
	})
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.ParentID == nil || *result.ParentID != parentID {
		t.Fatalf("expected parent ID to be preserved")
	}
}

type mockRepository struct{}

func (m *mockRepository) GetDashboard(ctx context.Context) (*HardeningDashboardResponse, error) {
	return &HardeningDashboardResponse{}, nil
}

func (m *mockRepository) ListOrganizations(ctx context.Context) ([]OrganizationResponse, error) {
	return []OrganizationResponse{}, nil
}

func (m *mockRepository) CreateOrganization(ctx context.Context, params CreateOrganizationParams) (*OrganizationResponse, error) {
	now := time.Now()
	return &OrganizationResponse{
		ID:          uuid.New(),
		ParentID:    params.ParentID,
		Code:        params.Code,
		Name:        params.Name,
		OrgType:     params.OrgType,
		CountryCode: params.CountryCode,
		IsActive:    true,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (m *mockRepository) ListSettings(ctx context.Context) ([]PlatformSettingResponse, error) {
	return []PlatformSettingResponse{}, nil
}

func (m *mockRepository) UpsertSetting(ctx context.Context, actorID uuid.UUID, input PlatformSettingInput) (*PlatformSettingResponse, error) {
	return &PlatformSettingResponse{ID: uuid.New(), SettingKey: input.SettingKey, SettingScope: input.SettingScope, SettingValue: input.SettingValue}, nil
}

func (m *mockRepository) ListIdentityProviders(ctx context.Context) ([]IdentityProviderResponse, error) {
	return []IdentityProviderResponse{}, nil
}

func (m *mockRepository) UpsertIdentityProvider(ctx context.Context, actorID uuid.UUID, params UpsertIdentityProviderParams) (*IdentityProviderResponse, error) {
	return &IdentityProviderResponse{ID: uuid.New(), ProviderKey: params.Input.ProviderKey}, nil
}

func (m *mockRepository) ListSIEMEvents(ctx context.Context) ([]SIEMEventResponse, error) {
	return []SIEMEventResponse{}, nil
}

func (m *mockRepository) CreateSIEMEvent(ctx context.Context, input SIEMEventInput) (*SIEMEventResponse, error) {
	return &SIEMEventResponse{ID: uuid.New(), EventType: input.EventType, Payload: input.Payload}, nil
}

func (m *mockRepository) ListRunbooks(ctx context.Context) ([]RunbookResponse, error) {
	return []RunbookResponse{}, nil
}

func (m *mockRepository) UpsertRunbook(ctx context.Context, actorID uuid.UUID, input RunbookInput) (*RunbookResponse, error) {
	return &RunbookResponse{ID: uuid.New(), RunbookKey: input.RunbookKey}, nil
}
