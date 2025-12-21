-- +goose Up
-- +goose StatementBegin
SET TIME ZONE 'Asia/Ho_Chi_Minh';
-- +goose StatementEnd

-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS go_student_period_credit (
    student_id VARCHAR(255) NOT NULL,
    period_id INT NOT NULL REFERENCES go_registration_periods(period_id) ON DELETE CASCADE,
    total_credits INT NOT NULL DEFAULT 0 CHECK (total_credits >= 0),
    max_credits INT NOT NULL DEFAULT 0 CHECK (max_credits >= 0),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    
    -- PRIMARY KEY: Uniquely identifies credit state per student per period
    PRIMARY KEY (student_id, period_id),
    
    
    -- CHECK CONSTRAINT: Maintain aggregate invariant at database level
    -- Prevents invalid states even if application logic fails
    CONSTRAINT ck_student_period_credits_within_limit 
        CHECK (total_credits <= max_credits)
);

-- INDEX: Support queries like "get all periods for student" (useful for reporting)
-- Used in: GetStudentRegisteredClassesInPeriod, credit calculations
CREATE INDEX idx_student_period_credit_student_id ON go_student_period_credit(student_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_student_period_credit CASCADE;
-- +goose StatementEnd
