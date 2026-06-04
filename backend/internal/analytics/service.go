package analytics

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput = errors.New("invalid analytics input")
	ErrViewNotFound = errors.New("saved report view not found")
)

type SaveReportViewInput struct {
	Name       string                 `json:"name" validate:"required,max=160"`
	ReportType string                 `json:"report_type" validate:"required,max=80"`
	Filters    map[string]interface{} `json:"filters,omitempty"`
	Visibility string                 `json:"visibility" validate:"required,oneof=private team public"`
}

type ScheduleReportInput struct {
	SavedViewID     string   `json:"saved_view_id" validate:"required,uuid"`
	ScheduleCron    string   `json:"schedule_cron" validate:"required,max=80"`
	DeliveryChannel string   `json:"delivery_channel" validate:"required,oneof=email webhook"`
	Recipients      []string `json:"recipients,omitempty"`
}

type SavingsPipelineInput struct {
	SourceObjectType string  `json:"source_object_type" validate:"required,oneof=plan rfq sourcing_event award contract"`
	SourceObjectID   string  `json:"source_object_id,omitempty" validate:"omitempty,uuid"`
	ProjectID        string  `json:"project_id,omitempty" validate:"omitempty,uuid"`
	VendorID         string  `json:"vendor_id,omitempty" validate:"omitempty,uuid"`
	Category         string  `json:"category" validate:"required,max=200"`
	Stage            string  `json:"stage" validate:"required,oneof=identified negotiated awarded realized"`
	BaselineAmount   float64 `json:"baseline_amount" validate:"gte=0"`
	CurrentAmount    float64 `json:"current_amount" validate:"gte=0"`
}

type ClassificationInput struct {
	SourceCategory   string  `json:"source_category" validate:"required,max=200"`
	InternalCategory string  `json:"internal_category" validate:"required,max=200"`
	UNSPSCCode       string  `json:"unspsc_code,omitempty" validate:"omitempty,max=20"`
	ConfidenceScore  float64 `json:"confidence_score" validate:"gte=0,lte=100"`
	Status           string  `json:"status" validate:"required,oneof=draft approved needs_review"`
}

type ExportJobInput struct {
	ExportType string                 `json:"export_type" validate:"required,oneof=ocds spend_cube saved_view"`
	Filters    map[string]interface{} `json:"filters,omitempty"`
}

type SpendCubeRow struct {
	SourceID         uuid.UUID  `json:"source_id"`
	SourceType       string     `json:"source_type"`
	ProjectID        uuid.UUID  `json:"project_id"`
	WBSID            *uuid.UUID `json:"wbs_id,omitempty"`
	CostCodeID       *uuid.UUID `json:"cost_code_id,omitempty"`
	Category         string     `json:"category"`
	VendorID         uuid.UUID  `json:"vendor_id"`
	ContractID       *uuid.UUID `json:"contract_id,omitempty"`
	BuyerID          uuid.UUID  `json:"buyer_id"`
	ProcurementRoute string     `json:"procurement_route"`
	SpendMonth       string     `json:"spend_month"`
	Status           string     `json:"status"`
	Amount           float64    `json:"amount"`
}

type ClassificationResponse struct {
	ID               uuid.UUID  `json:"id"`
	SourceCategory   string     `json:"source_category"`
	InternalCategory string     `json:"internal_category"`
	UNSPSCCode       *string    `json:"unspsc_code,omitempty"`
	ConfidenceScore  float64    `json:"confidence_score"`
	StewardUserID    *uuid.UUID `json:"steward_user_id,omitempty"`
	Status           string     `json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type SavingsPipelineResponse struct {
	ID               uuid.UUID  `json:"id"`
	SourceObjectType string     `json:"source_object_type"`
	SourceObjectID   *uuid.UUID `json:"source_object_id,omitempty"`
	ProjectID        *uuid.UUID `json:"project_id,omitempty"`
	VendorID         *uuid.UUID `json:"vendor_id,omitempty"`
	Category         string     `json:"category"`
	Stage            string     `json:"stage"`
	BaselineAmount   float64    `json:"baseline_amount"`
	CurrentAmount    float64    `json:"current_amount"`
	SavingsAmount    float64    `json:"savings_amount"`
	OwnerUserID      *uuid.UUID `json:"owner_user_id,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type SavedReportViewResponse struct {
	ID         uuid.UUID              `json:"id"`
	Name       string                 `json:"name"`
	ReportType string                 `json:"report_type"`
	Filters    map[string]interface{} `json:"filters"`
	Visibility string                 `json:"visibility"`
	CreatedBy  uuid.UUID              `json:"created_by"`
	CreatedAt  time.Time              `json:"created_at"`
	UpdatedAt  time.Time              `json:"updated_at"`
}

