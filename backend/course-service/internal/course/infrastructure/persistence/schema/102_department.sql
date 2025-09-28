-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_department (
        department_id SERIAL PRIMARY KEY,
        department_name VARCHAR(255) UNIQUE NOT NULL,
        department_code VARCHAR(10) UNIQUE NOT NULL
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_department;

-- +goose StatementEnd