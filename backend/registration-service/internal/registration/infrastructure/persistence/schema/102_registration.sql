-- +goose Up
-- +goose StatementBegin
SET TIME ZONE 'Asia/Ho_Chi_Minh';
-- +goose StatementEnd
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
        group_class VARCHAR(10) NOT NULL,
        student_id VARCHAR(255) NOT NULL,
        class_id INT NOT NULL,
        course_id INT NOT NULL,
        registration_status VARCHAR(50) NOT NULL DEFAULT 'success',
        period_id INT NOT NULL REFERENCES go_registration_periods(period_id) ON DELETE CASCADE,
        registration_date  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
        created_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
        updated_at         TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
        CONSTRAINT ck_registration_status CHECK (registration_status IN ('success','pending','canceled'))
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration;
-- +goose StatementEnd

-- +goose StatementBegin
DROP TYPE IF EXISTS go_registration_status;
-- +goose StatementEnd
