-- Migration 019: Bid Clarifications (post-bid)
-- Requirements: 8.7

CREATE TABLE bid_clarifications (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    bid_id UUID NOT NULL REFERENCES bids(id) ON DELETE CASCADE,
    question TEXT NOT NULL,
    response TEXT,
    asked_by UUID NOT NULL REFERENCES users(id),
    asked_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    responded_by UUID REFERENCES users(id),
    responded_at TIMESTAMPTZ
);

CREATE INDEX idx_bid_clarifications_bid_id ON bid_clarifications(bid_id);
