-- +goose Up
-- +goose StatementBegin
CREATE TABLE
    IF NOT EXISTS go_prerequisite (
        subject_id VARCHAR(10) NOT NULL,
        prerequisite_id VARCHAR(255) NOT NULL,
        prerequisite_type VARCHAR(20) CHECK (
            prerequisite_type IN ('prerequisite', 'corequisite', 'recommendation')
        ),
        PRIMARY KEY (subject_id, prerequisite_id),
        CONSTRAINT fk_go_prerequisite_subject_id FOREIGN KEY (subject_id) REFERENCES go_subject (subject_id) ON DELETE CASCADE,
        CONSTRAINT fk_go_prerequisite_requirement_id FOREIGN KEY (prerequisite_id) REFERENCES go_subject (subject_id) ON DELETE CASCADE
    );

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_prerequisite;

-- +goose StatementEnd