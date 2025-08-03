-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
      FROM pg_type
     WHERE typname = 'go_registration_status'
  ) THEN
    CREATE TYPE go_registration_status AS ENUM (
      'success',
      'canceled'
    );
  END IF;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration (
        registration_id SERIAL PRIMARY KEY,
        student_id INT NOT NULL,
        course_id INT NOT NULL,
        course_term VARCHAR(50) NOT NULL,
        registration_status VARCHAR(50) NOT NULL DEFAULT 'success',
        registration_date TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT CURRENT_TIMESTAMP
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TYPE IF EXISTS go_registration_status;
-- +goose StatementEnd
