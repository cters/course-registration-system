-- +goose Up
-- +goose StatementBegin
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

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS go_subject;

-- +goose StatementEnd