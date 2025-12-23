-- name: CreateClass :one
INSERT INTO go_class (semester_id, course_id, class_semester, group_class, room_id, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, subject_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
RETURNING class_id, semester_id, course_id, subject_id, class_semester, group_class, room_id, class_enrollment, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, version, created_at, updated_at;

-- name: ListClasses :many
SELECT class_id, semester_id, course_id, subject_id, class_semester, group_class, room_id, class_enrollment, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, version, created_at, updated_at FROM go_class;

-- name: GetClassByID :one
SELECT class_id, semester_id, course_id, subject_id, class_semester, group_class, room_id, class_enrollment, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, version, created_at, updated_at FROM go_class WHERE class_id = $1;

-- name: GetClassesBySemester :many
SELECT class_id, semester_id, course_id, subject_id, class_semester, group_class, room_id, class_enrollment, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, version, created_at, updated_at
FROM go_class
WHERE semester_id = $1;

-- name: GetClassesByCourse :many
SELECT class_id, semester_id, course_id, subject_id, class_semester, group_class, room_id, class_enrollment, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, version, created_at, updated_at
FROM go_class
WHERE course_id = $1;

-- name: UpdateClass :one
UPDATE go_class
SET 
    semester_id = $2,
    course_id = $3,
    subject_id = $15,
    class_semester = $4,
    group_class = $5,
    room_id = $6,
    language = $7,
    theory_lecturer = $8,
    practice_lecturer = $9,
    practice_room_id = $10,
    theory_capacity = $11,
    practice_capacity = $12,
    theory_instructor_id = $13,
    practice_instructor_id = $14,
    updated_at = CURRENT_TIMESTAMP
WHERE class_id = $1
RETURNING class_id, semester_id, course_id, subject_id, class_semester, group_class, room_id, class_enrollment, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, version, created_at, updated_at;

-- name: UpdateClassAddOneEnrollment :one
UPDATE go_class
SET 
    class_enrollment = class_enrollment + 1,
    updated_at = CURRENT_TIMESTAMP
WHERE class_id = $1
  AND class_enrollment < theory_capacity
RETURNING class_id, semester_id, course_id, subject_id, class_semester, group_class, room_id, class_enrollment, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, version, created_at, updated_at;

-- name: DeleteClass :exec
DELETE FROM go_class
WHERE class_id = $1;

-- name: GetClassDetails :one
SELECT 
    gc.class_id,
    gc.semester_id,
    gc.course_id,
    gs.subject_id, 
    gs.subject_title as subject_name,
    gs.subject_credit,
    gc.language,
    gc.class_semester,
    gc.group_class,
    gc.room_id,
    gc.theory_lecturer,
    gc.practice_lecturer,
    gc.practice_room_id,
    gc.theory_capacity,
    gc.practice_capacity,
    gc.class_enrollment,
    COALESCE(gs_schedule.day_of_week_name, 'TBD') as day_of_week,
    COALESCE(gs_schedule.time_slot, 'TBD') as time_slot,
    COALESCE(gr.room_name, 'TBD') as room,
    COALESCE(gs_schedule.campus, 'Main Campus') as campus,
    COALESCE(gr_practice.room_name, 'TBD') as practice_room,
    COALESCE(gs_schedule.weeks, 'All weeks') as study_week,
    gc.theory_instructor_id,
    gc.practice_instructor_id,
    gc.version,
    gc.created_at,
    gc.updated_at
FROM go_class gc
JOIN go_course gco ON gc.course_id = gco.course_id
JOIN go_subject gs ON gco.subject_id = gs.subject_id
LEFT JOIN go_schedule gs_schedule ON gc.class_id = gs_schedule.class_id
LEFT JOIN go_room gr ON gc.room_id = gr.room_id
LEFT JOIN go_room gr_practice ON gc.practice_room_id = gr_practice.room_id
WHERE gc.class_id = $1;

-- name: GetClassFact :one
SELECT 
    c.class_id,
    c.class_enrollment,
    c.theory_capacity,
    c.practice_capacity,
    c.version,
    s.subject_id,
    s.subject_credit,
    s.subject_level
FROM go_class c 
INNER JOIN go_subject s ON c.subject_id = s.subject_id
WHERE c.class_id = $1;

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

