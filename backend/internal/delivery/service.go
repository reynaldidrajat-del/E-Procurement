package delivery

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

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrGRNNotFound              = errors.New("GRN not found")
	ErrPONotFound               = errors.New("purchase order not found")
	ErrContractNotFound         = errors.New("contract not found")
	ErrProgressClaimNotFound    = errors.New("progress claim not found")
	ErrCumulativeQtyExceeded    = errors.New("cumulative received quantity would exceed ordered quantity")
	ErrCumulativeProgressExceed = errors.New("cumulative progress would exceed 100%")
	ErrRejectionNoteRequired    = errors.New("rejection note required when rejected quantity > 0 (minimum 10 characters)")
	ErrInvalidInput             = errors.New("invalid input")
	ErrClaimNotSubmitted        = errors.New("progress claim must be in submitted status for QS verification")
	ErrClaimNotVerified         = errors.New("progress claim must be in qs_verified status for PM approval")
	ErrMissingLineItems         = errors.New("GRN must have at least one line item")
)

// Progress claim status constants
const (
	ClaimStatusSubmitted = "submitted"
	ClaimStatusVerified  = "qs_verified"
	ClaimStatusApproved  = "approved"
	ClaimStatusRejected  = "rejected"
)

// Quality status constants
const (
	QualityAccepted          = "accepted"
	QualityAcceptedDeviation = "accepted_with_deviation"
	QualityRejected          = "rejected"
	QualityPendingInspection = "pending_inspection"
)

// --- Input Types ---

// CreateGRNInput represents the input for creating a GRN.
type CreateGRNInput struct {
	POID         string         `json:"po_id" validate:"required,uuid"`
	ReceivedDate string         `json:"received_date" validate:"required"`
	Notes        string         `json:"notes,omitempty" validate:"omitempty,max=2000"`
	LineItems    []GRNLineInput `json:"line_items" validate:"required,min=1,max=200,dive"`
}

// GRNLineInput represents a line item in a GRN creation request.
type GRNLineInput struct {
	POLineItemID     string  `json:"po_line_item_id" validate:"required,uuid"`
	ReceivedQuantity float64 `json:"received_quantity" validate:"required,gte=0,lte=999999999.99"`
	AcceptedQuantity float64 `json:"accepted_quantity" validate:"gte=0,lte=999999999.99"`
	RejectedQuantity float64 `json:"rejected_quantity" validate:"gte=0,lte=999999999.99"`
	QualityStatus    string  `json:"quality_status" validate:"required,oneof=accepted accepted_with_deviation rejected pending_inspection"`
	RejectionNote    string  `json:"rejection_note,omitempty" validate:"omitempty,max=2000"`
}

// CreateProgressClaimInput represents the input for creating a progress claim.
type CreateProgressClaimInput struct {
	ContractID          string           `json:"contract_id" validate:"required,uuid"`
	PeriodStart         string           `json:"period_start" validate:"required"`
	PeriodEnd           string           `json:"period_end" validate:"required"`
	ClaimedProgress     float64          `json:"claimed_progress" validate:"required,gte=0,lte=100"`
	RetentionPercentage float64          `json:"retention_percentage" validate:"gte=0,lte=100"`
	Deductions          []DeductionInput `json:"deductions,omitempty"`
}

// DeductionInput represents an itemized deduction in a progress claim.
type DeductionInput struct {
	Description string  `json:"description" validate:"required,max=500"`
	Amount      float64 `json:"amount" validate:"required,gt=0"`
}

// --- Response Types ---

// GRNResponse represents a GRN in API responses.
type GRNResponse struct {
	ID           uuid.UUID         `json:"id"`
	GRNNumber    string            `json:"grn_number"`
	POID         uuid.UUID         `json:"po_id"`
	VendorID     uuid.UUID         `json:"vendor_id"`
	ProjectID    uuid.UUID         `json:"project_id"`
	ReceivedDate string            `json:"received_date"`
	ReceiverID   uuid.UUID         `json:"receiver_id"`
	Notes        *string           `json:"notes,omitempty"`
	CreatedAt    time.Time         `json:"created_at"`
	LineItems    []GRNLineResponse `json:"line_items,omitempty"`
}

