-- +goose Up
-- +goose StatementBegin

-- Add key field to decision_definitions table
ALTER TABLE decision_definitions ADD COLUMN IF NOT EXISTS key TEXT UNIQUE;

-- Create index for key lookup
CREATE INDEX IF NOT EXISTS idx_decision_definitions_key ON decision_definitions(key);

ALTER TABLE decision_definitions ADD COLUMN IF NOT EXISTS input_schema JSONB NOT NULL DEFAULT '{}'::JSONB;

ALTER TABLE decision_definitions ADD COLUMN IF NOT EXISTS output_schema JSONB NOT NULL DEFAULT '{}'::JSONB;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_decision_definitions_key;
ALTER TABLE decision_definitions DROP COLUMN IF EXISTS key;
ALTER TABLE decision_definitions DROP COLUMN IF EXISTS input_schema;
ALTER TABLE decision_definitions DROP COLUMN IF EXISTS output_schema;

-- +goose StatementEnd
