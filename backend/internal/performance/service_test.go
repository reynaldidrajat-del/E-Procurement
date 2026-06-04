package performance

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// --- Mock Repository ---

type mockRepository struct {
	reviews            map[uuid.UUID]db.PerformanceReview
	vendors            map[uuid.UUID]db.Vendor
	cumulativeScores   map[uuid.UUID]float64
	submittedCounts    map[uuid.UUID]int64
	pendingCounts      map[uuid.UUID]int64
	mostRecentScores   map[uuid.UUID]float64
	mostRecentDates    map[uuid.UUID]string
	overdueReviews     []db.PerformanceReview
}

func newMockRepo() *mockRepository {
	return &mockRepository{
		reviews:          make(map[uuid.UUID]db.PerformanceReview),
		vendors:          make(map[uuid.UUID]db.Vendor),
		cumulativeScores: make(map[uuid.UUID]float64),
		submittedCounts:  make(map[uuid.UUID]int64),
		pendingCounts:    make(map[uuid.UUID]int64),
		mostRecentScores: make(map[uuid.UUID]float64),
		mostRecentDates:  make(map[uuid.UUID]string),
	}
}

func (m *mockRepository) CreatePerformanceReview(_ context.Context, arg CreateReviewParams) (db.PerformanceReview, error) {
	id := uuid.New()
	review := db.PerformanceReview{
		ID:                   id,
		VendorID:             arg.VendorID,
		PoID:                 arg.PoID,
		ContractID:           arg.ContractID,
		ReviewerID:           arg.ReviewerID,
		DeliveryTimeliness:   arg.DeliveryTimeliness,
		QualityCompliance:    arg.QualityCompliance,
		DocumentCompleteness: arg.DocumentCompleteness,
		Communication:        arg.Communication,
		HseCompliance:        arg.HseCompliance,
		ClaimDisputeHistory:  arg.ClaimDisputeHistory,
		OverallScore:         arg.OverallScore,
		Remarks:              arg.Remarks,
		Status:               arg.Status,
		TriggeredAt:          arg.TriggeredAt,
		SubmittedAt:          arg.SubmittedAt,
		CreatedAt:            time.Now(),
	}
	m.reviews[id] = review
	return review, nil
}

func (m *mockRepository) GetReviewByID(_ context.Context, id uuid.UUID) (db.PerformanceReview, error) {
	review, ok := m.reviews[id]
	if !ok {
		return db.PerformanceReview{}, pgx.ErrNoRows
	}
	return review, nil
}

func (m *mockRepository) ListReviewsByVendor(_ context.Context, vendorID uuid.UUID) ([]db.PerformanceReview, error) {
	var result []db.PerformanceReview
	for _, review := range m.reviews {
		if review.VendorID == vendorID {
			result = append(result, review)
		}
	}
	return result, nil
}

func (m *mockRepository) CountSubmittedReviews(_ context.Context, vendorID uuid.UUID) (int64, error) {
	if count, ok := m.submittedCounts[vendorID]; ok {
		return count, nil
	}
	// Count from reviews map
	var count int64
	for _, review := range m.reviews {
		if review.VendorID == vendorID && review.Status == StatusSubmitted {
			count++
		}
	}
	return count, nil
}

func (m *mockRepository) CountPendingReviews(_ context.Context, vendorID uuid.UUID) (int64, error) {
	if count, ok := m.pendingCounts[vendorID]; ok {
		return count, nil
	}
	return 0, nil
}

func (m *mockRepository) GetMostRecentReview(_ context.Context, vendorID uuid.UUID) (*float64, *string, error) {
	if score, ok := m.mostRecentScores[vendorID]; ok {
		date := m.mostRecentDates[vendorID]
		return &score, &date, nil
	}
	return nil, nil, pgx.ErrNoRows
}