// GRNLineResponse represents a GRN line item in API responses.
type GRNLineResponse struct {
	ID               uuid.UUID `json:"id"`
	GRNID            uuid.UUID `json:"grn_id"`
	POLineItemID     uuid.UUID `json:"po_line_item_id"`
	OrderedQuantity  float64   `json:"ordered_quantity"`
	ReceivedQuantity float64   `json:"received_quantity"`
	AcceptedQuantity float64   `json:"accepted_quantity"`
	RejectedQuantity float64   `json:"rejected_quantity"`
	QualityStatus    string    `json:"quality_status"`
	RejectionNote    *string   `json:"rejection_note,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
}

// ProgressClaimResponse represents a progress claim in API responses.
type ProgressClaimResponse struct {
	ID                  uuid.UUID       `json:"id"`
	ClaimNumber         string          `json:"claim_number"`
	ContractID          uuid.UUID       `json:"contract_id"`
	PeriodStart         string          `json:"period_start"`
	PeriodEnd           string          `json:"period_end"`
	ClaimedProgress     float64         `json:"claimed_progress"`
	PreviousCumulative  float64         `json:"previous_cumulative"`
	CurrentProgress     float64         `json:"current_progress"`
	CumulativeProgress  float64         `json:"cumulative_progress"`
	RetentionPercentage float64         `json:"retention_percentage"`
	Deductions          json.RawMessage `json:"deductions"`
	Status              string          `json:"status"`
	QSVerifiedBy        *uuid.UUID      `json:"qs_verified_by,omitempty"`
	ApprovedBy          *uuid.UUID      `json:"approved_by,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
}

// ListGRNResponse represents a paginated list of GRNs.
type ListGRNResponse struct {
	GRNs  []GRNResponse `json:"grns"`
	Total int64         `json:"total"`
}

// --- Service Interface ---

