-- name: UpsertStudentSemesterCredit :exec
-- Updates or inserts semester credit aggregate for a student
INSERT INTO go_student_semester_credit (
    student_id,
    semester_id,
    total_credits,
    max_credits,
    created_at,
    updated_at
)
VALUES ($1, $2, $3, $4, NOW(), NOW())
ON CONFLICT (student_id, semester_id) 
DO UPDATE 
SET total_credits = EXCLUDED.total_credits,
    updated_at = NOW();

-- name: GetStudentSemesterCredit :one
-- Fetches semester credit info for a student
SELECT 
    total_credits
FROM go_student_semester_credit
WHERE student_id = $1 AND semester_id = $2;

-- name: DeleteStudentSemesterCredit :exec
-- Removes semester credit record (on semester close or student deletion)
DELETE FROM go_student_semester_credit
WHERE student_id = $1 AND semester_id = $2;

-- name: IncrementStudentCredits :exec
INSERT INTO go_student_semester_credit 
    (student_id, semester_id, total_credits, max_credits, created_at, updated_at)
VALUES 
    ($1, $2, $3, $4, NOW(), NOW())
ON CONFLICT (student_id, semester_id) 
DO UPDATE SET 
    total_credits = go_student_semester_credit.total_credits + EXCLUDED.total_credits,
    updated_at = NOW();

-- name: DecrementStudentCredits :exec
UPDATE go_student_semester_credit
SET 
    total_credits = total_credits - $3,
    updated_at = NOW()
WHERE 
    student_id = $1
    AND semester_id = $2;

-- name: BulkIncrementStudentCredits :exec
INSERT INTO go_student_semester_credit
    (student_id, semester_id, total_credits, max_credits, created_at, updated_at)
SELECT
    unnest(@student_ids::varchar[]),
    unnest(@semester_ids::int[]),
    unnest(@credits::int[]),
    unnest(@max_credits::int[]),
    NOW(),
    NOW()
ON CONFLICT (student_id, semester_id)
DO UPDATE SET
    total_credits = go_student_semester_credit.total_credits + EXCLUDED.total_credits,
    updated_at    = NOW()
WHERE go_student_semester_credit.total_credits + EXCLUDED.total_credits
      <= go_student_semester_credit.max_credits;