DELETE FROM go_registration;
DELETE FROM go_student_semester_credit;

\COPY go_registration_count (class_id, shard_id, registration_count, max_capacity) FROM '/data/registration_count.csv' DELIMITER ',' CSV HEADER;