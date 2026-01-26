-- +goose Up
-- +goose StatementBegin

-- Add key field to decision_definitions table
-- Key is a unique identifier derived from name using camelCase, used for programmatic access
ALTER TABLE decision_definitions ADD COLUMN IF NOT EXISTS key TEXT UNIQUE;

-- Create index for key lookup
CREATE INDEX IF NOT EXISTS idx_decision_definitions_key ON decision_definitions(key);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_decision_definitions_key;
ALTER TABLE decision_definitions DROP COLUMN IF EXISTS key;

-- +goose StatementEnd
