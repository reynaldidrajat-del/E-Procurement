package evaluation

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog/log"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Errors
var (
	ErrRFQNotFound                = errors.New("RFQ not found")
	ErrBidNotFound                = errors.New("bid not found")
	ErrInvalidEvalType            = errors.New("invalid evaluation type")
	ErrIncompleteParameters       = errors.New("all 12 parameters must be scored")
	ErrScoreOutOfRange            = errors.New("score must be between 0 and 100")
	ErrTechnicalNotComplete       = errors.New("technical evaluation must be complete before commercial submission")
	ErrEvaluationAlreadySubmitted = errors.New("evaluation already submitted")
	ErrNoEvaluationsFound         = errors.New("no evaluations found for ranking")
)

// Technical evaluation parameters (12 parameters per Requirement 9.1)
var TechnicalParameters = []string{
	"compliance_to_specification",
	"experience",
	"method_statement",
	"manpower",
	"equipment",
	"delivery_capability",
	"hse_compliance",
	"warranty",
	"quality_assurance",
	"after_sales_service",
	"document_completeness",
	"deviation",
}

// Commercial evaluation parameters (12 parameters per Requirement 9.2)
var CommercialParameters = []string{
	"total_price",
	"unit_price",
	"discount",
	"tax",
	"payment_terms",
	"delivery_cost",
	"lead_time",
	"retention",
	"warranty_value",
	"commercial_deviation",
	"risk_allowance",
	"price_validity",
}

const RequiredParameterCount = 12

// --- Input Types ---

type ScoreEntry struct {
	Parameter string `json:"parameter" validate:"required"`
	Score     int    `json:"score" validate:"min=0,max=100"`
	Remarks   string `json:"remarks,omitempty"`
}

type SubmitEvaluationInput struct {
	BidID  string       `json:"bid_id" validate:"required,uuid"`
	Scores []ScoreEntry `json:"scores" validate:"required,min=12,max=12,dive"`
}

// --- Response Types ---

type EvaluationResponse struct {
	ID          uuid.UUID      `json:"id"`
	RfqID       uuid.UUID      `json:"rfq_id"`
	BidID       uuid.UUID      `json:"bid_id"`
	EvaluatorID uuid.UUID      `json:"evaluator_id"`
	EvalType    string         `json:"eval_type"`
	Status      string         `json:"status"`
	Scores      []ScoreDetail  `json:"scores"`
	SubmittedAt *string        `json:"submitted_at,omitempty"`
	CreatedAt   string         `json:"created_at"`
}

type ScoreDetail struct {
	Parameter string  `json:"parameter"`
	Score     int     `json:"score"`
	Remarks   *string `json:"remarks,omitempty"`
}

type VendorRanking struct {
	Rank              int       `json:"rank"`
	VendorID          uuid.UUID `json:"vendor_id"`
	VendorName        string    `json:"vendor_name"`
	BidID             uuid.UUID `json:"bid_id"`
	TechnicalAvg      float64   `json:"technical_avg"`
	CommercialAvg     float64   `json:"commercial_avg"`
	WeightedTechnical float64   `json:"weighted_technical"`
	WeightedCommercial float64  `json:"weighted_commercial"`
	FinalScore        float64   `json:"final_score"`
}

type RankingResponse struct {
	RfqID            uuid.UUID       `json:"rfq_id"`
	TechnicalWeight  int             `json:"technical_weight"`
	CommercialWeight int             `json:"commercial_weight"`
	Rankings         []VendorRanking `json:"rankings"`
}

type ComparativeVendor struct {
	VendorID           uuid.UUID          `json:"vendor_id"`
	VendorName         string             `json:"vendor_name"`
	BidID              uuid.UUID          `json:"bid_id"`
	TechnicalScores    map[string]float64 `json:"technical_scores"`
	CommercialScores   map[string]float64 `json:"commercial_scores"`
	TechnicalAvg       float64            `json:"technical_avg"`
	CommercialAvg      float64            `json:"commercial_avg"`
	WeightedTechnical  float64            `json:"weighted_technical"`
	WeightedCommercial float64            `json:"weighted_commercial"`
	FinalScore         float64            `json:"final_score"`
	Rank               int                `json:"rank"`
}

type ComparativeResponse struct {
	RfqID            uuid.UUID           `json:"rfq_id"`
	TechnicalWeight  int                 `json:"technical_weight"`
	CommercialWeight int                 `json:"commercial_weight"`
	Vendors          []ComparativeVendor `json:"vendors"`
}

