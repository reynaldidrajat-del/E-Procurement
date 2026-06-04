package analytics

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRecordNotFound = errors.New("record not found")

type spendCubeRecord struct {
	SourceID         uuid.UUID
	SourceType       string
	ProjectID        uuid.UUID
	WBSID            *uuid.UUID
	CostCodeID       *uuid.UUID
	Category         string
	VendorID         uuid.UUID
	ContractID       *uuid.UUID
	BuyerID          uuid.UUID
	ProcurementRoute string
	SpendMonth       time.Time
	Status           string
	Amount           float64
}

type classificationRecord struct {
	ID               uuid.UUID
	SourceCategory   string
	InternalCategory string
	UNSPSCCode       *string
	ConfidenceScore  float64
	StewardUserID    *uuid.UUID
	Status           string
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type savingsPipelineRecord struct {
	ID               uuid.UUID
	SourceObjectType string
	SourceObjectID   *uuid.UUID
	ProjectID        *uuid.UUID
	VendorID         *uuid.UUID
	Category         string
	Stage            string
	BaselineAmount   float64
	CurrentAmount    float64
	SavingsAmount    float64
	OwnerUserID      *uuid.UUID
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type savedReportViewRecord struct {
	ID         uuid.UUID
	Name       string
	ReportType string
	Filters    map[string]interface{}
	Visibility string
	CreatedBy  uuid.UUID
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type scheduledReportRecord struct {
	ID              uuid.UUID
	SavedViewID     uuid.UUID
	ScheduleCron    string
	DeliveryChannel string
	Recipients      []string
	IsActive        bool
	NextRunAt       *time.Time
	CreatedAt       time.Time
}

type exportJobRecord struct {
	ID          uuid.UUID
	ExportType  string
	Status      string
	RequestedBy uuid.UUID
	Filters     map[string]interface{}
	RowCount    int32
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type fraudBoardRecord struct {
	ID          uuid.UUID
	FlagType    string
	Severity    string
	ObjectType  string
	ObjectID    uuid.UUID
	VendorID    *uuid.UUID
	Description string
	Status      string
	DetectedAt  time.Time
}

type dashboardRecord struct {
	ClassifiedSpendPercent float64
	SpendUnderContract     float64
	SavingsRealized        float64
	DataCompletenessScore  float64
	OpenRedFlags           int
	TopSupplierShare       float64
}

type Repository interface {
	RefreshSpendCube(ctx context.Context) error
	GetDashboard(ctx context.Context) (dashboardRecord, error)
	ListSpendCube(ctx context.Context) ([]spendCubeRecord, error)
	ListClassifications(ctx context.Context) ([]classificationRecord, error)
	UpsertClassification(ctx context.Context, record classificationRecord) (*classificationRecord, error)
	CreateSavingsPipelineItem(ctx context.Context, record savingsPipelineRecord) (*savingsPipelineRecord, error)
	ListSavingsPipeline(ctx context.Context) ([]savingsPipelineRecord, error)
	CreateSavedView(ctx context.Context, record savedReportViewRecord) (*savedReportViewRecord, error)
	ListSavedViews(ctx context.Context, userID uuid.UUID) ([]savedReportViewRecord, error)
	ScheduleReport(ctx context.Context, record scheduledReportRecord) (*scheduledReportRecord, error)
	CreateExportJob(ctx context.Context, record exportJobRecord) (*exportJobRecord, error)
	ListExportJobs(ctx context.Context) ([]exportJobRecord, error)
	ListFraudBoard(ctx context.Context) ([]fraudBoardRecord, error)
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository { return &repository{db: db} }

func (r *repository) RefreshSpendCube(ctx context.Context) error {
	_, err := r.db.Exec(ctx, `REFRESH MATERIALIZED VIEW CONCURRENTLY analytics_spend_cube`)
	if err != nil {
		_, err = r.db.Exec(ctx, `REFRESH MATERIALIZED VIEW analytics_spend_cube`)
	}
	return err
}

func (r *repository) GetDashboard(ctx context.Context) (dashboardRecord, error) {
	var record dashboardRecord
	err := r.db.QueryRow(ctx, `
		WITH spend AS (
			SELECT COALESCE(SUM(amount),0) total,
				COALESCE(SUM(amount) FILTER (WHERE category <> 'Unclassified'),0) classified,
				COALESCE(SUM(amount) FILTER (WHERE contract_id IS NOT NULL),0) contracted
			FROM analytics_spend_cube
		), supplier AS (
			SELECT COALESCE(MAX(vendor_total),0) top_total
			FROM (SELECT vendor_id, SUM(amount) vendor_total FROM analytics_spend_cube GROUP BY vendor_id) x
		)
		SELECT
			COALESCE(ROUND((classified / NULLIF(total,0) * 100)::numeric, 2), 0),
			COALESCE(ROUND((contracted / NULLIF(total,0) * 100)::numeric, 2), 0),
			(SELECT COALESCE(SUM(savings_amount),0) FROM savings_pipeline_items WHERE stage='realized'),
			COALESCE(ROUND(((classified / NULLIF(total,0) * 70) + 30)::numeric, 2), 30),
			(SELECT COUNT(*) FROM fraud_flags WHERE status IN ('open','investigating')),
			COALESCE(ROUND((top_total / NULLIF(total,0) * 100)::numeric, 2), 0)
		FROM spend, supplier`).Scan(&record.ClassifiedSpendPercent, &record.SpendUnderContract, &record.SavingsRealized, &record.DataCompletenessScore, &record.OpenRedFlags, &record.TopSupplierShare)
	return record, err
}

func (r *repository) ListSpendCube(ctx context.Context) ([]spendCubeRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT source_id, source_type, project_id, wbs_id, cost_code_id, category, vendor_id, contract_id, buyer_id, procurement_route, spend_month, status, amount FROM analytics_spend_cube ORDER BY spend_month DESC, amount DESC LIMIT 200`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]spendCubeRecord, 0)
	for rows.Next() {
		var record spendCubeRecord
		if err := rows.Scan(&record.SourceID, &record.SourceType, &record.ProjectID, &record.WBSID, &record.CostCodeID, &record.Category, &record.VendorID, &record.ContractID, &record.BuyerID, &record.ProcurementRoute, &record.SpendMonth, &record.Status, &record.Amount); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (r *repository) ListClassifications(ctx context.Context) ([]classificationRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, source_category, internal_category, unspsc_code, confidence_score, steward_user_id, status, created_at, updated_at FROM spend_category_classifications ORDER BY source_category`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]classificationRecord, 0)
	for rows.Next() {
		rec, err := scanClassification(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *rec)
	}
	return records, rows.Err()
}

func (r *repository) UpsertClassification(ctx context.Context, record classificationRecord) (*classificationRecord, error) {
	return scanClassification(r.db.QueryRow(ctx, `
		INSERT INTO spend_category_classifications (source_category, internal_category, unspsc_code, confidence_score, steward_user_id, status)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (source_category) DO UPDATE SET internal_category=EXCLUDED.internal_category, unspsc_code=EXCLUDED.unspsc_code, confidence_score=EXCLUDED.confidence_score, steward_user_id=EXCLUDED.steward_user_id, status=EXCLUDED.status, updated_at=NOW()
		RETURNING id, source_category, internal_category, unspsc_code, confidence_score, steward_user_id, status, created_at, updated_at`,
		record.SourceCategory, record.InternalCategory, record.UNSPSCCode, record.ConfidenceScore, record.StewardUserID, record.Status))
}

func (r *repository) CreateSavingsPipelineItem(ctx context.Context, record savingsPipelineRecord) (*savingsPipelineRecord, error) {
	return scanSavings(r.db.QueryRow(ctx, `
		INSERT INTO savings_pipeline_items (source_object_type, source_object_id, project_id, vendor_id, category, stage, baseline_amount, current_amount, savings_amount, owner_user_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
		RETURNING id, source_object_type, source_object_id, project_id, vendor_id, category, stage, baseline_amount, current_amount, savings_amount, owner_user_id, created_at, updated_at`,
		record.SourceObjectType, record.SourceObjectID, record.ProjectID, record.VendorID, record.Category, record.Stage, record.BaselineAmount, record.CurrentAmount, record.SavingsAmount, record.OwnerUserID))
}

func (r *repository) ListSavingsPipeline(ctx context.Context) ([]savingsPipelineRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, source_object_type, source_object_id, project_id, vendor_id, category, stage, baseline_amount, current_amount, savings_amount, owner_user_id, created_at, updated_at FROM savings_pipeline_items ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]savingsPipelineRecord, 0)
	for rows.Next() {
		rec, err := scanSavings(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *rec)
	}
	return records, rows.Err()
}

func (r *repository) CreateSavedView(ctx context.Context, record savedReportViewRecord) (*savedReportViewRecord, error) {
	filters, err := json.Marshal(record.Filters)
	if err != nil {
		return nil, err
	}
	return scanSavedView(r.db.QueryRow(ctx, `INSERT INTO analytics_saved_report_views (name, report_type, filters, visibility, created_by) VALUES ($1,$2,$3,$4,$5) RETURNING id, name, report_type, filters, visibility, created_by, created_at, updated_at`, record.Name, record.ReportType, filters, record.Visibility, record.CreatedBy))
}

func (r *repository) ListSavedViews(ctx context.Context, userID uuid.UUID) ([]savedReportViewRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, report_type, filters, visibility, created_by, created_at, updated_at FROM analytics_saved_report_views WHERE visibility='public' OR created_by=$1 ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]savedReportViewRecord, 0)
	for rows.Next() {
		rec, err := scanSavedView(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *rec)
	}
	return records, rows.Err()
}

