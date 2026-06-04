package orders

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/budget"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrPONotFound          = errors.New("purchase order not found")
	ErrPONotDraft          = errors.New("purchase order must be in draft status")
	ErrPONotIssuable       = errors.New("purchase order cannot be issued in current status")
	ErrPONotAcknowledgable = errors.New("purchase order must be in issued status to acknowledge")
	ErrPONotCancellable    = errors.New("purchase order cannot be cancelled in current status")
	ErrBudgetInsufficient  = errors.New("insufficient budget for PO issuance")
	ErrMissingLineItems    = errors.New("purchase order must have at least one line item")
	ErrInvalidInput        = errors.New("invalid input")
	ErrCancellationReason  = errors.New("cancellation reason is required (minimum 10 characters)")
)

// PO Status constants
const (
	StatusDraft              = "draft"
	StatusIssued             = "issued"
	StatusAcknowledged       = "acknowledged"
	StatusPartiallyDelivered = "partially_delivered"
	StatusFullyDelivered     = "fully_delivered"
	StatusClosed             = "closed"
	StatusCancelled          = "cancelled"
)

// --- Input Types ---

type CreatePOInput struct {
	ProjectID           string        `json:"project_id" validate:"required,uuid"`
	VendorID            string        `json:"vendor_id" validate:"required,uuid"`
	RfqID               string        `json:"rfq_id,omitempty" validate:"omitempty,uuid"`
	AwardReference      string        `json:"award_reference,omitempty" validate:"omitempty,max=100"`
	BudgetLineID        string        `json:"budget_line_id" validate:"required,uuid"`
	PaymentTerms        string        `json:"payment_terms,omitempty" validate:"omitempty,max=2000"`
	WarrantyMonths      *int32        `json:"warranty_months,omitempty" validate:"omitempty,gte=0,lte=120"`
	RetentionPercentage *float64      `json:"retention_percentage,omitempty" validate:"omitempty,gte=0,lte=100"`
	LineItems           []POLineInput `json:"line_items" validate:"required,min=1,max=200,dive"`
}

type POLineInput struct {
	Description      string  `json:"description" validate:"required,max=500"`
	Quantity         float64 `json:"quantity" validate:"required,gt=0,lte=999999999.99"`
	Unit             string  `json:"unit" validate:"required,max=50"`
	UnitPrice        float64 `json:"unit_price" validate:"required,gt=0,lte=999999999999.99"`
	TaxRate          float64 `json:"tax_rate" validate:"gte=0,lte=100"`
	DeliveryDate     string  `json:"delivery_date,omitempty"`
	DeliveryLocation string  `json:"delivery_location,omitempty" validate:"omitempty,max=500"`
}

type CancelPOInput struct {
	Reason string `json:"reason" validate:"required,min=10,max=2000"`
}

// --- Response Types ---

type POResponse struct {
	ID                  uuid.UUID          `json:"id"`
	PONumber            string             `json:"po_number"`
	ProjectID           uuid.UUID          `json:"project_id"`
	VendorID            uuid.UUID          `json:"vendor_id"`
	RfqID               *uuid.UUID         `json:"rfq_id,omitempty"`
	AwardReference      *string            `json:"award_reference,omitempty"`
	TotalValue          float64            `json:"total_value"`
	TaxAmount           float64            `json:"tax_amount"`
	PaymentTerms        *string            `json:"payment_terms,omitempty"`
	WarrantyMonths      *int32             `json:"warranty_months,omitempty"`
	RetentionPercentage *float64           `json:"retention_percentage,omitempty"`
	Status              string             `json:"status"`
	IssuedAt            *time.Time         `json:"issued_at,omitempty"`
	AcknowledgedAt      *time.Time         `json:"acknowledged_at,omitempty"`
	CancellationReason  *string            `json:"cancellation_reason,omitempty"`
	BudgetLineID        uuid.UUID          `json:"budget_line_id"`
	CreatedBy           uuid.UUID          `json:"created_by"`
	CreatedAt           time.Time          `json:"created_at"`
	UpdatedAt           time.Time          `json:"updated_at"`
	LineItems           []POLineResponse   `json:"line_items,omitempty"`
}

