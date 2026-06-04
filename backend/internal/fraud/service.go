package fraud

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrVendorNotFound = errors.New("vendor not found")
	ErrFlagNotFound   = errors.New("fraud flag not found")
	ErrInvalidInput   = errors.New("invalid input")
)

// Flag type constants (Req 18.1)
const (
	FlagMultipleAwards       = "multiple_awards_same_project"
	FlagConcentrationRisk    = "vendor_concentration_risk"
	FlagBidPriceCollusion    = "bid_price_collusion"
	FlagSharedBankAccount    = "shared_bank_account"
	FlagSharedContactInfo    = "shared_contact_info"
	FlagLateRegistration     = "late_vendor_registration"
	FlagThresholdManipulation = "threshold_manipulation"
	FlagSplitOrder           = "split_order_pattern"
	FlagFrequentDirectAppoint = "frequent_direct_appointment"
	FlagPostDeadlineScope    = "post_deadline_scope_change"
)

// Risk level constants (Req 18.5)
const (
	RiskLevelLow        = "low"        // 75-100
	RiskLevelMedium     = "medium"     // 50-74
	RiskLevelHigh       = "high"       // 25-49
	RiskLevelRestricted = "restricted" // 0-24
)

// Default configuration
const (
	DefaultAwardMonths          = 12
	DefaultConcentrationPct     = 30.0
	DefaultBidVariancePct       = 2.0
	DefaultLateRegDays          = 7
	DefaultThresholdPct         = 5.0
	DefaultSplitOrderDays       = 30
	DefaultDirectAppointMonths  = 12
	DefaultDirectAppointMin     = 3
)


// RiskWeights holds configurable weights for risk score calculation (Req 18.4).
// Weights should sum to 100.
type RiskWeights struct {
	LegalCompleteness   float64 `json:"legal_completeness"`
	TaxCompliance       float64 `json:"tax_compliance"`
	FinancialStability  float64 `json:"financial_stability"`
	TechnicalCapability float64 `json:"technical_capability"`
	DeliveryPerformance float64 `json:"delivery_performance"`
	QualityPerformance  float64 `json:"quality_performance"`
	ClaimHistory        float64 `json:"claim_history"`
	DocumentExpiry      float64 `json:"document_expiry"`
	ConcentrationRisk   float64 `json:"concentration_risk"`
}

// DefaultRiskWeights returns equal weights (~11.11% each for 9 parameters).
func DefaultRiskWeights() RiskWeights {
	w := 100.0 / 9.0
	return RiskWeights{
		LegalCompleteness:   w,
		TaxCompliance:       w,
		FinancialStability:  w,
		TechnicalCapability: w,
		DeliveryPerformance: w,
		QualityPerformance:  w,
		ClaimHistory:        w,
		DocumentExpiry:      w,
		ConcentrationRisk:   w,
	}
}

// --- Response Types ---

// FraudFlagResponse represents a fraud flag in API responses.
type FraudFlagResponse struct {
	ID          uuid.UUID              `json:"id"`
	FlagType    string                 `json:"flag_type"`
	Severity    string                 `json:"severity"`
	ObjectType  string                 `json:"object_type"`
	ObjectID    uuid.UUID              `json:"object_id"`
	VendorID    *uuid.UUID             `json:"vendor_id,omitempty"`
	Description string                 `json:"description"`
	Evidence    map[string]interface{} `json:"evidence"`
	Status      string                 `json:"status"`
	DetectedAt  time.Time              `json:"detected_at"`
	ResolvedAt  *time.Time             `json:"resolved_at,omitempty"`
	ResolvedBy  *uuid.UUID             `json:"resolved_by,omitempty"`
}

// VendorRiskScoreResponse represents the vendor risk score API response.
type VendorRiskScoreResponse struct {
	VendorID   uuid.UUID  `json:"vendor_id"`
	VendorName string     `json:"vendor_name"`
	RiskScore  int        `json:"risk_score"`
	RiskLevel  string     `json:"risk_level"`
	Parameters RiskParams `json:"parameters"`
	Weights    RiskWeights `json:"weights"`
}


// --- Service Interface ---

