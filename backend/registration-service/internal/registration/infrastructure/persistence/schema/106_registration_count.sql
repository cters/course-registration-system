-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_registration_count (
        class_id INT PRIMARY KEY,
        registration_count INT NOT NULL DEFAULT 0 CHECK (registration_count >= 0),
        created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
        updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_registration_count;
-- +goose StatementEnd