// Service defines the delivery service interface.
type Service interface {
	CreateGRN(ctx context.Context, userID uuid.UUID, input CreateGRNInput) (*GRNResponse, error)
	GetGRN(ctx context.Context, grnID uuid.UUID) (*GRNResponse, error)
	ListGRNs(ctx context.Context, limit, offset int32, poID, projectID, vendorID string) ([]GRNResponse, error)
	ListGRNsByPO(ctx context.Context, poID uuid.UUID) ([]GRNResponse, error)

	CreateProgressClaim(ctx context.Context, userID uuid.UUID, input CreateProgressClaimInput) (*ProgressClaimResponse, error)
	GetProgressClaim(ctx context.Context, claimID uuid.UUID) (*ProgressClaimResponse, error)
	ListProgressClaims(ctx context.Context, limit, offset int32, contractID, status string) ([]ProgressClaimResponse, error)
	VerifyProgressClaim(ctx context.Context, claimID uuid.UUID, verifierID uuid.UUID) (*ProgressClaimResponse, error)
	ApproveProgressClaim(ctx context.Context, claimID uuid.UUID, approverID uuid.UUID) (*ProgressClaimResponse, error)
	ListProgressClaimsByContract(ctx context.Context, contractID uuid.UUID) ([]ProgressClaimResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo Repository
}

// NewService creates a new delivery service.
func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// CreateGRN creates a Goods Receipt Note with line items matching PO.
// Validates cumulative received quantity does not exceed PO ordered quantity (Req 14.3).
// Requires rejection note when rejected quantity > 0 (Req 14.2).
func (s *service) CreateGRN(ctx context.Context, userID uuid.UUID, input CreateGRNInput) (*GRNResponse, error) {
	poID, err := uuid.Parse(input.POID)
	if err != nil {
		return nil, ErrInvalidInput
	}

	// Validate PO exists
	po, err := s.repo.GetPurchaseOrderByID(ctx, poID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPONotFound
		}
		return nil, fmt.Errorf("getting purchase order: %w", err)
	}

	// Parse received date
	receivedDate, err := time.Parse("2006-01-02", input.ReceivedDate)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid received_date format, expected YYYY-MM-DD", ErrInvalidInput)
	}

	// Validate line items
	if len(input.LineItems) == 0 {
		return nil, ErrMissingLineItems
	}

	// Validate each line item: cumulative qty check and rejection note requirement
	for i, item := range input.LineItems {
		poLineItemID, err := uuid.Parse(item.POLineItemID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid po_line_item_id at index %d", ErrInvalidInput, i)
		}

		// Get the PO line item to check ordered quantity
		poLineItem, err := s.repo.GetPOLineItemByID(ctx, poLineItemID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("%w: PO line item not found at index %d", ErrInvalidInput, i)
			}
			return nil, fmt.Errorf("getting PO line item: %w", err)
		}

		orderedQty := numericToFloat64(poLineItem.Quantity)

		// Get cumulative received quantity for this PO line item (Req 14.3)
		cumulativeReceived, err := s.repo.GetCumulativeReceivedQuantity(ctx, poLineItemID)
		if err != nil {
			return nil, fmt.Errorf("getting cumulative received quantity: %w", err)
		}

		// Check if cumulative + new received would exceed ordered (Req 14.3)
		maxRemaining := orderedQty - cumulativeReceived
		if item.ReceivedQuantity > maxRemaining {
			return nil, fmt.Errorf("%w: line item %d - maximum remaining receivable quantity is %.2f",
				ErrCumulativeQtyExceeded, i+1, maxRemaining)
		}

		// Require rejection note when rejected quantity > 0 (Req 14.2)
		if item.RejectedQuantity > 0 {
			if len(item.RejectionNote) < 10 {
				return nil, fmt.Errorf("%w: line item %d", ErrRejectionNoteRequired, i+1)
			}
		}
	}

	// Generate GRN number: GRN-{ProjectCode}-NNNN
	seq, err := s.repo.GetNextGRNSequence(ctx, po.ProjectID)
	if err != nil {
		return nil, fmt.Errorf("getting next GRN sequence: %w", err)
	}
	grnNumber := fmt.Sprintf("GRN-%04d", seq)

	// Set optional notes
	var notes pgtype.Text
	if input.Notes != "" {
		notes = pgtype.Text{String: input.Notes, Valid: true}
	}

	// Create the GRN
	grn, err := s.repo.CreateGRN(ctx, db.CreateGRNParams{
		GrnNumber:    grnNumber,
		PoID:         poID,
		VendorID:     po.VendorID,
		ProjectID:    po.ProjectID,
		ReceivedDate: pgtype.Date{Time: receivedDate, Valid: true},
		ReceiverID:   userID,
		Notes:        notes,
	})
	if err != nil {
		return nil, fmt.Errorf("creating GRN: %w", err)
	}

	// Create line items
	for _, item := range input.LineItems {
		poLineItemID, _ := uuid.Parse(item.POLineItemID)

		// Get ordered quantity from PO line item
		poLineItem, _ := s.repo.GetPOLineItemByID(ctx, poLineItemID)
		orderedQty := numericToFloat64(poLineItem.Quantity)

		var rejectionNote pgtype.Text
		if item.RejectionNote != "" {
			rejectionNote = pgtype.Text{String: item.RejectionNote, Valid: true}
		}

		_, err := s.repo.CreateGRNLineItem(ctx, db.CreateGRNLineItemParams{
			GrnID:            grn.ID,
			PoLineItemID:     poLineItemID,
			OrderedQuantity:  float64ToNumeric(orderedQty),
			ReceivedQuantity: float64ToNumeric(item.ReceivedQuantity),
			AcceptedQuantity: float64ToNumeric(item.AcceptedQuantity),
			RejectedQuantity: float64ToNumeric(item.RejectedQuantity),
			QualityStatus:    item.QualityStatus,
			RejectionNote:    rejectionNote,
		})
		if err != nil {
			return nil, fmt.Errorf("creating GRN line item: %w", err)
		}
	}

	log.Info().
		Str("grn_id", grn.ID.String()).
		Str("grn_number", grnNumber).
		Str("po_id", poID.String()).
		Msg("GRN created")

	return s.GetGRN(ctx, grn.ID)
}

// GetGRN retrieves a GRN by ID with its line items.
func (s *service) GetGRN(ctx context.Context, grnID uuid.UUID) (*GRNResponse, error) {
	grn, err := s.repo.GetGRNByID(ctx, grnID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrGRNNotFound
		}
		return nil, fmt.Errorf("getting GRN: %w", err)
	}

	lineItems, err := s.repo.ListGRNLineItems(ctx, grnID)
	if err != nil {
		return nil, fmt.Errorf("listing GRN line items: %w", err)
	}

	resp := toGRNResponse(grn)
	resp.LineItems = toGRNLineResponses(lineItems)
	return resp, nil
}

