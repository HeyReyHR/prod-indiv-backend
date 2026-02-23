-- +goose Up

-- Approver groups for experimenters
CREATE TABLE approver_groups (
    id UUID PRIMARY KEY,
    experimenter_id UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    approvers  UUID[] NOT NULL DEFAULT '{}', -- Array of user IDs
    approval_threshold INTEGER NOT NULL DEFAULT 2 CHECK (approval_threshold >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT valid_approvers CHECK (array_length(approvers, 1) >= approval_threshold OR array_length(approvers, 1) IS NULL)
);

CREATE TRIGGER update_approver_groups_updated_at
    BEFORE UPDATE ON approver_groups
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();