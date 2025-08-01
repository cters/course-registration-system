-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    go_class_schedule (
        schedule_id SMALLSERIAL NOT NULL,
        class_id VARCHAR(255) NOT NULL,
        PRIMARY KEY (schedule_id, class_id)
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE go_class_schedule;

-- +goose StatementEnd