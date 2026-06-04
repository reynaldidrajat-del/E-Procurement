CREATE TABLE sourcing_event_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code VARCHAR(80) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    procurement_route VARCHAR(80) NOT NULL,
    description TEXT,
    default_technical_weight INT NOT NULL DEFAULT 60 CHECK (default_technical_weight BETWEEN 0 AND 100),
    default_commercial_weight INT NOT NULL DEFAULT 40 CHECK (default_commercial_weight BETWEEN 0 AND 100),
    sealed_bidding_default BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE sourcing_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    rfq_id UUID NOT NULL REFERENCES rfqs(id) ON DELETE CASCADE,
    template_id UUID REFERENCES sourcing_event_templates(id),
    title VARCHAR(250) NOT NULL,
    stage VARCHAR(50) NOT NULL DEFAULT 'opportunity',
    opportunity_summary TEXT,
    event_type VARCHAR(80) NOT NULL DEFAULT 'rfq',
    sealed_bidding BOOLEAN NOT NULL DEFAULT false,
    late_bid_policy VARCHAR(50) NOT NULL DEFAULT 'reject',
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (rfq_id)
);

CREATE TABLE sourcing_event_team_members (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_event_id UUID NOT NULL REFERENCES sourcing_events(id) ON DELETE CASCADE,
    user_id UUID NOT NULL REFERENCES users(id),
    role VARCHAR(80) NOT NULL,
    committee_role VARCHAR(80),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sourcing_event_id, user_id, role)
);

CREATE TABLE sourcing_criteria (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_event_id UUID NOT NULL REFERENCES sourcing_events(id) ON DELETE CASCADE,
    criteria_type VARCHAR(30) NOT NULL CHECK (criteria_type IN ('technical', 'commercial')),
    name VARCHAR(160) NOT NULL,
    weight NUMERIC(6,2) NOT NULL CHECK (weight >= 0 AND weight <= 100),
    pass_fail BOOLEAN NOT NULL DEFAULT false,
    minimum_score NUMERIC(6,2),
    sort_order INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE sourcing_evaluator_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_event_id UUID NOT NULL REFERENCES sourcing_events(id) ON DELETE CASCADE,
    evaluator_id UUID NOT NULL REFERENCES users(id),
    eval_type VARCHAR(30) NOT NULL CHECK (eval_type IN ('technical', 'commercial')),
    assigned_by UUID REFERENCES users(id),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sourcing_event_id, evaluator_id, eval_type)
);

CREATE TABLE sourcing_conflict_declarations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_event_id UUID NOT NULL REFERENCES sourcing_events(id) ON DELETE CASCADE,
    evaluator_id UUID NOT NULL REFERENCES users(id),
    has_conflict BOOLEAN NOT NULL,
    declaration TEXT NOT NULL,
    declared_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sourcing_event_id, evaluator_id)
);

CREATE TABLE sourcing_bid_openings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_event_id UUID NOT NULL REFERENCES sourcing_events(id) ON DELETE CASCADE,
    opened_by UUID NOT NULL REFERENCES users(id),
    opened_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    minutes TEXT NOT NULL,
    bid_count INT NOT NULL DEFAULT 0,
    audit_hash VARCHAR(128) NOT NULL,
    UNIQUE (sourcing_event_id)
);

CREATE TABLE sourcing_negotiation_rounds (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_event_id UUID NOT NULL REFERENCES sourcing_events(id) ON DELETE CASCADE,
    round_number INT NOT NULL,
    round_type VARCHAR(50) NOT NULL CHECK (round_type IN ('clarification', 'negotiation', 'bafo')),
    status VARCHAR(50) NOT NULL DEFAULT 'open',
    instructions TEXT NOT NULL,
    due_at TIMESTAMPTZ,
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sourcing_event_id, round_number)
);

CREATE TABLE sourcing_award_recommendations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sourcing_event_id UUID NOT NULL REFERENCES sourcing_events(id) ON DELETE CASCADE,
    scenario VARCHAR(80) NOT NULL,
    recommended_vendor_id UUID REFERENCES vendors(id),
    recommendation JSONB NOT NULL DEFAULT '{}'::jsonb,
    status VARCHAR(50) NOT NULL DEFAULT 'draft',
    created_by UUID REFERENCES users(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sourcing_events_rfq_id ON sourcing_events(rfq_id);
CREATE INDEX idx_sourcing_events_stage ON sourcing_events(stage);
CREATE INDEX idx_sourcing_team_event ON sourcing_event_team_members(sourcing_event_id);
CREATE INDEX idx_sourcing_criteria_event ON sourcing_criteria(sourcing_event_id);
CREATE INDEX idx_sourcing_assignments_event ON sourcing_evaluator_assignments(sourcing_event_id);
CREATE INDEX idx_sourcing_awards_event ON sourcing_award_recommendations(sourcing_event_id);

INSERT INTO sourcing_event_templates (code, name, procurement_route, description, default_technical_weight, default_commercial_weight, sealed_bidding_default)
VALUES
    ('TWO_ENVELOPE_WORKS', 'Two-envelope construction tender', 'two_envelope_tender', 'High-control tender with separate technical and commercial scoring.', 70, 30, true),
    ('COMPETITIVE_RFQ_MATERIAL', 'Competitive material RFQ', 'competitive_rfq', 'Standard multi-vendor RFQ for property materials.', 40, 60, false),
    ('FORMAL_TENDER_SERVICE', 'Formal service tender', 'formal_tender', 'Committee-led service sourcing event.', 60, 40, true)
ON CONFLICT (code) DO NOTHING;
