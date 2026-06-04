package normalization

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrRFQNotFound             = errors.New("RFQ not found")
	ErrBidNotFound             = errors.New("bid not found")
	ErrBidNotInRFQ             = errors.New("bid does not belong to this RFQ")
	ErrInvalidCategory         = errors.New("invalid adjustment category")
	ErrJustificationTooShort   = errors.New("justification must be at least 10 characters")
	ErrNoBidsFound             = errors.New("no submitted bids found for this RFQ")
	ErrAdjustmentNotFound      = errors.New("adjustment not found")
)

// Scope comparison checklist categories (Requirement 10.1)
var ChecklistCategories = []string{
	"missing_delivery_costs",
	"installation",
	"payment_term_differences",
	"lead_time_variations",
	"alternative_specifications",
	"missing_warranty",
}

// --- Input Types ---

type AddAdjustmentInput struct {
	BidID         string  `json:"bid_id" validate:"required,uuid"`
	Category      string  `json:"category" validate:"required"`
	Description   string  `json:"description" validate:"required"`
	Amount        float64 `json:"amount" validate:"required"`
	Justification string  `json:"justification" validate:"required,min=10"`
}

// --- Response Types ---

type ChecklistItem struct {
	Category    string `json:"category"`
	Label       string `json:"label"`
	Description string `json:"description"`
}

type ChecklistResponse struct {
	RfqID      uuid.UUID       `json:"rfq_id"`
	Categories []ChecklistItem `json:"categories"`
}

type AdjustmentResponse struct {
	ID            uuid.UUID `json:"id"`
	RfqID         uuid.UUID `json:"rfq_id"`
	BidID         uuid.UUID `json:"bid_id"`
	Category      string    `json:"category"`
	Description   string    `json:"description"`
	Amount        float64   `json:"amount"`
	Justification string    `json:"justification"`
	CreatedBy     uuid.UUID `json:"created_by"`
	CreatedAt     string    `json:"created_at"`
}

type VendorNormalizedPrice struct {
	VendorID        uuid.UUID            `json:"vendor_id"`
	VendorName      string               `json:"vendor_name"`
	BidID           uuid.UUID            `json:"bid_id"`
	OriginalPrice   float64              `json:"original_price"`
	AdjustmentsSum  float64              `json:"adjustments_sum"`
	NormalizedPrice float64              `json:"normalized_price"`
	AdjustmentCount int                  `json:"adjustment_count"`
	Adjustments     []AdjustmentResponse `json:"adjustments"`
}

type SummaryResponse struct {
	RfqID   uuid.UUID               `json:"rfq_id"`
	Vendors []VendorNormalizedPrice  `json:"vendors"`
}

// --- Service Interface ---

