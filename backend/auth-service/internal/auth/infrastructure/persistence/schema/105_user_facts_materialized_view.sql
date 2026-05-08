-- +goose Up
-- +goose StatementBegin
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_user_rule_facts AS
SELECT
    u.user_id,
    s.student_id,
    u.user_account,
    u.user_email,
    u.user_status,
    u.user_is_foreign,
    d.department_id,
    d.department_code,
    d.department_name,
    s.student_type,
    s.student_status AS academic_status,
    s.student_enrollment_year AS academic_year,
    s.student_academic_level,
    s.student_english_certificate AS has_english_certificate,
    s.student_it_certificate AS has_it_certificate,
    s.student_gpa,
    s.student_credit,
    s.student_max_credits,
    s.student_program,
    s.student_warning_count,
    s.student_priority_group,
    s.student_military_education AS has_military_education,
    s.student_physical_education AS has_physical_education
FROM go_user u
LEFT JOIN go_student s ON s.user_id = u.user_id
LEFT JOIN go_department d ON d.department_id = s.student_department_id;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS uq_mv_user_rule_facts_user_id ON mv_user_rule_facts (user_id);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE UNIQUE INDEX IF NOT EXISTS uq_mv_user_rule_facts_student_id
ON mv_user_rule_facts (student_id)
WHERE student_id IS NOT NULL;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_mv_user_rule_facts_department_code ON mv_user_rule_facts (department_code);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION refresh_mv_user_rule_facts()
RETURNS VOID
LANGUAGE plpgsql
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY mv_user_rule_facts;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS refresh_mv_user_rule_facts();
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS idx_mv_user_rule_facts_department_code;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS uq_mv_user_rule_facts_student_id;
-- +goose StatementEnd

-- +goose StatementBegin
DROP INDEX IF EXISTS uq_mv_user_rule_facts_user_id;
-- +goose StatementEnd

-- +goose StatementBegin
DROP MATERIALIZED VIEW IF EXISTS mv_user_rule_facts;
-- +goose StatementEnd
