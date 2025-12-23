DELETE FROM go_course;
DELETE FROM go_class;

\COPY go_course (
  course_id,
  subject_id,
  semester_id,
) from '../data/courses.csv' DELIMITER ',' CSV HEADER;

\COPY go_class (
  class_id,
  semester_id,
  course_id,
  subject_id,
  class_semester,
  group_class,
  theory_capacity,
  practice_capacity,
  room_id
) from '../data/classes.csv' DELIMITER ',' CSV HEADER;