package bids

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrRFQNotFound          = errors.New("RFQ not found")
	ErrRFQNotPublished      = errors.New("RFQ must be in published status")
	ErrBidNotFound          = errors.New("bid not found")
	ErrBidNotDraft          = errors.New("bid must be in draft status")
	ErrBidNotSubmitted      = errors.New("bid must be in submitted status")
	ErrDeadlinePassed       = errors.New("submission deadline has passed")
	ErrVendorNotInvited     = errors.New("vendor is not invited to this RFQ")
	ErrBidAlreadyExists     = errors.New("bid already exists for this vendor")
	ErrMandatoryFields      = errors.New("mandatory fields are missing")
	ErrValidityPeriod       = errors.New("validity period must be at least 30 days")
	ErrUnauthorized         = errors.New("unauthorized access to bid")
	ErrBidLocked            = errors.New("bid is locked and cannot be modified")
	ErrEncryptionKeyMissing = errors.New("encryption key not configured")
)

// --- Input Types ---

type SubmitBidInput struct {
	TechnicalResponse  string         `json:"technical_response" validate:"required"`
	CommercialResponse string         `json:"commercial_response,omitempty"`
	Items              []BidItemInput `json:"items" validate:"required,min=1,dive"`
	TotalPrice         float64        `json:"total_price" validate:"required,gt=0"`
	DiscountPercentage float64        `json:"discount_percentage,omitempty" validate:"min=0,max=100"`
	TaxAmount          float64        `json:"tax_amount,omitempty" validate:"min=0"`
	DeliveryDays       int            `json:"delivery_days" validate:"required,min=1"`
	PaymentTerms       string         `json:"payment_terms,omitempty"`
	WarrantyMonths     int            `json:"warranty_months,omitempty" validate:"min=0"`
	ValidityDays       int            `json:"validity_days" validate:"required,min=30"`
	DeviationStatement string         `json:"deviation_statement,omitempty"`
}

type BidItemInput struct {
	RFQItemID string  `json:"rfq_item_id" validate:"required,uuid"`
	UnitPrice float64 `json:"unit_price" validate:"required,gt=0"`
	Quantity  float64 `json:"quantity" validate:"required,gt=0"`
	Notes     string  `json:"notes,omitempty"`
}

type UpdateBidInput struct {
	TechnicalResponse  string         `json:"technical_response,omitempty"`
	CommercialResponse string         `json:"commercial_response,omitempty"`
	Items              []BidItemInput `json:"items,omitempty" validate:"omitempty,dive"`
	TotalPrice         float64        `json:"total_price,omitempty" validate:"omitempty,gt=0"`
	DiscountPercentage float64        `json:"discount_percentage,omitempty" validate:"min=0,max=100"`
	TaxAmount          float64        `json:"tax_amount,omitempty" validate:"min=0"`
	DeliveryDays       int            `json:"delivery_days,omitempty" validate:"omitempty,min=1"`
	PaymentTerms       string         `json:"payment_terms,omitempty"`
	WarrantyMonths     int            `json:"warranty_months,omitempty" validate:"min=0"`
	ValidityDays       int            `json:"validity_days,omitempty" validate:"omitempty,min=30"`
	DeviationStatement string         `json:"deviation_statement,omitempty"`
}

type ClarificationInput struct {
	Question string `json:"question,omitempty" validate:"omitempty,min=1,max=2000"`
	Response string `json:"response,omitempty" validate:"omitempty,min=1,max=2000"`
}

// --- Response Types ---

type BidResponse struct {
	ID                  uuid.UUID         `json:"id"`
	RfqID               uuid.UUID         `json:"rfq_id"`
	VendorID            uuid.UUID         `json:"vendor_id"`
	SubmissionReference string            `json:"submission_reference"`
	RevisionNumber      int               `json:"revision_number"`
	TechnicalResponse   *string           `json:"technical_response,omitempty"`
	CommercialResponse  *string           `json:"commercial_response,omitempty"`
	TotalPrice          *float64          `json:"total_price"`
	DiscountPercentage  *float64          `json:"discount_percentage"`
	TaxAmount           *float64          `json:"tax_amount"`
	DeliveryDays        *int              `json:"delivery_days,omitempty"`
	PaymentTerms        *string           `json:"payment_terms,omitempty"`
	WarrantyMonths      *int              `json:"warranty_months,omitempty"`
	ValidityDays        int               `json:"validity_days"`
	DeviationStatement  *string           `json:"deviation_statement,omitempty"`
	Status              string            `json:"status"`
	SubmittedBy         *uuid.UUID        `json:"submitted_by,omitempty"`
	SubmittedAt         *time.Time        `json:"submitted_at,omitempty"`
	Items               []BidItemResponse `json:"items,omitempty"`
	CreatedAt           time.Time         `json:"created_at"`
	UpdatedAt           time.Time         `json:"updated_at"`
}

