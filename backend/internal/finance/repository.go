package finance

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrRecordNotFound = errors.New("record not found")

type taxCodeRecord struct {
	ID              uuid.UUID
	Code            string
	Description     string
	TaxRate         float64
	WithholdingRate float64
	IsActive        bool
	CreatedAt       time.Time
}

type toleranceRecord struct {
	ID               uuid.UUID
	ToleranceType    string
	PercentTolerance float64
	AmountTolerance  float64
	IsActive         bool
	UpdatedBy        *uuid.UUID
	UpdatedAt        time.Time
}

type distributionRecord struct {
	ID                  uuid.UUID
	InvoiceID           uuid.UUID
	LineNumber          int32
	GLAccount           string
	CostCenter          *string
	WBSID               *uuid.UUID
	CostCodeID          *uuid.UUID
	Amount              float64
	DistributionPercent float64
	CreatedAt           time.Time
}

type taxDetailRecord struct {
	ID                uuid.UUID
	InvoiceID         uuid.UUID
	TaxCodeID         uuid.UUID
	TaxableAmount     float64
	TaxAmount         float64
	WithholdingAmount float64
	CreatedAt         time.Time
}

type adjustmentNoteRecord struct {
	ID         uuid.UUID
	InvoiceID  uuid.UUID
	NoteNumber string
	NoteType   string
	Reason     string
	Amount     float64
	CreatedBy  uuid.UUID
	CreatedAt  time.Time
}

type apPostingRecord struct {
	ID                uuid.UUID
	InvoiceID         uuid.UUID
	IdempotencyKey    string
	ERPDocumentNumber *string
	PostingStatus     string
	ErrorMessage      *string
	PostedAt          *time.Time
	CreatedAt         time.Time
}

type paymentProposalRecord struct {
	ID             uuid.UUID
	ProposalNumber string
	VendorID       *uuid.UUID
	DueOnOrBefore  time.Time
	Status         string
	TotalAmount    float64
	CreatedBy      uuid.UUID
	CreatedAt      time.Time
}

type paymentRunRecord struct {
	ID            uuid.UUID
	RunNumber     string
	ProposalID    *uuid.UUID
	Status        string
	BankReference *string
	TotalAmount   float64
	CreatedBy     uuid.UUID
	CreatedAt     time.Time
	CompletedAt   *time.Time
}

type remittanceRecord struct {
	ID                  uuid.UUID
	PaymentRunID        uuid.UUID
	InvoiceID           uuid.UUID
	VendorID            uuid.UUID
	Amount              float64
	RemittanceReference string
	VisibleToSupplier   bool
	CreatedAt           time.Time
}

