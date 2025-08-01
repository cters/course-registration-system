-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_schedule (
        schedule_id SMALLSERIAL PRIMARY KEY,
        schedule_start_time TIME NOT NULL,
        schedule_end_time TIME NOT NULL,
        schedule_name VARCHAR(255) NOT NULL,
        schedule_date_of_week VARCHAR(255) NOT NULL
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_schedule;

-- +goose StatementEnd