// Service defines the fraud detection service interface.
type Service interface {
	// ListActiveFlags returns active (open/investigating) fraud flags (Req 18.1).
	ListActiveFlags(ctx context.Context, limit, offset int32) ([]FraudFlagResponse, error)

	// GetVendorRiskScore calculates and returns vendor risk score (Req 18.4, 18.5).
	GetVendorRiskScore(ctx context.Context, vendorID uuid.UUID) (*VendorRiskScoreResponse, error)

	// CalculateRiskScore calculates risk score from parameters (Req 18.4).
	CalculateRiskScore(params *RiskParams, weights RiskWeights) int

	// ClassifyRiskLevel classifies score into risk level (Req 18.5).
	ClassifyRiskLevel(score int) string

	// DetectFraudPatterns runs all 10 fraud detection rules (Req 18.1, 25.8).
	// This is the background job entry point.
	DetectFraudPatterns(ctx context.Context) error
}

// --- Service Implementation ---

type service struct {
	repo    Repository
	weights RiskWeights
}

// ServiceConfig holds configuration for the fraud service.
type ServiceConfig struct {
	Weights RiskWeights
}

// NewService creates a new fraud detection service.
func NewService(repo Repository, cfg *ServiceConfig) Service {
	weights := DefaultRiskWeights()
	if cfg != nil && cfg.Weights.LegalCompleteness > 0 {
		weights = cfg.Weights
	}
	return &service{
		repo:    repo,
		weights: weights,
	}
}


// ListActiveFlags returns active fraud flags (Req 18.1).
func (s *service) ListActiveFlags(ctx context.Context, limit, offset int32) ([]FraudFlagResponse, error) {
	flags, err := s.repo.ListActiveFlags(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("listing active flags: %w", err)
	}

	responses := make([]FraudFlagResponse, 0, len(flags))
	for _, f := range flags {
		responses = append(responses, toFlagResponse(f))
	}
	return responses, nil
}

// GetVendorRiskScore calculates and returns vendor risk score (Req 18.4, 18.5).
func (s *service) GetVendorRiskScore(ctx context.Context, vendorID uuid.UUID) (*VendorRiskScoreResponse, error) {
	vendor, err := s.repo.GetVendorByID(ctx, vendorID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrVendorNotFound
		}
		return nil, fmt.Errorf("getting vendor: %w", err)
	}

	params, err := s.repo.GetVendorRiskParams(ctx, vendorID)
	if err != nil {
		return nil, fmt.Errorf("getting risk params: %w", err)
	}

	score := s.CalculateRiskScore(params, s.weights)
	level := s.ClassifyRiskLevel(score)

	// Persist the calculated score
	if err := s.repo.UpdateVendorRiskScore(ctx, vendorID, int32(score), level); err != nil {
		log.Error().Err(err).Str("vendor_id", vendorID.String()).Msg("failed to persist risk score")
	}

	return &VendorRiskScoreResponse{
		VendorID:   vendorID,
		VendorName: vendor.VendorName,
		RiskScore:  score,
		RiskLevel:  level,
		Parameters: *params,
		Weights:    s.weights,
	}, nil
}


// CalculateRiskScore calculates the weighted risk score from parameters (Req 18.4).
// Each parameter is 0-100, weights are percentages summing to ~100.
// Returns a score from 0 to 100.
func (s *service) CalculateRiskScore(params *RiskParams, weights RiskWeights) int {
	paramValues := []float64{
		params.LegalDocsComplete,
		params.TaxCompliance,
		params.FinancialStability,
		params.TechnicalCapability,
		params.DeliveryPerformance,
		params.QualityPerformance,
		params.ClaimHistory,
		params.DocumentExpiry,
		params.ConcentrationRisk,
	}
	weightValues := []float64{
		weights.LegalCompleteness,
		weights.TaxCompliance,
		weights.FinancialStability,
		weights.TechnicalCapability,
		weights.DeliveryPerformance,
		weights.QualityPerformance,
		weights.ClaimHistory,
		weights.DocumentExpiry,
		weights.ConcentrationRisk,
	}

	totalWeight := 0.0
	weightedSum := 0.0
	for i, val := range paramValues {
		weightedSum += val * weightValues[i]
		totalWeight += weightValues[i]
	}

	if totalWeight == 0 {
		return 0
	}

	score := weightedSum / totalWeight
	// Clamp to 0-100
	if score < 0 {
		score = 0
	}
	if score > 100 {
		score = 100
	}
	return int(score)
}

