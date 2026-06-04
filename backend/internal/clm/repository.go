package clm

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

type templateRecord struct {
	ID               uuid.UUID
	Code             string
	Name             string
	ProcurementRoute string
	Category         string
	ContractType     string
	ContentTemplate  string
	CreatedAt        time.Time
}

type clauseRecord struct {
	ID                  uuid.UUID
	ClauseCode          string
	Title               string
	ClauseType          string
	RiskLevel           string
	Body                string
	RequiresLegalReview bool
	ApprovalHistory     []map[string]interface{}
	CreatedAt           time.Time
}

type contractRequestRecord struct {
	ID              uuid.UUID
	AwardReference  string
	RFQID           *uuid.UUID
	SourcingEventID *uuid.UUID
	VendorID        uuid.UUID
	ProjectID       uuid.UUID
	RequestedBy     uuid.UUID
	Status          string
	ScopeSummary    string
	EstimatedValue  float64
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type documentRecord struct {
	ID                      uuid.UUID
	ContractID              *uuid.UUID
	ContractRequestID       *uuid.UUID
	Title                   string
	DocumentType            string
	Version                 int32
	Content                 string
	Status                  string
	GeneratedFromTemplateID uuid.UUID
	CreatedBy               uuid.UUID
	CreatedAt               time.Time
	UpdatedAt               time.Time
}

type reviewRecord struct {
	ID           uuid.UUID
	DocumentID   uuid.UUID
	ReviewerID   uuid.UUID
	ReviewStatus string
	Comments     *string
	Redline      *string
	CreatedAt    time.Time
}

type signatureRequestRecord struct {
	ID                 uuid.UUID
	DocumentID         uuid.UUID
	Provider           string
	ExternalEnvelopeID string
	Status             string
	RequestedBy        uuid.UUID
	RequestedAt        time.Time
	SignedAt           *time.Time
}

type obligationRecord struct {
	ID             uuid.UUID
	ContractID     uuid.UUID
	ObligationType string
	Title          string
	OwnerUserID    *uuid.UUID
	DueDate        time.Time
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type guaranteeRecord struct {
	ID              uuid.UUID
	ContractID      uuid.UUID
	GuaranteeType   string
	ProviderName    string
	ReferenceNumber string
	Amount          float64
	ExpiryDate      time.Time
	Status          string
	CreatedAt       time.Time
}

type complianceCheckRecord struct {
	ID         uuid.UUID
	ContractID uuid.UUID
	ObjectType string
	ObjectID   uuid.UUID
	Status     string
	Checks     map[string]CheckResult
	CreatedAt  time.Time
}

type variationImpactRecord struct {
	ID                     uuid.UUID
	VariationOrderID       uuid.UUID
	ContractID             uuid.UUID
	BudgetImpact           float64
	ScheduleImpactDays     int32
	CumulativeVOPercentage float64
	ApprovalThreshold      string
	RiskLevel              string
	CreatedAt              time.Time
}

type contractRecord struct {
	ID             uuid.UUID
	VendorID       uuid.UUID
	OriginalValue  float64
	CurrentValue   float64
	StartDate      time.Time
	EndDate        time.Time
	RevisedEndDate *time.Time
	Status         string
}

type variationRecord struct {
	ID                 uuid.UUID
	ContractID         uuid.UUID
	PriceChange        float64
	ScheduleImpactDays int32
}

type dashboardRecord struct {
	PendingRequests      int
	PendingReviews       int
	OverdueObligations   int
	ExpiringContracts30  int
	ExpiringGuarantees30 int
	UnsignedDocuments    int
}

type Repository interface {
	ListTemplates(ctx context.Context) ([]templateRecord, error)
	GetTemplate(ctx context.Context, id uuid.UUID) (*templateRecord, error)
	ListClauses(ctx context.Context) ([]clauseRecord, error)
	CreateContractRequest(ctx context.Context, record contractRequestRecord) (*contractRequestRecord, error)
	ListContractRequests(ctx context.Context) ([]contractRequestRecord, error)
	NextDocumentVersion(ctx context.Context, contractID uuid.UUID, requestID *uuid.UUID, title string) (int32, error)
	CreateDocument(ctx context.Context, record documentRecord) (*documentRecord, error)
	GetDocument(ctx context.Context, id uuid.UUID) (*documentRecord, error)
	ListDocuments(ctx context.Context, contractID uuid.UUID) ([]documentRecord, error)
	UpdateDocumentStatus(ctx context.Context, documentID uuid.UUID, status string) error
	CreateReview(ctx context.Context, record reviewRecord) (*reviewRecord, error)
	CreateSignatureRequest(ctx context.Context, record signatureRequestRecord) (*signatureRequestRecord, error)
	CreateObligation(ctx context.Context, record obligationRecord) (*obligationRecord, error)
	ListObligations(ctx context.Context, contractID uuid.UUID) ([]obligationRecord, error)
	CreateGuarantee(ctx context.Context, record guaranteeRecord) (*guaranteeRecord, error)
	ListExpiringGuarantees(ctx context.Context, days int) ([]guaranteeRecord, error)
	GetContract(ctx context.Context, contractID uuid.UUID) (*contractRecord, error)
	GetVariation(ctx context.Context, variationID uuid.UUID) (*variationRecord, error)
	SumApprovedVariationValue(ctx context.Context, contractID uuid.UUID) (float64, error)
	CreateComplianceCheck(ctx context.Context, record complianceCheckRecord) (*complianceCheckRecord, error)
	CreateVariationImpact(ctx context.Context, record variationImpactRecord) (*variationImpactRecord, error)
	GetDashboard(ctx context.Context) (dashboardRecord, error)
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) ListTemplates(ctx context.Context) ([]templateRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, code, name, procurement_route, category, contract_type, content_template, created_at FROM contract_templates ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]templateRecord, 0)
	for rows.Next() {
		record, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) GetTemplate(ctx context.Context, id uuid.UUID) (*templateRecord, error) {
	return scanTemplate(r.db.QueryRow(ctx, `SELECT id, code, name, procurement_route, category, contract_type, content_template, created_at FROM contract_templates WHERE id=$1`, id))
}

func (r *repository) ListClauses(ctx context.Context) ([]clauseRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, clause_code, title, clause_type, risk_level, body, requires_legal_review, approval_history, created_at FROM contract_clause_library ORDER BY clause_type, title`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]clauseRecord, 0)
	for rows.Next() {
		record, err := scanClause(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) CreateContractRequest(ctx context.Context, record contractRequestRecord) (*contractRequestRecord, error) {
	return scanContractRequest(r.db.QueryRow(ctx, `
		INSERT INTO contract_requests (award_reference, rfq_id, sourcing_event_id, vendor_id, project_id, requested_by, status, scope_summary, estimated_value)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, award_reference, rfq_id, sourcing_event_id, vendor_id, project_id, requested_by, status, scope_summary, estimated_value, created_at, updated_at`,
		record.AwardReference, record.RFQID, record.SourcingEventID, record.VendorID, record.ProjectID, record.RequestedBy, record.Status, record.ScopeSummary, record.EstimatedValue))
}

func (r *repository) ListContractRequests(ctx context.Context) ([]contractRequestRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, award_reference, rfq_id, sourcing_event_id, vendor_id, project_id, requested_by, status, scope_summary, estimated_value, created_at, updated_at FROM contract_requests ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]contractRequestRecord, 0)
	for rows.Next() {
		record, err := scanContractRequest(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) NextDocumentVersion(ctx context.Context, contractID uuid.UUID, requestID *uuid.UUID, title string) (int32, error) {
	var version int32
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(MAX(version), 0) + 1
		FROM contract_documents
		WHERE title=$1 AND (contract_id=$2 OR ($3::uuid IS NOT NULL AND contract_request_id=$3))`,
		title, contractID, requestID).Scan(&version)
	return version, err
}

