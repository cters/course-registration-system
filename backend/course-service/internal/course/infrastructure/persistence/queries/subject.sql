-- name: GetAllSubject :many
SELECT * FROM go_subject;

-- name: GetSubjectById :one
SELECT * FROM go_subject WHERE subject_id = $1;

-- name: CheckSubjectExist :one
SELECT COUNT(*) FROM go_subject WHERE subject_id = $1;

-- name: SearchSubjectsByCode :many
SELECT subject_id, subject_title, subject_credit, subject_note FROM go_subject 
WHERE subject_id ILIKE '%' || CAST($1 AS TEXT) || '%'
    OR subject_title ILIKE '%' || CAST($1 AS TEXT) || '%';