// --- Service Interface ---

type Service interface {
	SubmitTechnicalEvaluation(ctx context.Context, rfqID, evaluatorID uuid.UUID, input SubmitEvaluationInput) (*EvaluationResponse, error)
	SubmitCommercialEvaluation(ctx context.Context, rfqID, evaluatorID uuid.UUID, input SubmitEvaluationInput) (*EvaluationResponse, error)
	GetRanking(ctx context.Context, rfqID uuid.UUID) (*RankingResponse, error)
	GetComparativeStatement(ctx context.Context, rfqID uuid.UUID) (*ComparativeResponse, error)
}

// --- Service Implementation ---

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

// SubmitTechnicalEvaluation submits technical scores for a bid (Req 9.1, 9.9).
func (s *service) SubmitTechnicalEvaluation(ctx context.Context, rfqID, evaluatorID uuid.UUID, input SubmitEvaluationInput) (*EvaluationResponse, error) {
	return s.submitEvaluation(ctx, rfqID, evaluatorID, input, "technical", TechnicalParameters)
}

// SubmitCommercialEvaluation submits commercial scores for a bid (Req 9.2, 9.4, 9.9).
func (s *service) SubmitCommercialEvaluation(ctx context.Context, rfqID, evaluatorID uuid.UUID, input SubmitEvaluationInput) (*EvaluationResponse, error) {
	// Two-envelope enforcement (Req 9.4): technical must be complete before commercial
	technicalComplete, err := s.repo.IsTechnicalEvaluationComplete(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("checking technical completion: %w", err)
	}
	if !technicalComplete {
		return nil, ErrTechnicalNotComplete
	}

	return s.submitEvaluation(ctx, rfqID, evaluatorID, input, "commercial", CommercialParameters)
}

// submitEvaluation is the shared logic for submitting technical or commercial evaluations.
func (s *service) submitEvaluation(ctx context.Context, rfqID, evaluatorID uuid.UUID, input SubmitEvaluationInput, evalType string, validParams []string) (*EvaluationResponse, error) {
	// Validate RFQ exists
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}
	_ = rfq

	// Validate bid exists and belongs to this RFQ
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
	if bid.RfqID != rfqID {
		return nil, ErrBidNotFound
	}

	// Validate all 12 parameters are present (Req 9.9)
	if len(input.Scores) != RequiredParameterCount {
		return nil, ErrIncompleteParameters
	}

	// Validate parameter names and scores
	paramSet := make(map[string]bool)
	for _, p := range validParams {
		paramSet[p] = true
	}

	scoredParams := make(map[string]bool)
	for _, score := range input.Scores {
		if !paramSet[score.Parameter] {
			return nil, fmt.Errorf("invalid parameter: %s", score.Parameter)
		}
		if score.Score < 0 || score.Score > 100 {
			return nil, ErrScoreOutOfRange
		}
		if scoredParams[score.Parameter] {
			return nil, fmt.Errorf("duplicate parameter: %s", score.Parameter)
		}
		scoredParams[score.Parameter] = true
	}

	// Ensure all required parameters are scored
	for _, p := range validParams {
		if !scoredParams[p] {
			return nil, fmt.Errorf("%w: missing parameter %s", ErrIncompleteParameters, p)
		}
	}

	// Create or get existing evaluation record
	evaluation, err := s.repo.GetOrCreateEvaluation(ctx, rfqID, bidID, evaluatorID, evalType)
	if err != nil {
		return nil, fmt.Errorf("creating evaluation: %w", err)
	}

	// Check if already submitted
	if evaluation.Status == "submitted" {
		return nil, ErrEvaluationAlreadySubmitted
	}

	// Delete existing scores and insert new ones
	err = s.repo.DeleteEvalScoresByEvaluation(ctx, evaluation.ID)
	if err != nil {
		return nil, fmt.Errorf("clearing existing scores: %w", err)
	}

	var scoreDetails []ScoreDetail
	for _, score := range input.Scores {
		_, err := s.repo.CreateEvalScore(ctx, evaluation.ID, score.Parameter, int32(score.Score), score.Remarks)
		if err != nil {
			return nil, fmt.Errorf("creating score for %s: %w", score.Parameter, err)
		}
		detail := ScoreDetail{
			Parameter: score.Parameter,
			Score:     score.Score,
		}
		if score.Remarks != "" {
			detail.Remarks = &score.Remarks
		}
		scoreDetails = append(scoreDetails, detail)
	}

	// Mark evaluation as submitted
	err = s.repo.SubmitEvaluation(ctx, evaluation.ID)
	if err != nil {
		return nil, fmt.Errorf("submitting evaluation: %w", err)
	}

	log.Info().
		Str("rfq_id", rfqID.String()).
		Str("bid_id", bidID.String()).
		Str("evaluator_id", evaluatorID.String()).
		Str("eval_type", evalType).
		Msg("evaluation submitted")

	resp := &EvaluationResponse{
		ID:          evaluation.ID,
		RfqID:       rfqID,
		BidID:       bidID,
		EvaluatorID: evaluatorID,
		EvalType:    evalType,
		Status:      "submitted",
		Scores:      scoreDetails,
		CreatedAt:   evaluation.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	return resp, nil
}