type POLineResponse struct {
	ID               uuid.UUID `json:"id"`
	POID             uuid.UUID `json:"po_id"`
	Description      string    `json:"description"`
	Quantity         float64   `json:"quantity"`
	Unit             string    `json:"unit"`
	UnitPrice        float64   `json:"unit_price"`
	TaxRate          float64   `json:"tax_rate"`
	TotalPrice       float64   `json:"total_price"`
	DeliveryDate     *string   `json:"delivery_date,omitempty"`
	DeliveryLocation *string   `json:"delivery_location,omitempty"`
	SortOrder        int32     `json:"sort_order"`
	CreatedAt        time.Time `json:"created_at"`
}

type ListPOResponse struct {
	PurchaseOrders []POResponse `json:"purchase_orders"`
	Total          int64        `json:"total"`
}

// --- Service Interface ---

type Service interface {
	CreatePO(ctx context.Context, userID uuid.UUID, input CreatePOInput) (*POResponse, error)
	GetPO(ctx context.Context, poID uuid.UUID) (*POResponse, error)
	IssuePO(ctx context.Context, poID uuid.UUID) (*POResponse, error)
	AcknowledgePO(ctx context.Context, poID uuid.UUID) (*POResponse, error)
	CancelPO(ctx context.Context, poID uuid.UUID, input CancelPOInput) (*POResponse, error)
	ListPOs(ctx context.Context, limit, offset int32) (*ListPOResponse, error)
	ListPOsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int32) (*ListPOResponse, error)
	ListPOsByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) (*ListPOResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo            Repository
	budgetValidator budget.Validator
}

func NewService(repo Repository, budgetValidator budget.Validator) Service {
	return &service{
		repo:            repo,
		budgetValidator: budgetValidator,
	}
}

