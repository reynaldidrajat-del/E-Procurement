-- Migration 009: Evaluations, Eval Scores, Normalization Adjustments
-- Requirements: 9.1-9.7, 10.1-10.4

-- Evaluations
CREATE TABLE evaluations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    bid_id UUID NOT NULL REFERENCES bids(id),
    evaluator_id UUID NOT NULL REFERENCES users(id),
    eval_type VARCHAR(20) NOT NULL CHECK (eval_type IN ('technical', 'commercial')),
    status VARCHAR(20) NOT NULL DEFAULT 'in_progress'
        CHECK (status IN ('in_progress', 'submitted')),
    submitted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE(rfq_id, bid_id, evaluator_id, eval_type)
);

-- Evaluation scores
CREATE TABLE eval_scores (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    evaluation_id UUID NOT NULL REFERENCES evaluations(id) ON DELETE CASCADE,
    parameter VARCHAR(100) NOT NULL,
    score INT NOT NULL CHECK (score BETWEEN 0 AND 100),
    remarks TEXT,
    UNIQUE(evaluation_id, parameter)
);

-- Normalization adjustments
CREATE TABLE normalization_adjustments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id),
    bid_id UUID NOT NULL REFERENCES bids(id),
    category VARCHAR(50) NOT NULL,
    description TEXT NOT NULL,
    amount NUMERIC(15,2) NOT NULL,
    justification TEXT NOT NULL CHECK (char_length(justification) >= 10),
    created_by UUID NOT NULL REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_evaluations_rfq_id ON evaluations(rfq_id);
CREATE INDEX idx_evaluations_bid_id ON evaluations(bid_id);
CREATE INDEX idx_evaluations_evaluator_id ON evaluations(evaluator_id);
CREATE INDEX idx_eval_scores_evaluation_id ON eval_scores(evaluation_id);
CREATE INDEX idx_normalization_adjustments_rfq_id ON normalization_adjustments(rfq_id);
CREATE INDEX idx_normalization_adjustments_bid_id ON normalization_adjustments(bid_id);