// ClassifyRiskLevel classifies a risk score into a risk level (Req 18.5).
// Low: 75-100, Medium: 50-74, High: 25-49, Restricted: 0-24
func (s *service) ClassifyRiskLevel(score int) string {
	switch {
	case score >= 75:
		return RiskLevelLow
	case score >= 50:
		return RiskLevelMedium
	case score >= 25:
		return RiskLevelHigh
	default:
		return RiskLevelRestricted
	}
}


// DetectFraudPatterns runs all 10 fraud detection rules (Req 18.1, 25.8).
// Designed to be called by asynq background worker on schedule.
func (s *service) DetectFraudPatterns(ctx context.Context) error {
	log.Info().Msg("starting fraud pattern detection")

	var totalFlags int

	// Rule 1: Vendor winning ≥3 awards on same project within 12 months
	if n, err := s.detectMultipleAwards(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting multiple awards")
	} else {
		totalFlags += n
	}

	// Rule 2: Single vendor >30% of total procurement value on project
	if n, err := s.detectConcentrationRisk(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting concentration risk")
	} else {
		totalFlags += n
	}

	// Rule 3: Bid prices from ≥3 vendors varying <2%
	if n, err := s.detectBidCollusion(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting bid collusion")
	} else {
		totalFlags += n
	}

	// Rule 4: Same bank account among different vendors
	if n, err := s.detectSharedBankAccounts(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting shared bank accounts")
	} else {
		totalFlags += n
	}

	// Rule 5: Same phone/email among different vendors
	if n, err := s.detectSharedContacts(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting shared contacts")
	} else {
		totalFlags += n
	}

	// Rule 6: Vendor registered within 7 days before bid deadline
	if n, err := s.detectLateRegistration(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting late registration")
	} else {
		totalFlags += n
	}


	// Rule 7: Winning price within 5% below approval threshold
	if n, err := s.detectThresholdManipulation(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting threshold manipulation")
	} else {
		totalFlags += n
	}

	// Rule 8: Combined PR/PO value exceeding threshold within 30 days (split order)
	if n, err := s.detectSplitOrders(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting split orders")
	} else {
		totalFlags += n
	}

	// Rule 9: Vendor receiving ≥3 direct appointments within 12 months
	if n, err := s.detectFrequentDirectAppoint(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting frequent direct appointments")
	} else {
		totalFlags += n
	}

	// Rule 10: Scope revision after bid deadline without retender
	if n, err := s.detectPostDeadlineScope(ctx); err != nil {
		log.Error().Err(err).Msg("failed detecting post-deadline scope changes")
	} else {
		totalFlags += n
	}

	log.Info().Int("total_new_flags", totalFlags).Msg("fraud pattern detection completed")
	return nil
}


// --- Private detection helpers ---

func (s *service) detectMultipleAwards(ctx context.Context) (int, error) {
	results, err := s.repo.DetectMultipleAwards(ctx, DefaultAwardMonths)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagMultipleAwards,
			Severity:    "high",
			ObjectType:  "project",
			ObjectID:    r.ProjectID,
			VendorID:    r.VendorID,
			Description: fmt.Sprintf("Vendor won %d awards on same project within 12 months", r.AwardCount),
			Evidence: map[string]interface{}{
				"vendor_id":   r.VendorID.String(),
				"project_id":  r.ProjectID.String(),
				"award_count": r.AwardCount,
				"period":      "12_months",
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create multiple awards flag")
			continue
		}
		count++
	}
	return count, nil
}

func (s *service) detectConcentrationRisk(ctx context.Context) (int, error) {
	results, err := s.repo.DetectConcentrationRisk(ctx, DefaultConcentrationPct)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagConcentrationRisk,
			Severity:    "medium",
			ObjectType:  "project",
			ObjectID:    r.ProjectID,
			VendorID:    r.VendorID,
			Description: fmt.Sprintf("Vendor has %.1f%% of total procurement value on project", r.Percentage),
			Evidence: map[string]interface{}{
				"vendor_id":  r.VendorID.String(),
				"project_id": r.ProjectID.String(),
				"percentage": r.Percentage,
				"threshold":  DefaultConcentrationPct,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create concentration risk flag")
			continue
		}
		count++
	}
	return count, nil
}


