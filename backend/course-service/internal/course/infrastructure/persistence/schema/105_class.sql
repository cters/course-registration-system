-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_class (
        class_id VARCHAR(255) PRIMARY KEY,
        course_id INT NOT NULL,
        class_semester VARCHAR(255) NOT NULL,
        instructor_id BIGINT NOT NULL,
        room_id INTEGER NOT NULL,
        CONSTRAINT fk_go_class_go_course FOREIGN KEY (course_id) REFERENCES go_course (course_id) ON DELETE CASCADE,
        CONSTRAINT fk_go_class_go_room FOREIGN KEY (room_id) REFERENCES go_room (room_id) ON DELETE CASCADE,
        CONSTRAINT fk_go_class_go_instructor FOREIGN KEY (instructor_id) REFERENCES go_instructor (instructor_id) ON DELETE CASCADE
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_class;

-- +goose StatementEnd