DELETE FROM go_user where user_id in (select user_id from go_student);

\COPY go_user (
  user_id,
  user_account,
  user_password,
  user_email,
  user_name,
  user_phone,
  user_salt,
  user_gender,
  user_identity_card
) from '../data/users.csv' DELIMITER ',' CSV HEADER;

\COPY go_student (
  student_id,
  student_credit,
  student_enrollment_year,
  student_admission_date,
  student_gpa,
  student_department_id,
  user_id
) from '../data/students.csv' DELIMITER ',' CSV HEADER;