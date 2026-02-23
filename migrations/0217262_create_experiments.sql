-- +goose Up
-- +goose StatementBegin
CREATE TABLE experiments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    version INTEGER NOT NULL DEFAULT 1,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    feature_key VARCHAR(100) NOT NULL REFERENCES feature_flags(key) ON DELETE RESTRICT,
    hypothesis TEXT,
    status experiment_status NOT NULL DEFAULT 'draft',
    allocation_percentage INTEGER NOT NULL CHECK (allocation_percentage >= 1 AND allocation_percentage <= 100),
    targeting_expression TEXT,
    conflict_domain VARCHAR(100),

    duration_days INTEGER,
    end_date TIMESTAMPTZ,

    outcome experiment_outcome,
    winning_variant_id UUID,
    reasoning TEXT,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID NOT NULL REFERENCES users(id),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE INDEX idx_experiments_feature_key ON experiments(feature_key);

CREATE INDEX idx_experiments_created_by ON experiments(created_by);
CREATE INDEX idx_experiments_created_at ON experiments(created_at);

-- Unique constraint: only one ACTIVE/PAUSED experiment per feature_key
CREATE UNIQUE INDEX idx_experiments_active_per_feature
    ON experiments(feature_key)
    WHERE status IN ('active', 'paused');

CREATE TRIGGER update_experiments_updated_at
    BEFORE UPDATE ON experiments
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
-- +goose StatementEnd

-- +goose Down

-- +goose StatementBegin
DROP TRIGGER IF EXISTS update_experiments_updated_at ON experiments;
DROP TABLE IF EXISTS experiments;
-- +goose StatementEnd