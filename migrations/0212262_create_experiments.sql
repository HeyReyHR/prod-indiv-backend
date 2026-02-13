-- +goose Up
CREATE TABLE experiments (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    feature_key VARCHAR(100) NOT NULL REFERENCES feature_flags(key) ON DELETE RESTRICT,
    owner VARCHAR(100) NOT NULL,
    hypothesis TEXT,
    status experiment_status NOT NULL DEFAULT 'draft',

    -- Allocation
    allocation_percentage INTEGER NOT NULL CHECK (allocation_percentage >= 1 AND allocation_percentage <= 100),

    -- Expressions (DSL)
    targeting_expression TEXT,
    guardrail_expression TEXT,

    -- Metrics
    primary_metrics TEXT[] DEFAULT '{}',
    secondary_metrics TEXT[] DEFAULT '{}',

    -- Conflict resolution
    conflict_domain VARCHAR(100),

    -- Lifecycle timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by VARCHAR(100) NOT NULL,

    submitted_at TIMESTAMPTZ,
    submitted_by VARCHAR(100),

    approved_at TIMESTAMPTZ,

    started_at TIMESTAMPTZ,
    started_by VARCHAR(100),

    paused_at TIMESTAMPTZ,
    pause_reason TEXT,

    resumed_at TIMESTAMPTZ,

    stopped_at TIMESTAMPTZ,
    stop_reason TEXT,

    concluded_at TIMESTAMPTZ,
    concluded_by VARCHAR(100),
    outcome experiment_outcome,
    winning_variant_id VARCHAR(50),
    reasoning TEXT,

    rejected_at TIMESTAMPTZ,
    rejected_by VARCHAR(100),
    rejection_reason TEXT,

    -- Approval tracking
    approval_threshold INTEGER DEFAULT 2,
    approvals_count INTEGER DEFAULT 0,

    -- Dates
    start_date TIMESTAMPTZ,
    end_date TIMESTAMPTZ,
);


CREATE INDEX idx_experiments_feature_key ON experiments(feature_key);

CREATE INDEX idx_experiments_owner ON experiments(owner);
CREATE INDEX idx_experiments_created_at ON experiments(created_at);

-- Unique constraint: only one ACTIVE/PAUSED experiment per feature_key
CREATE UNIQUE INDEX idx_experiments_active_per_feature
    ON experiments(feature_key)
    WHERE status IN ('active', 'paused');

CREATE TRIGGER update_experiments_updated_at
    BEFORE UPDATE ON experiments
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS update_experiments_updated_at ON experiments;
DROP TABLE IF EXISTS experiments;