func (s *service) detectBidCollusion(ctx context.Context) (int, error) {
	results, err := s.repo.DetectBidPriceCollusion(ctx, DefaultBidVariancePct)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		vendorID := uuid.Nil
		if len(r.VendorIDs) > 0 {
			vendorID = r.VendorIDs[0]
		}
		vendorStrs := make([]string, len(r.VendorIDs))
		for i, v := range r.VendorIDs {
			vendorStrs[i] = v.String()
		}
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagBidPriceCollusion,
			Severity:    "critical",
			ObjectType:  "rfq",
			ObjectID:    r.RfqID,
			VendorID:    vendorID,
			Description: fmt.Sprintf("Bid prices from %d vendors vary less than %.1f%%", len(r.VendorIDs), r.MaxVariance),
			Evidence: map[string]interface{}{
				"rfq_id":       r.RfqID.String(),
				"vendor_ids":   vendorStrs,
				"max_variance": r.MaxVariance,
				"threshold":    DefaultBidVariancePct,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create bid collusion flag")
			continue
		}
		count++
	}
	return count, nil
}

func (s *service) detectSharedBankAccounts(ctx context.Context) (int, error) {
	results, err := s.repo.DetectSharedBankAccounts(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		objectID := uuid.Nil
		if len(r.VendorIDs) > 0 {
			objectID = r.VendorIDs[0]
		}
		vendorStrs := make([]string, len(r.VendorIDs))
		for i, v := range r.VendorIDs {
			vendorStrs[i] = v.String()
		}
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagSharedBankAccount,
			Severity:    "critical",
			ObjectType:  "vendor",
			ObjectID:    objectID,
			VendorID:    objectID,
			Description: fmt.Sprintf("%d vendors share the same bank account", len(r.VendorIDs)),
			Evidence: map[string]interface{}{
				"vendor_ids": vendorStrs,
				"info_type":  r.InfoType,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create shared bank account flag")
			continue
		}
		count++
	}
	return count, nil
}


func (s *service) detectSharedContacts(ctx context.Context) (int, error) {
	results, err := s.repo.DetectSharedContactInfo(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		objectID := uuid.Nil
		if len(r.VendorIDs) > 0 {
			objectID = r.VendorIDs[0]
		}
		vendorStrs := make([]string, len(r.VendorIDs))
		for i, v := range r.VendorIDs {
			vendorStrs[i] = v.String()
		}
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagSharedContactInfo,
			Severity:    "high",
			ObjectType:  "vendor",
			ObjectID:    objectID,
			VendorID:    objectID,
			Description: fmt.Sprintf("%d vendors share the same %s", len(r.VendorIDs), r.InfoType),
			Evidence: map[string]interface{}{
				"vendor_ids": vendorStrs,
				"info_type":  r.InfoType,
				"info_value": r.InfoValue,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create shared contact flag")
			continue
		}
		count++
	}
	return count, nil
}

func (s *service) detectLateRegistration(ctx context.Context) (int, error) {
	results, err := s.repo.DetectLateRegistration(ctx, DefaultLateRegDays)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagLateRegistration,
			Severity:    "medium",
			ObjectType:  "rfq",
			ObjectID:    r.RfqID,
			VendorID:    r.VendorID,
			Description: fmt.Sprintf("Vendor registered %d days before bid deadline", r.DaysBefore),
			Evidence: map[string]interface{}{
				"vendor_id":   r.VendorID.String(),
				"rfq_id":      r.RfqID.String(),
				"reg_date":    r.RegDate.Format(time.RFC3339),
				"deadline":    r.Deadline.Format(time.RFC3339),
				"days_before": r.DaysBefore,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create late registration flag")
			continue
		}
		count++
	}
	return count, nil
}