func (m *mockRepository) CalculateCumulativeScore(_ context.Context, vendorID uuid.UUID) (float64, error) {
	if score, ok := m.cumulativeScores[vendorID]; ok {
		return score, nil
	}
	// Calculate from reviews
	var total float64
	var count int
	for _, review := range m.reviews {
		if review.VendorID == vendorID && review.Status == StatusSubmitted {
			total += numericToFloat64(review.OverallScore)
			count++
		}
	}
	if count == 0 {
		return 0, nil
	}
	return total / float64(count), nil
}

func (m *mockRepository) GetVendorByID(_ context.Context, id uuid.UUID) (db.Vendor, error) {
	vendor, ok := m.vendors[id]
	if !ok {
		return db.Vendor{}, pgx.ErrNoRows
	}
	return vendor, nil
}

func (m *mockRepository) UpdateVendorCumulativeScore(_ context.Context, vendorID uuid.UUID, score pgtype.Numeric) error {
	if vendor, ok := m.vendors[vendorID]; ok {
		vendor.CumulativePerformanceScore = score
		m.vendors[vendorID] = vendor
	}
	return nil
}

func (m *mockRepository) UpdateVendorStatus(_ context.Context, vendorID uuid.UUID, status string) error {
	if vendor, ok := m.vendors[vendorID]; ok {
		vendor.Status = status
		m.vendors[vendorID] = vendor
	}
	return nil
}

func (m *mockRepository) ListOverdueReviews(_ context.Context, _ int, _ int) ([]db.PerformanceReview, error) {
	return m.overdueReviews, nil
}

func (m *mockRepository) MarkReviewOverdue(_ context.Context, reviewID uuid.UUID) error {
	if review, ok := m.reviews[reviewID]; ok {
		review.Status = StatusOverdue
		m.reviews[reviewID] = review
	}
	return nil
}

func (m *mockRepository) CreatePendingReview(_ context.Context, arg CreateReviewParams) (db.PerformanceReview, error) {
	return m.CreatePerformanceReview(context.Background(), arg)
}

// --- Tests ---

func TestCalculateWeightedScore_EqualWeights(t *testing.T) {
	svc := NewService(newMockRepo(), nil)

	// All scores = 3, equal weights → should be 3.0
	scores := [6]int{3, 3, 3, 3, 3, 3}
	result := svc.CalculateWeightedScore(scores, DefaultWeights())

	if result < 2.99 || result > 3.01 {
		t.Errorf("expected ~3.0, got %f", result)
	}
}

func TestCalculateWeightedScore_MixedScores(t *testing.T) {
	svc := NewService(newMockRepo(), nil)

	// Scores: 5, 4, 3, 2, 1, 5 with equal weights
	// Expected: (5+4+3+2+1+5) / 6 = 20/6 ≈ 3.33
	scores := [6]int{5, 4, 3, 2, 1, 5}
	result := svc.CalculateWeightedScore(scores, DefaultWeights())

	expected := 20.0 / 6.0
	if result < expected-0.01 || result > expected+0.01 {
		t.Errorf("expected ~%.2f, got %f", expected, result)
	}
}

func TestCalculateWeightedScore_CustomWeights(t *testing.T) {
	svc := NewService(newMockRepo(), nil)

	// Custom weights: delivery=40, quality=20, others=8 each
	weights := DimensionWeights{
		DeliveryTimeliness:   40,
		QualityCompliance:    20,
		DocumentCompleteness: 10,
		Communication:        10,
		HseCompliance:        10,
		ClaimDisputeHistory:  10,
	}

	// Scores: delivery=5, quality=4, rest=3
	scores := [6]int{5, 4, 3, 3, 3, 3}
	result := svc.CalculateWeightedScore(scores, weights)

	// Expected: (5*40 + 4*20 + 3*10 + 3*10 + 3*10 + 3*10) / (40+20+10+10+10+10)
	// = (200 + 80 + 30 + 30 + 30 + 30) / 100 = 400/100 = 4.0
	if result < 3.99 || result > 4.01 {
		t.Errorf("expected ~4.0, got %f", result)
	}
}

