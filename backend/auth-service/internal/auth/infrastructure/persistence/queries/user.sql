-- name: GetUserByEmail :one
SELECT user_id, user_password, user_account, user_email, user_name, user_salt, user_phone FROM go_user WHERE user_email = $1 LIMIT 1;

-- name: GetUserById :one
SELECT user_id, user_account, user_email, user_name, user_phone FROM go_user WHERE user_id = $1 LIMIT 1;

-- name: AddUser :one
INSERT INTO go_user (
    user_account, user_email, user_phone, user_salt, user_name, user_password, user_created_at, user_updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, NOW(), NOW()
) RETURNING user_id;

-- name: CheckUserExist :one
SELECT COUNT(*) FROM go_user WHERE user_email = $1;

-- name: CheckStudentExist :one
SELECT COUNT(*) FROM go_student WHERE student_id = $1;

-- name: CheckInstructorExist :one
SELECT COUNT(*) FROM go_instructor WHERE instructor_id = $1;

-- name: CheckOperatorExist :one
SELECT COUNT(*) FROM go_operator WHERE operator_id = $1;

-- name: GetInstructorById :one
SELECT 
    i.instructor_id,
    i.instructor_department_id,
    i.instructor_hire_date,
    i.instructor_title,
    i.user_id,
    u.user_name as instructor_name,
    u.user_email as instructor_email
FROM go_instructor i
JOIN go_user u ON i.user_id = u.user_id
WHERE i.instructor_id = $1;

-- name: GetInstructorsByIds :many
SELECT 
    i.instructor_id,
    i.instructor_department_id,
    i.instructor_hire_date,
    i.instructor_title,
    i.user_id,
    u.user_name as instructor_name,
    u.user_email as instructor_email
FROM go_instructor i
JOIN go_user u ON i.user_id = u.user_id
WHERE i.instructor_id = ANY($1::varchar[]);