type BidItemResponse struct {
	ID         uuid.UUID `json:"id"`
	BidID      uuid.UUID `json:"bid_id"`
	RFQItemID  uuid.UUID `json:"rfq_item_id"`
	UnitPrice  *float64  `json:"unit_price"`
	Quantity   float64   `json:"quantity"`
	TotalPrice *float64  `json:"total_price"`
	Notes      *string   `json:"notes,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type BidClarification struct {
	ID          uuid.UUID  `json:"id"`
	BidID       uuid.UUID  `json:"bid_id"`
	Question    string     `json:"question"`
	Response    *string    `json:"response,omitempty"`
	AskedBy     uuid.UUID  `json:"asked_by"`
	AskedAt     time.Time  `json:"asked_at"`
	RespondedBy *uuid.UUID `json:"responded_by,omitempty"`
	RespondedAt *time.Time `json:"responded_at,omitempty"`
}

type SubmissionConfirmation struct {
	BidID               uuid.UUID `json:"bid_id"`
	SubmissionReference string    `json:"submission_reference"`
	SubmittedAt         time.Time `json:"submitted_at"`
	Status              string    `json:"status"`
}

// --- Service Interface ---

type Service interface {
	SubmitBid(ctx context.Context, rfqID, vendorID, userID uuid.UUID, input SubmitBidInput) (*SubmissionConfirmation, error)
	UpdateBid(ctx context.Context, rfqID, bidID, userID uuid.UUID, input UpdateBidInput) (*BidResponse, error)
	WithdrawBid(ctx context.Context, rfqID, bidID, userID uuid.UUID) (*BidResponse, error)
	ListBids(ctx context.Context, rfqID, userID uuid.UUID, userType string, vendorID *uuid.UUID) ([]BidResponse, error)
	PostClarification(ctx context.Context, rfqID, bidID, userID uuid.UUID, input ClarificationInput) (*BidClarification, error)
}

// --- Service Implementation ---

type service struct {
	repo          Repository
	encryptionKey []byte // 32 bytes for AES-256
}

// NewService creates a new Bid service.
func NewService(repo Repository, encryptionKey string) Service {
	var key []byte
	if encryptionKey != "" {
		key = []byte(encryptionKey)
		if len(key) < 32 {
			padded := make([]byte, 32)
			copy(padded, key)
			key = padded
		} else if len(key) > 32 {
			key = key[:32]
		}
	}
	return &service{repo: repo, encryptionKey: key}
}

// SubmitBid creates and submits a bid for an RFQ (Req 8.1, 8.2, 8.8, 8.10).
func (s *service) SubmitBid(ctx context.Context, rfqID, vendorID, userID uuid.UUID, input SubmitBidInput) (*SubmissionConfirmation, error) {
	// Validate RFQ exists and is published
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	if rfq.Status != "published" {
		return nil, ErrRFQNotPublished
	}

	// Check submission deadline (Req 8.4, 8.9)
	if time.Now().After(rfq.SubmissionDeadline) {
		return nil, ErrDeadlinePassed
	}

	// Verify vendor is invited to this RFQ
	invited, err := s.repo.IsVendorInvited(ctx, rfqID, vendorID)
	if err != nil {
		return nil, fmt.Errorf("checking vendor invitation: %w", err)
	}
	if !invited {
		return nil, ErrVendorNotInvited
	}

	// Validate mandatory fields (Req 8.2)
	if input.ValidityDays < 30 {
		return nil, ErrValidityPeriod
	}

	// Generate submission reference: BID-YYYY-NNNN
	year := fmt.Sprintf("%d", time.Now().Year())
	seq, err := s.repo.GetNextBidSequence(ctx, year)
	if err != nil {
		return nil, fmt.Errorf("getting next bid sequence: %w", err)
	}
	submissionRef := fmt.Sprintf("BID-%s-%04d", year, seq)

	// Encrypt prices if sealed bidding is enabled (Req 8.5)
	var totalPriceEncrypted []byte
	var totalPrice pgtype.Numeric
	if rfq.SealedBidding {
		if len(s.encryptionKey) == 0 {
			return nil, ErrEncryptionKeyMissing
		}
		priceBytes := []byte(fmt.Sprintf("%.2f", input.TotalPrice))
		totalPriceEncrypted, err = s.encrypt(priceBytes)
		if err != nil {
			return nil, fmt.Errorf("encrypting total price: %w", err)
		}
		// Store NULL in plaintext column when sealed
	} else {
		totalPrice = float64ToNumeric(input.TotalPrice)
	}

	// Create bid record
	bid, err := s.repo.CreateBid(ctx, db.CreateBidParams{
		RfqID:               rfqID,
		VendorID:            vendorID,
		SubmissionReference: submissionRef,
		RevisionNumber:      1,
		TechnicalResponse:   toPgText(input.TechnicalResponse),
		CommercialResponse:  toPgText(input.CommercialResponse),
		TotalPriceEncrypted: totalPriceEncrypted,
		TotalPrice:          totalPrice,
		DiscountPercentage:  float64ToNumeric(input.DiscountPercentage),
		TaxAmount:           float64ToNumeric(input.TaxAmount),
		DeliveryDays:        pgtype.Int4{Int32: int32(input.DeliveryDays), Valid: true},
		PaymentTerms:        toPgText(input.PaymentTerms),
		WarrantyMonths:      pgtype.Int4{Int32: int32(input.WarrantyMonths), Valid: input.WarrantyMonths > 0},
		ValidityDays:        int32(input.ValidityDays),
		DeviationStatement:  toPgText(input.DeviationStatement),
		Status:              "submitted",
		SubmittedBy:         pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating bid: %w", err)
	}

	// Create bid items
	for _, item := range input.Items {
		rfqItemID, _ := uuid.Parse(item.RFQItemID)
		var unitPriceEncrypted []byte
		var unitPrice pgtype.Numeric
		itemTotal := item.UnitPrice * item.Quantity

		if rfq.SealedBidding {
			priceBytes := []byte(fmt.Sprintf("%.2f", item.UnitPrice))
			unitPriceEncrypted, _ = s.encrypt(priceBytes)
		} else {
			unitPrice = float64ToNumeric(item.UnitPrice)
		}

		_, err = s.repo.CreateBidItem(ctx, db.CreateBidItemParams{
			BidID:              bid.ID,
			RfqItemID:          rfqItemID,
			UnitPriceEncrypted: unitPriceEncrypted,
			UnitPrice:          unitPrice,
			Quantity:           float64ToNumeric(item.Quantity),
			TotalPrice:         float64ToNumeric(itemTotal),
			Notes:              toPgText(item.Notes),
		})
		if err != nil {
			log.Warn().Err(err).Str("bid_id", bid.ID.String()).Msg("failed to create bid item")
		}
	}

	// Mark as submitted with timestamp
	err = s.repo.SubmitBid(ctx, db.SubmitBidParams{
		ID:          bid.ID,
		SubmittedBy: pgtype.UUID{Bytes: userID, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("submitting bid: %w", err)
	}

	// Create revision record (Req 8.6)
	snapshot, _ := json.Marshal(input)
	_, err = s.repo.CreateBidRevision(ctx, db.CreateBidRevisionParams{
		BidID:          bid.ID,
		RevisionNumber: 1,
		Action:         "submitted",
		SubmittedBy:    userID,
		Snapshot:       snapshot,
	})
	if err != nil {
		log.Warn().Err(err).Msg("failed to create bid revision")
	}

	now := time.Now()
	log.Info().Str("bid_id", bid.ID.String()).Str("reference", submissionRef).Msg("bid submitted")

	return &SubmissionConfirmation{
		BidID:               bid.ID,
		SubmissionReference: submissionRef,
		SubmittedAt:         now,
		Status:              "submitted",
	}, nil
}

// UpdateBid updates a draft bid before the deadline (Req 8.1, 8.3).
func (s *service) UpdateBid(ctx context.Context, rfqID, bidID, userID uuid.UUID, input UpdateBidInput) (*BidResponse, error) {
	// Get RFQ and check deadline
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	if time.Now().After(rfq.SubmissionDeadline) {
		return nil, ErrDeadlinePassed
	}

	// Get bid and validate ownership
	bid, err := s.repo.GetBidByID(ctx, bidID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBidNotFound
		}
		return nil, fmt.Errorf("getting bid: %w", err)
	}
	if bid.RfqID != rfqID {
		return nil, ErrBidNotFound
	}
	if bid.Status == "locked" {
		return nil, ErrBidLocked
	}
	if bid.Status == "withdrawn" {
		return nil, ErrBidNotDraft
	}

	// Build update params
	params := db.UpdateBidParams{
		ID:                  bidID,
		TechnicalResponse:   bid.TechnicalResponse,
		CommercialResponse:  bid.CommercialResponse,
		TotalPriceEncrypted: bid.TotalPriceEncrypted,
		TotalPrice:          bid.TotalPrice,
		DiscountPercentage:  bid.DiscountPercentage,
		TaxAmount:           bid.TaxAmount,
		DeliveryDays:        bid.DeliveryDays,
		PaymentTerms:        bid.PaymentTerms,
		WarrantyMonths:      bid.WarrantyMonths,
		ValidityDays:        bid.ValidityDays,
		DeviationStatement:  bid.DeviationStatement,
	}

	if input.TechnicalResponse != "" {
		params.TechnicalResponse = toPgText(input.TechnicalResponse)
	}
	if input.CommercialResponse != "" {
		params.CommercialResponse = toPgText(input.CommercialResponse)
	}
	if input.TotalPrice > 0 {
		if rfq.SealedBidding && len(s.encryptionKey) > 0 {
			priceBytes := []byte(fmt.Sprintf("%.2f", input.TotalPrice))
			encrypted, encErr := s.encrypt(priceBytes)
			if encErr == nil {
				params.TotalPriceEncrypted = encrypted
				params.TotalPrice = pgtype.Numeric{}
			}
		} else {
			params.TotalPrice = float64ToNumeric(input.TotalPrice)
		}
	}
	if input.DiscountPercentage > 0 {
		params.DiscountPercentage = float64ToNumeric(input.DiscountPercentage)
	}
	if input.TaxAmount > 0 {
		params.TaxAmount = float64ToNumeric(input.TaxAmount)
	}
	if input.DeliveryDays > 0 {
		params.DeliveryDays = pgtype.Int4{Int32: int32(input.DeliveryDays), Valid: true}
	}
	if input.PaymentTerms != "" {
		params.PaymentTerms = toPgText(input.PaymentTerms)
	}
	if input.WarrantyMonths > 0 {
		params.WarrantyMonths = pgtype.Int4{Int32: int32(input.WarrantyMonths), Valid: true}
	}
	if input.ValidityDays > 0 {
		params.ValidityDays = int32(input.ValidityDays)
	}
	if input.DeviationStatement != "" {
		params.DeviationStatement = toPgText(input.DeviationStatement)
	}

	updated, err := s.repo.UpdateBid(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("updating bid: %w", err)
	}

	// Update bid items if provided
	if len(input.Items) > 0 {
		_ = s.repo.DeleteBidItemsByBid(ctx, bidID)
		for _, item := range input.Items {
			rfqItemID, _ := uuid.Parse(item.RFQItemID)
			var unitPriceEncrypted []byte
			var unitPrice pgtype.Numeric
			itemTotal := item.UnitPrice * item.Quantity

			if rfq.SealedBidding && len(s.encryptionKey) > 0 {
				priceBytes := []byte(fmt.Sprintf("%.2f", item.UnitPrice))
				unitPriceEncrypted, _ = s.encrypt(priceBytes)
			} else {
				unitPrice = float64ToNumeric(item.UnitPrice)
			}

			_, _ = s.repo.CreateBidItem(ctx, db.CreateBidItemParams{
				BidID:              bidID,
				RfqItemID:          rfqItemID,
				UnitPriceEncrypted: unitPriceEncrypted,
				UnitPrice:          unitPrice,
				Quantity:           float64ToNumeric(item.Quantity),
				TotalPrice:         float64ToNumeric(itemTotal),
				Notes:              toPgText(item.Notes),
			})
		}
	}

	log.Info().Str("bid_id", bidID.String()).Msg("bid updated")
	return s.toBidResponse(ctx, updated, rfq.SealedBidding, rfq.BidOpeningTime, false), nil
}

// WithdrawBid withdraws a submitted bid with revision tracking (Req 8.3).
func (s *service) WithdrawBid(ctx context.Context, rfqID, bidID, userID uuid.UUID) (*BidResponse, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	// Check deadline
	if time.Now().After(rfq.SubmissionDeadline) {
		return nil, ErrDeadlinePassed
	}

	bid, err := s.repo.GetBidByID(ctx, bidID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBidNotFound
		}
		return nil, fmt.Errorf("getting bid: %w", err)
	}
	if bid.RfqID != rfqID {
		return nil, ErrBidNotFound
	}
	if bid.Status == "locked" {
		return nil, ErrBidLocked
	}
	if bid.Status != "submitted" && bid.Status != "draft" {
		return nil, ErrBidNotSubmitted
	}

	// Withdraw the bid
	err = s.repo.WithdrawBid(ctx, bidID)
	if err != nil {
		return nil, fmt.Errorf("withdrawing bid: %w", err)
	}

	// Create revision record (Req 8.6)
	newRevision := bid.RevisionNumber + 1
	snapshot, _ := json.Marshal(map[string]interface{}{
		"action":       "withdrawn",
		"bid_id":       bidID,
		"withdrawn_by": userID,
	})
	_, _ = s.repo.CreateBidRevision(ctx, db.CreateBidRevisionParams{
		BidID:          bidID,
		RevisionNumber: int32(newRevision),
		Action:         "withdrawn",
		SubmittedBy:    userID,
		Snapshot:       snapshot,
	})

	log.Info().Str("bid_id", bidID.String()).Msg("bid withdrawn")

	// Return updated bid
	withdrawn, _ := s.repo.GetBidByID(ctx, bidID)
	return s.toBidResponse(ctx, withdrawn, rfq.SealedBidding, rfq.BidOpeningTime, false), nil
}

// ListBids lists bids for an RFQ respecting sealed bidding rules (Req 8.5).
func (s *service) ListBids(ctx context.Context, rfqID, userID uuid.UUID, userType string, vendorID *uuid.UUID) ([]BidResponse, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	bids, err := s.repo.ListBidsByRFQ(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("listing bids: %w", err)
	}

	// Determine if prices should be concealed
	concealPrices := rfq.SealedBidding && rfq.BidOpeningTime.Valid && time.Now().Before(rfq.BidOpeningTime.Time)

	var responses []BidResponse
	for _, bid := range bids {
		// Vendor users can only see their own bids
		if userType == "vendor" && vendorID != nil && bid.VendorID != *vendorID {
			continue
		}
		resp := s.toBidResponse(ctx, bid, rfq.SealedBidding, rfq.BidOpeningTime, concealPrices)
		responses = append(responses, *resp)
	}

	return responses, nil
}

// PostClarification creates a post-bid clarification record (Req 8.7).
func (s *service) PostClarification(ctx context.Context, rfqID, bidID, userID uuid.UUID, input ClarificationInput) (*BidClarification, error) {
	_, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	bid, err := s.repo.GetBidByID(ctx, bidID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBidNotFound
		}
		return nil, fmt.Errorf("getting bid: %w", err)
	}
	if bid.RfqID != rfqID {
		return nil, ErrBidNotFound
	}

	clarification, err := s.repo.CreateBidClarification(ctx, bidID, userID, input.Question, input.Response)
	if err != nil {
		return nil, fmt.Errorf("creating bid clarification: %w", err)
	}

	log.Info().Str("bid_id", bidID.String()).Msg("post-bid clarification created")
	return &clarification, nil
}

// --- Encryption Helpers ---

func (s *service) encrypt(plaintext []byte) ([]byte, error) {
	if len(s.encryptionKey) == 0 {
		return nil, ErrEncryptionKeyMissing
	}
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("generating nonce: %w", err)
	}
	return aesGCM.Seal(nonce, nonce, plaintext, nil), nil
}

func (s *service) decrypt(ciphertext []byte) ([]byte, error) {
	if len(s.encryptionKey) == 0 {
		return nil, ErrEncryptionKeyMissing
	}
	block, err := aes.NewCipher(s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}
	nonceSize := aesGCM.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return aesGCM.Open(nil, nonce, ciphertext, nil)
}

// --- Conversion Helpers ---

func (s *service) toBidResponse(ctx context.Context, bid db.Bid, sealedBidding bool, bidOpeningTime pgtype.Timestamptz, concealPrices bool) *BidResponse {
	resp := &BidResponse{
		ID:                  bid.ID,
		RfqID:               bid.RfqID,
		VendorID:            bid.VendorID,
		SubmissionReference: bid.SubmissionReference,
		RevisionNumber:      int(bid.RevisionNumber),
		ValidityDays:        int(bid.ValidityDays),
		Status:              bid.Status,
		CreatedAt:           bid.CreatedAt,
		UpdatedAt:           bid.UpdatedAt,
	}

	if bid.TechnicalResponse.Valid {
		resp.TechnicalResponse = &bid.TechnicalResponse.String
	}
	if bid.CommercialResponse.Valid {
		resp.CommercialResponse = &bid.CommercialResponse.String
	}
	if bid.DeliveryDays.Valid {
		d := int(bid.DeliveryDays.Int32)
		resp.DeliveryDays = &d
	}
	if bid.PaymentTerms.Valid {
		resp.PaymentTerms = &bid.PaymentTerms.String
	}
	if bid.WarrantyMonths.Valid {
		w := int(bid.WarrantyMonths.Int32)
		resp.WarrantyMonths = &w
	}
	if bid.DeviationStatement.Valid {
		resp.DeviationStatement = &bid.DeviationStatement.String
	}
	if bid.SubmittedBy.Valid {
		id := uuid.UUID(bid.SubmittedBy.Bytes)
		resp.SubmittedBy = &id
	}
	if bid.SubmittedAt.Valid {
		resp.SubmittedAt = &bid.SubmittedAt.Time
	}

	// Handle price concealment for sealed bidding (Req 8.5)
	if concealPrices {
		resp.TotalPrice = nil
		resp.DiscountPercentage = nil
		resp.TaxAmount = nil
	} else {
		// If sealed and after opening time, decrypt prices
		if sealedBidding && len(bid.TotalPriceEncrypted) > 0 && len(s.encryptionKey) > 0 {
			decrypted, err := s.decrypt(bid.TotalPriceEncrypted)
			if err == nil {
				var price float64
				fmt.Sscanf(string(decrypted), "%f", &price)
				resp.TotalPrice = &price
			}
		} else if bid.TotalPrice.Valid {
			f, _ := bid.TotalPrice.Float64Value()
			val := f.Float64
			resp.TotalPrice = &val
		}
		if bid.DiscountPercentage.Valid {
			f, _ := bid.DiscountPercentage.Float64Value()
			val := f.Float64
			resp.DiscountPercentage = &val
		}
		if bid.TaxAmount.Valid {
			f, _ := bid.TaxAmount.Float64Value()
			val := f.Float64
			resp.TaxAmount = &val
		}
	}

	// Load bid items
	items, err := s.repo.ListBidItems(ctx, bid.ID)
	if err == nil {
		for _, item := range items {
			itemResp := BidItemResponse{
				ID:        item.ID,
				BidID:     item.BidID,
				RFQItemID: item.RfqItemID,
				Quantity:  numericToFloat64(item.Quantity),
				CreatedAt: item.CreatedAt,
			}
			if item.Notes.Valid {
				itemResp.Notes = &item.Notes.String
			}
			if concealPrices {
				itemResp.UnitPrice = nil
				itemResp.TotalPrice = nil
			} else {
				if sealedBidding && len(item.UnitPriceEncrypted) > 0 && len(s.encryptionKey) > 0 {
					decrypted, decErr := s.decrypt(item.UnitPriceEncrypted)
					if decErr == nil {
						var price float64
						fmt.Sscanf(string(decrypted), "%f", &price)
						itemResp.UnitPrice = &price
					}
				} else if item.UnitPrice.Valid {
					f, _ := item.UnitPrice.Float64Value()
					val := f.Float64
					itemResp.UnitPrice = &val
				}
				if item.TotalPrice.Valid {
					f, _ := item.TotalPrice.Float64Value()
					val := f.Float64
					itemResp.TotalPrice = &val
				}
			}
			resp.Items = append(resp.Items, itemResp)
		}
	}

	return resp
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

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