func (r *repository) ScheduleReport(ctx context.Context, record scheduledReportRecord) (*scheduledReportRecord, error) {
	recipients, err := json.Marshal(record.Recipients)
	if err != nil {
		return nil, err
	}
	return scanScheduledReport(r.db.QueryRow(ctx, `INSERT INTO analytics_scheduled_reports (saved_view_id, schedule_cron, delivery_channel, recipients, is_active) VALUES ($1,$2,$3,$4,$5) RETURNING id, saved_view_id, schedule_cron, delivery_channel, recipients, is_active, next_run_at, created_at`, record.SavedViewID, record.ScheduleCron, record.DeliveryChannel, recipients, record.IsActive))
}

func (r *repository) CreateExportJob(ctx context.Context, record exportJobRecord) (*exportJobRecord, error) {
	filters, err := json.Marshal(record.Filters)
	if err != nil {
		return nil, err
	}
	return scanExportJob(r.db.QueryRow(ctx, `INSERT INTO analytics_export_jobs (export_type, status, requested_by, filters) VALUES ($1,$2,$3,$4) RETURNING id, export_type, status, requested_by, filters, row_count, created_at, completed_at`, record.ExportType, record.Status, record.RequestedBy, filters))
}

func (r *repository) ListExportJobs(ctx context.Context) ([]exportJobRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, export_type, status, requested_by, filters, row_count, created_at, completed_at FROM analytics_export_jobs ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]exportJobRecord, 0)
	for rows.Next() {
		rec, err := scanExportJob(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *rec)
	}
	return records, rows.Err()
}

