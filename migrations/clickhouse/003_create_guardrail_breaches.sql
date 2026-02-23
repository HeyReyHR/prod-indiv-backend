-- +goose Up
-- +goose StatementBegin

-- Append-only audit log of guardrail breach events.
-- Plain MergeTree — breaches are immutable facts, no deduplication needed.
--
-- Fields map directly to section 6.5 requirements:
--   involved_metrics  — metric keys that were evaluated
--   window_minutes    — observation window used for this check
--   action            — what the platform did: 'pause' | 'rollback'
--   actual_values     — computed metric value(s) at the moment of breach,
--                       keyed by metric_key (e.g. {"error_rate": 0.032})
--   triggered_at      — wall-clock time of breach
--
-- guardrail_id references experiment_guardrails.id in Postgres and is kept
-- here so a JOIN can reconstruct the full guardrail definition if needed.
CREATE TABLE IF NOT EXISTS guardrail_breaches
(
    breach_id        String,
    experiment_id    LowCardinality(String),
    guardrail_id     String,
    dsl_expression   String,
    involved_metrics Array(String),
    window_minutes   UInt32,
    action           LowCardinality(String),   -- 'pause' | 'rollback'
    actual_values    Map(String, Float64),      -- metric_key -> value at breach
    triggered_at     DateTime64(3, 'UTC'),
    received_at      DateTime64(3, 'UTC')
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(triggered_at)
ORDER BY (experiment_id, triggered_at, guardrail_id)
TTL triggered_at + INTERVAL 365 DAY
SETTINGS index_granularity = 8192;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS guardrail_breaches;
-- +goose StatementEnd
