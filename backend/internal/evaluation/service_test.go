package evaluation

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepository struct {
	rfq                    db.Rfq
	rfqErr                 error
	bids                   map[uuid.UUID]db.Bid
	vendors                map[uuid.UUID]db.Vendor
	evaluations            map[uuid.UUID]db.Evaluation
	evalScores             map[uuid.UUID][]db.EvalScore
	technicalComplete      bool
	technicalCompleteErr   error
	createdEvaluation      db.Evaluation
	submittedEvaluationIDs []uuid.UUID
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		bids:        make(map[uuid.UUID]db.Bid),
		vendors:     make(map[uuid.UUID]db.Vendor),
		evaluations: make(map[uuid.UUID]db.Evaluation),
		evalScores:  make(map[uuid.UUID][]db.EvalScore),
	}
}

func (m *mockRepository) GetRFQByID(_ context.Context, id uuid.UUID) (db.Rfq, error) {
	if m.rfqErr != nil {
		return db.Rfq{}, m.rfqErr
	}
	return m.rfq, nil
}

func (m *mockRepository) GetBidByID(_ context.Context, id uuid.UUID) (db.Bid, error) {
	bid, ok := m.bids[id]
	if !ok {
		return db.Bid{}, pgxErrNoRows
	}
	return bid, nil
}

func (m *mockRepository) GetVendorByID(_ context.Context, id uuid.UUID) (db.Vendor, error) {
	vendor, ok := m.vendors[id]
	if !ok {
		return db.Vendor{}, pgxErrNoRows
	}
	return vendor, nil
}

func (m *mockRepository) GetOrCreateEvaluation(_ context.Context, rfqID, bidID, evaluatorID uuid.UUID, evalType string) (db.Evaluation, error) {
	// Check if already exists
	for _, eval := range m.evaluations {
		if eval.RfqID == rfqID && eval.BidID == bidID && eval.EvaluatorID == evaluatorID && eval.EvalType == evalType {
			return eval, nil
		}
	}
	// Create new
	eval := db.Evaluation{
		ID:          uuid.New(),
		RfqID:       rfqID,
		BidID:       bidID,
		EvaluatorID: evaluatorID,
		EvalType:    evalType,
		Status:      "in_progress",
		CreatedAt:   time.Now(),
	}
	m.evaluations[eval.ID] = eval
	m.createdEvaluation = eval
	return eval, nil
}

func (m *mockRepository) SubmitEvaluation(_ context.Context, id uuid.UUID) error {
	if eval, ok := m.evaluations[id]; ok {
		eval.Status = "submitted"
		m.evaluations[id] = eval
	}
	m.submittedEvaluationIDs = append(m.submittedEvaluationIDs, id)
	return nil
}

func (m *mockRepository) ListSubmittedEvaluationsByRFQ(_ context.Context, rfqID uuid.UUID) ([]db.Evaluation, error) {
	var result []db.Evaluation
	for _, eval := range m.evaluations {
		if eval.RfqID == rfqID && eval.Status == "submitted" {
			result = append(result, eval)
		}
	}
	return result, nil
}

func (m *mockRepository) CreateEvalScore(_ context.Context, evaluationID uuid.UUID, parameter string, score int32, remarks string) (db.EvalScore, error) {
	es := db.EvalScore{
		ID:           uuid.New(),
		EvaluationID: evaluationID,
		Parameter:    parameter,
		Score:        score,
	}
	if remarks != "" {
		es.Remarks = pgtype.Text{String: remarks, Valid: true}
	}
	m.evalScores[evaluationID] = append(m.evalScores[evaluationID], es)
	return es, nil
}

func (m *mockRepository) ListEvalScores(_ context.Context, evaluationID uuid.UUID) ([]db.EvalScore, error) {
	return m.evalScores[evaluationID], nil
}

func (m *mockRepository) DeleteEvalScoresByEvaluation(_ context.Context, evaluationID uuid.UUID) error {
	m.evalScores[evaluationID] = nil
	return nil
}

func (m *mockRepository) IsTechnicalEvaluationComplete(_ context.Context, rfqID uuid.UUID) (bool, error) {
	if m.technicalCompleteErr != nil {
		return false, m.technicalCompleteErr
	}
	return m.technicalComplete, nil
}

// pgxErrNoRows simulates pgx.ErrNoRows for testing
var pgxErrNoRows = pgxNoRowsError{}

type pgxNoRowsError struct{}

func (e pgxNoRowsError) Error() string { return "no rows in result set" }

// --- Tests ---

func TestSubmitTechnicalEvaluation_Success(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{
		ID:              rfqID,
		TechnicalWeight: 60,
		CommercialWeight: 40,
	}
	repo.bids[bidID] = db.Bid{
		ID:       bidID,
		RfqID:    rfqID,
		VendorID: vendorID,
	}

	svc := NewService(repo)

	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: makeTechnicalScores(80),
	}

	result, err := svc.SubmitTechnicalEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.EvalType != "technical" {
		t.Errorf("expected eval_type 'technical', got %q", result.EvalType)
	}
	if result.Status != "submitted" {
		t.Errorf("expected status 'submitted', got %q", result.Status)
	}
	if len(result.Scores) != 12 {
		t.Errorf("expected 12 scores, got %d", len(result.Scores))
	}
}