type integrationEventRecord struct {
	ID             uuid.UUID
	EventType      string
	ObjectType     string
	ObjectID       uuid.UUID
	IdempotencyKey string
	Status         string
	Attempts       int32
	LastError      *string
	NextRetryAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type invoiceExceptionRecord struct {
	InvoiceID     uuid.UUID
	InvoiceNumber string
	VendorID      uuid.UUID
	Status        string
	MatchStatus   string
	Issue         string
	Amount        float64
	CreatedAt     time.Time
}

type dashboardRecord struct {
	TouchlessInvoiceRate   float64
	MatchExceptionRate     float64
	PaymentOnTimeRate      float64
	APPending              int
	APPostingFailures      int
	OpenInvoiceExceptions  int
	PendingPaymentProposal int
}

type Repository interface {
	ListTaxCodes(ctx context.Context) ([]taxCodeRecord, error)
	ListTolerances(ctx context.Context) ([]toleranceRecord, error)
	UpsertTolerance(ctx context.Context, record toleranceRecord) (*toleranceRecord, error)
	AddDistribution(ctx context.Context, record distributionRecord) (*distributionRecord, error)
	ListDistributions(ctx context.Context, invoiceID uuid.UUID) ([]distributionRecord, error)
	AddTaxDetail(ctx context.Context, record taxDetailRecord) (*taxDetailRecord, error)
	CreateAdjustmentNote(ctx context.Context, record adjustmentNoteRecord) (*adjustmentNoteRecord, error)
	GetAPPostingByKey(ctx context.Context, idempotencyKey string) (*apPostingRecord, error)
	CreateAPPosting(ctx context.Context, record apPostingRecord) (*apPostingRecord, error)
	CreateIntegrationEvent(ctx context.Context, record integrationEventRecord) error
	NextPaymentProposalNumber(ctx context.Context) (string, error)
	SumApprovedInvoicesDue(ctx context.Context, vendorID *uuid.UUID, dueOnOrBefore time.Time) (float64, error)
	CreatePaymentProposal(ctx context.Context, record paymentProposalRecord) (*paymentProposalRecord, error)
	GetPaymentProposal(ctx context.Context, id uuid.UUID) (*paymentProposalRecord, error)
	ListPaymentProposals(ctx context.Context) ([]paymentProposalRecord, error)
	NextPaymentRunNumber(ctx context.Context) (string, error)
	CreatePaymentRun(ctx context.Context, record paymentRunRecord) (*paymentRunRecord, error)
	ListPaymentRuns(ctx context.Context) ([]paymentRunRecord, error)
	CreateRemittance(ctx context.Context, record remittanceRecord) (*remittanceRecord, error)
	ListInvoiceExceptions(ctx context.Context) ([]invoiceExceptionRecord, error)
	ListIntegrationEvents(ctx context.Context) ([]integrationEventRecord, error)
	GetDashboard(ctx context.Context) (dashboardRecord, error)
}

type repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) ListTaxCodes(ctx context.Context) ([]taxCodeRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, code, description, tax_rate, withholding_rate, is_active, created_at FROM finance_tax_codes ORDER BY code`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]taxCodeRecord, 0)
	for rows.Next() {
		record, err := scanTaxCode(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) ListTolerances(ctx context.Context) ([]toleranceRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, tolerance_type, percent_tolerance, amount_tolerance, is_active, updated_by, updated_at FROM finance_tolerance_configs ORDER BY tolerance_type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]toleranceRecord, 0)
	for rows.Next() {
		record, err := scanTolerance(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) UpsertTolerance(ctx context.Context, record toleranceRecord) (*toleranceRecord, error) {
	return scanTolerance(r.db.QueryRow(ctx, `
		INSERT INTO finance_tolerance_configs (tolerance_type, percent_tolerance, amount_tolerance, updated_by)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (tolerance_type) DO UPDATE SET percent_tolerance=EXCLUDED.percent_tolerance, amount_tolerance=EXCLUDED.amount_tolerance, updated_by=EXCLUDED.updated_by, updated_at=NOW()
		RETURNING id, tolerance_type, percent_tolerance, amount_tolerance, is_active, updated_by, updated_at`,
		record.ToleranceType, record.PercentTolerance, record.AmountTolerance, record.UpdatedBy))
}

func (r *repository) AddDistribution(ctx context.Context, record distributionRecord) (*distributionRecord, error) {
	return scanDistribution(r.db.QueryRow(ctx, `
		INSERT INTO invoice_accounting_distributions (invoice_id, line_number, gl_account, cost_center, wbs_id, cost_code_id, amount, distribution_percent)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8)
		ON CONFLICT (invoice_id, line_number) DO UPDATE SET gl_account=EXCLUDED.gl_account, cost_center=EXCLUDED.cost_center, wbs_id=EXCLUDED.wbs_id, cost_code_id=EXCLUDED.cost_code_id, amount=EXCLUDED.amount, distribution_percent=EXCLUDED.distribution_percent
		RETURNING id, invoice_id, line_number, gl_account, cost_center, wbs_id, cost_code_id, amount, distribution_percent, created_at`,
		record.InvoiceID, record.LineNumber, record.GLAccount, record.CostCenter, record.WBSID, record.CostCodeID, record.Amount, record.DistributionPercent))
}

func (r *repository) ListDistributions(ctx context.Context, invoiceID uuid.UUID) ([]distributionRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, invoice_id, line_number, gl_account, cost_center, wbs_id, cost_code_id, amount, distribution_percent, created_at FROM invoice_accounting_distributions WHERE invoice_id=$1 ORDER BY line_number`, invoiceID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]distributionRecord, 0)
	for rows.Next() {
		record, err := scanDistribution(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) AddTaxDetail(ctx context.Context, record taxDetailRecord) (*taxDetailRecord, error) {
	return scanTaxDetail(r.db.QueryRow(ctx, `
		INSERT INTO invoice_tax_details (invoice_id, tax_code_id, taxable_amount, tax_amount, withholding_amount)
		VALUES ($1,$2,$3,$4,$5)
		RETURNING id, invoice_id, tax_code_id, taxable_amount, tax_amount, withholding_amount, created_at`,
		record.InvoiceID, record.TaxCodeID, record.TaxableAmount, record.TaxAmount, record.WithholdingAmount))
}

func (r *repository) CreateAdjustmentNote(ctx context.Context, record adjustmentNoteRecord) (*adjustmentNoteRecord, error) {
	return scanAdjustmentNote(r.db.QueryRow(ctx, `
		INSERT INTO invoice_adjustment_notes (invoice_id, note_number, note_type, reason, amount, created_by)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, invoice_id, note_number, note_type, reason, amount, created_by, created_at`,
		record.InvoiceID, record.NoteNumber, record.NoteType, record.Reason, record.Amount, record.CreatedBy))
}

func (r *repository) GetAPPostingByKey(ctx context.Context, idempotencyKey string) (*apPostingRecord, error) {
	return scanAPPosting(r.db.QueryRow(ctx, `SELECT id, invoice_id, idempotency_key, erp_document_number, posting_status, error_message, posted_at, created_at FROM ap_postings WHERE idempotency_key=$1`, idempotencyKey))
}

func (r *repository) CreateAPPosting(ctx context.Context, record apPostingRecord) (*apPostingRecord, error) {
	return scanAPPosting(r.db.QueryRow(ctx, `
		INSERT INTO ap_postings (invoice_id, idempotency_key, erp_document_number, posting_status, error_message, posted_at)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, invoice_id, idempotency_key, erp_document_number, posting_status, error_message, posted_at, created_at`,
		record.InvoiceID, record.IdempotencyKey, record.ERPDocumentNumber, record.PostingStatus, record.ErrorMessage, record.PostedAt))
}

func (r *repository) CreateIntegrationEvent(ctx context.Context, record integrationEventRecord) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO finance_integration_events (event_type, object_type, object_id, idempotency_key, status)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (idempotency_key) DO NOTHING`,
		record.EventType, record.ObjectType, record.ObjectID, record.IdempotencyKey, record.Status)
	return err
}

func (r *repository) NextPaymentProposalNumber(ctx context.Context) (string, error) {
	var seq int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) + 1 FROM payment_proposals WHERE proposal_number LIKE $1`, fmt.Sprintf("PAYP-%d-%%", time.Now().Year())).Scan(&seq)
	return fmt.Sprintf("PAYP-%d-%04d", time.Now().Year(), seq), err
}