func TestCalculateWeightedScore_AllFives(t *testing.T) {
	svc := NewService(newMockRepo(), nil)

	scores := [6]int{5, 5, 5, 5, 5, 5}
	result := svc.CalculateWeightedScore(scores, DefaultWeights())

	if result < 4.99 || result > 5.01 {
		t.Errorf("expected ~5.0, got %f", result)
	}
}

func TestCalculateWeightedScore_AllOnes(t *testing.T) {
	svc := NewService(newMockRepo(), nil)

	scores := [6]int{1, 1, 1, 1, 1, 1}
	result := svc.CalculateWeightedScore(scores, DefaultWeights())

	if result < 0.99 || result > 1.01 {
		t.Errorf("expected ~1.0, got %f", result)
	}
}

func TestSubmitReview_Success(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:         vendorID,
		VendorName: "Test Vendor",
		Status:     "qualified",
	}

	svc := NewService(repo, nil)
	reviewerID := uuid.New()

	input := SubmitReviewInput{
		VendorID:             vendorID.String(),
		DeliveryTimeliness:   4,
		QualityCompliance:    5,
		DocumentCompleteness: 3,
		Communication:        4,
		HseCompliance:        4,
		ClaimDisputeHistory:  5,
	}

	review, err := svc.SubmitReview(context.Background(), reviewerID, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if review == nil {
		t.Fatal("expected review, got nil")
	}

	if review.Status != StatusSubmitted {
		t.Errorf("expected status %s, got %s", StatusSubmitted, review.Status)
	}

	if review.VendorID != vendorID {
		t.Errorf("expected vendor_id %s, got %s", vendorID, review.VendorID)
	}

	if review.ReviewerID != reviewerID {
		t.Errorf("expected reviewer_id %s, got %s", reviewerID, review.ReviewerID)
	}

	// Check overall score is calculated (weighted average of 4,5,3,4,4,5 = 25/6 ≈ 4.17)
	expectedScore := 25.0 / 6.0
	if review.OverallScore < expectedScore-0.1 || review.OverallScore > expectedScore+0.1 {
		t.Errorf("expected overall score ~%.2f, got %.2f", expectedScore, review.OverallScore)
	}
}

func TestSubmitReview_VendorNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, nil)

	input := SubmitReviewInput{
		VendorID:             uuid.New().String(),
		DeliveryTimeliness:   4,
		QualityCompliance:    5,
		DocumentCompleteness: 3,
		Communication:        4,
		HseCompliance:        4,
		ClaimDisputeHistory:  5,
	}

	_, err := svc.SubmitReview(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err != ErrVendorNotFound {
		t.Errorf("expected ErrVendorNotFound, got %v", err)
	}
}

func TestSubmitReview_InvalidVendorID(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, nil)

	input := SubmitReviewInput{
		VendorID:             "not-a-uuid",
		DeliveryTimeliness:   4,
		QualityCompliance:    5,
		DocumentCompleteness: 3,
		Communication:        4,
		HseCompliance:        4,
		ClaimDisputeHistory:  5,
	}

	_, err := svc.SubmitReview(context.Background(), uuid.New(), input)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestSubmitReview_AutoRestriction(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:         vendorID,
		VendorName: "Low Performer",
		Status:     "qualified",
	}

	// Set cumulative score to return a low value after submission
	repo.cumulativeScores[vendorID] = 2.0

	svc := NewService(repo, nil)

	input := SubmitReviewInput{
		VendorID:             vendorID.String(),
		DeliveryTimeliness:   1,
		QualityCompliance:    2,
		DocumentCompleteness: 2,
		Communication:        2,
		HseCompliance:        2,
		ClaimDisputeHistory:  1,
	}

	_, err := svc.SubmitReview(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Vendor should be restricted
	vendor := repo.vendors[vendorID]
	if vendor.Status != "restricted" {
		t.Errorf("expected vendor status 'restricted', got '%s'", vendor.Status)
	}
}