func TestSubmitTechnicalEvaluation_IncompleteParameters(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID}

	svc := NewService(repo)

	// Only 11 scores (missing one)
	scores := makeTechnicalScores(80)
	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: scores[:11],
	}

	_, err := svc.SubmitTechnicalEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err == nil {
		t.Fatal("expected error for incomplete parameters")
	}
	if err != ErrIncompleteParameters {
		t.Errorf("expected ErrIncompleteParameters, got: %v", err)
	}
}

func TestSubmitTechnicalEvaluation_ScoreOutOfRange(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID}

	svc := NewService(repo)

	scores := makeTechnicalScores(80)
	scores[0].Score = 101 // Out of range

	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: scores,
	}

	_, err := svc.SubmitTechnicalEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err == nil {
		t.Fatal("expected error for score out of range")
	}
	if err != ErrScoreOutOfRange {
		t.Errorf("expected ErrScoreOutOfRange, got: %v", err)
	}
}

func TestSubmitCommercialEvaluation_TechnicalNotComplete(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID}
	repo.technicalComplete = false // Technical NOT complete

	svc := NewService(repo)

	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: makeCommercialScores(75),
	}

	_, err := svc.SubmitCommercialEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err == nil {
		t.Fatal("expected error for technical not complete")
	}
	if err != ErrTechnicalNotComplete {
		t.Errorf("expected ErrTechnicalNotComplete, got: %v", err)
	}
}

func TestSubmitCommercialEvaluation_Success(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{
		ID:              rfqID,
		TechnicalWeight: 60,
		CommercialWeight: 40,
	}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID}
	repo.technicalComplete = true // Technical IS complete

	svc := NewService(repo)

	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: makeCommercialScores(75),
	}

	result, err := svc.SubmitCommercialEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.EvalType != "commercial" {
		t.Errorf("expected eval_type 'commercial', got %q", result.EvalType)
	}
	if result.Status != "submitted" {
		t.Errorf("expected status 'submitted', got %q", result.Status)
	}
}

func TestSubmitTechnicalEvaluation_InvalidParameter(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID}

	svc := NewService(repo)

	scores := makeTechnicalScores(80)
	scores[0].Parameter = "invalid_parameter" // Invalid parameter name

	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: scores,
	}

	_, err := svc.SubmitTechnicalEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err == nil {
		t.Fatal("expected error for invalid parameter")
	}
}

func TestSubmitTechnicalEvaluation_DuplicateParameter(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: rfqID, VendorID: vendorID}

	svc := NewService(repo)

	scores := makeTechnicalScores(80)
	scores[1].Parameter = scores[0].Parameter // Duplicate

	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: scores,
	}

	_, err := svc.SubmitTechnicalEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err == nil {
		t.Fatal("expected error for duplicate parameter")
	}
}

func TestSubmitTechnicalEvaluation_BidNotBelongToRFQ(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	otherRfqID := uuid.New()
	bidID := uuid.New()
	evaluatorID := uuid.New()
	vendorID := uuid.New()

	repo.rfq = db.Rfq{ID: rfqID}
	repo.bids[bidID] = db.Bid{ID: bidID, RfqID: otherRfqID, VendorID: vendorID} // Different RFQ

	svc := NewService(repo)

	input := SubmitEvaluationInput{
		BidID:  bidID.String(),
		Scores: makeTechnicalScores(80),
	}

	_, err := svc.SubmitTechnicalEvaluation(context.Background(), rfqID, evaluatorID, input)
	if err == nil {
		t.Fatal("expected error for bid not belonging to RFQ")
	}
	if err != ErrBidNotFound {
		t.Errorf("expected ErrBidNotFound, got: %v", err)
	}
}

