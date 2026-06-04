package invoices

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	"github.com/nicofx/e-procurement/backend/internal/matching"
	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrInvoiceNotFound  = errors.New("invoice not found")
	ErrPONotFound       = errors.New("purchase order not found")
	ErrContractNotFound = errors.New("contract not found")
	ErrDuplicateInvoice = errors.New("duplicate invoice: same invoice number already exists for this vendor and PO/contract")
	ErrInvalidInput     = errors.New("invalid input")
	ErrInvalidStatus    = errors.New("invalid status transition")
	ErrMatchingFailed   = errors.New("three-way matching failed with discrepancies")
	ErrNotPendingVerify = errors.New("invoice must be in pending_verification status for verification")
	ErrNotVerified      = errors.New("invoice must be in verified status for payment approval")
	ErrMissingReference = errors.New("invoice must reference either a PO or a contract")
	ErrInvoiceOnHold    = errors.New("invoice is on hold due to matching discrepancies")
)

// Invoice status constants
const (
	StatusSubmitted           = "submitted"
	StatusPendingVerification = "pending_verification"
	StatusVerified            = "verified"
	StatusApprovedForPayment  = "approved_for_payment"
	StatusPaid                = "paid"
	StatusRejected            = "rejected"
	StatusOnHold              = "on_hold"
)

// Match status constants
const (
	MatchStatusPending     = "pending"
	MatchStatusMatched     = "matched"
	MatchStatusDiscrepancy = "discrepancy"
)

// --- Input Types ---

// CreateInvoiceInput represents the input for submitting a vendor invoice.
type CreateInvoiceInput struct {
	InvoiceNumber    string   `json:"invoice_number" validate:"required,max=100"`
	VendorID         string   `json:"vendor_id" validate:"required,uuid"`
	POID             string   `json:"po_id,omitempty" validate:"omitempty,uuid"`
	ContractID       string   `json:"contract_id,omitempty" validate:"omitempty,uuid"`
	InvoiceDate      string   `json:"invoice_date" validate:"required"`
	Value            float64  `json:"value" validate:"required,gt=0"`
	TaxInvoiceNumber string   `json:"tax_invoice_number,omitempty" validate:"omitempty,max=100"`
	GRNIDs           []string `json:"grn_ids,omitempty"`
}

// TriggerMatchInput represents the input for triggering three-way matching.
type TriggerMatchInput struct {
	GRNIDs []string `json:"grn_ids,omitempty"`
}

// UpdatePaymentStatusInput represents the input for updating payment status.
type UpdatePaymentStatusInput struct {
	Status string `json:"status" validate:"required,oneof=approved_for_payment paid rejected on_hold"`
}

// --- Response Types ---

// InvoiceResponse represents an invoice in API responses.
type InvoiceResponse struct {
	ID                 uuid.UUID              `json:"id"`
	InvoiceNumber      string                 `json:"invoice_number"`
	VendorID           uuid.UUID              `json:"vendor_id"`
	POID               *uuid.UUID             `json:"po_id,omitempty"`
	ContractID         *uuid.UUID             `json:"contract_id,omitempty"`
	InvoiceDate        string                 `json:"invoice_date"`
	Value              float64                `json:"value"`
	TaxInvoiceNumber   *string                `json:"tax_invoice_number,omitempty"`
	Status             string                 `json:"status"`
	MatchStatus        string                 `json:"match_status"`
	DiscrepancyDetails []matching.Discrepancy `json:"discrepancy_details,omitempty"`
	VerifiedBy         *uuid.UUID             `json:"verified_by,omitempty"`
	VerifiedAt         *time.Time             `json:"verified_at,omitempty"`
	PaidAt             *time.Time             `json:"paid_at,omitempty"`
	CreatedAt          time.Time              `json:"created_at"`
	UpdatedAt          time.Time              `json:"updated_at"`
}

// MatchResponse represents the result of a three-way match operation.
type MatchResponse struct {
	InvoiceID     uuid.UUID              `json:"invoice_id"`
	Matched       bool                   `json:"matched"`
	MatchStatus   string                 `json:"match_status"`
	Discrepancies []matching.Discrepancy `json:"discrepancies,omitempty"`
	InvoiceStatus string                 `json:"invoice_status"`
}

// --- Service Interface ---

