DELETE FROM go_course;
DELETE FROM go_class;

\COPY go_course (course_id, subject_id, semester_id) FROM '/data/courses.csv' DELIMITER ',' CSV HEADER;

\COPY go_class (class_id, semester_id, course_id, subject_id, class_semester, group_class, theory_capacity, practice_capacity, room_id) FROM '/data/classes.csv' DELIMITER ',' CSV HEADER;

\COPY go_student_course_term (student_id, course_id, subject_id, class_id, semester_id, grade, status, subject_credits) FROM '/data/student_course_terms.csv' DELIMITER ',' CSV HEADER;