func (r *repository) CreateDocument(ctx context.Context, record documentRecord) (*documentRecord, error) {
	return scanDocument(r.db.QueryRow(ctx, `
		INSERT INTO contract_documents (contract_id, contract_request_id, title, document_type, version, content, status, generated_from_template_id, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		RETURNING id, contract_id, contract_request_id, title, document_type, version, content, status, generated_from_template_id, created_by, created_at, updated_at`,
		record.ContractID, record.ContractRequestID, record.Title, record.DocumentType, record.Version, record.Content, record.Status, record.GeneratedFromTemplateID, record.CreatedBy))
}

func (r *repository) GetDocument(ctx context.Context, id uuid.UUID) (*documentRecord, error) {
	return scanDocument(r.db.QueryRow(ctx, `SELECT id, contract_id, contract_request_id, title, document_type, version, content, status, generated_from_template_id, created_by, created_at, updated_at FROM contract_documents WHERE id=$1`, id))
}

func (r *repository) ListDocuments(ctx context.Context, contractID uuid.UUID) ([]documentRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, contract_id, contract_request_id, title, document_type, version, content, status, generated_from_template_id, created_by, created_at, updated_at FROM contract_documents WHERE contract_id=$1 ORDER BY title, version DESC`, contractID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]documentRecord, 0)
	for rows.Next() {
		record, err := scanDocument(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) UpdateDocumentStatus(ctx context.Context, documentID uuid.UUID, status string) error {
	_, err := r.db.Exec(ctx, `UPDATE contract_documents SET status=$2, updated_at=NOW() WHERE id=$1`, documentID, status)
	return err
}

func (r *repository) CreateReview(ctx context.Context, record reviewRecord) (*reviewRecord, error) {
	return scanReview(r.db.QueryRow(ctx, `
		INSERT INTO contract_document_reviews (document_id, reviewer_id, review_status, comments, redline)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, document_id, reviewer_id, review_status, comments, redline, created_at`,
		record.DocumentID, record.ReviewerID, record.ReviewStatus, record.Comments, record.Redline))
}

func (r *repository) CreateSignatureRequest(ctx context.Context, record signatureRequestRecord) (*signatureRequestRecord, error) {
	return scanSignatureRequest(r.db.QueryRow(ctx, `
		INSERT INTO contract_signature_requests (document_id, provider, external_envelope_id, status, requested_by)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, document_id, provider, external_envelope_id, status, requested_by, requested_at, signed_at`,
		record.DocumentID, record.Provider, record.ExternalEnvelopeID, record.Status, record.RequestedBy))
}

func (r *repository) CreateObligation(ctx context.Context, record obligationRecord) (*obligationRecord, error) {
	return scanObligation(r.db.QueryRow(ctx, `
		INSERT INTO contract_obligations (contract_id, obligation_type, title, owner_user_id, due_date, status)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, contract_id, obligation_type, title, owner_user_id, due_date, status, created_at, updated_at`,
		record.ContractID, record.ObligationType, record.Title, record.OwnerUserID, record.DueDate, record.Status))
}

func (r *repository) ListObligations(ctx context.Context, contractID uuid.UUID) ([]obligationRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, contract_id, obligation_type, title, owner_user_id, due_date, status, created_at, updated_at FROM contract_obligations WHERE contract_id=$1 ORDER BY due_date`, contractID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]obligationRecord, 0)
	for rows.Next() {
		record, err := scanObligation(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) CreateGuarantee(ctx context.Context, record guaranteeRecord) (*guaranteeRecord, error) {
	return scanGuarantee(r.db.QueryRow(ctx, `
		INSERT INTO contract_guarantees (contract_id, guarantee_type, provider_name, reference_number, amount, expiry_date, status)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, contract_id, guarantee_type, provider_name, reference_number, amount, expiry_date, status, created_at`,
		record.ContractID, record.GuaranteeType, record.ProviderName, record.ReferenceNumber, record.Amount, record.ExpiryDate, record.Status))
}

func (r *repository) ListExpiringGuarantees(ctx context.Context, days int) ([]guaranteeRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, contract_id, guarantee_type, provider_name, reference_number, amount, expiry_date, status, created_at
		FROM contract_guarantees
		WHERE status='active' AND expiry_date BETWEEN CURRENT_DATE AND CURRENT_DATE + $1 * INTERVAL '1 day'
		ORDER BY expiry_date`, days)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]guaranteeRecord, 0)
	for rows.Next() {
		record, err := scanGuarantee(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) GetContract(ctx context.Context, contractID uuid.UUID) (*contractRecord, error) {
	return scanContract(r.db.QueryRow(ctx, `SELECT id, vendor_id, original_value, current_value, start_date, end_date, revised_end_date, status FROM contracts WHERE id=$1`, contractID))
}

func (r *repository) GetVariation(ctx context.Context, variationID uuid.UUID) (*variationRecord, error) {
	return scanVariation(r.db.QueryRow(ctx, `SELECT id, contract_id, price_change, COALESCE(schedule_impact_days,0) FROM variation_orders WHERE id=$1`, variationID))
}

func (r *repository) SumApprovedVariationValue(ctx context.Context, contractID uuid.UUID) (float64, error) {
	var total float64
	err := r.db.QueryRow(ctx, `SELECT COALESCE(SUM(price_change), 0) FROM variation_orders WHERE contract_id=$1 AND status='approved'`, contractID).Scan(&total)
	return total, err
}

func (r *repository) CreateComplianceCheck(ctx context.Context, record complianceCheckRecord) (*complianceCheckRecord, error) {
	checksJSON, err := json.Marshal(record.Checks)
	if err != nil {
		return nil, err
	}
	return scanComplianceCheck(r.db.QueryRow(ctx, `
		INSERT INTO contract_compliance_checks (contract_id, object_type, object_id, status, checks)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, contract_id, object_type, object_id, status, checks, created_at`,
		record.ContractID, record.ObjectType, record.ObjectID, record.Status, checksJSON))
}

func (r *repository) CreateVariationImpact(ctx context.Context, record variationImpactRecord) (*variationImpactRecord, error) {
	return scanVariationImpact(r.db.QueryRow(ctx, `
		INSERT INTO contract_variation_impact_assessments (variation_order_id, contract_id, budget_impact, schedule_impact_days, cumulative_vo_percentage, approval_threshold, risk_level)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		RETURNING id, variation_order_id, contract_id, budget_impact, schedule_impact_days, cumulative_vo_percentage, approval_threshold, risk_level, created_at`,
		record.VariationOrderID, record.ContractID, record.BudgetImpact, record.ScheduleImpactDays, record.CumulativeVOPercentage, record.ApprovalThreshold, record.RiskLevel))
}

func (r *repository) GetDashboard(ctx context.Context) (dashboardRecord, error) {
	var result dashboardRecord
	err := r.db.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM contract_requests WHERE status IN ('draft','submitted','legal_review')),
			(SELECT COUNT(*) FROM contract_documents WHERE status IN ('review','changes_requested')),
			(SELECT COUNT(*) FROM contract_obligations WHERE status <> 'completed' AND due_date < CURRENT_DATE),
			(SELECT COUNT(*) FROM contracts WHERE status IN ('active','issued') AND COALESCE(revised_end_date,end_date) BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '30 days'),
			(SELECT COUNT(*) FROM contract_guarantees WHERE status='active' AND expiry_date BETWEEN CURRENT_DATE AND CURRENT_DATE + INTERVAL '30 days'),
			(SELECT COUNT(*) FROM contract_documents WHERE status IN ('approved','signature_requested'))`).Scan(
		&result.PendingRequests,
		&result.PendingReviews,
		&result.OverdueObligations,
		&result.ExpiringContracts30,
		&result.ExpiringGuarantees30,
		&result.UnsignedDocuments,
	)
	return result, err
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanTemplate(row scanner) (*templateRecord, error) {
	var record templateRecord
	if err := row.Scan(&record.ID, &record.Code, &record.Name, &record.ProcurementRoute, &record.Category, &record.ContractType, &record.ContentTemplate, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanClause(row scanner) (*clauseRecord, error) {
	var record clauseRecord
	var history []byte
	if err := row.Scan(&record.ID, &record.ClauseCode, &record.Title, &record.ClauseType, &record.RiskLevel, &record.Body, &record.RequiresLegalReview, &history, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	if len(history) > 0 {
		_ = json.Unmarshal(history, &record.ApprovalHistory)
	}
	return &record, nil
}

func scanContractRequest(row scanner) (*contractRequestRecord, error) {
	var record contractRequestRecord
	if err := row.Scan(&record.ID, &record.AwardReference, &record.RFQID, &record.SourcingEventID, &record.VendorID, &record.ProjectID, &record.RequestedBy, &record.Status, &record.ScopeSummary, &record.EstimatedValue, &record.CreatedAt, &record.UpdatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanDocument(row scanner) (*documentRecord, error) {
	var record documentRecord
	if err := row.Scan(&record.ID, &record.ContractID, &record.ContractRequestID, &record.Title, &record.DocumentType, &record.Version, &record.Content, &record.Status, &record.GeneratedFromTemplateID, &record.CreatedBy, &record.CreatedAt, &record.UpdatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanReview(row scanner) (*reviewRecord, error) {
	var record reviewRecord
	if err := row.Scan(&record.ID, &record.DocumentID, &record.ReviewerID, &record.ReviewStatus, &record.Comments, &record.Redline, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanSignatureRequest(row scanner) (*signatureRequestRecord, error) {
	var record signatureRequestRecord
	if err := row.Scan(&record.ID, &record.DocumentID, &record.Provider, &record.ExternalEnvelopeID, &record.Status, &record.RequestedBy, &record.RequestedAt, &record.SignedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanObligation(row scanner) (*obligationRecord, error) {
	var record obligationRecord
	if err := row.Scan(&record.ID, &record.ContractID, &record.ObligationType, &record.Title, &record.OwnerUserID, &record.DueDate, &record.Status, &record.CreatedAt, &record.UpdatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanGuarantee(row scanner) (*guaranteeRecord, error) {
	var record guaranteeRecord
	if err := row.Scan(&record.ID, &record.ContractID, &record.GuaranteeType, &record.ProviderName, &record.ReferenceNumber, &record.Amount, &record.ExpiryDate, &record.Status, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanContract(row scanner) (*contractRecord, error) {
	var record contractRecord
	if err := row.Scan(&record.ID, &record.VendorID, &record.OriginalValue, &record.CurrentValue, &record.StartDate, &record.EndDate, &record.RevisedEndDate, &record.Status); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanVariation(row scanner) (*variationRecord, error) {
	var record variationRecord
	if err := row.Scan(&record.ID, &record.ContractID, &record.PriceChange, &record.ScheduleImpactDays); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanComplianceCheck(row scanner) (*complianceCheckRecord, error) {
	var record complianceCheckRecord
	var checks []byte
	if err := row.Scan(&record.ID, &record.ContractID, &record.ObjectType, &record.ObjectID, &record.Status, &checks, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	record.Checks = make(map[string]CheckResult)
	if len(checks) > 0 {
		_ = json.Unmarshal(checks, &record.Checks)
	}
	return &record, nil
}

func scanVariationImpact(row scanner) (*variationImpactRecord, error) {
	var record variationImpactRecord
	if err := row.Scan(&record.ID, &record.VariationOrderID, &record.ContractID, &record.BudgetImpact, &record.ScheduleImpactDays, &record.CumulativeVOPercentage, &record.ApprovalThreshold, &record.RiskLevel, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func normalizeScanError(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRecordNotFound
	}
	return err
}
