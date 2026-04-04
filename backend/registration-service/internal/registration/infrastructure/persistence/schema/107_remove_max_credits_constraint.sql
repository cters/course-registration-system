-- +goose Up
-- +goose StatementBegin
-- Remove the max credits check constraint if it exists
-- Allows students to register for more credits than max_credits
ALTER TABLE go_student_semester_credit
DROP CONSTRAINT IF EXISTS go_student_semester_credit_max_credits_check;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Restore the max credits check constraint
ALTER TABLE go_student_semester_credit
DROP CONSTRAINT IF EXISTS go_student_semester_credit_max_credits_check;
-- +goose StatementEnd
