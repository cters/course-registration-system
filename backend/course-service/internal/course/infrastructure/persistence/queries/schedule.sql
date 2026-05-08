-- name: GetScheduleByClassIDs :many
SELECT 
    s.schedule_id,
    s.class_id,
    s.subject_id,
    s.class_group,
    s.day_of_week,
    s.period_start,
    s.period_end,
    s.room_id,
    s.campus,
    s.weeks,
    s.weeks_mask,

    r.room_name,
    r.room_building,

    subj.subject_title

FROM go_schedule s
LEFT JOIN go_room r 
    ON s.room_id = r.room_id
LEFT JOIN go_subject subj
    ON s.subject_id = subj.subject_id
WHERE s.class_id = ANY($1::int4[]);
