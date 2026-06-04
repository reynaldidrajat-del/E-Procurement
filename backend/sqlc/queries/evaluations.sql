-- Evaluations queries
-- Evaluation scores, normalization

-- name: GetEvaluationByID :one
SELECT * FROM evaluations WHERE id = $1;

-- name: GetEvaluation :one
SELECT * FROM evaluations
WHERE rfq_id = $1 AND bid_id = $2 AND evaluator_id = $3 AND eval_type = $4;

-- name: ListEvaluationsByRFQ :many
SELECT * FROM evaluations WHERE rfq_id = $1 ORDER BY eval_type, created_at;

-- name: ListEvaluationsByBid :many
SELECT * FROM evaluations WHERE bid_id = $1 ORDER BY eval_type, created_at;

-- name: ListEvaluationsByEvaluator :many
SELECT * FROM evaluations WHERE evaluator_id = $1 ORDER BY created_at DESC;

-- name: CreateEvaluation :one
INSERT INTO evaluations (rfq_id, bid_id, evaluator_id, eval_type, status)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: SubmitEvaluation :exec
UPDATE evaluations SET status = 'submitted', submitted_at = NOW() WHERE id = $1;

-- name: DeleteEvaluation :exec
DELETE FROM evaluations WHERE id = $1;

-- name: CountEvaluationsByRFQAndType :one
SELECT COUNT(*) FROM evaluations
WHERE rfq_id = $1 AND eval_type = $2 AND status = 'submitted';

-- name: CountPendingEvaluationsByRFQAndType :one
SELECT COUNT(*) FROM evaluations
WHERE rfq_id = $1 AND eval_type = $2 AND status = 'in_progress';

-- Evaluation Scores

-- name: GetEvalScoreByID :one
SELECT * FROM eval_scores WHERE id = $1;

-- name: ListEvalScores :many
SELECT * FROM eval_scores WHERE evaluation_id = $1 ORDER BY parameter;

-- name: CreateEvalScore :one
INSERT INTO eval_scores (evaluation_id, parameter, score, remarks)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: UpdateEvalScore :exec
UPDATE eval_scores SET score = $2, remarks = $3
WHERE evaluation_id = $1 AND parameter = $4;

-- name: DeleteEvalScoresByEvaluation :exec
DELETE FROM eval_scores WHERE evaluation_id = $1;

-- name: CountEvalScores :one
SELECT COUNT(*) FROM eval_scores WHERE evaluation_id = $1;

-- Normalization Adjustments

-- name: GetNormalizationAdjustmentByID :one
SELECT * FROM normalization_adjustments WHERE id = $1;

-- name: ListNormalizationAdjustmentsByBid :many
SELECT * FROM normalization_adjustments
WHERE rfq_id = $1 AND bid_id = $2
ORDER BY created_at;

-- name: ListNormalizationAdjustmentsByRFQ :many
SELECT * FROM normalization_adjustments
WHERE rfq_id = $1
ORDER BY bid_id, created_at;

-- name: CreateNormalizationAdjustment :one
INSERT INTO normalization_adjustments (rfq_id, bid_id, category, description, amount, justification, created_by)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: DeleteNormalizationAdjustment :exec
DELETE FROM normalization_adjustments WHERE id = $1;

-- name: SumNormalizationAdjustments :one
SELECT COALESCE(SUM(amount), 0)::NUMERIC(15,2) AS total
FROM normalization_adjustments WHERE rfq_id = $1 AND bid_id = $2;
