-- +goose Up
CREATE TABLE event_library (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL UNIQUE, -- purchase, click
    description TEXT,
    category event_category NOT NULL,

    requires_exposure BOOLEAN NOT NULL DEFAULT true,

    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'archived')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);


CREATE TABLE event_properties (
     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
     event_id UUID NOT NULL REFERENCES event_library(id) ON DELETE CASCADE,
     name VARCHAR(100) NOT NULL,
     type value_type NOT NULL,
     created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
     UNIQUE(event_id, name)
);

CREATE TABLE metrics (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    metric_type metric_type NOT NULL,

    event_name VARCHAR(100) NOT NULL REFERENCES event_library(name),

    property_id UUID NOT NULL REFERENCES event_properties(id) ON DELETE RESTRICT,

    value_field VARCHAR(100), -- avg sum p99
    direction metric_direction NOT NULL,

    status VARCHAR(20) NOT NULL DEFAULT 'active'
        CHECK (status IN ('active', 'archived')),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_metrics_event_name ON metrics(event_name);

CREATE TRIGGER update_metrics_updated_at
    BEFORE UPDATE ON metrics
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_event_library_updated_at
    BEFORE UPDATE ON event_library
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();


-- +goose Down
DROP TRIGGER IF EXISTS update_metrics_updated_at ON metrics;
DROP TRIGGER IF EXISTS update_event_library_updated_at ON event_library;
DROP TABLE IF EXISTS metrics;
DROP TABLE IF EXISTS event_library;