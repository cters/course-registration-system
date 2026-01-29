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

-- name: RecalculateDistinctCreditsForSemester :exec
-- Recalculates DISTINCT subject credits for a student in a semester
-- This is the main query used after enrollment/withdrawal/change-class
WITH registration_valid AS (
    SELECT DISTINCT
        r.student_id,
        p.semester_id,
        r.subject_id,
        r.subject_credits
    FROM go_registration r
    JOIN go_registration_periods p ON p.period_id = r.period_id
    WHERE r.student_id = $1
        AND p.semester_id = $2
        AND r.registration_status = 'success'
),
semester_totals AS (
    SELECT
        $1::varchar as std_id,
        $2::int as sem_id,
        COALESCE(SUM(subject_credits), 0)::int as total_credits
    FROM registration_valid
)
INSERT INTO go_student_semester_credit (
    student_id,
    semester_id,
    total_credits,
    max_credits,
    created_at,
    updated_at
)
SELECT
    std_id,
    sem_id,
    total_credits,
    COALESCE((
        SELECT max_credits FROM go_student_semester_credit 
        WHERE student_id = std_id AND semester_id = sem_id
    ), 21),
    NOW(),
    NOW()
FROM semester_totals
ON CONFLICT (student_id, semester_id) 
DO UPDATE 
SET total_credits = EXCLUDED.total_credits,
    updated_at = NOW();

-- name: AtomicIncrementStudentCredits :execrows
INSERT INTO go_student_semester_credit 
    (student_id, semester_id, total_credits, max_credits, created_at, updated_at)
VALUES 
    ($1, $2, $3, $4, NOW(), NOW()) -- $3 is the new class credits, $4 is student's max limit
ON CONFLICT (student_id, semester_id) 
DO UPDATE SET 
    total_credits = go_student_semester_credit.total_credits + EXCLUDED.total_credits,
    updated_at = NOW()
WHERE 
    (go_student_semester_credit.total_credits + EXCLUDED.total_credits) <= go_student_semester_credit.max_credits;

-- name: IncrementStudentCredits :exec
INSERT INTO go_student_semester_credit 
    (student_id, semester_id, total_credits, max_credits, created_at, updated_at)
VALUES 
    ($1, $2, $3, $4, NOW(), NOW())
ON CONFLICT (student_id, semester_id) 
DO UPDATE SET 
    total_credits = go_student_semester_credit.total_credits + EXCLUDED.total_credits,
    updated_at = NOW();

-- name: AtomicDecrementStudentCredits :execrows
UPDATE go_student_semester_credit
SET 
    total_credits = total_credits - $3,
    updated_at = NOW()
WHERE 
    student_id = $1
    AND semester_id = $2
    AND total_credits >= $3;

-- name: DecrementStudentCredits :exec
UPDATE go_student_semester_credit
SET 
    total_credits = total_credits - $3,
    updated_at = NOW()
WHERE 
    student_id = $1
    AND semester_id = $2;