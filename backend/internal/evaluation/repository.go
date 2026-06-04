package evaluation

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	db "github.com/nicofx/e-procurement/backend/sqlc/generated"
)

// Repository defines the data access interface for the Evaluation service.
type Repository interface {
	// RFQ access
	GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error)

	// Bid access
	GetBidByID(ctx context.Context, id uuid.UUID) (db.Bid, error)

	// Vendor access
	GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error)

	// Evaluation CRUD
	GetOrCreateEvaluation(ctx context.Context, rfqID, bidID, evaluatorID uuid.UUID, evalType string) (db.Evaluation, error)
	SubmitEvaluation(ctx context.Context, id uuid.UUID) error
	ListSubmittedEvaluationsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.Evaluation, error)

	// Eval Scores
	CreateEvalScore(ctx context.Context, evaluationID uuid.UUID, parameter string, score int32, remarks string) (db.EvalScore, error)
	ListEvalScores(ctx context.Context, evaluationID uuid.UUID) ([]db.EvalScore, error)
	DeleteEvalScoresByEvaluation(ctx context.Context, evaluationID uuid.UUID) error

	// Two-envelope check
	IsTechnicalEvaluationComplete(ctx context.Context, rfqID uuid.UUID) (bool, error)
}

// repository implements Repository using sqlc queries and raw SQL.
type repository struct {
	queries *db.Queries
	dbtx    db.DBTX
}

// NewRepository creates a new Evaluation repository.
func NewRepository(queries *db.Queries, dbtx db.DBTX) Repository {
	return &repository{queries: queries, dbtx: dbtx}
}

func (r *repository) GetRFQByID(ctx context.Context, id uuid.UUID) (db.Rfq, error) {
	return r.queries.GetRFQByID(ctx, id)
}

func (r *repository) GetBidByID(ctx context.Context, id uuid.UUID) (db.Bid, error) {
	return r.queries.GetBidByID(ctx, id)
}

func (r *repository) GetVendorByID(ctx context.Context, id uuid.UUID) (db.Vendor, error) {
	return r.queries.GetVendorByID(ctx, id)
}

// GetOrCreateEvaluation retrieves an existing evaluation or creates a new one.
func (r *repository) GetOrCreateEvaluation(ctx context.Context, rfqID, bidID, evaluatorID uuid.UUID, evalType string) (db.Evaluation, error) {
	// Try to get existing evaluation
	eval, err := r.queries.GetEvaluation(ctx, db.GetEvaluationParams{
		RfqID:       rfqID,
		BidID:       bidID,
		EvaluatorID: evaluatorID,
		EvalType:    evalType,
	})
	if err == nil {
		return eval, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return db.Evaluation{}, fmt.Errorf("querying evaluation: %w", err)
	}

	// Create new evaluation
	eval, err = r.queries.CreateEvaluation(ctx, db.CreateEvaluationParams{
		RfqID:       rfqID,
		BidID:       bidID,
		EvaluatorID: evaluatorID,
		EvalType:    evalType,
		Status:      "in_progress",
	})
	if err != nil {
		return db.Evaluation{}, fmt.Errorf("creating evaluation: %w", err)
	}

	return eval, nil
}

func (r *repository) SubmitEvaluation(ctx context.Context, id uuid.UUID) error {
	return r.queries.SubmitEvaluation(ctx, id)
}

// ListSubmittedEvaluationsByRFQ returns all submitted evaluations for an RFQ.
func (r *repository) ListSubmittedEvaluationsByRFQ(ctx context.Context, rfqID uuid.UUID) ([]db.Evaluation, error) {
	query := `
SELECT id, rfq_id, bid_id, evaluator_id, eval_type, status, submitted_at, created_at
FROM evaluations
WHERE rfq_id = $1 AND status = 'submitted'
ORDER BY eval_type, created_at
`
	rows, err := r.dbtx.Query(ctx, query, rfqID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var evaluations []db.Evaluation
	for rows.Next() {
		var e db.Evaluation
		if err := rows.Scan(
			&e.ID,
			&e.RfqID,
			&e.BidID,
			&e.EvaluatorID,
			&e.EvalType,
			&e.Status,
			&e.SubmittedAt,
			&e.CreatedAt,
		); err != nil {
			return nil, err
		}
		evaluations = append(evaluations, e)
	}
	return evaluations, rows.Err()
}

func (r *repository) CreateEvalScore(ctx context.Context, evaluationID uuid.UUID, parameter string, score int32, remarks string) (db.EvalScore, error) {
	var remarksText pgtype.Text
	if remarks != "" {
		remarksText = pgtype.Text{String: remarks, Valid: true}
	}

	return r.queries.CreateEvalScore(ctx, db.CreateEvalScoreParams{
		EvaluationID: evaluationID,
		Parameter:    parameter,
		Score:        score,
		Remarks:      remarksText,
	})
}

func (r *repository) ListEvalScores(ctx context.Context, evaluationID uuid.UUID) ([]db.EvalScore, error) {
	return r.queries.ListEvalScores(ctx, evaluationID)
}

func (r *repository) DeleteEvalScoresByEvaluation(ctx context.Context, evaluationID uuid.UUID) error {
	return r.queries.DeleteEvalScoresByEvaluation(ctx, evaluationID)
}

// IsTechnicalEvaluationComplete checks whether each submitted bid has a complete technical score set.
// Stale in-progress evaluation rows are ignored so old seed data cannot block commercial evaluation.
func (r *repository) IsTechnicalEvaluationComplete(ctx context.Context, rfqID uuid.UUID) (bool, error) {
	const submittedBidCountQuery = `
SELECT COUNT(*)
FROM bids
WHERE rfq_id = $1
  AND status IN ('submitted', 'locked')
`
	var submittedBidCount int64
	if err := r.dbtx.QueryRow(ctx, submittedBidCountQuery, rfqID).Scan(&submittedBidCount); err != nil {
		return false, fmt.Errorf("counting submitted bids: %w", err)
	}
	if submittedBidCount == 0 {
		return false, nil
	}

	const completedTechnicalBidCountQuery = `
SELECT COUNT(DISTINCT e.bid_id)
FROM evaluations e
JOIN (
	SELECT evaluation_id
	FROM eval_scores
	GROUP BY evaluation_id
	HAVING COUNT(DISTINCT parameter) >= 12
) complete_scores ON complete_scores.evaluation_id = e.id
WHERE e.rfq_id = $1
  AND e.eval_type = 'technical'
  AND e.status = 'submitted'
`
	var completedBidCount int64
	if err := r.dbtx.QueryRow(ctx, completedTechnicalBidCountQuery, rfqID).Scan(&completedBidCount); err != nil {
		return false, fmt.Errorf("counting complete technical evaluations: %w", err)
	}

	return completedBidCount >= submittedBidCount, nil
}
