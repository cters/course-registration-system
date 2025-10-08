-- name: CreateClass :one
INSERT INTO go_class (semester_id, course_id, class_semester, group_class, instructor_id, room_id)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING class_id, semester_id, course_id, class_semester, group_class, instructor_id, room_id, created_at, updated_at;

-- name: ListClasses :many
SELECT * FROM go_class;

-- name: GetClassByID :one
SELECT * FROM go_class WHERE class_id = $1;

-- name: GetClassesBySemester :many
SELECT class_id, semester_id, course_id, class_semester, group_class, instructor_id, room_id
FROM go_class
WHERE semester_id = $1;

-- name: GetClassesByCourse :many
SELECT class_id, semester_id, course_id, class_semester, group_class, instructor_id, room_id
FROM go_class
WHERE course_id = $1;

-- name: UpdateClass :one
UPDATE go_class
SET 
    semester_id = $2,
    course_id = $3,
    class_semester = $4,
    group_class = $5,
    instructor_id = $6,
    room_id = $7,
    updated_at = CURRENT_TIMESTAMP
WHERE class_id = $1
RETURNING class_id, semester_id, course_id, class_semester, group_class, instructor_id, room_id, created_at, updated_at;

-- name: DeleteClass :exec
DELETE FROM go_class
WHERE class_id = $1;

-- name: GetClassesByRoom :many
-- SELECT class_id, semester_id, course_id, class_semester, group_class, instructor_id, room_id
-- FROM go_class
-- WHERE room_id = $1;

-- name: CountClassesBySemester :many
-- SELECT semester_id, COUNT(*) AS class_count
-- FROM go_class
-- GROUP BY semester_id;

-- name: GetClassWithCourseDetails :many
-- SELECT gc.class_id, gc.class_semester, gc.group_class, gc.instructor_id, gc.room_id, gco.course_name
-- FROM go_class gc
-- JOIN go_course gco ON gc.course_id = gco.course_id;

