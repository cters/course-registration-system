-- +goose Up
-- +goose StatementBegin

-- Add key field to decision_definitions table
ALTER TABLE decision_definitions ADD COLUMN IF NOT EXISTS key TEXT UNIQUE;

-- Create index for key lookup
CREATE INDEX IF NOT EXISTS idx_decision_definitions_key ON decision_definitions(key);

ALTER TABLE decision_definitions ADD COLUMN IF NOT EXISTS input_schema JSONB NOT NULL DEFAULT '{}'::JSONB;

ALTER TABLE decision_definitions ADD COLUMN IF NOT EXISTS output_schema JSONB NOT NULL DEFAULT '{}'::JSONB;

COMMENT ON COLUMN decision_definitions.key IS 'Unique semantic key for this business rule, providing an alternative identifier alongside the name field. Examples: "prerequisite_check_v2", "credit_limit_validation", "priority_enrollment". Used for programmatic rule lookup and versioning. Different from name in that key may be version-specific while name is stable.';

COMMENT ON COLUMN decision_definitions.input_schema IS 'JSON Schema defining the expected structure and validation rules for input parameters to this decision rule. Describes required fields, data types, constraints for rule invocation. Example: {"type": "object", "required": ["student_id", "course_id"], "properties": {"student_id": {"type": "string"}, "course_id": {"type": "integer"}}}. Used for input validation and API documentation.';

COMMENT ON COLUMN decision_definitions.output_schema IS 'JSON Schema defining the expected structure and data types of the output/result produced when executing this decision rule. Describes decision outcomes, result fields, and their types. Example: {"type": "object", "properties": {"eligible": {"type": "boolean"}, "reason": {"type": "string"}, "alternative_actions": {"type": "array"}}}. Used for output validation and contract documentation.';

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_decision_definitions_key;
ALTER TABLE decision_definitions DROP COLUMN IF EXISTS key;
ALTER TABLE decision_definitions DROP COLUMN IF EXISTS input_schema;
ALTER TABLE decision_definitions DROP COLUMN IF EXISTS output_schema;

-- +goose StatementEnd