func (s *service) detectThresholdManipulation(ctx context.Context) (int, error) {
	results, err := s.repo.DetectThresholdManipulation(ctx, DefaultThresholdPct)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagThresholdManipulation,
			Severity:    "high",
			ObjectType:  r.ObjectType,
			ObjectID:    r.ObjectID,
			VendorID:    r.VendorID,
			Description: fmt.Sprintf("Winning price %.2f is %.1f%% below approval threshold %.2f", r.Price, r.Percentage, r.Threshold),
			Evidence: map[string]interface{}{
				"vendor_id":  r.VendorID.String(),
				"object_id":  r.ObjectID.String(),
				"price":      r.Price,
				"threshold":  r.Threshold,
				"percentage": r.Percentage,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create threshold manipulation flag")
			continue
		}
		count++
	}
	return count, nil
}

func (s *service) detectSplitOrders(ctx context.Context) (int, error) {
	results, err := s.repo.DetectSplitOrders(ctx, DefaultSplitOrderDays)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagSplitOrder,
			Severity:    "high",
			ObjectType:  "purchase_order",
			ObjectID:    r.ProjectID,
			VendorID:    r.VendorID,
			Description: fmt.Sprintf("Split order pattern: %d orders totaling %.2f within %d days", r.OrderCount, r.TotalValue, r.WindowDays),
			Evidence: map[string]interface{}{
				"requester_id": r.RequesterID.String(),
				"vendor_id":    r.VendorID.String(),
				"project_id":   r.ProjectID.String(),
				"cost_code":    r.CostCode,
				"total_value":  r.TotalValue,
				"order_count":  r.OrderCount,
				"window_days":  r.WindowDays,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create split order flag")
			continue
		}
		count++
	}
	return count, nil
}


func (s *service) detectFrequentDirectAppoint(ctx context.Context) (int, error) {
	results, err := s.repo.DetectFrequentDirectAppoint(ctx, DefaultDirectAppointMonths, DefaultDirectAppointMin)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagFrequentDirectAppoint,
			Severity:    "high",
			ObjectType:  "vendor",
			ObjectID:    r.VendorID,
			VendorID:    r.VendorID,
			Description: fmt.Sprintf("Vendor received %d direct appointments within %d months", r.AppointCount, r.PeriodMonths),
			Evidence: map[string]interface{}{
				"vendor_id":     r.VendorID.String(),
				"appoint_count": r.AppointCount,
				"period_months": r.PeriodMonths,
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create frequent direct appointment flag")
			continue
		}
		count++
	}
	return count, nil
}

func (s *service) detectPostDeadlineScope(ctx context.Context) (int, error) {
	results, err := s.repo.DetectPostDeadlineScopeChange(ctx)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, r := range results {
		_, err := s.repo.CreateFraudFlag(ctx, CreateFlagParams{
			FlagType:    FlagPostDeadlineScope,
			Severity:    "high",
			ObjectType:  "rfq",
			ObjectID:    r.RfqID,
			VendorID:    r.VendorID,
			Description: "Scope revision issued after bid deadline without retender",
			Evidence: map[string]interface{}{
				"rfq_id":      r.RfqID.String(),
				"vendor_id":   r.VendorID.String(),
				"change_date": r.ChangeDate.Format(time.RFC3339),
				"deadline":    r.Deadline.Format(time.RFC3339),
			},
		})
		if err != nil {
			log.Error().Err(err).Msg("failed to create post-deadline scope flag")
			continue
		}
		count++
	}
	return count, nil
}


// --- Conversion Helpers ---

func toFlagResponse(f db.FraudFlag) FraudFlagResponse {
	resp := FraudFlagResponse{
		ID:          f.ID,
		FlagType:    f.FlagType,
		Severity:    f.Severity,
		ObjectType:  f.ObjectType,
		ObjectID:    f.ObjectID,
		Description: f.Description,
		Status:      f.Status,
		DetectedAt:  f.DetectedAt,
	}

	if f.VendorID.Valid {
		id := uuid.UUID(f.VendorID.Bytes)
		resp.VendorID = &id
	}

	if f.ResolvedAt.Valid {
		resp.ResolvedAt = &f.ResolvedAt.Time
	}

	if f.ResolvedBy.Valid {
		id := uuid.UUID(f.ResolvedBy.Bytes)
		resp.ResolvedBy = &id
	}

	// Parse evidence JSON
	if f.Evidence != nil {
		var evidence map[string]interface{}
		if err := json.Unmarshal(f.Evidence, &evidence); err == nil {
			resp.Evidence = evidence
		}
	}

	return resp
}
