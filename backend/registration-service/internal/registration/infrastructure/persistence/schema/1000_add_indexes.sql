-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_semester_is_active ON go_semester(is_active);
CREATE INDEX IF NOT EXISTS idx_registration_periods_semester_id ON go_registration_periods(semester_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_semester_is_active;
DROP INDEX IF EXISTS idx_registration_periods_semester_id;
-- +goose StatementEnd
