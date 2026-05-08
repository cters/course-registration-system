-- Clear faker-generated course data (order respects FK constraints)
DELETE FROM go_schedule;
DELETE FROM go_student_course_term;
DELETE FROM go_class;
DELETE FROM go_course;
DELETE FROM go_room;

-- Rooms
\COPY go_room (room_id, room_name, room_building, room_capacity) FROM '/data/rooms.csv' DELIMITER ',' CSV HEADER;

-- Courses (offerings per subject per semester)
\COPY go_course (course_id, subject_id, semester_id) FROM '/data/courses.csv' DELIMITER ',' CSV HEADER;

-- Classes (sections with capacities, rooms, lecturers)
\COPY go_class (class_id, semester_id, course_id, subject_id, class_semester, group_class, theory_capacity, practice_capacity, room_id, language, theory_lecturer, practice_lecturer, theory_instructor_id, practice_instructor_id, practice_room_id) FROM '/data/classes.csv' DELIMITER ',' CSV HEADER;

-- Schedules (weekly meeting times for each class)
\COPY go_schedule (schedule_id, class_id, subject_id, class_group, day_of_week, period_start, period_end, room_id, campus, weeks, weeks_mask, time_slot, room_name, building, day_of_week_name) FROM '/data/schedules.csv' DELIMITER ',' CSV HEADER;

-- Student course terms (transcript: completed/failed prerequisites and electives)
\COPY go_student_course_term (student_id, course_id, subject_id, class_id, semester_id, grade, status, subject_credits) FROM '/data/student_course_terms.csv' DELIMITER ',' CSV HEADER;
