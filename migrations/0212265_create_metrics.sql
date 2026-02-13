-- +goose Up
CREATE TABLE metrics (
    id VARCHAR(50) PRIMARY KEY,
    key VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    metric_type metric_type NOT NULL,
    event_name VARCHAR(100) NOT NULL,
    direction metric_direction NOT NULL,
    owner_team VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_metrics_event_name ON metrics(event_name);

CREATE TRIGGER update_metrics_updated_at
    BEFORE UPDATE ON metrics
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- +goose Down
DROP TRIGGER IF EXISTS update_metrics_updated_at ON metrics;
DROP TABLE IF EXISTS metrics;