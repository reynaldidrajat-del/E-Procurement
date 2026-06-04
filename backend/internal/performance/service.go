package performance

import (
	"context"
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
	ErrReviewNotFound       = errors.New("performance review not found")
	ErrVendorNotFound       = errors.New("vendor not found")
	ErrInvalidInput         = errors.New("invalid input")
	ErrReviewAlreadySubmitted = errors.New("performance review already submitted")
	ErrScoreOutOfRange      = errors.New("dimension scores must be between 1 and 5")
)

// Review status constants
const (
	StatusPending   = "pending"
	StatusSubmitted = "submitted"
	StatusOverdue   = "overdue"
)

// Default configuration
const (
	DefaultRestrictionThreshold = 2.5
	DefaultDimensionWeight      = 16.67 // Equal weight for 6 dimensions (100/6)
	ReminderDays                = 14
	EscalationDays              = 21
)

// DimensionWeights holds configurable weights for the 6 performance dimensions.
// Weights should sum to 100.
type DimensionWeights struct {
	DeliveryTimeliness   float64 `json:"delivery_timeliness"`
	QualityCompliance    float64 `json:"quality_compliance"`
	DocumentCompleteness float64 `json:"document_completeness"`
	Communication        float64 `json:"communication"`
	HseCompliance        float64 `json:"hse_compliance"`
	ClaimDisputeHistory  float64 `json:"claim_dispute_history"`
}

// DefaultWeights returns equal weights (16.67% each).
func DefaultWeights() DimensionWeights {
	return DimensionWeights{
		DeliveryTimeliness:   DefaultDimensionWeight,
		QualityCompliance:    DefaultDimensionWeight,
		DocumentCompleteness: DefaultDimensionWeight,
		Communication:        DefaultDimensionWeight,
		HseCompliance:        DefaultDimensionWeight,
		ClaimDisputeHistory:  DefaultDimensionWeight,
	}
}

// --- Input Types ---

// SubmitReviewInput represents the input for submitting a performance review.
type SubmitReviewInput struct {
	VendorID             string `json:"vendor_id" validate:"required,uuid"`
	POID                 string `json:"po_id,omitempty" validate:"omitempty,uuid"`
	ContractID           string `json:"contract_id,omitempty" validate:"omitempty,uuid"`
	DeliveryTimeliness   int    `json:"delivery_timeliness" validate:"required,min=1,max=5"`
	QualityCompliance    int    `json:"quality_compliance" validate:"required,min=1,max=5"`
	DocumentCompleteness int    `json:"document_completeness" validate:"required,min=1,max=5"`
	Communication        int    `json:"communication" validate:"required,min=1,max=5"`
	HseCompliance        int    `json:"hse_compliance" validate:"required,min=1,max=5"`
	ClaimDisputeHistory  int    `json:"claim_dispute_history" validate:"required,min=1,max=5"`
	Remarks              string `json:"remarks,omitempty" validate:"omitempty,max=2000"`
}

// --- Response Types ---

