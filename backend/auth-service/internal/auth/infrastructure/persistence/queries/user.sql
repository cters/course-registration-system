-- name: GetUserByEmail :one
SELECT
    u.user_id,
    u.user_password,
    u.user_account,
    u.user_email,
    u.user_name,
    u.user_salt,
    u.user_phone,
    u.user_gender,
    u.user_address,
    u.user_status,
    u.user_identity_card,
    u.user_nationality,
    u.user_ethnicity,
    u.user_religion,
    u.user_is_foreign,
    s.student_id
FROM go_user u
LEFT JOIN go_student s ON s.user_id = u.user_id
WHERE u.user_email = $1
LIMIT 1;

-- name: GetUserById :one
SELECT
    u.user_id,
    u.user_account,
    u.user_email,
    u.user_name,
    u.user_phone,
    u.user_gender,
    u.user_address,
    u.user_status,
    u.user_identity_card,
    u.user_nationality,
    u.user_ethnicity,
    u.user_religion,
    u.user_is_foreign,
    s.student_id
FROM go_user u
LEFT JOIN go_student s ON s.user_id = u.user_id
WHERE u.user_id = $1
LIMIT 1;

-- name: AddUser :one
INSERT INTO go_user (
    user_account, user_email, user_phone, user_salt, user_name, user_password,
    user_gender, user_address, user_status, user_identity_card, user_nationality,
    user_ethnicity, user_religion, user_is_foreign, user_created_at, user_updated_at
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, NOW(), NOW()
) RETURNING user_id;

-- name: CheckUserExist :one
SELECT EXISTS(SELECT 1 FROM go_user WHERE user_email = $1);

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