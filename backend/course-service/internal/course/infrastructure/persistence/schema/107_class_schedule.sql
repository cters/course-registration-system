-- +goose Up
-- +goose StatementBegin
-- CREATE TABLE
--     go_class_schedule (
--         class_schedule_id SERIAL PRIMARY KEY,
--         schedule_id INT NOT NULL,
--         week_no INT NOT NULL,
--         date DATE,
--         CONSTRAINT fk_class_schedule_schedule FOREIGN KEY (schedule_id) REFERENCES go_schedule (schedule_id) ON DELETE CASCADE,
--         CONSTRAINT fk_class_schedule_class FOREIGN KEY (class_id) REFERENCES go_class (class_id) ON DELETE CASCADE
--     );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
-- DROP TABLE go_class_schedule;

-- +goose StatementEnd