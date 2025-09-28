-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_class (
        class_id SERIAL PRIMARY KEY,
        semester_id INT NOT NULL,
        course_id INT NOT NULL,
        class_semester VARCHAR(5) NOT NULL,
        group_class VARCHAR(10) NOT NULL,
        instructor_id BIGINT,
        room_id INTEGER,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        CONSTRAINT fk_go_class_go_course FOREIGN KEY (course_id) REFERENCES go_course (course_id) ON DELETE CASCADE
        -- UNIQUE(course_id, group_class)
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_class;

-- +goose StatementEnd