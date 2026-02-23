-- +goose Up
-- +goose StatementBegin
ALTER TABLE experiments 
    ALTER COLUMN winning_variant_id TYPE VARCHAR(50) USING winning_variant_id::text;
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
ALTER TABLE experiments 
    ALTER COLUMN winning_variant_id TYPE UUID USING winning_variant_id::uuid;
-- +goose StatementEnd