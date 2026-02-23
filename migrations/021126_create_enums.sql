-- +goose Up

-- Experiment statuses
CREATE TYPE experiment_status AS ENUM (
    'draft',
    'pending_review',
    'approved',
    'active',
    'paused',
    'stopped',
    'concluded',
    'rejected',
    'archived'
);

-- Experiment outcomes
CREATE TYPE experiment_outcome AS ENUM (
    'rollout',
    'rollback',
    'no_effect'
);

-- Feature flag statuses
CREATE TYPE feature_status AS ENUM (
    'active',
    'archived'
);

-- Value types
CREATE TYPE value_type AS ENUM (
    'string',
    'number',
    'boolean',
    'json'
);

-- Metric types
CREATE TYPE metric_type AS ENUM (
    'conversion_rate',
    'count',
    'avg_value',
    'sum_value',
    'error_rate',
    'p95_value'
);

-- Metric direction
CREATE TYPE metric_direction AS ENUM (
    'increase',
    'decrease'
);

-- Approval/Review statuses
CREATE TYPE review_status AS ENUM (
    'changes_requested',
    'approved',
    'rejected'
);

-- User roles
CREATE TYPE roles AS ENUM (
    'admin',
    'experimenter',
    'approver',
    'viewer'
);

CREATE TYPE event_category AS ENUM (
    'exposure',
    'conversion',
    'diagnostic'
);



-- +goose Down
DROP TYPE IF EXISTS review_status;
DROP TYPE IF EXISTS metric_direction;
DROP TYPE IF EXISTS metric_type;
DROP TYPE IF EXISTS value_type;
DROP TYPE IF EXISTS event_category;
DROP TYPE IF EXISTS feature_status;
DROP TYPE IF EXISTS experiment_outcome;
DROP TYPE IF EXISTS experiment_status;
DROP TYPE IF EXISTS roles;