func TestSubmitReview_NoRestrictionAboveThreshold(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:         vendorID,
		VendorName: "Good Performer",
		Status:     "qualified",
	}

	// Set cumulative score above threshold
	repo.cumulativeScores[vendorID] = 4.0

	svc := NewService(repo, nil)

	input := SubmitReviewInput{
		VendorID:             vendorID.String(),
		DeliveryTimeliness:   4,
		QualityCompliance:    4,
		DocumentCompleteness: 4,
		Communication:        4,
		HseCompliance:        4,
		ClaimDisputeHistory:  4,
	}

	_, err := svc.SubmitReview(context.Background(), uuid.New(), input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Vendor should NOT be restricted
	vendor := repo.vendors[vendorID]
	if vendor.Status != "qualified" {
		t.Errorf("expected vendor status 'qualified', got '%s'", vendor.Status)
	}
}

func TestGetVendorPerformance_Success(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()

	cumulativeScore := float64ToNumeric(3.75)
	repo.vendors[vendorID] = db.Vendor{
		ID:                         vendorID,
		VendorName:                 "Test Vendor",
		Status:                     "qualified",
		CumulativePerformanceScore: cumulativeScore,
	}
	repo.submittedCounts[vendorID] = 5
	repo.pendingCounts[vendorID] = 1
	repo.mostRecentScores[vendorID] = 4.2
	repo.mostRecentDates[vendorID] = "2026-05-20"

	svc := NewService(repo, nil)

	summary, err := svc.GetVendorPerformance(context.Background(), vendorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if summary.VendorID != vendorID {
		t.Errorf("expected vendor_id %s, got %s", vendorID, summary.VendorID)
	}
	if summary.VendorName != "Test Vendor" {
		t.Errorf("expected vendor name 'Test Vendor', got '%s'", summary.VendorName)
	}
	if summary.TotalEngagements != 5 {
		t.Errorf("expected 5 engagements, got %d", summary.TotalEngagements)
	}
	if summary.PendingReviews != 1 {
		t.Errorf("expected 1 pending review, got %d", summary.PendingReviews)
	}
	if summary.CumulativeScore == nil {
		t.Fatal("expected cumulative score, got nil")
	}
	if *summary.CumulativeScore < 3.74 || *summary.CumulativeScore > 3.76 {
		t.Errorf("expected cumulative score ~3.75, got %f", *summary.CumulativeScore)
	}
	if summary.MostRecentScore == nil || *summary.MostRecentScore != 4.2 {
		t.Errorf("expected most recent score 4.2, got %v", summary.MostRecentScore)
	}
	if summary.IsRestricted {
		t.Error("expected vendor not restricted")
	}
}

func TestGetVendorPerformance_VendorNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, nil)

	_, err := svc.GetVendorPerformance(context.Background(), uuid.New())
	if err != ErrVendorNotFound {
		t.Errorf("expected ErrVendorNotFound, got %v", err)
	}
}

