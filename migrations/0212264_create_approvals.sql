-- +goose Up
CREATE TABLE experiment_approvals (
    id VARCHAR(50) PRIMARY KEY,
    experiment_id VARCHAR(50) NOT NULL REFERENCES experiments(id) ON DELETE CASCADE,
    approver_id VARCHAR(100) NOT NULL,
    status review_status NOT NULL,
    comment TEXT,
    reviewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    UNIQUE(experiment_id, approver_id)
);

CREATE INDEX idx_experiment_approvals_approver_id ON experiment_approvals(approver_id);

-- +goose Down
DROP TABLE IF EXISTS experiment_approvals;
