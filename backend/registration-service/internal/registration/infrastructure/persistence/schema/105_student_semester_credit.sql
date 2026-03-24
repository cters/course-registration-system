-- +goose Up
-- +goose StatementBegin
SET TIME ZONE 'Asia/Ho_Chi_Minh';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS go_student_semester_credit (
    student_id VARCHAR(255) NOT NULL,
    semester_id INT NOT NULL REFERENCES go_semester(semester_id) ON DELETE CASCADE,
    total_credits INT NOT NULL DEFAULT 0 CHECK (total_credits >= 0),
    max_credits INT NOT NULL DEFAULT 20 CHECK (max_credits > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    PRIMARY KEY (student_id, semester_id),
    
    CONSTRAINT ck_student_semester_credits_within_limit 
        CHECK (total_credits <= max_credits)
);

-- Index: Hỗ trợ queries lấy sinh viên vượt quota
CREATE INDEX idx_student_semester_credit_student_id 
    ON go_student_semester_credit(student_id);

CREATE INDEX idx_student_semester_credit_semester_id 
    ON go_student_semester_credit(semester_id);

COMMENT ON TABLE go_student_semester_credit IS 'Represents a student''s credit enrollment tracking and quota management for a specific semester at HCMUT. This administrative entity records the total credits an individual student has registered for and the maximum allowed credits for that semester, enforcing enrollment load limits. Used to validate registration requests, prevent credit overload, and track semester enrollment intensity.';

COMMENT ON COLUMN go_student_semester_credit.student_id IS 'Unique identifier for the student. Part of composite primary key combined with semester_id. Foreign key reference to student identity system. Used to track credit enrollment per student across multiple semesters.';

COMMENT ON COLUMN go_student_semester_credit.semester_id IS 'References the academic semester for this credit tracking record. Foreign key to go_semester.semester_id. Part of composite primary key. Enables separate credit quotas for different semesters (e.g., normal semester vs. summer).';

COMMENT ON COLUMN go_student_semester_credit.total_credits IS 'Sum of credit hours the student has successfully registered for in this semester. Non-negative integer (0 or positive). Updated as student enrolls in or drops courses. Must not exceed max_credits per CHECK constraint.';

COMMENT ON COLUMN go_student_semester_credit.max_credits IS 'Maximum allowed credit hours the student is permitted to register for in this semester. Positive integer (typically 18-24). Defaults to 20. Enforces institutional enrollment load policies. Can vary by student academic standing or program requirements.';

COMMENT ON COLUMN go_student_semester_credit.created_at IS 'Audit timestamp recording when this student-semester credit record was created in the system. Stored in Asia/Ho_Chi_Minh timezone. Automatically set to current timestamp at insertion.';

COMMENT ON COLUMN go_student_semester_credit.updated_at IS 'Audit timestamp recording the last modification time of this credit tracking record. Stored in Asia/Ho_Chi_Minh timezone. Updated whenever total_credits or max_credits change (course registration, drop, or policy adjustment).';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_student_semester_credit CASCADE;
-- +goose StatementEnd
