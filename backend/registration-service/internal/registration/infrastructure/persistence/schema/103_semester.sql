-- +goose Up
-- +goose StatementBegin
SET TIME ZONE 'Asia/Ho_Chi_Minh';
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_semester (
        semester_id SERIAL PRIMARY KEY,
        semester_code VARCHAR(20) NOT NULL UNIQUE,
        semester_name VARCHAR(50) NOT NULL,
        start_date DATE NOT NULL,
        end_date DATE NOT NULL,
        is_active BOOLEAN DEFAULT FALSE NOT NULL,
        created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        CONSTRAINT ck_semester_dates CHECK (end_date >= start_date)
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_semester;
-- +goose StatementEnd