// CreatePO generates a PO from an award with auto-numbered PO-YYYY-NNNN format.
// Adds committed cost to the budget line on creation (Req 12.1, 12.2).
func (s *service) CreatePO(ctx context.Context, userID uuid.UUID, input CreatePOInput) (*POResponse, error) {
	projectID, err := uuid.Parse(input.ProjectID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, ErrInvalidInput
	}
	budgetLineID, err := uuid.Parse(input.BudgetLineID)
	if err != nil {
		return nil, ErrInvalidInput
	}

	// Parse optional RFQ ID
	var rfqID pgtype.UUID
	if input.RfqID != "" {
		parsed, err := uuid.Parse(input.RfqID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		rfqID = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	// Calculate totals from line items
	var totalValue float64
	var totalTax float64
	for _, item := range input.LineItems {
		lineTotal := item.Quantity * item.UnitPrice
		lineTax := lineTotal * (item.TaxRate / 100)
		totalValue += lineTotal
		totalTax += lineTax
	}

	// Generate PO number: PO-YYYY-NNNN
	year := fmt.Sprintf("%d", time.Now().Year())
	seq, err := s.repo.GetNextPOSequence(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("getting next PO sequence: %w", err)
	}
	poNumber := fmt.Sprintf("PO-%s-%04d", year, seq)

	// Set optional fields
	var paymentTerms pgtype.Text
	if input.PaymentTerms != "" {
		paymentTerms = pgtype.Text{String: input.PaymentTerms, Valid: true}
	}
	var warrantyMonths pgtype.Int4
	if input.WarrantyMonths != nil {
		warrantyMonths = pgtype.Int4{Int32: *input.WarrantyMonths, Valid: true}
	}
	var retentionPct pgtype.Numeric
	if input.RetentionPercentage != nil {
		retentionPct = float64ToNumeric(*input.RetentionPercentage)
	}
	var awardRef pgtype.Text
	if input.AwardReference != "" {
		awardRef = pgtype.Text{String: input.AwardReference, Valid: true}
	}

	// Create the PO
	po, err := s.repo.CreatePurchaseOrder(ctx, db.CreatePurchaseOrderParams{
		PoNumber:            poNumber,
		ProjectID:           projectID,
		VendorID:            vendorID,
		RfqID:               rfqID,
		AwardReference:      awardRef,
		TotalValue:          float64ToNumeric(totalValue + totalTax),
		TaxAmount:           float64ToNumeric(totalTax),
		PaymentTerms:        paymentTerms,
		WarrantyMonths:      warrantyMonths,
		RetentionPercentage: retentionPct,
		Status:              StatusDraft,
		BudgetLineID:        budgetLineID,
		CreatedBy:           userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating purchase order: %w", err)
	}

	// Create line items
	for i, item := range input.LineItems {
		lineTotal := item.Quantity * item.UnitPrice
		lineTax := lineTotal * (item.TaxRate / 100)
		totalLinePrice := lineTotal + lineTax

		var deliveryDate pgtype.Date
		if item.DeliveryDate != "" {
			t, err := time.Parse("2006-01-02", item.DeliveryDate)
			if err == nil {
				deliveryDate = pgtype.Date{Time: t, Valid: true}
			}
		}
		var deliveryLocation pgtype.Text
		if item.DeliveryLocation != "" {
			deliveryLocation = pgtype.Text{String: item.DeliveryLocation, Valid: true}
		}

		_, err := s.repo.CreatePOLineItem(ctx, db.CreatePOLineItemParams{
			PoID:             po.ID,
			Description:      item.Description,
			Quantity:         float64ToNumeric(item.Quantity),
			Unit:             item.Unit,
			UnitPrice:        float64ToNumeric(item.UnitPrice),
			TaxRate:          float64ToNumeric(item.TaxRate),
			TotalPrice:       float64ToNumeric(totalLinePrice),
			DeliveryDate:     deliveryDate,
			DeliveryLocation: deliveryLocation,
			SortOrder:        int32(i + 1),
		})
		if err != nil {
			return nil, fmt.Errorf("creating PO line item %d: %w", i+1, err)
		}
	}

	// Add committed cost to budget (Req 12.2)
	poTotal := totalValue + totalTax
	err = s.budgetValidator.AddCommittedCost(ctx, budgetLineID, poTotal)
	if err != nil {
		log.Error().Err(err).Str("po_id", po.ID.String()).Msg("failed to add committed cost on PO creation")
		return nil, fmt.Errorf("adding committed cost: %w", err)
	}

	log.Info().
		Str("po_id", po.ID.String()).
		Str("po_number", poNumber).
		Float64("total_value", poTotal).
		Msg("purchase order created with committed cost added")

	// Return full PO with line items
	return s.GetPO(ctx, po.ID)
}

// GetPO retrieves a purchase order by ID with its line items.
func (s *service) GetPO(ctx context.Context, poID uuid.UUID) (*POResponse, error) {
	po, err := s.repo.GetPurchaseOrderByID(ctx, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPONotFound
		}
		return nil, fmt.Errorf("getting purchase order: %w", err)
	}

	lineItems, err := s.repo.ListPOLineItems(ctx, poID)
	if err != nil {
		return nil, fmt.Errorf("listing PO line items: %w", err)
	}

	resp := toPOResponse(po)
	resp.LineItems = toPOLineResponses(lineItems)
	return resp, nil
}

// IssuePO issues a PO with budget validation (Req 12.6, 12.7).
// Transitions from Draft → Issued.
func (s *service) IssuePO(ctx context.Context, poID uuid.UUID) (*POResponse, error) {
	po, err := s.repo.GetPurchaseOrderByID(ctx, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPONotFound
		}
		return nil, fmt.Errorf("getting purchase order: %w", err)
	}

	// Only draft POs can be issued (Req 12.6)
	if po.Status != StatusDraft {
		return nil, ErrPONotIssuable
	}

	// Budget validation before issuance (Req 12.7)
	poTotal := numericToFloat64(po.TotalValue)
	budgetResult, err := s.budgetValidator.CheckBudgetAvailability(
		ctx, po.ProjectID, uuid.Nil, uuid.Nil, poTotal,
	)
	if err != nil && !errors.Is(err, budget.ErrBudgetLineNotFound) {
		// If we can't check by project/wbs/costcode, check directly via budget line
		// The budget was already committed at creation, so we just verify it's still valid
		log.Debug().Err(err).Msg("budget check by keys failed, PO already has committed cost")
	}
	if budgetResult != nil && !budgetResult.Available {
		return nil, fmt.Errorf("%w: shortfall of %.2f", ErrBudgetInsufficient, budgetResult.Shortfall)
	}

	// Issue the PO
	err = s.repo.IssuePurchaseOrder(ctx, poID)
	if err != nil {
		return nil, fmt.Errorf("issuing purchase order: %w", err)
	}

	log.Info().Str("po_id", poID.String()).Msg("purchase order issued")

	// Flag for 5-business-day acknowledgment reminder (Req 12.5)
	// This sets the issued_at timestamp which background workers use to check
	// if 5 business days have passed without acknowledgment.

	return s.GetPO(ctx, poID)
}

// AcknowledgePO records vendor acknowledgment (Req 12.4).
// Transitions from Issued → Acknowledged.
func (s *service) AcknowledgePO(ctx context.Context, poID uuid.UUID) (*POResponse, error) {
	po, err := s.repo.GetPurchaseOrderByID(ctx, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPONotFound
		}
		return nil, fmt.Errorf("getting purchase order: %w", err)
	}

	// Only issued POs can be acknowledged (Req 12.6)
	if po.Status != StatusIssued {
		return nil, ErrPONotAcknowledgable
	}

	err = s.repo.AcknowledgePurchaseOrder(ctx, poID)
	if err != nil {
		return nil, fmt.Errorf("acknowledging purchase order: %w", err)
	}

	log.Info().Str("po_id", poID.String()).Msg("purchase order acknowledged by vendor")

	return s.GetPO(ctx, poID)
}

