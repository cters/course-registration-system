-- +goose Up
-- +goose StatementBegin
CREATE MATERIALIZED VIEW IF NOT EXISTS mv_subject_rule_facts AS
WITH prereq_agg AS (
    -- Gộp toàn bộ môn tiên quyết 1 lần
    SELECT subject_id, ARRAY_AGG(DISTINCT prerequisite_id ORDER BY prerequisite_id) AS arr_prereq
    FROM go_prerequisite
    WHERE prerequisite_type = 'prerequisite'
    GROUP BY subject_id
),
coreq_agg AS (
    -- Gộp toàn bộ môn song hành 1 lần
    SELECT subject_id, ARRAY_AGG(DISTINCT prerequisite_id ORDER BY prerequisite_id) AS arr_coreq
    FROM go_prerequisite
    WHERE prerequisite_type = 'corequisite'
    GROUP BY subject_id
)
SELECT
    s.subject_id,
    s.subject_title,
    s.subject_credit,
    s.subject_graduation_type,
    s.subject_type,
    s.subject_level,
    s.subject_required_accumulated_credit_ratio AS required_credit_ratio,
    s.subject_foreign_language_required AS require_foreign_language,
    
    -- Map kết quả vào, dùng COALESCE để chống NULL
    COALESCE(p.arr_prereq, ARRAY[]::VARCHAR[]) AS required_prerequisites,
    COALESCE(c.arr_coreq, ARRAY[]::VARCHAR[]) AS required_corequisites
    
FROM go_subject s
LEFT JOIN prereq_agg p ON s.subject_id = p.subject_id
LEFT JOIN coreq_agg c ON s.subject_id = c.subject_id;
-- +goose StatementEnd

-- +goose StatementBegin
-- Index chính bắt buộc phải có để hỗ trợ REFRESH CONCURRENTLY
CREATE UNIQUE INDEX IF NOT EXISTS uq_mv_subject_rule_facts_subject_id 
ON mv_subject_rule_facts (subject_id);
-- +goose StatementEnd

-- +goose StatementBegin
-- Thêm index trên các mảng để support việc tìm kiếm nếu Rule Engine cần tra truy ngược (vd: tìm tất cả các môn yêu cầu môn Toán làm tiên quyết)
CREATE INDEX IF NOT EXISTS idx_mv_subject_rule_facts_prerequisites 
ON mv_subject_rule_facts USING GIN (required_prerequisites);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION refresh_mv_subject_rule_facts()
RETURNS VOID
LANGUAGE plpgsql
AS $$
BEGIN
    REFRESH MATERIALIZED VIEW CONCURRENTLY mv_subject_rule_facts;
END;
$$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS refresh_mv_subject_rule_facts();
-- +goose StatementEnd

-- +goose StatementBegin
DROP MATERIALIZED VIEW IF EXISTS mv_subject_rule_facts CASCADE;
-- +goose StatementEnd