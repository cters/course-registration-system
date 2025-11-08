-- +goose Up
-- +goose StatementBegin
SET TIME ZONE 'Asia/Ho_Chi_Minh';
-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration_logs (
        log_id SERIAL PRIMARY KEY,
        registration_id INT NOT NULL,
        action VARCHAR(200) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_logs;
-- +goose StatementEnd
