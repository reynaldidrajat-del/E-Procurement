-- Fraud queries
-- Fraud flags, performance reviews

-- name: GetFraudFlagByID :one
SELECT * FROM fraud_flags WHERE id = $1;

-- name: ListFraudFlags :many
SELECT * FROM fraud_flags
ORDER BY detected_at DESC
LIMIT $1 OFFSET $2;

-- name: ListFraudFlagsByStatus :many
SELECT * FROM fraud_flags
WHERE status = $1
ORDER BY detected_at DESC
LIMIT $2 OFFSET $3;

-- name: ListFraudFlagsByVendor :many
SELECT * FROM fraud_flags
WHERE vendor_id = $1
ORDER BY detected_at DESC
LIMIT $2 OFFSET $3;

-- name: ListFraudFlagsByObject :many
SELECT * FROM fraud_flags
WHERE object_type = $1 AND object_id = $2
ORDER BY detected_at DESC;

-- name: ListFraudFlagsBySeverity :many
SELECT * FROM fraud_flags
WHERE severity = $1
ORDER BY detected_at DESC
LIMIT $2 OFFSET $3;

-- name: CreateFraudFlag :one
INSERT INTO fraud_flags (
    flag_type, severity, object_type, object_id,
    vendor_id, description, evidence, status
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateFraudFlagStatus :exec
UPDATE fraud_flags SET status = $2 WHERE id = $1;

-- name: ResolveFraudFlag :exec
UPDATE fraud_flags SET
    status = 'resolved',
    resolved_at = NOW(),
    resolved_by = $2
WHERE id = $1;

-- name: DismissFraudFlag :exec
UPDATE fraud_flags SET
    status = 'dismissed',
    resolved_at = NOW(),
    resolved_by = $2
WHERE id = $1;

-- name: DeleteFraudFlag :exec
DELETE FROM fraud_flags WHERE id = $1;

-- name: CountOpenFraudFlags :one
SELECT COUNT(*) FROM fraud_flags WHERE status IN ('open', 'investigating');

-- name: CountFraudFlagsByVendor :one
SELECT COUNT(*) FROM fraud_flags WHERE vendor_id = $1 AND status IN ('open', 'investigating');

-- Performance Reviews

-- name: GetPerformanceReviewByID :one
SELECT * FROM performance_reviews WHERE id = $1;

-- name: ListPerformanceReviewsByVendor :many
SELECT * FROM performance_reviews
WHERE vendor_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPerformanceReviewsByStatus :many
SELECT * FROM performance_reviews
WHERE status = $1
ORDER BY triggered_at DESC
LIMIT $2 OFFSET $3;

-- name: ListPerformanceReviewsByReviewer :many
SELECT * FROM performance_reviews
WHERE reviewer_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CreatePerformanceReview :one
INSERT INTO performance_reviews (
    vendor_id, po_id, contract_id, reviewer_id,
    delivery_timeliness, quality_compliance, document_completeness,
    communication, hse_compliance, claim_dispute_history,
    overall_score, remarks, status
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
RETURNING *;

-- name: SubmitPerformanceReview :exec
UPDATE performance_reviews SET status = 'submitted', submitted_at = NOW() WHERE id = $1;

-- name: DeletePerformanceReview :exec
DELETE FROM performance_reviews WHERE id = $1;

-- name: AveragePerformanceScoreByVendor :one
SELECT COALESCE(AVG(overall_score), 0)::NUMERIC(3,2) AS avg_score
FROM performance_reviews WHERE vendor_id = $1 AND status = 'submitted';

-- SOD Actions

-- name: CreateSODAction :exec
INSERT INTO sod_actions (user_id, action_type, object_type, object_id)
VALUES ($1, $2, $3, $4)
ON CONFLICT DO NOTHING;

-- name: CheckSODConflict :one
SELECT COUNT(*) FROM sod_actions
WHERE user_id = $1 AND object_type = $2 AND object_id = $3 AND action_type = $4;

-- name: ListSODActionsByUser :many
SELECT * FROM sod_actions
WHERE user_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: ListSODActionsByObject :many
SELECT * FROM sod_actions
WHERE object_type = $1 AND object_id = $2
ORDER BY created_at DESC;
