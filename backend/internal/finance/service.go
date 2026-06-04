package finance

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/google/uuid"
)

var (
	ErrInvalidInput     = errors.New("invalid finance input")
	ErrInvoiceNotFound  = errors.New("invoice not found")
	ErrPostingNotFound  = errors.New("AP posting not found")
	ErrProposalNotFound = errors.New("payment proposal not found")
)

type DistributionInput struct {
	LineNumber          int32   `json:"line_number" validate:"required,gte=1"`
	GLAccount           string  `json:"gl_account" validate:"required,max=80"`
	CostCenter          string  `json:"cost_center,omitempty" validate:"omitempty,max=80"`
	WBSID               string  `json:"wbs_id,omitempty" validate:"omitempty,uuid"`
	CostCodeID          string  `json:"cost_code_id,omitempty" validate:"omitempty,uuid"`
	Amount              float64 `json:"amount" validate:"required,gt=0"`
	DistributionPercent float64 `json:"distribution_percent" validate:"required,gt=0,lte=100"`
}

type TaxDetailInput struct {
	TaxCodeID         string  `json:"tax_code_id" validate:"required,uuid"`
	TaxableAmount     float64 `json:"taxable_amount" validate:"required,gte=0"`
	TaxAmount         float64 `json:"tax_amount" validate:"required,gte=0"`
	WithholdingAmount float64 `json:"withholding_amount,omitempty" validate:"omitempty,gte=0"`
}

type AdjustmentNoteInput struct {
	NoteNumber string  `json:"note_number" validate:"required,max=100"`
	NoteType   string  `json:"note_type" validate:"required,oneof=credit debit"`
	Reason     string  `json:"reason" validate:"required,max=4000"`
	Amount     float64 `json:"amount" validate:"required,gt=0"`
}

type APPostingInput struct {
	IdempotencyKey string `json:"idempotency_key" validate:"required,max=160"`
}

type ToleranceInput struct {
	ToleranceType    string  `json:"tolerance_type" validate:"required,oneof=quantity price tax freight retention progress_claim"`
	PercentTolerance float64 `json:"percent_tolerance" validate:"gte=0,lte=100"`
	AmountTolerance  float64 `json:"amount_tolerance" validate:"gte=0"`
}

type PaymentProposalInput struct {
	VendorID      string `json:"vendor_id,omitempty" validate:"omitempty,uuid"`
	DueOnOrBefore string `json:"due_on_or_before" validate:"required"`
}

type PaymentRunInput struct {
	ProposalID    string `json:"proposal_id" validate:"required,uuid"`
	BankReference string `json:"bank_reference,omitempty" validate:"omitempty,max=120"`
}

type RemittanceInput struct {
	InvoiceID           string  `json:"invoice_id" validate:"required,uuid"`
	VendorID            string  `json:"vendor_id" validate:"required,uuid"`
	Amount              float64 `json:"amount" validate:"required,gt=0"`
	RemittanceReference string  `json:"remittance_reference" validate:"required,max=120"`
}

type TaxCodeResponse struct {
	ID              uuid.UUID `json:"id"`
	Code            string    `json:"code"`
	Description     string    `json:"description"`
	TaxRate         float64   `json:"tax_rate"`
	WithholdingRate float64   `json:"withholding_rate"`
	IsActive        bool      `json:"is_active"`
	CreatedAt       time.Time `json:"created_at"`
}