// ListGRNsByPO returns all GRNs for a purchase order (supports multiple partial deliveries - Req 14.7).
func (s *service) ListGRNsByPO(ctx context.Context, poID uuid.UUID) ([]GRNResponse, error) {
	grns, err := s.repo.ListGRNsByPO(ctx, poID)
	if err != nil {
		return nil, fmt.Errorf("listing GRNs by PO: %w", err)
	}

	responses := make([]GRNResponse, 0, len(grns))
	for _, grn := range grns {
		responses = append(responses, *toGRNResponse(grn))
	}
	return responses, nil
}

func (s *service) ListGRNs(ctx context.Context, limit, offset int32, poID, projectID, vendorID string) ([]GRNResponse, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	var rows []db.Grn
	var err error
	switch {
	case poID != "":
		id, parseErr := uuid.Parse(poID)
		if parseErr != nil {
			return nil, ErrInvalidInput
		}
		return s.ListGRNsByPO(ctx, id)
	case projectID != "":
		id, parseErr := uuid.Parse(projectID)
		if parseErr != nil {
			return nil, ErrInvalidInput
		}
		rows, err = s.repo.ListGRNsByProject(ctx, db.ListGRNsByProjectParams{ProjectID: id, Limit: limit, Offset: offset})
	case vendorID != "":
		id, parseErr := uuid.Parse(vendorID)
		if parseErr != nil {
			return nil, ErrInvalidInput
		}
		rows, err = s.repo.ListGRNsByVendor(ctx, db.ListGRNsByVendorParams{VendorID: id, Limit: limit, Offset: offset})
	default:
		rows, err = s.repo.ListGRNs(ctx, limit, offset)
	}
	if err != nil {
		return nil, fmt.Errorf("listing GRNs: %w", err)
	}

	responses := make([]GRNResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, *toGRNResponse(row))
	}
	return responses, nil
}

// CreateProgressClaim creates a work progress claim with cumulative validation (Req 14.4, 14.6).
func (s *service) CreateProgressClaim(ctx context.Context, userID uuid.UUID, input CreateProgressClaimInput) (*ProgressClaimResponse, error) {
	contractID, err := uuid.Parse(input.ContractID)
	if err != nil {
		return nil, ErrInvalidInput
	}

	// Validate contract exists
	contract, err := s.repo.GetContractByID(ctx, contractID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrContractNotFound
		}
		return nil, fmt.Errorf("getting contract: %w", err)
	}

	// Parse dates
	periodStart, err := time.Parse("2006-01-02", input.PeriodStart)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid period_start format, expected YYYY-MM-DD", ErrInvalidInput)
	}
	periodEnd, err := time.Parse("2006-01-02", input.PeriodEnd)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid period_end format, expected YYYY-MM-DD", ErrInvalidInput)
	}

	// Get cumulative progress for this contract (Req 14.6)
	previousCumulative, err := s.repo.GetCumulativeProgress(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("getting cumulative progress: %w", err)
	}

	// Calculate current progress and new cumulative
	currentProgress := input.ClaimedProgress
	cumulativeProgress := previousCumulative + currentProgress

	// Validate cumulative progress does not exceed 100% (Req 14.6)
	if cumulativeProgress > 100.00 {
		maxClaimable := 100.00 - previousCumulative
		return nil, fmt.Errorf("%w: maximum claimable progress for current period is %.2f%%",
			ErrCumulativeProgressExceed, maxClaimable)
	}

	// Use contract retention percentage if not provided
	retentionPct := input.RetentionPercentage
	if retentionPct == 0 {
		retentionPct = numericToFloat64(contract.RetentionPercentage)
	}

	// Serialize deductions
	deductionsJSON, err := json.Marshal(input.Deductions)
	if err != nil {
		return nil, fmt.Errorf("marshaling deductions: %w", err)
	}
	if input.Deductions == nil {
		deductionsJSON = []byte("[]")
	}

	// Generate claim number: CLM-NNNN
	seq, err := s.repo.GetNextClaimSequence(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("getting next claim sequence: %w", err)
	}
	claimNumber := fmt.Sprintf("CLM-%04d", seq)

	// Create the progress claim
	claim, err := s.repo.CreateProgressClaim(ctx, db.CreateProgressClaimParams{
		ClaimNumber:         claimNumber,
		ContractID:          contractID,
		PeriodStart:         pgtype.Date{Time: periodStart, Valid: true},
		PeriodEnd:           pgtype.Date{Time: periodEnd, Valid: true},
		ClaimedProgress:     float64ToNumeric(input.ClaimedProgress),
		PreviousCumulative:  float64ToNumeric(previousCumulative),
		CurrentProgress:     float64ToNumeric(currentProgress),
		CumulativeProgress:  float64ToNumeric(cumulativeProgress),
		RetentionPercentage: float64ToNumeric(retentionPct),
		Deductions:          deductionsJSON,
		Status:              ClaimStatusSubmitted,
	})
	if err != nil {
		return nil, fmt.Errorf("creating progress claim: %w", err)
	}

	log.Info().
		Str("claim_id", claim.ID.String()).
		Str("claim_number", claimNumber).
		Str("contract_id", contractID.String()).
		Float64("claimed_progress", input.ClaimedProgress).
		Float64("cumulative_progress", cumulativeProgress).
		Msg("progress claim created")

	return toProgressClaimResponse(claim), nil
}

