-- +goose Up
-- +goose StatementBegin
CREATE TABLE feature_flags (
    id UUID PRIMARY KEY,
    key VARCHAR(100) NOT NULL UNIQUE,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    value_type value_type NOT NULL,
    default_value JSONB NOT NULL,
    owner_team VARCHAR(100),
    tags TEXT[] DEFAULT '{}',
    status feature_status NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_feature_flags_key ON feature_flags(key);
CREATE INDEX idx_feature_flags_owner_team ON feature_flags(owner_team);

-- Trigger to update updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER update_feature_flags_updated_at
    BEFORE UPDATE ON feature_flags
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TRIGGER IF EXISTS update_feature_flags_updated_at ON feature_flags;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS feature_flags;
-- +goose StatementEnd