func (r *repository) SumApprovedInvoicesDue(ctx context.Context, vendorID *uuid.UUID, dueOnOrBefore time.Time) (float64, error) {
	var total float64
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(SUM(value),0)
		FROM invoices
		WHERE status='approved_for_payment'
		  AND invoice_date <= $1
		  AND ($2::uuid IS NULL OR vendor_id=$2)`, dueOnOrBefore, vendorID).Scan(&total)
	return total, err
}

func (r *repository) CreatePaymentProposal(ctx context.Context, record paymentProposalRecord) (*paymentProposalRecord, error) {
	return scanPaymentProposal(r.db.QueryRow(ctx, `
		INSERT INTO payment_proposals (proposal_number, vendor_id, due_on_or_before, status, total_amount, created_by)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, proposal_number, vendor_id, due_on_or_before, status, total_amount, created_by, created_at`,
		record.ProposalNumber, record.VendorID, record.DueOnOrBefore, record.Status, record.TotalAmount, record.CreatedBy))
}

func (r *repository) GetPaymentProposal(ctx context.Context, id uuid.UUID) (*paymentProposalRecord, error) {
	return scanPaymentProposal(r.db.QueryRow(ctx, `SELECT id, proposal_number, vendor_id, due_on_or_before, status, total_amount, created_by, created_at FROM payment_proposals WHERE id=$1`, id))
}

func (r *repository) ListPaymentProposals(ctx context.Context) ([]paymentProposalRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, proposal_number, vendor_id, due_on_or_before, status, total_amount, created_by, created_at FROM payment_proposals ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]paymentProposalRecord, 0)
	for rows.Next() {
		record, err := scanPaymentProposal(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) NextPaymentRunNumber(ctx context.Context) (string, error) {
	var seq int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) + 1 FROM payment_runs WHERE run_number LIKE $1`, fmt.Sprintf("PAYR-%d-%%", time.Now().Year())).Scan(&seq)
	return fmt.Sprintf("PAYR-%d-%04d", time.Now().Year(), seq), err
}