// Service defines the invoice service interface.
type Service interface {
	CreateInvoice(ctx context.Context, userID uuid.UUID, input CreateInvoiceInput) (*InvoiceResponse, error)
	ListInvoices(ctx context.Context, limit, offset int32, vendorID, status string) ([]InvoiceResponse, error)
	GetInvoice(ctx context.Context, invoiceID uuid.UUID) (*InvoiceResponse, error)
	TriggerMatch(ctx context.Context, invoiceID uuid.UUID, input TriggerMatchInput) (*MatchResponse, error)
	VerifyInvoice(ctx context.Context, invoiceID uuid.UUID, verifierID uuid.UUID) (*InvoiceResponse, error)
	UpdatePaymentStatus(ctx context.Context, invoiceID uuid.UUID, input UpdatePaymentStatusInput) (*InvoiceResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo        Repository
	matchingSvc matching.Service
}

// NewService creates a new invoice service.
func NewService(repo Repository, matchingSvc matching.Service) Service {
	return &service{
		repo:        repo,
		matchingSvc: matchingSvc,
	}
}

func (s *service) ListInvoices(ctx context.Context, limit, offset int32, vendorID, status string) ([]InvoiceResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var rows []db.Invoice
	var err error
	switch {
	case vendorID != "":
		id, parseErr := uuid.Parse(vendorID)
		if parseErr != nil {
			return nil, ErrInvalidInput
		}
		rows, err = s.repo.ListInvoicesByVendor(ctx, db.ListInvoicesByVendorParams{VendorID: id, Limit: limit, Offset: offset})
	case status != "":
		rows, err = s.repo.ListInvoicesByStatus(ctx, db.ListInvoicesByStatusParams{Status: status, Limit: limit, Offset: offset})
	default:
		rows, err = s.repo.ListInvoices(ctx, db.ListInvoicesParams{Limit: limit, Offset: offset})
	}
	if err != nil {
		return nil, fmt.Errorf("listing invoices: %w", err)
	}

	responses := make([]InvoiceResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toInvoiceResponse(row))
	}
	return responses, nil
}

