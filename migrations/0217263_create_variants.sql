-- +goose Up
-- +goose StatementBegin
CREATE TABLE variants (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    variant_id VARCHAR(50) NOT NULL, -- ID within experiment (e.g., "control", "variant_a")
    name VARCHAR(255) NOT NULL,
    value JSONB NOT NULL,
    weight INTEGER NOT NULL CHECK (weight >= 0 AND weight <= 100),
    is_control BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(experiment_id, variant_id)
);

-- Ensure exactly one control variant per experiment
CREATE UNIQUE INDEX idx_variants_one_control_per_experiment
    ON variants(experiment_id)
    WHERE is_control = TRUE;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS variants;
-- +goose StatementEnd