-- +goose Up
-- +goose StatementBegin

-- Append-only log of rejected inbound events.
-- Written best-effort by the service on every validation or dedup failure.
-- Used for data-quality dashboards in Grafana (section 8.2).
--
-- reason values:
--   unknown_event  — event_name not present in event_library
--   event_archived — event exists but is archived
--   duplicate      — idempotency_key already processed (Redis hit)
CREATE TABLE IF NOT EXISTS rejected_events
(
    event_name    LowCardinality(String),  -- as sent by the client; may be unknown
    experiment_id LowCardinality(String),  -- empty string when not provided
    reason        LowCardinality(String),  -- see values above
    received_at   DateTime64(3, 'UTC')
)
ENGINE = MergeTree()
PARTITION BY toYYYYMM(received_at)
ORDER BY (experiment_id, reason, received_at)
TTL received_at + INTERVAL 90 DAY
SETTINGS index_granularity = 8192;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS rejected_events;
-- +goose StatementEnd
