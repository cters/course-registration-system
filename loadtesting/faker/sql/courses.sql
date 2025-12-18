DELETE FROM go_course;
DELETE FROM go_class;

\COPY go_course (
  course_id,
  subject_id,
  semester_id,
  course_max_slot,
  course_current_slot
) from '../data/courses.csv' DELIMITER ',' CSV HEADER;

\COPY go_class (
  class_id,
  semester_id,
  course_id,
  class_semester,
  group_class,
  room_id
) from '../data/classes.csv' DELIMITER ',' CSV HEADER;