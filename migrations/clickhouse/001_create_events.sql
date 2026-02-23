-- +goose Up
-- +goose StatementBegin

-- Main events table.
--
-- event_id          — idempotency key; ReplacingMergeTree deduplicates rows
--                     with the same ORDER BY, so event_id in ORDER BY guarantees
--                     exactly-once semantics after merge.
-- category          — copied from event_library at insert time so ClickHouse
--                     never needs to JOIN with Postgres.
-- requires_exposure — same: copied from event_library.requires_exposure.
--                     0 = count unconditionally, 1 = attribution JOIN required.
-- decision_id       — opaque string "{experiment_id}.{variant_id}" that ties
--                     the event back to the Decide call. Must be non-empty for
--                     exposure events and for any event where attribution is needed.
-- experiment_id / variant_id — extracted from decision_id by the service before
--                     insert so we can filter cheaply without string parsing in CH.
-- properties        — key/value bag matching the event_library property definitions
--                     for this event_name (e.g. {"amount": "49.99"} for purchase).
--                     Values are stored as String; cast at query time.
CREATE TABLE IF NOT EXISTS events
(
    event_id          String,
    event_name        LowCardinality(String),
    category          LowCardinality(String),  -- 'exposure' | 'conversion' | 'diagnostic'
    requires_exposure UInt8,                   -- 0 | 1
    subject_id        String,
    decision_id       String,
    experiment_id     LowCardinality(String),
    variant_id        LowCardinality(String),
    occurred_at       DateTime64(3, 'UTC'),
    received_at       DateTime64(3, 'UTC'),
    properties        Map(String, String),

    -- Bloom-filter secondary indices for equality predicates on non-ORDER-BY columns.
    -- They dramatically reduce granule scans for "WHERE decision_id = ?" queries.
    INDEX idx_decision_id  (decision_id)  TYPE bloom_filter(0.01) GRANULARITY 1,
    INDEX idx_subject_id   (subject_id)   TYPE bloom_filter(0.01) GRANULARITY 1
)
ENGINE = ReplacingMergeTree()
PARTITION BY toYYYYMM(occurred_at)
ORDER BY (experiment_id, event_name, subject_id, occurred_at, event_id)
TTL occurred_at + INTERVAL 365 DAY
SETTINGS index_granularity = 8192;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS events;
-- +goose StatementEnd