func (r *repository) CreatePaymentRun(ctx context.Context, record paymentRunRecord) (*paymentRunRecord, error) {
	return scanPaymentRun(r.db.QueryRow(ctx, `
		INSERT INTO payment_runs (run_number, proposal_id, status, bank_reference, total_amount, created_by)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, run_number, proposal_id, status, bank_reference, total_amount, created_by, created_at, completed_at`,
		record.RunNumber, record.ProposalID, record.Status, record.BankReference, record.TotalAmount, record.CreatedBy))
}

func (r *repository) ListPaymentRuns(ctx context.Context) ([]paymentRunRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, run_number, proposal_id, status, bank_reference, total_amount, created_by, created_at, completed_at FROM payment_runs ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]paymentRunRecord, 0)
	for rows.Next() {
		record, err := scanPaymentRun(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) CreateRemittance(ctx context.Context, record remittanceRecord) (*remittanceRecord, error) {
	return scanRemittance(r.db.QueryRow(ctx, `
		INSERT INTO payment_remittances (payment_run_id, invoice_id, vendor_id, amount, remittance_reference, visible_to_supplier)
		VALUES ($1,$2,$3,$4,$5,$6)
		RETURNING id, payment_run_id, invoice_id, vendor_id, amount, remittance_reference, visible_to_supplier, created_at`,
		record.PaymentRunID, record.InvoiceID, record.VendorID, record.Amount, record.RemittanceReference, record.VisibleToSupplier))
}

func (r *repository) ListInvoiceExceptions(ctx context.Context) ([]invoiceExceptionRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, invoice_number, vendor_id, status, COALESCE(match_status,'pending'), 
			CASE WHEN status='on_hold' THEN 'invoice on hold' WHEN COALESCE(match_status,'pending')='discrepancy' THEN 'matching discrepancy' ELSE 'AP posting failure' END,
			value, created_at
		FROM invoices
		WHERE status='on_hold' OR COALESCE(match_status,'pending')='discrepancy' OR EXISTS (SELECT 1 FROM ap_postings ap WHERE ap.invoice_id=invoices.id AND ap.posting_status='failed')
		ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]invoiceExceptionRecord, 0)
	for rows.Next() {
		var record invoiceExceptionRecord
		if err := rows.Scan(&record.InvoiceID, &record.InvoiceNumber, &record.VendorID, &record.Status, &record.MatchStatus, &record.Issue, &record.Amount, &record.CreatedAt); err != nil {
			return nil, err
		}
		records = append(records, record)
	}
	return records, rows.Err()
}