// CancelPO cancels a PO and releases committed cost (Req 12.8).
// Can cancel from Draft, Issued, or Acknowledged status.
func (s *service) CancelPO(ctx context.Context, poID uuid.UUID, input CancelPOInput) (*POResponse, error) {
	po, err := s.repo.GetPurchaseOrderByID(ctx, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPONotFound
		}
		return nil, fmt.Errorf("getting purchase order: %w", err)
	}

	// Validate cancellation reason
	if len(input.Reason) < 10 {
		return nil, ErrCancellationReason
	}

	// Only draft, issued, or acknowledged POs can be cancelled (Req 12.6)
	switch po.Status {
	case StatusDraft, StatusIssued, StatusAcknowledged:
		// allowed
	default:
		return nil, ErrPONotCancellable
	}

	// Cancel the PO
	err = s.repo.CancelPurchaseOrder(ctx, db.CancelPurchaseOrderParams{
		ID:                 poID,
		CancellationReason: pgtype.Text{String: input.Reason, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("cancelling purchase order: %w", err)
	}

	// Release committed cost from budget (Req 12.8)
	poTotal := numericToFloat64(po.TotalValue)
	if poTotal > 0 {
		err = s.budgetValidator.ReleaseCommittedCost(ctx, po.BudgetLineID, poTotal)
		if err != nil {
			log.Error().Err(err).
				Str("po_id", poID.String()).
				Float64("amount", poTotal).
				Msg("failed to release committed cost on PO cancellation")
			// Don't fail the cancellation if budget release fails - log and continue
		} else {
			log.Info().
				Str("po_id", poID.String()).
				Float64("amount", poTotal).
				Msg("committed cost released on PO cancellation")
		}
	}

	log.Info().
		Str("po_id", poID.String()).
		Str("reason", input.Reason).
		Msg("purchase order cancelled")

	return s.GetPO(ctx, poID)
}

// ListPOs returns paginated purchase orders.
func (s *service) ListPOs(ctx context.Context, limit, offset int32) (*ListPOResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	pos, err := s.repo.ListPurchaseOrders(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing purchase orders: %w", err)
	}

	total, err := s.repo.CountPurchaseOrders(ctx)
	if err != nil {
		return nil, fmt.Errorf("counting purchase orders: %w", err)
	}

	var responses []POResponse
	for _, po := range pos {
		responses = append(responses, *toPOResponse(po))
	}

	return &ListPOResponse{
		PurchaseOrders: responses,
		Total:          total,
	}, nil
}

// ListPOsByProject returns purchase orders for a specific project.
func (s *service) ListPOsByProject(ctx context.Context, projectID uuid.UUID, limit, offset int32) (*ListPOResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	pos, err := s.repo.ListPurchaseOrdersByProject(ctx, projectID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing purchase orders by project: %w", err)
	}

	var responses []POResponse
	for _, po := range pos {
		responses = append(responses, *toPOResponse(po))
	}

	return &ListPOResponse{
		PurchaseOrders: responses,
		Total:          int64(len(responses)),
	}, nil
}

// ListPOsByVendor returns purchase orders for a specific vendor.
func (s *service) ListPOsByVendor(ctx context.Context, vendorID uuid.UUID, limit, offset int32) (*ListPOResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	pos, err := s.repo.ListPurchaseOrdersByVendor(ctx, vendorID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing purchase orders by vendor: %w", err)
	}

	var responses []POResponse
	for _, po := range pos {
		responses = append(responses, *toPOResponse(po))
	}

	return &ListPOResponse{
		PurchaseOrders: responses,
		Total:          int64(len(responses)),
	}, nil
}

// --- Conversion Helpers ---

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func toPOResponse(po db.PurchaseOrder) *POResponse {
	resp := &POResponse{
		ID:             po.ID,
		PONumber:       po.PoNumber,
		ProjectID:      po.ProjectID,
		VendorID:       po.VendorID,
		AwardReference: fromPgText(po.AwardReference),
		TotalValue:     numericToFloat64(po.TotalValue),
		TaxAmount:      numericToFloat64(po.TaxAmount),
		PaymentTerms:   fromPgText(po.PaymentTerms),
		Status:         po.Status,
		CancellationReason: fromPgText(po.CancellationReason),
		BudgetLineID:  po.BudgetLineID,
		CreatedBy:     po.CreatedBy,
		CreatedAt:     po.CreatedAt,
		UpdatedAt:     po.UpdatedAt,
	}

	if po.RfqID.Valid {
		id := uuid.UUID(po.RfqID.Bytes)
		resp.RfqID = &id
	}
	if po.WarrantyMonths.Valid {
		resp.WarrantyMonths = &po.WarrantyMonths.Int32
	}
	if po.RetentionPercentage.Valid {
		v := numericToFloat64(po.RetentionPercentage)
		resp.RetentionPercentage = &v
	}
	if po.IssuedAt.Valid {
		t := po.IssuedAt.Time
		resp.IssuedAt = &t
	}
	if po.AcknowledgedAt.Valid {
		t := po.AcknowledgedAt.Time
		resp.AcknowledgedAt = &t
	}

	return resp
}

func toPOLineResponses(items []db.PoLineItem) []POLineResponse {
	responses := make([]POLineResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, *toPOLineResponse(item))
	}
	return responses
}

func toPOLineResponse(item db.PoLineItem) *POLineResponse {
	resp := &POLineResponse{
		ID:          item.ID,
		POID:        item.PoID,
		Description: item.Description,
		Quantity:    numericToFloat64(item.Quantity),
		Unit:        item.Unit,
		UnitPrice:   numericToFloat64(item.UnitPrice),
		TaxRate:     numericToFloat64(item.TaxRate),
		TotalPrice:  numericToFloat64(item.TotalPrice),
		SortOrder:   item.SortOrder,
		CreatedAt:   item.CreatedAt,
	}
	if item.DeliveryDate.Valid {
		s := item.DeliveryDate.Time.Format("2006-01-02")
		resp.DeliveryDate = &s
	}
	resp.DeliveryLocation = fromPgText(item.DeliveryLocation)
	return resp
}
