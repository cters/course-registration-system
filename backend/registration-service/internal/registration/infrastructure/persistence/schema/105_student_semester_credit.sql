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

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_student_semester_credit CASCADE;
-- +goose StatementEnd