func (r *repository) ListFraudBoard(ctx context.Context) ([]fraudBoardRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, flag_type, severity, object_type, object_id, vendor_id, description, status, detected_at FROM fraud_flags ORDER BY detected_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]fraudBoardRecord, 0)
	for rows.Next() {
		var rec fraudBoardRecord
		if err := rows.Scan(&rec.ID, &rec.FlagType, &rec.Severity, &rec.ObjectType, &rec.ObjectID, &rec.VendorID, &rec.Description, &rec.Status, &rec.DetectedAt); err != nil {
			return nil, err
		}
		records = append(records, rec)
	}
	return records, rows.Err()
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanClassification(row scanner) (*classificationRecord, error) {
	var rec classificationRecord
	if err := row.Scan(&rec.ID, &rec.SourceCategory, &rec.InternalCategory, &rec.UNSPSCCode, &rec.ConfidenceScore, &rec.StewardUserID, &rec.Status, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &rec, nil
}

func scanSavings(row scanner) (*savingsPipelineRecord, error) {
	var rec savingsPipelineRecord
	if err := row.Scan(&rec.ID, &rec.SourceObjectType, &rec.SourceObjectID, &rec.ProjectID, &rec.VendorID, &rec.Category, &rec.Stage, &rec.BaselineAmount, &rec.CurrentAmount, &rec.SavingsAmount, &rec.OwnerUserID, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &rec, nil
}

func scanSavedView(row scanner) (*savedReportViewRecord, error) {
	var rec savedReportViewRecord
	var filters []byte
	if err := row.Scan(&rec.ID, &rec.Name, &rec.ReportType, &filters, &rec.Visibility, &rec.CreatedBy, &rec.CreatedAt, &rec.UpdatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	rec.Filters = map[string]interface{}{}
	_ = json.Unmarshal(filters, &rec.Filters)
	return &rec, nil
}

func scanScheduledReport(row scanner) (*scheduledReportRecord, error) {
	var rec scheduledReportRecord
	var recipients []byte
	if err := row.Scan(&rec.ID, &rec.SavedViewID, &rec.ScheduleCron, &rec.DeliveryChannel, &recipients, &rec.IsActive, &rec.NextRunAt, &rec.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	_ = json.Unmarshal(recipients, &rec.Recipients)
	return &rec, nil
}

func scanExportJob(row scanner) (*exportJobRecord, error) {
	var rec exportJobRecord
	var filters []byte
	if err := row.Scan(&rec.ID, &rec.ExportType, &rec.Status, &rec.RequestedBy, &filters, &rec.RowCount, &rec.CreatedAt, &rec.CompletedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	rec.Filters = map[string]interface{}{}
	_ = json.Unmarshal(filters, &rec.Filters)
	return &rec, nil
}

func normalizeScanError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRecordNotFound
	}
	return err
}
