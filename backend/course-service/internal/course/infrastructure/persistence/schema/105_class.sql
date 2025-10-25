-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_class (
        class_id SERIAL PRIMARY KEY,
        semester_id INT NOT NULL,
        course_id INT NOT NULL,
        class_semester VARCHAR(5) NOT NULL,
        group_class VARCHAR(10) NOT NULL,
        room_id INTEGER,
        language VARCHAR(20) DEFAULT 'Vietnamese',
        theory_lecturer VARCHAR(100),
        practice_lecturer VARCHAR(100),
        practice_room_id INTEGER,
        theory_capacity INTEGER DEFAULT 50,
        practice_capacity INTEGER DEFAULT 30,
        theory_instructor_id VARCHAR(255),
        practice_instructor_id VARCHAR(255),
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        CONSTRAINT fk_go_class_go_course FOREIGN KEY (course_id) REFERENCES go_course (course_id) ON DELETE CASCADE,
        CONSTRAINT fk_go_class_room FOREIGN KEY (room_id) REFERENCES go_room (room_id) ON DELETE SET NULL,
        CONSTRAINT fk_go_class_practice_room FOREIGN KEY (practice_room_id) REFERENCES go_room (room_id) ON DELETE SET NULL
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_class;

-- +goose StatementEnd