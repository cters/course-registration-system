-- +goose Up
-- +goose StatementBegin
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE
    IF NOT EXISTS go_subject (
        subject_id VARCHAR(10) PRIMARY KEY,
        subject_title VARCHAR(255) NOT NULL,
        subject_credit SMALLINT NOT NULL CHECK (subject_credit >= 0),
        subject_graduation_type VARCHAR(50),
        subject_type VARCHAR(50) NOT NULL DEFAULT 'NORMAL', -- NORMAL, GRADUATION, INTERSHIP, THESIS
        subject_level SMALLINT NOT NULL DEFAULT 1 CHECK (subject_level > 0),
        subject_required_accumulated_credit_ratio DECIMAL(8,2) NOT NULL DEFAULT 0.0 CHECK (subject_required_accumulated_credit_ratio >= 0),
        subject_foreign_language_required BOOLEAN NOT NULL DEFAULT FALSE,
        subject_note VARCHAR(255)
    );

CREATE INDEX idx_subject_id_trgm ON go_subject USING GIN (subject_id gin_trgm_ops);

CREATE INDEX idx_subject_title_trgm ON go_subject USING GIN (subject_title gin_trgm_ops);

COMMENT ON TABLE go_subject IS 'Represents academic courses offered at HCMUT. This is an academic unit entity storing metadata about all subjects/courses in the university curriculum, including their credit values, academic level, classification type, and enrollment prerequisites.';

COMMENT ON COLUMN go_subject.subject_id IS 'Unique course code identifier. Primary key format is typically 5-10 characters, e.g., "CO1005" for Discrete Mathematics or "MA1001" for Calculus I. Used to reference and enroll students.';

COMMENT ON COLUMN go_subject.subject_title IS 'Display name of the course. Examples: "Discrete Mathematics", "Data Structures", "Linear Algebra". Full human-readable course title used in academic transcripts and course catalogs.';

COMMENT ON COLUMN go_subject.subject_credit IS 'Number of credit hours awarded upon course completion. Non-negative integer value (0 or positive). Most courses are 3 or 4 credits; 0-credit courses are used for non-credit activities.';

COMMENT ON COLUMN go_subject.subject_graduation_type IS 'Categorizes the course within the graduation/degree plan structure. Examples: "GENERAL_EDUCATION", "CORE_REQUIRED", "MAJOR_ELECTIVE", "MAJOR_REQUIRED". Determines how credits count toward degree completion.';

COMMENT ON COLUMN go_subject.subject_type IS 'Classification of course delivery/content type: NORMAL (regular classroom course), GRADUATION (capstone or thesis course), INTERSHIP (internship/work placement), THESIS (thesis/research). Defaults to NORMAL.';

COMMENT ON COLUMN go_subject.subject_level IS 'Academic level/semester when course is typically offered, ranging from 1-4. Level 1 are first-year courses, 2 are second-year, 3 are third-year, 4 are fourth-year. Defaults to 1.';

COMMENT ON COLUMN go_subject.subject_required_accumulated_credit_ratio IS 'Minimum ratio (0.0 to 1.0) of total accumulated credits required before student can enroll. Example: 0.75 means student must have completed 75% of prerequisite credits. Defaults to 0.0 (no requirement).';

COMMENT ON COLUMN go_subject.subject_foreign_language_required IS 'Boolean flag indicating if course requires foreign language proficiency certification (typically English). TRUE if course is taught in English or requires English competency. Defaults to FALSE.';

COMMENT ON COLUMN go_subject.subject_note IS 'Free-form text field for additional course information. Examples: "Prerequisite: CO1001 and MA1001", "Only offered in Fall semester", "Taught in English", "Lab component required".';
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_subject_title_trgm;
DROP INDEX IF EXISTS idx_subject_id_trgm;
DROP TABLE IF EXISTS go_subject;
DROP EXTENSION IF EXISTS pg_trgm;
-- +goose StatementEnd