func TestGetEngagementHistory_Success(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()
	repo.vendors[vendorID] = db.Vendor{
		ID:         vendorID,
		VendorName: "Test Vendor",
		Status:     "qualified",
	}

	// Add some reviews
	reviewID1 := uuid.New()
	repo.reviews[reviewID1] = db.PerformanceReview{
		ID:                   reviewID1,
		VendorID:             vendorID,
		ReviewerID:           uuid.New(),
		DeliveryTimeliness:   4,
		QualityCompliance:    5,
		DocumentCompleteness: 3,
		Communication:        4,
		HseCompliance:        4,
		ClaimDisputeHistory:  5,
		OverallScore:         float64ToNumeric(4.17),
		Status:               StatusSubmitted,
		TriggeredAt:          time.Now().Add(-48 * time.Hour),
		SubmittedAt:          pgtype.Timestamptz{Time: time.Now().Add(-24 * time.Hour), Valid: true},
		CreatedAt:            time.Now().Add(-48 * time.Hour),
	}

	reviewID2 := uuid.New()
	repo.reviews[reviewID2] = db.PerformanceReview{
		ID:                   reviewID2,
		VendorID:             vendorID,
		ReviewerID:           uuid.New(),
		DeliveryTimeliness:   3,
		QualityCompliance:    3,
		DocumentCompleteness: 3,
		Communication:        3,
		HseCompliance:        3,
		ClaimDisputeHistory:  3,
		OverallScore:         float64ToNumeric(3.0),
		Status:               StatusSubmitted,
		TriggeredAt:          time.Now().Add(-96 * time.Hour),
		SubmittedAt:          pgtype.Timestamptz{Time: time.Now().Add(-72 * time.Hour), Valid: true},
		CreatedAt:            time.Now().Add(-96 * time.Hour),
	}

	svc := NewService(repo, nil)

	history, err := svc.GetEngagementHistory(context.Background(), vendorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(history) != 2 {
		t.Errorf("expected 2 history items, got %d", len(history))
	}
}

func TestGetEngagementHistory_VendorNotFound(t *testing.T) {
	repo := newMockRepo()
	svc := NewService(repo, nil)

	_, err := svc.GetEngagementHistory(context.Background(), uuid.New())
	if err != ErrVendorNotFound {
		t.Errorf("expected ErrVendorNotFound, got %v", err)
	}
}

func TestCheckAndRestrictVendor_BelowThreshold(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()

	lowScore := float64ToNumeric(2.0)
	repo.vendors[vendorID] = db.Vendor{
		ID:                         vendorID,
		VendorName:                 "Low Performer",
		Status:                     "qualified",
		CumulativePerformanceScore: lowScore,
	}

	svc := NewService(repo, nil)

	restricted, err := svc.CheckAndRestrictVendor(context.Background(), vendorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !restricted {
		t.Error("expected vendor to be restricted")
	}

	vendor := repo.vendors[vendorID]
	if vendor.Status != "restricted" {
		t.Errorf("expected status 'restricted', got '%s'", vendor.Status)
	}
}

func TestCheckAndRestrictVendor_AboveThreshold(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()

	goodScore := float64ToNumeric(4.0)
	repo.vendors[vendorID] = db.Vendor{
		ID:                         vendorID,
		VendorName:                 "Good Performer",
		Status:                     "qualified",
		CumulativePerformanceScore: goodScore,
	}

	svc := NewService(repo, nil)

	restricted, err := svc.CheckAndRestrictVendor(context.Background(), vendorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if restricted {
		t.Error("expected vendor NOT to be restricted")
	}
}

func TestCheckAndRestrictVendor_AlreadyRestricted(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()

	lowScore := float64ToNumeric(2.0)
	repo.vendors[vendorID] = db.Vendor{
		ID:                         vendorID,
		VendorName:                 "Already Restricted",
		Status:                     "restricted",
		CumulativePerformanceScore: lowScore,
	}

	svc := NewService(repo, nil)

	restricted, err := svc.CheckAndRestrictVendor(context.Background(), vendorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should not re-restrict
	if restricted {
		t.Error("expected vendor NOT to be re-restricted (already restricted)")
	}
}

func TestCustomRestrictionThreshold(t *testing.T) {
	repo := newMockRepo()
	vendorID := uuid.New()

	// Score of 3.0 - above default 2.5 but below custom 3.5
	score := float64ToNumeric(3.0)
	repo.vendors[vendorID] = db.Vendor{
		ID:                         vendorID,
		VendorName:                 "Borderline Vendor",
		Status:                     "qualified",
		CumulativePerformanceScore: score,
	}

	// Use custom threshold of 3.5
	svc := NewService(repo, &ServiceConfig{
		RestrictionThreshold: 3.5,
	})

	restricted, err := svc.CheckAndRestrictVendor(context.Background(), vendorID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !restricted {
		t.Error("expected vendor to be restricted with custom threshold 3.5")
	}
}
