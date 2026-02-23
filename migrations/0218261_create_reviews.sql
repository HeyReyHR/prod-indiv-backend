-- +goose Up
CREATE TABLE experiment_reviews (
    id UUID PRIMARY KEY,
    experiment_id UUID NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    reviewer_id UUID NOT NULL,
    status review_status NOT NULL,
    experiment_version INTEGER NOT NULL,
    comment TEXT,
    reviewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(experiment_id, reviewer_id, experiment_version)
);

CREATE INDEX idx_experiment_reviews_reviewer_id ON experiment_reviews(reviewer_id);

-- +goose Down
DROP TABLE IF EXISTS experiment_reviews;