func (r *repository) ListIntegrationEvents(ctx context.Context) ([]integrationEventRecord, error) {
	rows, err := r.db.Query(ctx, `SELECT id, event_type, object_type, object_id, idempotency_key, status, attempts, last_error, next_retry_at, created_at, updated_at FROM finance_integration_events ORDER BY updated_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	records := make([]integrationEventRecord, 0)
	for rows.Next() {
		record, err := scanIntegrationEvent(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (r *repository) GetDashboard(ctx context.Context) (dashboardRecord, error) {
	var record dashboardRecord
	err := r.db.QueryRow(ctx, `
		WITH invoice_stats AS (
			SELECT
				COUNT(*)::float AS total,
				COUNT(*) FILTER (WHERE match_status='matched' AND status IN ('verified','approved_for_payment','paid'))::float AS touchless,
				COUNT(*) FILTER (WHERE match_status='discrepancy')::float AS exceptions,
				COUNT(*) FILTER (WHERE status='paid')::float AS paid
			FROM invoices
		)
		SELECT
			COALESCE(ROUND((touchless / NULLIF(total,0) * 100)::numeric, 2), 0),
			COALESCE(ROUND((exceptions / NULLIF(total,0) * 100)::numeric, 2), 0),
			COALESCE(ROUND((paid / NULLIF(total,0) * 100)::numeric, 2), 0),
			(SELECT COUNT(*) FROM ap_postings WHERE posting_status='pending'),
			(SELECT COUNT(*) FROM ap_postings WHERE posting_status='failed'),
			(SELECT COUNT(*) FROM invoices WHERE status='on_hold' OR COALESCE(match_status,'pending')='discrepancy'),
			(SELECT COUNT(*) FROM payment_proposals WHERE status='draft')
		FROM invoice_stats`).Scan(&record.TouchlessInvoiceRate, &record.MatchExceptionRate, &record.PaymentOnTimeRate, &record.APPending, &record.APPostingFailures, &record.OpenInvoiceExceptions, &record.PendingPaymentProposal)
	return record, err
}

type scanner interface {
	Scan(dest ...interface{}) error
}

func scanTaxCode(row scanner) (*taxCodeRecord, error) {
	var record taxCodeRecord
	if err := row.Scan(&record.ID, &record.Code, &record.Description, &record.TaxRate, &record.WithholdingRate, &record.IsActive, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanTolerance(row scanner) (*toleranceRecord, error) {
	var record toleranceRecord
	if err := row.Scan(&record.ID, &record.ToleranceType, &record.PercentTolerance, &record.AmountTolerance, &record.IsActive, &record.UpdatedBy, &record.UpdatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanDistribution(row scanner) (*distributionRecord, error) {
	var record distributionRecord
	if err := row.Scan(&record.ID, &record.InvoiceID, &record.LineNumber, &record.GLAccount, &record.CostCenter, &record.WBSID, &record.CostCodeID, &record.Amount, &record.DistributionPercent, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanTaxDetail(row scanner) (*taxDetailRecord, error) {
	var record taxDetailRecord
	if err := row.Scan(&record.ID, &record.InvoiceID, &record.TaxCodeID, &record.TaxableAmount, &record.TaxAmount, &record.WithholdingAmount, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanAdjustmentNote(row scanner) (*adjustmentNoteRecord, error) {
	var record adjustmentNoteRecord
	if err := row.Scan(&record.ID, &record.InvoiceID, &record.NoteNumber, &record.NoteType, &record.Reason, &record.Amount, &record.CreatedBy, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanAPPosting(row scanner) (*apPostingRecord, error) {
	var record apPostingRecord
	if err := row.Scan(&record.ID, &record.InvoiceID, &record.IdempotencyKey, &record.ERPDocumentNumber, &record.PostingStatus, &record.ErrorMessage, &record.PostedAt, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanPaymentProposal(row scanner) (*paymentProposalRecord, error) {
	var record paymentProposalRecord
	if err := row.Scan(&record.ID, &record.ProposalNumber, &record.VendorID, &record.DueOnOrBefore, &record.Status, &record.TotalAmount, &record.CreatedBy, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanPaymentRun(row scanner) (*paymentRunRecord, error) {
	var record paymentRunRecord
	if err := row.Scan(&record.ID, &record.RunNumber, &record.ProposalID, &record.Status, &record.BankReference, &record.TotalAmount, &record.CreatedBy, &record.CreatedAt, &record.CompletedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanRemittance(row scanner) (*remittanceRecord, error) {
	var record remittanceRecord
	if err := row.Scan(&record.ID, &record.PaymentRunID, &record.InvoiceID, &record.VendorID, &record.Amount, &record.RemittanceReference, &record.VisibleToSupplier, &record.CreatedAt); err != nil {
		return nil, normalizeScanError(err)
	}
	return &record, nil
}

func scanIntegrationEvent(row scanner) (*integrationEventRecord, error) {
	var record integrationEventRecord
	if err := row.Scan(&record.ID, &record.EventType, &record.ObjectType, &record.ObjectID, &record.IdempotencyKey, &record.Status, &record.Attempts, &record.LastError, &record.NextRetryAt, &record.CreatedAt, &record.UpdatedAt); err != nil {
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