type ScheduledReportResponse struct {
	ID              uuid.UUID  `json:"id"`
	SavedViewID     uuid.UUID  `json:"saved_view_id"`
	ScheduleCron    string     `json:"schedule_cron"`
	DeliveryChannel string     `json:"delivery_channel"`
	Recipients      []string   `json:"recipients"`
	IsActive        bool       `json:"is_active"`
	NextRunAt       *time.Time `json:"next_run_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
}

type ExportJobResponse struct {
	ID          uuid.UUID              `json:"id"`
	ExportType  string                 `json:"export_type"`
	Status      string                 `json:"status"`
	RequestedBy uuid.UUID              `json:"requested_by"`
	Filters     map[string]interface{} `json:"filters"`
	RowCount    int32                  `json:"row_count"`
	CreatedAt   time.Time              `json:"created_at"`
	CompletedAt *time.Time             `json:"completed_at,omitempty"`
}

type FraudBoardItem struct {
	ID          uuid.UUID  `json:"id"`
	FlagType    string     `json:"flag_type"`
	Severity    string     `json:"severity"`
	ObjectType  string     `json:"object_type"`
	ObjectID    uuid.UUID  `json:"object_id"`
	VendorID    *uuid.UUID `json:"vendor_id,omitempty"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	DetectedAt  time.Time  `json:"detected_at"`
}

type DashboardResponse struct {
	ClassifiedSpendPercent float64 `json:"classified_spend_percent"`
	SpendUnderContract     float64 `json:"spend_under_contract"`
	SavingsRealized        float64 `json:"savings_realized"`
	DataCompletenessScore  float64 `json:"data_completeness_score"`
	OpenRedFlags           int     `json:"open_red_flags"`
	TopSupplierShare       float64 `json:"top_supplier_share"`
}

type Service interface {
	Refresh(ctx context.Context) error
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
	ListSpendCube(ctx context.Context) ([]SpendCubeRow, error)
	ListClassifications(ctx context.Context) ([]ClassificationResponse, error)
	UpsertClassification(ctx context.Context, userID uuid.UUID, input ClassificationInput) (*ClassificationResponse, error)
	CreateSavingsPipelineItem(ctx context.Context, userID uuid.UUID, input SavingsPipelineInput) (*SavingsPipelineResponse, error)
	ListSavingsPipeline(ctx context.Context) ([]SavingsPipelineResponse, error)
	CreateSavedView(ctx context.Context, userID uuid.UUID, input SaveReportViewInput) (*SavedReportViewResponse, error)
	ListSavedViews(ctx context.Context, userID uuid.UUID) ([]SavedReportViewResponse, error)
	ScheduleReport(ctx context.Context, input ScheduleReportInput) (*ScheduledReportResponse, error)
	CreateExportJob(ctx context.Context, userID uuid.UUID, input ExportJobInput) (*ExportJobResponse, error)
	ListExportJobs(ctx context.Context) ([]ExportJobResponse, error)
	ListFraudBoard(ctx context.Context) ([]FraudBoardItem, error)
}

type service struct{ repo Repository }

func NewService(repo Repository) Service { return &service{repo: repo} }

func (s *service) Refresh(ctx context.Context) error {
	return s.repo.RefreshSpendCube(ctx)
}

func (s *service) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	row, err := s.repo.GetDashboard(ctx)
	if err != nil {
		return nil, err
	}
	return &DashboardResponse{
		ClassifiedSpendPercent: row.ClassifiedSpendPercent,
		SpendUnderContract:     row.SpendUnderContract,
		SavingsRealized:        row.SavingsRealized,
		DataCompletenessScore:  row.DataCompletenessScore,
		OpenRedFlags:           row.OpenRedFlags,
		TopSupplierShare:       row.TopSupplierShare,
	}, nil
}

func (s *service) ListSpendCube(ctx context.Context) ([]SpendCubeRow, error) {
	rows, err := s.repo.ListSpendCube(ctx)
	if err != nil {
		return nil, err
	}
	return mapSpendCube(rows), nil
}

func (s *service) ListClassifications(ctx context.Context) ([]ClassificationResponse, error) {
	rows, err := s.repo.ListClassifications(ctx)
	if err != nil {
		return nil, err
	}
	return mapClassifications(rows), nil
}

