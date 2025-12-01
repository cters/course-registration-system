-- +goose Up
-- +goose StatementBegin
SET TIME ZONE 'Asia/Ho_Chi_Minh';
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration_periods (
        period_id SERIAL PRIMARY KEY,
        semester_id INT NOT NULL,
        period_name VARCHAR(50) NOT NULL,
        period_description TEXT NOT NULL,
        start_date TIMESTAMPTZ NOT NULL,
        end_date TIMESTAMPTZ NOT NULL,
        is_active BOOLEAN DEFAULT FALSE NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW() 
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_periods;
-- +goose StatementEnd