// GetRanking calculates and returns vendor ranking (Req 9.7).
// Formula: final = (avg(technical) × Wt + avg(commercial) × Wc) / 100
func (s *service) GetRanking(ctx context.Context, rfqID uuid.UUID) (*RankingResponse, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	rankings, err := s.calculateRankings(ctx, rfqID, rfq)
	if err != nil {
		return nil, err
	}

	if len(rankings) == 0 {
		return nil, ErrNoEvaluationsFound
	}

	return &RankingResponse{
		RfqID:            rfqID,
		TechnicalWeight:  int(rfq.TechnicalWeight),
		CommercialWeight: int(rfq.CommercialWeight),
		Rankings:         rankings,
	}, nil
}

// GetComparativeStatement generates a comparative statement (Req 9.8).
func (s *service) GetComparativeStatement(ctx context.Context, rfqID uuid.UUID) (*ComparativeResponse, error) {
	rfq, err := s.repo.GetRFQByID(ctx, rfqID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrRFQNotFound
		}
		return nil, fmt.Errorf("getting RFQ: %w", err)
	}

	// Get all submitted evaluations for this RFQ
	evaluations, err := s.repo.ListSubmittedEvaluationsByRFQ(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("listing evaluations: %w", err)
	}

	if len(evaluations) == 0 {
		return nil, ErrNoEvaluationsFound
	}

	// Group evaluations by bid
	type bidEvalData struct {
		bidID            uuid.UUID
		vendorID         uuid.UUID
		vendorName       string
		technicalScores  map[string][]int32 // parameter -> scores from multiple evaluators
		commercialScores map[string][]int32
	}

	bidMap := make(map[uuid.UUID]*bidEvalData)

	for _, eval := range evaluations {
		if _, exists := bidMap[eval.BidID]; !exists {
			bid, err := s.repo.GetBidByID(ctx, eval.BidID)
			if err != nil {
				continue
			}
			vendor, err := s.repo.GetVendorByID(ctx, bid.VendorID)
			if err != nil {
				continue
			}
			bidMap[eval.BidID] = &bidEvalData{
				bidID:            eval.BidID,
				vendorID:         bid.VendorID,
				vendorName:       vendor.VendorName,
				technicalScores:  make(map[string][]int32),
				commercialScores: make(map[string][]int32),
			}
		}

		scores, err := s.repo.ListEvalScores(ctx, eval.ID)
		if err != nil {
			continue
		}

		data := bidMap[eval.BidID]
		for _, score := range scores {
			if eval.EvalType == "technical" {
				data.technicalScores[score.Parameter] = append(data.technicalScores[score.Parameter], score.Score)
			} else {
				data.commercialScores[score.Parameter] = append(data.commercialScores[score.Parameter], score.Score)
			}
		}
	}

	// Calculate averages and final scores
	wt := float64(rfq.TechnicalWeight)
	wc := float64(rfq.CommercialWeight)

	var vendors []ComparativeVendor
	for _, data := range bidMap {
		techAvgScores := make(map[string]float64)
		commAvgScores := make(map[string]float64)

		var techTotal float64
		var techCount int
		for param, scores := range data.technicalScores {
			avg := averageScores(scores)
			techAvgScores[param] = avg
			techTotal += avg
			techCount++
		}

		var commTotal float64
		var commCount int
		for param, scores := range data.commercialScores {
			avg := averageScores(scores)
			commAvgScores[param] = avg
			commTotal += avg
			commCount++
		}

		techAvg := 0.0
		if techCount > 0 {
			techAvg = techTotal / float64(techCount)
		}
		commAvg := 0.0
		if commCount > 0 {
			commAvg = commTotal / float64(commCount)
		}

		weightedTech := techAvg * wt / 100
		weightedComm := commAvg * wc / 100
		finalScore := weightedTech + weightedComm

		vendors = append(vendors, ComparativeVendor{
			VendorID:           data.vendorID,
			VendorName:         data.vendorName,
			BidID:              data.bidID,
			TechnicalScores:    techAvgScores,
			CommercialScores:   commAvgScores,
			TechnicalAvg:       roundTo2(techAvg),
			CommercialAvg:      roundTo2(commAvg),
			WeightedTechnical:  roundTo2(weightedTech),
			WeightedCommercial: roundTo2(weightedComm),
			FinalScore:         roundTo2(finalScore),
		})
	}

	// Sort by final score descending
	sort.Slice(vendors, func(i, j int) bool {
		return vendors[i].FinalScore > vendors[j].FinalScore
	})

	// Assign ranks
	for i := range vendors {
		vendors[i].Rank = i + 1
	}

	return &ComparativeResponse{
		RfqID:            rfqID,
		TechnicalWeight:  int(rfq.TechnicalWeight),
		CommercialWeight: int(rfq.CommercialWeight),
		Vendors:          vendors,
	}, nil
}