// ReviewResponse represents a performance review in API responses.
type ReviewResponse struct {
	ID                   uuid.UUID  `json:"id"`
	VendorID             uuid.UUID  `json:"vendor_id"`
	POID                 *uuid.UUID `json:"po_id,omitempty"`
	ContractID           *uuid.UUID `json:"contract_id,omitempty"`
	ReviewerID           uuid.UUID  `json:"reviewer_id"`
	DeliveryTimeliness   int        `json:"delivery_timeliness"`
	QualityCompliance    int        `json:"quality_compliance"`
	DocumentCompleteness int        `json:"document_completeness"`
	Communication        int        `json:"communication"`
	HseCompliance        int        `json:"hse_compliance"`
	ClaimDisputeHistory  int        `json:"claim_dispute_history"`
	OverallScore         float64    `json:"overall_score"`
	Remarks              *string    `json:"remarks,omitempty"`
	Status               string     `json:"status"`
	TriggeredAt          time.Time  `json:"triggered_at"`
	SubmittedAt          *time.Time `json:"submitted_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
}

// VendorPerformanceSummary represents the vendor performance summary response.
type VendorPerformanceSummary struct {
	VendorID            uuid.UUID `json:"vendor_id"`
	VendorName          string    `json:"vendor_name"`
	CumulativeScore     *float64  `json:"cumulative_score"`
	TotalEngagements    int       `json:"total_engagements"`
	MostRecentScore     *float64  `json:"most_recent_score,omitempty"`
	MostRecentDate      *string   `json:"most_recent_date,omitempty"`
	IsRestricted        bool      `json:"is_restricted"`
	RestrictionThreshold float64  `json:"restriction_threshold"`
	PendingReviews      int       `json:"pending_reviews"`
}

// EngagementHistoryItem represents a single engagement in the history.
type EngagementHistoryItem struct {
	ID                   uuid.UUID  `json:"id"`
	POID                 *uuid.UUID `json:"po_id,omitempty"`
	ContractID           *uuid.UUID `json:"contract_id,omitempty"`
	ReviewerID           uuid.UUID  `json:"reviewer_id"`
	DeliveryTimeliness   int        `json:"delivery_timeliness"`
	QualityCompliance    int        `json:"quality_compliance"`
	DocumentCompleteness int        `json:"document_completeness"`
	Communication        int        `json:"communication"`
	HseCompliance        int        `json:"hse_compliance"`
	ClaimDisputeHistory  int        `json:"claim_dispute_history"`
	OverallScore         float64    `json:"overall_score"`
	Remarks              *string    `json:"remarks,omitempty"`
	Status               string     `json:"status"`
	SubmittedAt          *time.Time `json:"submitted_at,omitempty"`
	TriggeredAt          time.Time  `json:"triggered_at"`
}

// --- Service Interface ---

// Service defines the performance service interface.
type Service interface {
	SubmitReview(ctx context.Context, reviewerID uuid.UUID, input SubmitReviewInput) (*ReviewResponse, error)
	GetVendorPerformance(ctx context.Context, vendorID uuid.UUID) (*VendorPerformanceSummary, error)
	GetEngagementHistory(ctx context.Context, vendorID uuid.UUID) ([]EngagementHistoryItem, error)
	GetReview(ctx context.Context, reviewID uuid.UUID) (*ReviewResponse, error)

	// CalculateWeightedScore calculates the weighted average of 6 dimension scores.
	CalculateWeightedScore(scores [6]int, weights DimensionWeights) float64

	// CheckAndRestrictVendor checks if vendor cumulative score is below threshold
	// and auto-restricts if needed (Req 16.6). Returns true if vendor was restricted.
	CheckAndRestrictVendor(ctx context.Context, vendorID uuid.UUID) (bool, error)
}

// --- Service Implementation ---

type service struct {
	repo                 Repository
	weights              DimensionWeights
	restrictionThreshold float64
}

// ServiceConfig holds configuration for the performance service.
type ServiceConfig struct {
	Weights              DimensionWeights
	RestrictionThreshold float64
}

// NewService creates a new performance service with the given configuration.
func NewService(repo Repository, cfg *ServiceConfig) Service {
	weights := DefaultWeights()
	threshold := DefaultRestrictionThreshold

	if cfg != nil {
		if cfg.Weights.DeliveryTimeliness > 0 {
			weights = cfg.Weights
		}
		if cfg.RestrictionThreshold > 0 {
			threshold = cfg.RestrictionThreshold
		}
	}

	return &service{
		repo:                 repo,
		weights:              weights,
		restrictionThreshold: threshold,
	}
}

// SubmitReview submits a vendor performance review with 6 dimensions (Req 16.3, 16.4).
// Calculates weighted average and updates vendor cumulative score (Req 16.5).
// Auto-restricts vendor if cumulative score falls below threshold (Req 16.6).
func (s *service) SubmitReview(ctx context.Context, reviewerID uuid.UUID, input SubmitReviewInput) (*ReviewResponse, error) {
	vendorID, err := uuid.Parse(input.VendorID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid vendor_id", ErrInvalidInput)
	}

	// Validate vendor exists
	_, err = s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	// Validate dimension scores are in range 1-5 (Req 16.3)
	scores := [6]int{
		input.DeliveryTimeliness,
		input.QualityCompliance,
		input.DocumentCompleteness,
		input.Communication,
		input.HseCompliance,
		input.ClaimDisputeHistory,
	}
	for _, score := range scores {
		if score < 1 || score > 5 {
			return nil, ErrScoreOutOfRange
		}
	}

	// Calculate weighted average (Req 16.4)
	overallScore := s.CalculateWeightedScore(scores, s.weights)

	// Parse optional PO ID
	var poID pgtype.UUID
	if input.POID != "" {
		parsed, err := uuid.Parse(input.POID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid po_id", ErrInvalidInput)
		}
		poID = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	// Parse optional Contract ID
	var contractID pgtype.UUID
	if input.ContractID != "" {
		parsed, err := uuid.Parse(input.ContractID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid contract_id", ErrInvalidInput)
		}
		contractID = pgtype.UUID{Bytes: parsed, Valid: true}
	}

	// Set remarks
	var remarks pgtype.Text
	if input.Remarks != "" {
		remarks = pgtype.Text{String: input.Remarks, Valid: true}
	}

	now := time.Now()

	// Create the performance review
	review, err := s.repo.CreatePerformanceReview(ctx, CreateReviewParams{
		VendorID:             vendorID,
		PoID:                 poID,
		ContractID:           contractID,
		ReviewerID:           reviewerID,
		DeliveryTimeliness:   int32(input.DeliveryTimeliness),
		QualityCompliance:    int32(input.QualityCompliance),
		DocumentCompleteness: int32(input.DocumentCompleteness),
		Communication:        int32(input.Communication),
		HseCompliance:        int32(input.HseCompliance),
		ClaimDisputeHistory:  int32(input.ClaimDisputeHistory),
		OverallScore:         float64ToNumeric(overallScore),
		Remarks:              remarks,
		Status:               StatusSubmitted,
		TriggeredAt:          now,
		SubmittedAt:          pgtype.Timestamptz{Time: now, Valid: true},
	})
	if err != nil {
		return nil, fmt.Errorf("creating performance review: %w", err)
	}

	// Update vendor cumulative score (Req 16.5)
	cumulativeScore, err := s.repo.CalculateCumulativeScore(ctx, vendorID)
	if err != nil {
		log.Error().Err(err).Str("vendor_id", vendorID.String()).Msg("failed to calculate cumulative score")
	} else {
		err = s.repo.UpdateVendorCumulativeScore(ctx, vendorID, float64ToNumeric(cumulativeScore))
		if err != nil {
			log.Error().Err(err).Str("vendor_id", vendorID.String()).Msg("failed to update vendor cumulative score")
		}
	}

	// Check and auto-restrict vendor if below threshold (Req 16.6)
	restricted, err := s.CheckAndRestrictVendor(ctx, vendorID)
	if err != nil {
		log.Error().Err(err).Str("vendor_id", vendorID.String()).Msg("failed to check vendor restriction")
	}
	if restricted {
		log.Warn().
			Str("vendor_id", vendorID.String()).
			Float64("cumulative_score", cumulativeScore).
			Float64("threshold", s.restrictionThreshold).
			Msg("vendor auto-restricted due to low performance score")
	}

	log.Info().
		Str("review_id", review.ID.String()).
		Str("vendor_id", vendorID.String()).
		Float64("overall_score", overallScore).
		Msg("performance review submitted")

	return toReviewResponse(review), nil
}

// GetVendorPerformance returns the vendor performance summary (Req 16.7).
func (s *service) GetVendorPerformance(ctx context.Context, vendorID uuid.UUID) (*VendorPerformanceSummary, error) {
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	// Get total submitted engagements
	totalEngagements, err := s.repo.CountSubmittedReviews(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("counting engagements: %w", err)
	}

	// Get most recent review
	mostRecentScore, mostRecentDate, err := s.repo.GetMostRecentReview(ctx, vendorID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("getting most recent review: %w", err)
	}

	// Get pending reviews count
	pendingReviews, err := s.repo.CountPendingReviews(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("counting pending reviews: %w", err)
	}

	summary := &VendorPerformanceSummary{
		VendorID:             vendorID,
		VendorName:           vendor.VendorName,
		TotalEngagements:     int(totalEngagements),
		IsRestricted:         vendor.Status == "restricted",
		RestrictionThreshold: s.restrictionThreshold,
		PendingReviews:       int(pendingReviews),
	}

	// Set cumulative score if available
	if vendor.CumulativePerformanceScore.Valid {
		score := numericToFloat64(vendor.CumulativePerformanceScore)
		summary.CumulativeScore = &score
	}

	// Set most recent score if available
	if mostRecentScore != nil {
		summary.MostRecentScore = mostRecentScore
		summary.MostRecentDate = mostRecentDate
	}

	return summary, nil
}

// GetEngagementHistory returns all engagement reviews for a vendor (Req 16.8).
func (s *service) GetEngagementHistory(ctx context.Context, vendorID uuid.UUID) ([]EngagementHistoryItem, error) {
	// Validate vendor exists
	_, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	reviews, err := s.repo.ListReviewsByVendor(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("listing reviews: %w", err)
	}

	items := make([]EngagementHistoryItem, 0, len(reviews))
	for _, review := range reviews {
		items = append(items, toEngagementHistoryItem(review))
	}

	return items, nil
}

// GetReview retrieves a single performance review by ID.
func (s *service) GetReview(ctx context.Context, reviewID uuid.UUID) (*ReviewResponse, error) {
	review, err := s.repo.GetReviewByID(ctx, reviewID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReviewNotFound
		}
		return nil, fmt.Errorf("getting review: %w", err)
	}
	return toReviewResponse(review), nil
}

// CalculateWeightedScore calculates the weighted average of 6 dimension scores (Req 16.4).
// Each dimension is rated 1-5, weights are percentages summing to ~100%.
func (s *service) CalculateWeightedScore(scores [6]int, weights DimensionWeights) float64 {
	weightSlice := []float64{
		weights.DeliveryTimeliness,
		weights.QualityCompliance,
		weights.DocumentCompleteness,
		weights.Communication,
		weights.HseCompliance,
		weights.ClaimDisputeHistory,
	}

	totalWeight := 0.0
	weightedSum := 0.0
	for i, score := range scores {
		weightedSum += float64(score) * weightSlice[i]
		totalWeight += weightSlice[i]
	}

	if totalWeight == 0 {
		return 0
	}

	// Weighted average: sum(score * weight) / sum(weights)
	return weightedSum / totalWeight
}

// CheckAndRestrictVendor checks if vendor cumulative score is below threshold
// and auto-restricts if needed (Req 16.6).
func (s *service) CheckAndRestrictVendor(ctx context.Context, vendorID uuid.UUID) (bool, error) {
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		return false, fmt.Errorf("getting vendor: %w", err)
	}

	// Only check if vendor has a cumulative score
	if !vendor.CumulativePerformanceScore.Valid {
		return false, nil
	}

	cumulativeScore := numericToFloat64(vendor.CumulativePerformanceScore)

	// If score is below threshold and vendor is not already restricted/suspended/blacklisted
	if cumulativeScore < s.restrictionThreshold {
		if vendor.Status != "restricted" && vendor.Status != "suspended" && vendor.Status != "blacklisted" {
			err = s.repo.UpdateVendorStatus(ctx, vendorID, "restricted")
			if err != nil {
				return false, fmt.Errorf("updating vendor status: %w", err)
			}
			// Flag for notification (background worker would pick this up)
			return true, nil
		}
	}

	return false, nil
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

func fromPgText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func fromPgUUID(u pgtype.UUID) *uuid.UUID {
	if !u.Valid {
		return nil
	}
	id := uuid.UUID(u.Bytes)
	return &id
}

func fromPgTimestamptz(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func toReviewResponse(review db.PerformanceReview) *ReviewResponse {
	return &ReviewResponse{
		ID:                   review.ID,
		VendorID:             review.VendorID,
		POID:                 fromPgUUID(review.PoID),
		ContractID:           fromPgUUID(review.ContractID),
		ReviewerID:           review.ReviewerID,
		DeliveryTimeliness:   int(review.DeliveryTimeliness),
		QualityCompliance:    int(review.QualityCompliance),
		DocumentCompleteness: int(review.DocumentCompleteness),
		Communication:        int(review.Communication),
		HseCompliance:        int(review.HseCompliance),
		ClaimDisputeHistory:  int(review.ClaimDisputeHistory),
		OverallScore:         numericToFloat64(review.OverallScore),
		Remarks:              fromPgText(review.Remarks),
		Status:               review.Status,
		TriggeredAt:          review.TriggeredAt,
		SubmittedAt:          fromPgTimestamptz(review.SubmittedAt),
		CreatedAt:            review.CreatedAt,
	}
}

func toEngagementHistoryItem(review db.PerformanceReview) EngagementHistoryItem {
	return EngagementHistoryItem{
		ID:                   review.ID,
		POID:                 fromPgUUID(review.PoID),
		ContractID:           fromPgUUID(review.ContractID),
		ReviewerID:           review.ReviewerID,
		DeliveryTimeliness:   int(review.DeliveryTimeliness),
		QualityCompliance:    int(review.QualityCompliance),
		DocumentCompleteness: int(review.DocumentCompleteness),
		Communication:        int(review.Communication),
		HseCompliance:        int(review.HseCompliance),
		ClaimDisputeHistory:  int(review.ClaimDisputeHistory),
		OverallScore:         numericToFloat64(review.OverallScore),
		Remarks:              fromPgText(review.Remarks),
		Status:               review.Status,
		SubmittedAt:          fromPgTimestamptz(review.SubmittedAt),
		TriggeredAt:          review.TriggeredAt,
	}
}
