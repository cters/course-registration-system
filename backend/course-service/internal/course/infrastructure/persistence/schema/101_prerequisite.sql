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

COMMENT ON TABLE go_prerequisite IS 'Represents prerequisite/corequisite relationships between courses in the curriculum. This junction table defines academic requirements that must be satisfied before a student can enroll in a subject. Each row links a subject to another subject that serves as a prerequisite, corequisite, or recommendation.';

COMMENT ON COLUMN go_prerequisite.subject_id IS 'The course that requires prerequisites. Foreign key reference to go_subject.subject_id. Example: "CO2013" (Data Structures) requires "CO1005" (Discrete Mathematics).';

COMMENT ON COLUMN go_prerequisite.prerequisite_id IS 'The prerequisite/corequisite course that must be completed first. Foreign key reference to go_subject.subject_id. Combined with subject_id forms the composite primary key.';

COMMENT ON COLUMN go_prerequisite.prerequisite_type IS 'Classification of the relationship type between the two courses: "prerequisite" (must complete before enrollment), "corequisite" (must take simultaneously), "recommendation" (strongly suggested but not mandatory). Enum-like field with strict validation.';
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_prerequisite;

-- +goose StatementEnd