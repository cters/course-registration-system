-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration_logs (
        log_id SERIAL PRIMARY KEY,
        registration_id INT NOT NULL,
        action VARCHAR(200) NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_logs;
-- +goose StatementEnd
