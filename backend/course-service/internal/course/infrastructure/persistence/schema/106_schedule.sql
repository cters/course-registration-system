-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_period (
        period_id SERIAL PRIMARY KEY,
        period_start TIME NOT NULL,
        period_end TIME NOT NULL
    );

-- +goose StatementEnd
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS go_schedule (
    schedule_id SERIAL PRIMARY KEY,
    class_id INT NOT NULL,
    subject_id VARCHAR(10) NOT NULL,
    class_group VARCHAR(10) NOT NULL,
    day_of_week SMALLINT NOT NULL CHECK (day_of_week BETWEEN 2 AND 7),  -- Thứ 2..7
    period_start SMALLINT NOT NULL,
    period_end SMALLINT NOT NULL,
    room_id INT NOT NULL,
    campus VARCHAR(20) NOT NULL,
    weeks TEXT,   -- lưu dạng "35,36,37,38,39" hoặc JSON
    CONSTRAINT fk_go_schedule_class FOREIGN KEY (class_id) REFERENCES go_class(class_id) ON DELETE CASCADE,
    CONSTRAINT fk_go_schedule_room FOREIGN KEY (room_id) REFERENCES go_room(room_id) ON DELETE CASCADE
);
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_period;
-- +goose StatementEnd
-- +goose StatementBegin
DROP TABLE IF EXISTS go_schedule;
-- +goose StatementEnd