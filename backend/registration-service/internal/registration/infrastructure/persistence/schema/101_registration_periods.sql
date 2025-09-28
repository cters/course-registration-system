-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration_periods (
        period_id SERIAL PRIMARY KEY,
        semester_id INT NOT NULL,
        period_name VARCHAR(50) NOT NULL,
        period_description TEXT NOT NULL,
        start_date TIMESTAMP NOT NULL,
        end_date TIMESTAMP NOT NULL,
        is_active BOOLEAN DEFAULT FALSE NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_periods;
-- +goose StatementEnd