// CreateInvoice submits a vendor invoice with duplicate check (Req 15.1, 15.8).
// Duplicate = same invoice number + vendor + PO/contract.
func (s *service) CreateInvoice(ctx context.Context, userID uuid.UUID, input CreateInvoiceInput) (*InvoiceResponse, error) {
	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid vendor_id", ErrInvalidInput)
	}

	// Must reference either PO or contract
	if input.POID == "" && input.ContractID == "" {
		return nil, ErrMissingReference
	}

	// Parse optional PO ID
	var poID pgtype.UUID
	if input.POID != "" {
		parsed, err := uuid.Parse(input.POID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid po_id", ErrInvalidInput)
		}
		poID = pgtype.UUID{Bytes: parsed, Valid: true}

		// Validate PO exists
		_, err = s.repo.GetPurchaseOrderByID(ctx, parsed)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrPONotFound
			}
			return nil, fmt.Errorf("getting purchase order: %w", err)
		}
	}

	// Parse optional contract ID
	var contractID pgtype.UUID
	if input.ContractID != "" {
		parsed, err := uuid.Parse(input.ContractID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid contract_id", ErrInvalidInput)
		}
		contractID = pgtype.UUID{Bytes: parsed, Valid: true}

		// Validate contract exists
		_, err = s.repo.GetContractByID(ctx, parsed)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrContractNotFound
			}
			return nil, fmt.Errorf("getting contract: %w", err)
		}
	}

	// Parse invoice date
	invoiceDate, err := time.Parse("2006-01-02", input.InvoiceDate)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid invoice_date format, expected YYYY-MM-DD", ErrInvalidInput)
	}

	// Duplicate check (Req 15.8): same invoice number + vendor + PO/contract
	isDuplicate, err := s.repo.CheckDuplicateInvoice(ctx, input.InvoiceNumber, vendorID, poID, contractID)
	if err != nil {
		return nil, fmt.Errorf("checking duplicate invoice: %w", err)
	}
	if isDuplicate {
		return nil, ErrDuplicateInvoice
	}

	// Set optional tax invoice number
	var taxInvoiceNumber pgtype.Text
	if input.TaxInvoiceNumber != "" {
		taxInvoiceNumber = pgtype.Text{String: input.TaxInvoiceNumber, Valid: true}
	}

	// Create the invoice
	invoice, err := s.repo.CreateInvoice(ctx, db.CreateInvoiceParams{
		InvoiceNumber:    input.InvoiceNumber,
		VendorID:         vendorID,
		PoID:             poID,
		ContractID:       contractID,
		InvoiceDate:      pgtype.Date{Time: invoiceDate, Valid: true},
		Value:            float64ToNumeric(input.Value),
		TaxInvoiceNumber: taxInvoiceNumber,
		Status:           StatusSubmitted,
		MatchStatus:      pgtype.Text{String: MatchStatusPending, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating invoice: %w", err)
	}

	log.Info().
		Str("invoice_id", invoice.ID.String()).
		Str("invoice_number", input.InvoiceNumber).
		Str("vendor_id", vendorID.String()).
		Msg("invoice submitted")

	return s.GetInvoice(ctx, invoice.ID)
}

// TriggerMatch triggers three-way matching for an invoice (Req 15.2, 15.3, 15.4, 15.5, 15.9).
func (s *service) TriggerMatch(ctx context.Context, invoiceID uuid.UUID, input TriggerMatchInput) (*MatchResponse, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvoiceNotFound
		}
		return nil, fmt.Errorf("getting invoice: %w", err)
	}

	invoiceValue := numericToFloat64(invoice.Value)

	var matchResult *matching.MatchResult

	if invoice.PoID.Valid {
		// Material invoice — PO/GRN/Invoice three-way match (Req 15.2, 15.9)
		poID := uuid.UUID(invoice.PoID.Bytes)

		// Parse GRN IDs from input
		var grnIDs []uuid.UUID
		for _, grnIDStr := range input.GRNIDs {
			grnID, err := uuid.Parse(grnIDStr)
			if err != nil {
				return nil, fmt.Errorf("%w: invalid grn_id: %s", ErrInvalidInput, grnIDStr)
			}
			grnIDs = append(grnIDs, grnID)
		}

		matchResult, err = s.matchingSvc.MatchMaterialInvoice(ctx, invoiceID, invoiceValue, poID, grnIDs)
		if err != nil {
			return nil, fmt.Errorf("material matching: %w", err)
		}
	} else if invoice.ContractID.Valid {
		// Service invoice — Contract/Progress/Invoice match (Req 15.3)
		contractID := uuid.UUID(invoice.ContractID.Bytes)

		matchResult, err = s.matchingSvc.MatchServiceInvoice(ctx, invoiceID, invoiceValue, contractID)
		if err != nil {
			return nil, fmt.Errorf("service matching: %w", err)
		}
	} else {
		return nil, ErrMissingReference
	}

	// Update invoice based on match result
	var newMatchStatus string
	var newInvoiceStatus string
	var discrepancyJSON json.RawMessage

	if matchResult.Matched {
		// Req 15.5: matching passes → set to pending_verification
		newMatchStatus = MatchStatusMatched
		newInvoiceStatus = StatusPendingVerification
		discrepancyJSON = nil
	} else {
		// Req 15.4: matching fails → set to on_hold with discrepancy details
		newMatchStatus = MatchStatusDiscrepancy
		newInvoiceStatus = StatusOnHold
		discrepancyJSON, _ = json.Marshal(matchResult.Discrepancies)
	}

	// Update match status
	err = s.repo.UpdateInvoiceMatchStatus(ctx, db.UpdateInvoiceMatchStatusParams{
		ID:                 invoiceID,
		MatchStatus:        pgtype.Text{String: newMatchStatus, Valid: true},
		DiscrepancyDetails: discrepancyJSON,
	})
	if err != nil {
		return nil, fmt.Errorf("updating match status: %w", err)
	}

	// Update invoice status
	err = s.repo.UpdateInvoiceStatus(ctx, db.UpdateInvoiceStatusParams{
		ID:     invoiceID,
		Status: newInvoiceStatus,
	})
	if err != nil {
		return nil, fmt.Errorf("updating invoice status: %w", err)
	}

	log.Info().
		Str("invoice_id", invoiceID.String()).
		Bool("matched", matchResult.Matched).
		Str("match_status", newMatchStatus).
		Str("invoice_status", newInvoiceStatus).
		Msg("three-way match completed")

	return &MatchResponse{
		InvoiceID:     invoiceID,
		Matched:       matchResult.Matched,
		MatchStatus:   newMatchStatus,
		Discrepancies: matchResult.Discrepancies,
		InvoiceStatus: newInvoiceStatus,
	}, nil
}

