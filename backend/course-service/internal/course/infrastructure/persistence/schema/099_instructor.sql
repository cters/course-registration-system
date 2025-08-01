-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_instructor (instructor_id BIGINT PRIMARY KEY);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_instructor;

-- +goose StatementEnd