func TestGetRanking_Success(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()
	bidID1 := uuid.New()
	bidID2 := uuid.New()
	vendorID1 := uuid.New()
	vendorID2 := uuid.New()
	evaluatorID := uuid.New()

	repo.rfq = db.Rfq{
		ID:              rfqID,
		TechnicalWeight: 60,
		CommercialWeight: 40,
	}
	repo.bids[bidID1] = db.Bid{ID: bidID1, RfqID: rfqID, VendorID: vendorID1}
	repo.bids[bidID2] = db.Bid{ID: bidID2, RfqID: rfqID, VendorID: vendorID2}
	repo.vendors[vendorID1] = db.Vendor{ID: vendorID1, VendorName: "Vendor A"}
	repo.vendors[vendorID2] = db.Vendor{ID: vendorID2, VendorName: "Vendor B"}

	// Create submitted evaluations with scores
	evalID1Tech := uuid.New()
	evalID1Comm := uuid.New()
	evalID2Tech := uuid.New()
	evalID2Comm := uuid.New()

	repo.evaluations[evalID1Tech] = db.Evaluation{ID: evalID1Tech, RfqID: rfqID, BidID: bidID1, EvaluatorID: evaluatorID, EvalType: "technical", Status: "submitted"}
	repo.evaluations[evalID1Comm] = db.Evaluation{ID: evalID1Comm, RfqID: rfqID, BidID: bidID1, EvaluatorID: evaluatorID, EvalType: "commercial", Status: "submitted"}
	repo.evaluations[evalID2Tech] = db.Evaluation{ID: evalID2Tech, RfqID: rfqID, BidID: bidID2, EvaluatorID: evaluatorID, EvalType: "technical", Status: "submitted"}
	repo.evaluations[evalID2Comm] = db.Evaluation{ID: evalID2Comm, RfqID: rfqID, BidID: bidID2, EvaluatorID: evaluatorID, EvalType: "commercial", Status: "submitted"}

	// Vendor A: technical avg = 90, commercial avg = 80
	// Final = (90*60 + 80*40) / 100 = (5400 + 3200) / 100 = 86
	for _, param := range TechnicalParameters {
		repo.evalScores[evalID1Tech] = append(repo.evalScores[evalID1Tech], db.EvalScore{Parameter: param, Score: 90})
	}
	for _, param := range CommercialParameters {
		repo.evalScores[evalID1Comm] = append(repo.evalScores[evalID1Comm], db.EvalScore{Parameter: param, Score: 80})
	}

	// Vendor B: technical avg = 70, commercial avg = 95
	// Final = (70*60 + 95*40) / 100 = (4200 + 3800) / 100 = 80
	for _, param := range TechnicalParameters {
		repo.evalScores[evalID2Tech] = append(repo.evalScores[evalID2Tech], db.EvalScore{Parameter: param, Score: 70})
	}
	for _, param := range CommercialParameters {
		repo.evalScores[evalID2Comm] = append(repo.evalScores[evalID2Comm], db.EvalScore{Parameter: param, Score: 95})
	}

	svc := NewService(repo)

	ranking, err := svc.GetRanking(context.Background(), rfqID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(ranking.Rankings) != 2 {
		t.Fatalf("expected 2 rankings, got %d", len(ranking.Rankings))
	}

	// Vendor A should be ranked first (86 > 80)
	if ranking.Rankings[0].FinalScore != 86.0 {
		t.Errorf("expected first rank final score 86.0, got %v", ranking.Rankings[0].FinalScore)
	}
	if ranking.Rankings[0].Rank != 1 {
		t.Errorf("expected rank 1, got %d", ranking.Rankings[0].Rank)
	}
	if ranking.Rankings[1].FinalScore != 80.0 {
		t.Errorf("expected second rank final score 80.0, got %v", ranking.Rankings[1].FinalScore)
	}
	if ranking.Rankings[1].Rank != 2 {
		t.Errorf("expected rank 2, got %d", ranking.Rankings[1].Rank)
	}
}

func TestGetRanking_NoEvaluations(t *testing.T) {
	repo := newMockRepo()
	rfqID := uuid.New()

	repo.rfq = db.Rfq{
		ID:              rfqID,
		TechnicalWeight: 60,
		CommercialWeight: 40,
	}

	svc := NewService(repo)

	_, err := svc.GetRanking(context.Background(), rfqID)
	if err == nil {
		t.Fatal("expected error for no evaluations")
	}
	if err != ErrNoEvaluationsFound {
		t.Errorf("expected ErrNoEvaluationsFound, got: %v", err)
	}
}

func TestRoundTo2(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
	}{
		{86.666, 86.67},
		{80.0, 80.0},
		{75.555, 75.56},
		{0.0, 0.0},
		{100.0, 100.0},
		{50.125, 50.13},
	}

	for _, tt := range tests {
		result := roundTo2(tt.input)
		if result != tt.expected {
			t.Errorf("roundTo2(%v) = %v, want %v", tt.input, result, tt.expected)
		}
	}
}

func TestWeightedScoreCalculation(t *testing.T) {
	// Verify: final = (avg(technical) × Wt + avg(commercial) × Wc) / 100
	techAvg := 85.0
	commAvg := 75.0
	wt := 60.0
	wc := 40.0

	expected := (techAvg*wt + commAvg*wc) / 100 // (5100 + 3000) / 100 = 81.0
	result := roundTo2((techAvg*wt + commAvg*wc) / 100)

	if result != expected {
		t.Errorf("weighted score = %v, want %v", result, expected)
	}
}

// --- Helper Functions ---

func makeTechnicalScores(score int) []ScoreEntry {
	scores := make([]ScoreEntry, len(TechnicalParameters))
	for i, param := range TechnicalParameters {
		scores[i] = ScoreEntry{
			Parameter: param,
			Score:     score,
		}
	}
	return scores
}

func makeCommercialScores(score int) []ScoreEntry {
	scores := make([]ScoreEntry, len(CommercialParameters))
	for i, param := range CommercialParameters {
		scores[i] = ScoreEntry{
			Parameter: param,
			Score:     score,
		}
	}
	return scores
}
