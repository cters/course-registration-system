-- Queries for Student_Period_Credit aggregate management
-- Used for O(1) credit validation in high-concurrency enrollment scenarios

-- name: GetStudentPeriodCreditForUpdate :one
-- Fetch and lock aggregate row for credit validation + update
-- SKIP LOCKED behavior: returns NULL if row is locked by another transaction
-- Used in: Enroll, Withdraw, ChangeClass (critical section)
SELECT student_id, period_id, total_credits, max_credits, updated_at, created_at
FROM go_student_period_credit
WHERE student_id = $1 AND period_id = $2
FOR UPDATE SKIP LOCKED;

-- name: GetStudentPeriodCredit :one
-- Fetch aggregate without lock (read-only)
-- Used for: credit limit validation in queries, reporting
SELECT student_id, period_id, total_credits, max_credits, updated_at, created_at
FROM go_student_period_credit
WHERE student_id = $1 AND period_id = $2;

-- name: GetStudentAllPeriodCredits :many
-- Fetch all periods for a student (useful for cross-semester queries)
-- Used in: GetStudentRegisteredClassesInPeriod, credit summary queries
SELECT student_id, period_id, total_credits, max_credits, updated_at, created_at
FROM go_student_period_credit
WHERE student_id = $1
ORDER BY created_at DESC;

-- name: InsertStudentPeriodCredit :exec
-- Create new aggregate row for first enrollment in period
-- Caller must ensure row doesn't already exist (or use CreateOrUpdate)
-- Used in: Enroll (Case B: first enrollment in period)
INSERT INTO go_student_period_credit (
    student_id,
    period_id,
    total_credits,
    max_credits,
    created_at,
    updated_at
) VALUES ($1, $2, $3, $4, NOW(), NOW());

-- name: CreateOrUpdateStudentPeriodCredit :exec
-- Upsert aggregate: insert if not exists, update if exists
-- Used in: Enroll (Case B: create if first enrollment)
-- PostgreSQL specific: ON CONFLICT DO UPDATE
INSERT INTO go_student_period_credit (
    student_id,
    period_id,
    total_credits,
    max_credits,
    created_at,
    updated_at
) VALUES ($1, $2, $3, $4, NOW(), NOW())
ON CONFLICT (student_id, period_id) DO UPDATE SET
    total_credits = EXCLUDED.total_credits,
    max_credits = EXCLUDED.max_credits,
    updated_at = NOW();

-- name: UpdateStudentPeriodCredit :exec
-- Update aggregate credits and timestamp
-- Must be called within transaction that holds row lock (FOR UPDATE)
-- Used in: Enroll, Withdraw, ChangeClass (Phase 7: persist + update aggregate)
UPDATE go_student_period_credit
SET
    total_credits = $3,
    updated_at = NOW()
WHERE student_id = $1 AND period_id = $2;

-- name: UpdateStudentPeriodCreditCredits :exec
-- Update only credits column (alternative to full update)
-- Used in: High-frequency credit adjustment
UPDATE go_student_period_credit
SET
    total_credits = total_credits + $3, -- Can be negative for withdrawal
    updated_at = NOW()
WHERE student_id = $1 AND period_id = $2;

-- name: DeleteStudentPeriodCredit :exec
-- Delete aggregate row (used during semester cleanup, not in normal flow)
-- Risk: Orphan registrations if used carelessly
-- Consider: Use soft-delete (is_deleted flag) instead
DELETE FROM go_student_period_credit
WHERE student_id = $1 AND period_id = $2;

-- name: GetStudentCreditUtilization :one
-- Get credit utilization percentage for student in period
-- Query: SELECT (total_credits::float / max_credits) * 100 as utilization_percent
-- Used in: Dashboard, reporting, quota warnings
SELECT 
    student_id,
    period_id,
    total_credits,
    max_credits,
    ROUND((total_credits::float / NULLIF(max_credits, 0)) * 100, 2)::float as utilization_percent
FROM go_student_period_credit
WHERE student_id = $1 AND period_id = $2;

-- name: GetAllStudentCreditsByPeriod :many
-- Fetch all students' credits for a period (analytics, reporting)
-- Used in: Admin dashboards, period analysis
SELECT student_id, period_id, total_credits, max_credits, updated_at
FROM go_student_period_credit
WHERE period_id = $1
ORDER BY total_credits DESC
LIMIT $2 OFFSET $3;

-- name: GetStudentsPeriodCreditsAboveThreshold :many
-- Get students exceeding credit limit in a period (data quality check)
-- Used in: Audit, detecting inconsistencies
SELECT student_id, period_id, total_credits, max_credits
FROM go_student_period_credit
WHERE period_id = $1 AND total_credits > max_credits
ORDER BY total_credits DESC;

-- name: CleanupOrphanedStudentPeriodCredits :exec
-- Cleanup rows where no registrations exist (data maintenance)
-- Risk: Long running, use in off-peak hours
-- Pattern: DELETE rows where no JOIN to registrations (soft delete alternative)
DELETE FROM go_student_period_credit spc
WHERE NOT EXISTS (
    SELECT 1
    FROM go_registration r
    WHERE r.student_id = spc.student_id
    AND r.period_id = spc.period_id
);