// calculateRankings computes vendor rankings from evaluations.
func (s *service) calculateRankings(ctx context.Context, rfqID uuid.UUID, rfq db.Rfq) ([]VendorRanking, error) {
	evaluations, err := s.repo.ListSubmittedEvaluationsByRFQ(ctx, rfqID)
	if err != nil {
		return nil, fmt.Errorf("listing evaluations: %w", err)
	}

	// Group scores by bid
	type bidScores struct {
		bidID      uuid.UUID
		vendorID   uuid.UUID
		vendorName string
		techScores []int32
		commScores []int32
	}

	bidMap := make(map[uuid.UUID]*bidScores)

	for _, eval := range evaluations {
		if _, exists := bidMap[eval.BidID]; !exists {
			bid, err := s.repo.GetBidByID(ctx, eval.BidID)
			if err != nil {
				continue
			}
			vendor, err := s.repo.GetVendorByID(ctx, bid.VendorID)
			if err != nil {
				continue
			}
			bidMap[eval.BidID] = &bidScores{
				bidID:      eval.BidID,
				vendorID:   bid.VendorID,
				vendorName: vendor.VendorName,
			}
		}

		scores, err := s.repo.ListEvalScores(ctx, eval.ID)
		if err != nil {
			continue
		}

		data := bidMap[eval.BidID]
		for _, score := range scores {
			if eval.EvalType == "technical" {
				data.techScores = append(data.techScores, score.Score)
			} else {
				data.commScores = append(data.commScores, score.Score)
			}
		}
	}

	wt := float64(rfq.TechnicalWeight)
	wc := float64(rfq.CommercialWeight)

	var rankings []VendorRanking
	for _, data := range bidMap {
		techAvg := averageInt32Scores(data.techScores)
		commAvg := averageInt32Scores(data.commScores)

		weightedTech := techAvg * wt / 100
		weightedComm := commAvg * wc / 100
		finalScore := weightedTech + weightedComm

		rankings = append(rankings, VendorRanking{
			VendorID:           data.vendorID,
			VendorName:         data.vendorName,
			BidID:              data.bidID,
			TechnicalAvg:       roundTo2(techAvg),
			CommercialAvg:      roundTo2(commAvg),
			WeightedTechnical:  roundTo2(weightedTech),
			WeightedCommercial: roundTo2(weightedComm),
			FinalScore:         roundTo2(finalScore),
		})
	}

	// Sort by final score descending (highest first)
	sort.Slice(rankings, func(i, j int) bool {
		return rankings[i].FinalScore > rankings[j].FinalScore
	})

	// Assign ranks
	for i := range rankings {
		rankings[i].Rank = i + 1
	}

	return rankings, nil
}

// --- Helper Functions ---

func averageScores(scores []int32) float64 {
	if len(scores) == 0 {
		return 0
	}
	var sum int32
	for _, s := range scores {
		sum += s
	}
	return float64(sum) / float64(len(scores))
}

func averageInt32Scores(scores []int32) float64 {
	if len(scores) == 0 {
		return 0
	}
	var sum int32
	for _, s := range scores {
		sum += s
	}
	return float64(sum) / float64(len(scores))
}

func roundTo2(f float64) float64 {
	return float64(int(f*100+0.5)) / 100
}
