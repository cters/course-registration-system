-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_course (
        course_id SERIAL PRIMARY KEY,
        subject_id VARCHAR(20) NOT NULL,
        course_semester VARCHAR(5) NOT NULL,
        course_max_slot SMALLINT NOT NULL DEFAULT 2000 CHECK (course_max_slot > 0),
        course_current_slot SMALLINT NOT NULL DEFAULT 0 CHECK (course_current_slot >= 0),
        course_created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        course_updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        CONSTRAINT fk_go_cousre_go_subject FOREIGN KEY (subject_id) REFERENCES go_subject (subject_id) ON DELETE CASCADE,
        CONSTRAINT chk_current_slot CHECK (course_current_slot <= course_max_slot)
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_course;

-- +goose StatementEnd