func (s *service) UpsertClassification(ctx context.Context, userID uuid.UUID, input ClassificationInput) (*ClassificationResponse, error) {
	rec, err := s.repo.UpsertClassification(ctx, classificationRecord{
		SourceCategory:   input.SourceCategory,
		InternalCategory: input.InternalCategory,
		UNSPSCCode:       optionalString(input.UNSPSCCode),
		ConfidenceScore:  input.ConfidenceScore,
		StewardUserID:    &userID,
		Status:           input.Status,
	})
	if err != nil {
		return nil, err
	}
	return toClassificationResponse(*rec), nil
}

func (s *service) CreateSavingsPipelineItem(ctx context.Context, userID uuid.UUID, input SavingsPipelineInput) (*SavingsPipelineResponse, error) {
	rec, err := savingsRecordFromInput(userID, input)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreateSavingsPipelineItem(ctx, rec)
	if err != nil {
		return nil, err
	}
	return toSavingsPipelineResponse(*created), nil
}

func (s *service) ListSavingsPipeline(ctx context.Context) ([]SavingsPipelineResponse, error) {
	rows, err := s.repo.ListSavingsPipeline(ctx)
	if err != nil {
		return nil, err
	}
	return mapSavingsPipeline(rows), nil
}

func (s *service) CreateSavedView(ctx context.Context, userID uuid.UUID, input SaveReportViewInput) (*SavedReportViewResponse, error) {
	if input.Filters == nil {
		input.Filters = map[string]interface{}{}
	}
	rec, err := s.repo.CreateSavedView(ctx, savedReportViewRecord{
		Name:       input.Name,
		ReportType: input.ReportType,
		Filters:    input.Filters,
		Visibility: input.Visibility,
		CreatedBy:  userID,
	})
	if err != nil {
		return nil, err
	}
	return toSavedReportViewResponse(*rec), nil
}

func (s *service) ListSavedViews(ctx context.Context, userID uuid.UUID) ([]SavedReportViewResponse, error) {
	rows, err := s.repo.ListSavedViews(ctx, userID)
	if err != nil {
		return nil, err
	}
	return mapSavedViews(rows), nil
}

func (s *service) ScheduleReport(ctx context.Context, input ScheduleReportInput) (*ScheduledReportResponse, error) {
	viewID, err := uuid.Parse(input.SavedViewID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	rec, err := s.repo.ScheduleReport(ctx, scheduledReportRecord{
		SavedViewID:     viewID,
		ScheduleCron:    input.ScheduleCron,
		DeliveryChannel: input.DeliveryChannel,
		Recipients:      input.Recipients,
		IsActive:        true,
	})
	if err != nil {
		return nil, err
	}
	return toScheduledReportResponse(*rec), nil
}

func (s *service) CreateExportJob(ctx context.Context, userID uuid.UUID, input ExportJobInput) (*ExportJobResponse, error) {
	if input.Filters == nil {
		input.Filters = map[string]interface{}{}
	}
	rec, err := s.repo.CreateExportJob(ctx, exportJobRecord{
		ExportType:  input.ExportType,
		Status:      "queued",
		RequestedBy: userID,
		Filters:     input.Filters,
	})
	if err != nil {
		return nil, err
	}
	return toExportJobResponse(*rec), nil
}

func (s *service) ListExportJobs(ctx context.Context) ([]ExportJobResponse, error) {
	rows, err := s.repo.ListExportJobs(ctx)
	if err != nil {
		return nil, err
	}
	return mapExportJobs(rows), nil
}

func (s *service) ListFraudBoard(ctx context.Context) ([]FraudBoardItem, error) {
	rows, err := s.repo.ListFraudBoard(ctx)
	if err != nil {
		return nil, err
	}
	return mapFraudBoard(rows), nil
}

func savingsRecordFromInput(userID uuid.UUID, input SavingsPipelineInput) (savingsPipelineRecord, error) {
	rec := savingsPipelineRecord{
		SourceObjectType: input.SourceObjectType,
		Category:         input.Category,
		Stage:            input.Stage,
		BaselineAmount:   input.BaselineAmount,
		CurrentAmount:    input.CurrentAmount,
		SavingsAmount:    input.BaselineAmount - input.CurrentAmount,
		OwnerUserID:      &userID,
	}
	for value, target := range map[string]**uuid.UUID{
		input.SourceObjectID: &rec.SourceObjectID,
		input.ProjectID:      &rec.ProjectID,
		input.VendorID:       &rec.VendorID,
	} {
		if value == "" {
			continue
		}
		parsed, err := uuid.Parse(value)
		if err != nil {
			return savingsPipelineRecord{}, ErrInvalidInput
		}
		*target = &parsed
	}
	return rec, nil
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func formatMonth(value time.Time) string {
	return value.Format("2006-01")
}

func exportFileName(exportType string) string {
	return fmt.Sprintf("%s-%s.json", exportType, time.Now().Format("20060102150405"))
}