// GetProgressClaim retrieves a progress claim by ID.
func (s *service) GetProgressClaim(ctx context.Context, claimID uuid.UUID) (*ProgressClaimResponse, error) {
	claim, err := s.repo.GetProgressClaimByID(ctx, claimID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProgressClaimNotFound
		}
		return nil, fmt.Errorf("getting progress claim: %w", err)
	}
	return toProgressClaimResponse(claim), nil
}

// VerifyProgressClaim performs QS verification of a progress claim (Req 14.5).
// Transitions from submitted to qs_verified.
func (s *service) VerifyProgressClaim(ctx context.Context, claimID uuid.UUID, verifierID uuid.UUID) (*ProgressClaimResponse, error) {
	claim, err := s.repo.GetProgressClaimByID(ctx, claimID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProgressClaimNotFound
		}
		return nil, fmt.Errorf("getting progress claim: %w", err)
	}

	// Only submitted claims can be verified (Req 14.5)
	if claim.Status != ClaimStatusSubmitted {
		return nil, ErrClaimNotSubmitted
	}

	err = s.repo.VerifyProgressClaim(ctx, db.VerifyProgressClaimParams{
		ID:           claimID,
		QsVerifiedBy: pgtype.UUID{Bytes: verifierID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("verifying progress claim: %w", err)
	}

	log.Info().
		Str("claim_id", claimID.String()).
		Str("verifier_id", verifierID.String()).
		Msg("progress claim QS verified")

	return s.GetProgressClaim(ctx, claimID)
}

// ApproveProgressClaim performs PM approval of a progress claim (Req 14.5).
// Transitions from qs_verified to approved.
func (s *service) ApproveProgressClaim(ctx context.Context, claimID uuid.UUID, approverID uuid.UUID) (*ProgressClaimResponse, error) {
	claim, err := s.repo.GetProgressClaimByID(ctx, claimID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrProgressClaimNotFound
		}
		return nil, fmt.Errorf("getting progress claim: %w", err)
	}

	// Only QS-verified claims can be approved (Req 14.5)
	if claim.Status != ClaimStatusVerified {
		return nil, ErrClaimNotVerified
	}

	err = s.repo.ApproveProgressClaim(ctx, db.ApproveProgressClaimParams{
		ID:         claimID,
		ApprovedBy: pgtype.UUID{Bytes: approverID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("approving progress claim: %w", err)
	}

	log.Info().
		Str("claim_id", claimID.String()).
		Str("approver_id", approverID.String()).
		Msg("progress claim PM approved")

	return s.GetProgressClaim(ctx, claimID)
}

// ListProgressClaimsByContract returns all progress claims for a contract (supports partial claims - Req 14.7).
func (s *service) ListProgressClaimsByContract(ctx context.Context, contractID uuid.UUID) ([]ProgressClaimResponse, error) {
	claims, err := s.repo.ListProgressClaimsByContract(ctx, contractID)
	if err != nil {
		return nil, fmt.Errorf("listing progress claims: %w", err)
	}

	responses := make([]ProgressClaimResponse, 0, len(claims))
	for _, claim := range claims {
		responses = append(responses, *toProgressClaimResponse(claim))
	}
	return responses, nil
}

func (s *service) ListProgressClaims(ctx context.Context, limit, offset int32, contractID, status string) ([]ProgressClaimResponse, error) {
	if contractID != "" {
		id, err := uuid.Parse(contractID)
		if err != nil {
			return nil, ErrInvalidInput
		}
		return s.ListProgressClaimsByContract(ctx, id)
	}
	if status == "" {
		claims, err := s.repo.ListProgressClaims(ctx, limit, offset)
		if err != nil {
			return nil, fmt.Errorf("listing progress claims: %w", err)
		}
		responses := make([]ProgressClaimResponse, 0, len(claims))
		for _, claim := range claims {
			responses = append(responses, *toProgressClaimResponse(claim))
		}
		return responses, nil
	}
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	claims, err := s.repo.ListProgressClaimsByStatus(ctx, db.ListProgressClaimsByStatusParams{Status: status, Limit: limit, Offset: offset})
	if err != nil {
		return nil, fmt.Errorf("listing progress claims: %w", err)
	}
	responses := make([]ProgressClaimResponse, 0, len(claims))
	for _, claim := range claims {
		responses = append(responses, *toProgressClaimResponse(claim))
	}
	return responses, nil
}

// --- Conversion Helpers ---

func float64ToNumeric(f float64) pgtype.Numeric {
	n := pgtype.Numeric{}
	_ = n.Scan(fmt.Sprintf("%.2f", f))
	return n
}

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func toGRNResponse(grn db.Grn) *GRNResponse {
	resp := &GRNResponse{
		ID:         grn.ID,
		GRNNumber:  grn.GrnNumber,
		POID:       grn.PoID,
		VendorID:   grn.VendorID,
		ProjectID:  grn.ProjectID,
		ReceiverID: grn.ReceiverID,
		Notes:      fromPgText(grn.Notes),
		CreatedAt:  grn.CreatedAt,
	}
	if grn.ReceivedDate.Valid {
		resp.ReceivedDate = grn.ReceivedDate.Time.Format("2006-01-02")
	}
	return resp
}

func toGRNLineResponses(items []db.GrnLineItem) []GRNLineResponse {
	responses := make([]GRNLineResponse, 0, len(items))
	for _, item := range items {
		responses = append(responses, *toGRNLineResponse(item))
	}
	return responses
}

func toGRNLineResponse(item db.GrnLineItem) *GRNLineResponse {
	resp := &GRNLineResponse{
		ID:               item.ID,
		GRNID:            item.GrnID,
		POLineItemID:     item.PoLineItemID,
		OrderedQuantity:  numericToFloat64(item.OrderedQuantity),
		ReceivedQuantity: numericToFloat64(item.ReceivedQuantity),
		AcceptedQuantity: numericToFloat64(item.AcceptedQuantity),
		RejectedQuantity: numericToFloat64(item.RejectedQuantity),
		QualityStatus:    item.QualityStatus,
		RejectionNote:    fromPgText(item.RejectionNote),
		CreatedAt:        item.CreatedAt,
	}
	return resp
}

func toProgressClaimResponse(claim db.ProgressClaim) *ProgressClaimResponse {
	resp := &ProgressClaimResponse{
		ID:                  claim.ID,
		ClaimNumber:         claim.ClaimNumber,
		ContractID:          claim.ContractID,
		ClaimedProgress:     numericToFloat64(claim.ClaimedProgress),
		PreviousCumulative:  numericToFloat64(claim.PreviousCumulative),
		CurrentProgress:     numericToFloat64(claim.CurrentProgress),
		CumulativeProgress:  numericToFloat64(claim.CumulativeProgress),
		RetentionPercentage: numericToFloat64(claim.RetentionPercentage),
		Deductions:          claim.Deductions,
		Status:              claim.Status,
		CreatedAt:           claim.CreatedAt,
	}
	if claim.PeriodStart.Valid {
		resp.PeriodStart = claim.PeriodStart.Time.Format("2006-01-02")
	}
	if claim.PeriodEnd.Valid {
		resp.PeriodEnd = claim.PeriodEnd.Time.Format("2006-01-02")
	}
	if claim.QsVerifiedBy.Valid {
		id := uuid.UUID(claim.QsVerifiedBy.Bytes)
		resp.QSVerifiedBy = &id
	}
	if claim.ApprovedBy.Valid {
		id := uuid.UUID(claim.ApprovedBy.Bytes)
		resp.ApprovedBy = &id
	}
	return resp
}
