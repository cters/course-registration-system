-- +goose Up
-- +goose StatementBegin
ALTER TABLE go_class
ADD COLUMN subject_id VARCHAR(10) NOT NULL DEFAULT '0';

-- Populate subject_id from go_course (join go_class -> go_course -> get subject_id)
UPDATE go_class gc
SET subject_id = gc2.subject_id
FROM (
    SELECT gc.class_id, gco.subject_id
    FROM go_class gc
    INNER JOIN go_course gco ON gc.course_id = gco.course_id
) gc2
WHERE gc.class_id = gc2.class_id;

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin

-- Drop column
ALTER TABLE go_class
DROP COLUMN subject_id;

-- +goose StatementEnd