type ToleranceResponse struct {
	ID               uuid.UUID  `json:"id"`
	ToleranceType    string     `json:"tolerance_type"`
	PercentTolerance float64    `json:"percent_tolerance"`
	AmountTolerance  float64    `json:"amount_tolerance"`
	IsActive         bool       `json:"is_active"`
	UpdatedBy        *uuid.UUID `json:"updated_by,omitempty"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

type DistributionResponse struct {
	ID                  uuid.UUID  `json:"id"`
	InvoiceID           uuid.UUID  `json:"invoice_id"`
	LineNumber          int32      `json:"line_number"`
	GLAccount           string     `json:"gl_account"`
	CostCenter          *string    `json:"cost_center,omitempty"`
	WBSID               *uuid.UUID `json:"wbs_id,omitempty"`
	CostCodeID          *uuid.UUID `json:"cost_code_id,omitempty"`
	Amount              float64    `json:"amount"`
	DistributionPercent float64    `json:"distribution_percent"`
	CreatedAt           time.Time  `json:"created_at"`
}

type TaxDetailResponse struct {
	ID                uuid.UUID `json:"id"`
	InvoiceID         uuid.UUID `json:"invoice_id"`
	TaxCodeID         uuid.UUID `json:"tax_code_id"`
	TaxableAmount     float64   `json:"taxable_amount"`
	TaxAmount         float64   `json:"tax_amount"`
	WithholdingAmount float64   `json:"withholding_amount"`
	CreatedAt         time.Time `json:"created_at"`
}

type AdjustmentNoteResponse struct {
	ID         uuid.UUID `json:"id"`
	InvoiceID  uuid.UUID `json:"invoice_id"`
	NoteNumber string    `json:"note_number"`
	NoteType   string    `json:"note_type"`
	Reason     string    `json:"reason"`
	Amount     float64   `json:"amount"`
	CreatedBy  uuid.UUID `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
}

type APPostingResponse struct {
	ID                uuid.UUID  `json:"id"`
	InvoiceID         uuid.UUID  `json:"invoice_id"`
	IdempotencyKey    string     `json:"idempotency_key"`
	ERPDocumentNumber *string    `json:"erp_document_number,omitempty"`
	PostingStatus     string     `json:"posting_status"`
	ErrorMessage      *string    `json:"error_message,omitempty"`
	PostedAt          *time.Time `json:"posted_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
}

type PaymentProposalResponse struct {
	ID             uuid.UUID  `json:"id"`
	ProposalNumber string     `json:"proposal_number"`
	VendorID       *uuid.UUID `json:"vendor_id,omitempty"`
	DueOnOrBefore  string     `json:"due_on_or_before"`
	Status         string     `json:"status"`
	TotalAmount    float64    `json:"total_amount"`
	CreatedBy      uuid.UUID  `json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
}

type PaymentRunResponse struct {
	ID            uuid.UUID  `json:"id"`
	RunNumber     string     `json:"run_number"`
	ProposalID    *uuid.UUID `json:"proposal_id,omitempty"`
	Status        string     `json:"status"`
	BankReference *string    `json:"bank_reference,omitempty"`
	TotalAmount   float64    `json:"total_amount"`
	CreatedBy     uuid.UUID  `json:"created_by"`
	CreatedAt     time.Time  `json:"created_at"`
	CompletedAt   *time.Time `json:"completed_at,omitempty"`
}

type RemittanceResponse struct {
	ID                  uuid.UUID `json:"id"`
	PaymentRunID        uuid.UUID `json:"payment_run_id"`
	InvoiceID           uuid.UUID `json:"invoice_id"`
	VendorID            uuid.UUID `json:"vendor_id"`
	Amount              float64   `json:"amount"`
	RemittanceReference string    `json:"remittance_reference"`
	VisibleToSupplier   bool      `json:"visible_to_supplier"`
	CreatedAt           time.Time `json:"created_at"`
}