type Service interface {
	GetChecklist(ctx context.Context, rfqID uuid.UUID) (*ChecklistResponse, error)
	AddAdjustment(ctx context.Context, rfqID, userID uuid.UUID, input AddAdjustmentInput) (*AdjustmentResponse, error)
	GetSummary(ctx context.Context, rfqID uuid.UUID) (*SummaryResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// GetChecklist returns the scope comparison checklist for normalization (Req 10.1).
func (s *service) GetChecklist(ctx context.Context, rfqID uuid.UUID) (*ChecklistResponse, error) {
	// Validate RFQ exists
	_, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	categories := []ChecklistItem{
		{Category: "missing_delivery_costs", Label: "Missing Delivery Costs", Description: "Vendor quotation does not include delivery/freight costs to site"},
		{Category: "installation", Label: "Installation", Description: "Vendor quotation does not include installation or commissioning costs"},
		{Category: "payment_term_differences", Label: "Payment Term Differences", Description: "Vendor payment terms differ from RFQ standard terms (e.g., advance payment vs net-30)"},
		{Category: "lead_time_variations", Label: "Lead Time Variations", Description: "Vendor delivery lead time differs significantly from RFQ requirement"},
		{Category: "alternative_specifications", Label: "Alternative Specifications", Description: "Vendor offers alternative specification that requires cost adjustment for comparison"},
		{Category: "missing_warranty", Label: "Missing Warranty", Description: "Vendor quotation does not include warranty coverage as specified in RFQ scope"},
	}

	return &ChecklistResponse{
		RfqID:      rfqID,
		Categories: categories,
	}, nil
}

// AddAdjustment adds a normalization adjustment to a vendor bid (Req 10.2, 10.4).
func (s *service) AddAdjustment(ctx context.Context, rfqID, userID uuid.UUID, input AddAdjustmentInput) (*AdjustmentResponse, error) {
	// Validate RFQ exists
	_, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	// Validate bid exists
	bidID, err := uuid.Parse(input.BidID)
	if err != nil {
		return nil, ErrBidNotFound
	}

	bid, err := s.repo.GetBidByID(ctx, bidID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrBidNotFound
		}
		return nil, fmt.Errorf("getting bid: %w", err)
	}

	// Validate bid belongs to this RFQ
	if bid.RfqID != rfqID {
		return nil, ErrBidNotInRFQ
	}

	// Validate category
	if !isValidCategory(input.Category) {
		return nil, ErrInvalidCategory
	}

	// Validate justification length (Req 10.2, 10.6: ≥10 chars)
	if len(input.Justification) < 10 {
		return nil, ErrJustificationTooShort
	}

	// Convert amount to pgtype.Numeric
	amountNumeric := pgtype.Numeric{}
	if err := amountNumeric.Scan(fmt.Sprintf("%.2f", input.Amount)); err != nil {
		return nil, fmt.Errorf("invalid amount value: %w", err)
	}

	// Create adjustment (Req 10.4: original submitted price is NEVER modified)
	adjustment, err := s.repo.CreateNormalizationAdjustment(ctx, db.CreateNormalizationAdjustmentParams{
		RfqID:         rfqID,
		BidID:         bidID,
		Category:      input.Category,
		Description:   input.Description,
		Amount:        amountNumeric,
		Justification: input.Justification,
		CreatedBy:     userID,
	})
	if err != nil {
		return nil, fmt.Errorf("creating adjustment: %w", err)
	}

	log.Info().
		Str("rfq_id", rfqID.String()).
		Str("bid_id", bidID.String()).
		Str("category", input.Category).
		Float64("amount", input.Amount).
		Str("created_by", userID.String()).
		Msg("normalization adjustment added")

	return toAdjustmentResponse(adjustment), nil
}

// GetSummary returns normalized prices per vendor (Req 10.3, 10.4, 10.5).
// Normalized price = original + sum(adjustments), rounded to 2 decimal places.
func (s *service) GetSummary(ctx context.Context, rfqID uuid.UUID) (*SummaryResponse, error) {
	// Validate RFQ exists
	_, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	// Get all submitted bids for this RFQ
	bids, err := s.repo.ListSubmittedBidsByRFQ(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("listing bids: %w", err)
	}

	if len(bids) == 0 {
		return nil, ErrNoBidsFound
	}

	var vendors []VendorNormalizedPrice

	for _, bid := range bids {
		// Get vendor info
		vendor, err := s.repo.GetVendorByID(ctx, bid.VendorID)
		if err != nil {
			continue
		}

		// Get original price from bid
		originalPrice := numericToFloat64(bid.TotalPrice)

		// Get adjustments for this bid
		adjustments, err := s.repo.ListNormalizationAdjustmentsByBid(ctx, rfqID, bid.ID)
		if err != nil {
			return nil, fmt.Errorf("listing adjustments for bid %s: %w", bid.ID, err)
		}

		// Calculate sum of adjustments
		var adjustmentsSum float64
		var adjustmentResponses []AdjustmentResponse
		for _, adj := range adjustments {
			adjAmount := numericToFloat64(adj.Amount)
			adjustmentsSum += adjAmount
			adjustmentResponses = append(adjustmentResponses, *toAdjustmentResponse(adj))
		}

		// Normalized price = original + sum(adjustments), rounded to 2 decimal places (Req 10.3)
		normalizedPrice := roundTo2(originalPrice + adjustmentsSum)

		vendors = append(vendors, VendorNormalizedPrice{
			VendorID:        bid.VendorID,
			VendorName:      vendor.VendorName,
			BidID:           bid.ID,
			OriginalPrice:   originalPrice,
			AdjustmentsSum:  roundTo2(adjustmentsSum),
			NormalizedPrice: normalizedPrice,
			AdjustmentCount: len(adjustments),
			Adjustments:     adjustmentResponses,
		})
	}

	return &SummaryResponse{
		RfqID:   rfqID,
		Vendors: vendors,
	}, nil
}

// --- Helper Functions ---

func isValidCategory(category string) bool {
	for _, c := range ChecklistCategories {
		if c == category {
			return true
		}
	}
	return false
}

func numericToFloat64(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, err := n.Float64Value()
	if err != nil {
		return 0
	}
	return f.Float64
}

func roundTo2(f float64) float64 {
	return math.Round(f*100) / 100
}

func toAdjustmentResponse(adj db.NormalizationAdjustment) *AdjustmentResponse {
	return &AdjustmentResponse{
		ID:            adj.ID,
		RfqID:         adj.RfqID,
		BidID:         adj.BidID,
		Category:      adj.Category,
		Description:   adj.Description,
		Amount:        numericToFloat64(adj.Amount),
		Justification: adj.Justification,
		CreatedBy:     adj.CreatedBy,
		CreatedAt:     adj.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
