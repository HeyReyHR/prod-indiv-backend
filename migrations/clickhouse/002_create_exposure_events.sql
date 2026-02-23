-- +goose Up
-- +goose StatementBegin

-- Target table for the materialized view.
-- Uses AggregatingMergeTree so minMerge(first_exposure_at) works at query time.
-- ORDER BY matches the join pattern used in reporting queries:
--   GROUP BY subject_id, decision_id WHERE experiment_id = ?
CREATE TABLE IF NOT EXISTS exposure_events
(
    subject_id        String,
    experiment_id     LowCardinality(String),
    variant_id        LowCardinality(String),
    decision_id       String,
    first_exposure_at AggregateFunction(min, DateTime64(3, 'UTC'))
)
ENGINE = AggregatingMergeTree()
ORDER BY (experiment_id, subject_id, decision_id)
SETTINGS index_granularity = 8192;

-- +goose StatementEnd
-- +goose StatementBegin

-- Materialized view: fires on every INSERT into events where category='exposure'.
-- minState accumulates the minimum occurred_at per (subject_id, decision_id) key.
CREATE MATERIALIZED VIEW IF NOT EXISTS exposure_events_mv
TO exposure_events
AS
SELECT
    subject_id,
    experiment_id,
    variant_id,
    decision_id,
    minState(occurred_at) AS first_exposure_at
FROM events
WHERE category = 'exposure'
GROUP BY subject_id, experiment_id, variant_id, decision_id;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS exposure_events_mv;
-- +goose StatementEnd
-- +goose StatementBegin
DROP TABLE IF EXISTS exposure_events;
-- +goose StatementEnd