// VerifyInvoice performs finance verification of an invoice (Req 15.5, 15.6).
// Transitions from pending_verification → verified.
func (s *service) VerifyInvoice(ctx context.Context, invoiceID uuid.UUID, verifierID uuid.UUID) (*InvoiceResponse, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvoiceNotFound
		}
		return nil, fmt.Errorf("getting invoice: %w", err)
	}

	// Only pending_verification invoices can be verified
	if invoice.Status != StatusPendingVerification {
		return nil, ErrNotPendingVerify
	}

	err = s.repo.VerifyInvoice(ctx, db.VerifyInvoiceParams{
		ID:         invoiceID,
		VerifiedBy: pgtype.UUID{Bytes: verifierID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("verifying invoice: %w", err)
	}

	log.Info().
		Str("invoice_id", invoiceID.String()).
		Str("verifier_id", verifierID.String()).
		Msg("invoice verified by finance")

	return s.GetInvoice(ctx, invoiceID)
}

// UpdatePaymentStatus updates the payment status of an invoice (Req 15.6).
// Valid transitions: verified → approved_for_payment → paid
// Also supports: any → rejected, any → on_hold
func (s *service) UpdatePaymentStatus(ctx context.Context, invoiceID uuid.UUID, input UpdatePaymentStatusInput) (*InvoiceResponse, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvoiceNotFound
		}
		return nil, fmt.Errorf("getting invoice: %w", err)
	}

	// Validate status transition
	if !isValidTransition(invoice.Status, input.Status) {
		return nil, fmt.Errorf("%w: cannot transition from %s to %s", ErrInvalidStatus, invoice.Status, input.Status)
	}

	if input.Status == StatusPaid {
		// Mark as paid with timestamp
		err = s.repo.MarkInvoicePaid(ctx, invoiceID)
	} else {
		err = s.repo.UpdateInvoiceStatus(ctx, db.UpdateInvoiceStatusParams{
			ID:     invoiceID,
			Status: input.Status,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("updating payment status: %w", err)
	}

	log.Info().
		Str("invoice_id", invoiceID.String()).
		Str("old_status", invoice.Status).
		Str("new_status", input.Status).
		Msg("invoice payment status updated")

	return s.GetInvoice(ctx, invoiceID)
}

// GetInvoice retrieves an invoice by ID.
func (s *service) GetInvoice(ctx context.Context, invoiceID uuid.UUID) (*InvoiceResponse, error) {
	invoice, err := s.repo.GetInvoiceByID(ctx, invoiceID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInvoiceNotFound
		}
		return nil, fmt.Errorf("getting invoice: %w", err)
	}
	return toInvoiceResponse(invoice), nil
}

// --- Status Transition Validation ---

// isValidTransition checks if a status transition is allowed.
// Lifecycle: Submitted → Pending Verification → Verified → Approved → Paid
// Also: any → Rejected, any → On Hold
func isValidTransition(current, next string) bool {
	// Rejected and On Hold can be set from most states
	if next == StatusRejected || next == StatusOnHold {
		// Cannot reject/hold an already paid invoice
		return current != StatusPaid
	}

	switch current {
	case StatusVerified:
		return next == StatusApprovedForPayment
	case StatusApprovedForPayment:
		return next == StatusPaid
	default:
		return false
	}
}

// --- Conversion Helpers ---

func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

func toInvoiceResponse(inv db.Invoice) *InvoiceResponse {
	resp := &InvoiceResponse{
		ID:            inv.ID,
		InvoiceNumber: inv.InvoiceNumber,
		VendorID:      inv.VendorID,
		Status:        inv.Status,
		Value:         numericToFloat64(inv.Value),
		CreatedAt:     inv.CreatedAt,
		UpdatedAt:     inv.UpdatedAt,
	}

	if inv.InvoiceDate.Valid {
		resp.InvoiceDate = inv.InvoiceDate.Time.Format("2006-01-02")
	}

	if inv.PoID.Valid {
		id := uuid.UUID(inv.PoID.Bytes)
		resp.POID = &id
	}

	if inv.ContractID.Valid {
		id := uuid.UUID(inv.ContractID.Bytes)
		resp.ContractID = &id
	}

	if inv.TaxInvoiceNumber.Valid {
		resp.TaxInvoiceNumber = &inv.TaxInvoiceNumber.String
	}

	if inv.MatchStatus.Valid {
		resp.MatchStatus = inv.MatchStatus.String
	}

	if inv.DiscrepancyDetails != nil {
		var discrepancies []matching.Discrepancy
		if err := json.Unmarshal(inv.DiscrepancyDetails, &discrepancies); err == nil {
			resp.DiscrepancyDetails = discrepancies
		}
	}

	if inv.VerifiedBy.Valid {
		id := uuid.UUID(inv.VerifiedBy.Bytes)
		resp.VerifiedBy = &id
	}

	if inv.VerifiedAt.Valid {
		t := inv.VerifiedAt.Time
		resp.VerifiedAt = &t
	}

	if inv.PaidAt.Valid {
		t := inv.PaidAt.Time
		resp.PaidAt = &t
	}

	return resp
}