type IntegrationEventResponse struct {
	ID             uuid.UUID  `json:"id"`
	EventType      string     `json:"event_type"`
	ObjectType     string     `json:"object_type"`
	ObjectID       uuid.UUID  `json:"object_id"`
	IdempotencyKey string     `json:"idempotency_key"`
	Status         string     `json:"status"`
	Attempts       int32      `json:"attempts"`
	LastError      *string    `json:"last_error,omitempty"`
	NextRetryAt    *time.Time `json:"next_retry_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type InvoiceExceptionResponse struct {
	InvoiceID     uuid.UUID `json:"invoice_id"`
	InvoiceNumber string    `json:"invoice_number"`
	VendorID      uuid.UUID `json:"vendor_id"`
	Status        string    `json:"status"`
	MatchStatus   string    `json:"match_status"`
	Issue         string    `json:"issue"`
	Amount        float64   `json:"amount"`
	CreatedAt     time.Time `json:"created_at"`
}

type DashboardResponse struct {
	TouchlessInvoiceRate   float64 `json:"touchless_invoice_rate"`
	MatchExceptionRate     float64 `json:"match_exception_rate"`
	PaymentOnTimeRate      float64 `json:"payment_on_time_rate"`
	APPending              int     `json:"ap_pending"`
	APPostingFailures      int     `json:"ap_posting_failures"`
	OpenInvoiceExceptions  int     `json:"open_invoice_exceptions"`
	PendingPaymentProposal int     `json:"pending_payment_proposals"`
}

type ERPConnector interface {
	PostAPInvoice(ctx context.Context, invoiceID uuid.UUID, idempotencyKey string) (string, error)
}

type noopERPConnector struct{}

func NewNoopERPConnector() ERPConnector { return noopERPConnector{} }

func (noopERPConnector) PostAPInvoice(_ context.Context, invoiceID uuid.UUID, idempotencyKey string) (string, error) {
	return fmt.Sprintf("NOOP-AP-%s-%s", invoiceID.String()[:8], idempotencyKey[:min(8, len(idempotencyKey))]), nil
}

type Service interface {
	ListTaxCodes(ctx context.Context) ([]TaxCodeResponse, error)
	ListTolerances(ctx context.Context) ([]ToleranceResponse, error)
	UpsertTolerance(ctx context.Context, userID uuid.UUID, input ToleranceInput) (*ToleranceResponse, error)
	AddDistribution(ctx context.Context, invoiceID uuid.UUID, input DistributionInput) (*DistributionResponse, error)
	ListDistributions(ctx context.Context, invoiceID uuid.UUID) ([]DistributionResponse, error)
	AddTaxDetail(ctx context.Context, invoiceID uuid.UUID, input TaxDetailInput) (*TaxDetailResponse, error)
	CreateAdjustmentNote(ctx context.Context, invoiceID uuid.UUID, userID uuid.UUID, input AdjustmentNoteInput) (*AdjustmentNoteResponse, error)
	PostAPInvoice(ctx context.Context, invoiceID uuid.UUID, input APPostingInput) (*APPostingResponse, error)
	CreatePaymentProposal(ctx context.Context, userID uuid.UUID, input PaymentProposalInput) (*PaymentProposalResponse, error)
	ListPaymentProposals(ctx context.Context) ([]PaymentProposalResponse, error)
	CreatePaymentRun(ctx context.Context, userID uuid.UUID, input PaymentRunInput) (*PaymentRunResponse, error)
	ListPaymentRuns(ctx context.Context) ([]PaymentRunResponse, error)
	CreateRemittance(ctx context.Context, runID uuid.UUID, input RemittanceInput) (*RemittanceResponse, error)
	ListInvoiceExceptions(ctx context.Context) ([]InvoiceExceptionResponse, error)
	ListIntegrationEvents(ctx context.Context) ([]IntegrationEventResponse, error)
	GetDashboard(ctx context.Context) (*DashboardResponse, error)
}

type service struct {
	repo Repository
	erp  ERPConnector
}

func NewService(repo Repository, erp ERPConnector) Service {
	return &service{repo: repo, erp: erp}
}

func (s *service) ListTaxCodes(ctx context.Context) ([]TaxCodeResponse, error) {
	rows, err := s.repo.ListTaxCodes(ctx)
	if err != nil {
		return nil, err
	}
	return mapTaxCodes(rows), nil
}

func (s *service) ListTolerances(ctx context.Context) ([]ToleranceResponse, error) {
	rows, err := s.repo.ListTolerances(ctx)
	if err != nil {
		return nil, err
	}
	return mapTolerances(rows), nil
}

func (s *service) UpsertTolerance(ctx context.Context, userID uuid.UUID, input ToleranceInput) (*ToleranceResponse, error) {
	record, err := s.repo.UpsertTolerance(ctx, toleranceRecord{
		ToleranceType:    input.ToleranceType,
		PercentTolerance: input.PercentTolerance,
		AmountTolerance:  input.AmountTolerance,
		UpdatedBy:        &userID,
	})
	if err != nil {
		return nil, err
	}
	return toToleranceResponse(*record), nil
}

func (s *service) AddDistribution(ctx context.Context, invoiceID uuid.UUID, input DistributionInput) (*DistributionResponse, error) {
	record := distributionRecord{
		InvoiceID:           invoiceID,
		LineNumber:          input.LineNumber,
		GLAccount:           input.GLAccount,
		CostCenter:          optionalString(input.CostCenter),
		Amount:              input.Amount,
		DistributionPercent: input.DistributionPercent,
	}
	if input.WBSID != "" {
		id, err := uuid.Parse(input.WBSID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		record.WBSID = &id
	}
	if input.CostCodeID != "" {
		id, err := uuid.Parse(input.CostCodeID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		record.CostCodeID = &id
	}
	created, err := s.repo.AddDistribution(ctx, record)
	if err != nil {
		return nil, err
	}
	return toDistributionResponse(*created), nil
}

func (s *service) ListDistributions(ctx context.Context, invoiceID uuid.UUID) ([]DistributionResponse, error) {
	rows, err := s.repo.ListDistributions(ctx, invoiceID)
	if err != nil {
		return nil, err
	}
	return mapDistributions(rows), nil
}

func (s *service) AddTaxDetail(ctx context.Context, invoiceID uuid.UUID, input TaxDetailInput) (*TaxDetailResponse, error) {
	taxCodeID, err := uuid.Parse(input.TaxCodeID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	created, err := s.repo.AddTaxDetail(ctx, taxDetailRecord{
		InvoiceID:         invoiceID,
		TaxCodeID:         taxCodeID,
		TaxableAmount:     input.TaxableAmount,
		TaxAmount:         input.TaxAmount,
		WithholdingAmount: input.WithholdingAmount,
	})
	if err != nil {
		return nil, err
	}
	return toTaxDetailResponse(*created), nil
}

func (s *service) CreateAdjustmentNote(ctx context.Context, invoiceID uuid.UUID, userID uuid.UUID, input AdjustmentNoteInput) (*AdjustmentNoteResponse, error) {
	created, err := s.repo.CreateAdjustmentNote(ctx, adjustmentNoteRecord{
		InvoiceID:  invoiceID,
		NoteNumber: input.NoteNumber,
		NoteType:   input.NoteType,
		Reason:     input.Reason,
		Amount:     input.Amount,
		CreatedBy:  userID,
	})
	if err != nil {
		return nil, err
	}
	return toAdjustmentNoteResponse(*created), nil
}

func (s *service) PostAPInvoice(ctx context.Context, invoiceID uuid.UUID, input APPostingInput) (*APPostingResponse, error) {
	existing, err := s.repo.GetAPPostingByKey(ctx, input.IdempotencyKey)
	if err == nil {
		return toAPPostingResponse(*existing), nil
	}
	if !errors.Is(err, ErrRecordNotFound) {
		return nil, err
	}
	erpDoc, postErr := s.erp.PostAPInvoice(ctx, invoiceID, input.IdempotencyKey)
	status := "posted"
	var errorMessage *string
	var postedAt *time.Time
	if postErr != nil {
		status = "failed"
		msg := postErr.Error()
		errorMessage = &msg
	} else {
		now := time.Now()
		postedAt = &now
	}
	created, err := s.repo.CreateAPPosting(ctx, apPostingRecord{
		InvoiceID:         invoiceID,
		IdempotencyKey:    input.IdempotencyKey,
		ERPDocumentNumber: optionalString(erpDoc),
		PostingStatus:     status,
		ErrorMessage:      errorMessage,
		PostedAt:          postedAt,
	})
	if err != nil {
		return nil, err
	}
	_ = s.repo.CreateIntegrationEvent(ctx, integrationEventRecord{
		EventType:      "ap_posting",
		ObjectType:     "invoice",
		ObjectID:       invoiceID,
		IdempotencyKey: input.IdempotencyKey,
		Status:         mapPostingStatusToEvent(status),
	})
	return toAPPostingResponse(*created), nil
}

func (s *service) CreatePaymentProposal(ctx context.Context, userID uuid.UUID, input PaymentProposalInput) (*PaymentProposalResponse, error) {
	dueDate, err := parseDate(input.DueOnOrBefore)
	if err != nil {
		return nil, err
	}
	var vendorID *uuid.UUID
	if input.VendorID != "" {
		parsed, err := uuid.Parse(input.VendorID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		vendorID = &parsed
	}
	number, err := s.repo.NextPaymentProposalNumber(ctx)
	if err != nil {
		return nil, err
	}
	total, err := s.repo.SumApprovedInvoicesDue(ctx, vendorID, dueDate)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreatePaymentProposal(ctx, paymentProposalRecord{
		ProposalNumber: number,
		VendorID:       vendorID,
		DueOnOrBefore:  dueDate,
		Status:         "draft",
		TotalAmount:    total,
		CreatedBy:      userID,
	})
	if err != nil {
		return nil, err
	}
	return toPaymentProposalResponse(*created), nil
}

func (s *service) ListPaymentProposals(ctx context.Context) ([]PaymentProposalResponse, error) {
	rows, err := s.repo.ListPaymentProposals(ctx)
	if err != nil {
		return nil, err
	}
	return mapPaymentProposals(rows), nil
}

func (s *service) CreatePaymentRun(ctx context.Context, userID uuid.UUID, input PaymentRunInput) (*PaymentRunResponse, error) {
	proposalID, err := uuid.Parse(input.ProposalID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	proposal, err := s.repo.GetPaymentProposal(ctx, proposalID)
	if err != nil {
		return nil, mapRepoError(err, ErrProposalNotFound)
	}
	number, err := s.repo.NextPaymentRunNumber(ctx)
	if err != nil {
		return nil, err
	}
	created, err := s.repo.CreatePaymentRun(ctx, paymentRunRecord{
		RunNumber:     number,
		ProposalID:    &proposalID,
		Status:        "created",
		BankReference: optionalString(input.BankReference),
		TotalAmount:   proposal.TotalAmount,
		CreatedBy:     userID,
	})
	if err != nil {
		return nil, err
	}
	return toPaymentRunResponse(*created), nil
}

func (s *service) ListPaymentRuns(ctx context.Context) ([]PaymentRunResponse, error) {
	rows, err := s.repo.ListPaymentRuns(ctx)
	if err != nil {
		return nil, err
	}
	return mapPaymentRuns(rows), nil
}

func (s *service) CreateRemittance(ctx context.Context, runID uuid.UUID, input RemittanceInput) (*RemittanceResponse, error) {
	invoiceID, err := uuid.Parse(input.InvoiceID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	created, err := s.repo.CreateRemittance(ctx, remittanceRecord{
		PaymentRunID:        runID,
		InvoiceID:           invoiceID,
		VendorID:            vendorID,
		Amount:              input.Amount,
		RemittanceReference: input.RemittanceReference,
		VisibleToSupplier:   true,
	})
	if err != nil {
		return nil, err
	}
	return toRemittanceResponse(*created), nil
}

func (s *service) ListInvoiceExceptions(ctx context.Context) ([]InvoiceExceptionResponse, error) {
	rows, err := s.repo.ListInvoiceExceptions(ctx)
	if err != nil {
		return nil, err
	}
	return mapInvoiceExceptions(rows), nil
}

func (s *service) ListIntegrationEvents(ctx context.Context) ([]IntegrationEventResponse, error) {
	rows, err := s.repo.ListIntegrationEvents(ctx)
	if err != nil {
		return nil, err
	}
	return mapIntegrationEvents(rows), nil
}

func (s *service) GetDashboard(ctx context.Context) (*DashboardResponse, error) {
	row, err := s.repo.GetDashboard(ctx)
	if err != nil {
		return nil, err
	}
	return &DashboardResponse{
		TouchlessInvoiceRate:   row.TouchlessInvoiceRate,
		MatchExceptionRate:     row.MatchExceptionRate,
		PaymentOnTimeRate:      row.PaymentOnTimeRate,
		APPending:              row.APPending,
		APPostingFailures:      row.APPostingFailures,
		OpenInvoiceExceptions:  row.OpenInvoiceExceptions,
		PendingPaymentProposal: row.PendingPaymentProposal,
	}, nil
}

func mapPostingStatusToEvent(status string) string {
	if status == "posted" {
		return "sent"
	}
	return "failed"
}

func parseDate(value string) (time.Time, error) {
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return time.Time{}, fmt.Errorf("%w: expected YYYY-MM-DD", ErrInvalidInput)
	}
	return parsed, nil
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func mapRepoError(err error, notFound error) error {
	if errors.Is(err, ErrRecordNotFound) {
		return notFound
	}
	return err
}

func roundMoney(value float64) float64 {
	return math.Round(value*100) / 100
}
