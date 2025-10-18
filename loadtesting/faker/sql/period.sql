DELETE FROM go_registration_periods;
DELETE FROM go_semester;

INSERT INTO go_semester (
  semester_id,
  semester_code,
  semester_name,
  start_date,
  end_date,
  is_active
) VALUES
  (101, '251', 'Học kỳ 1 năm học 2025-2026', '2025-10-01T00:00:00Z', '2026-01-15T23:59:59Z', TRUE);

INSERT INTO go_registration_periods (
  semester_id,
  period_name,
  period_description,
  start_date,
  end_date,
  is_active
) VALUES
  (101, 'Đợt đăng ký học kỳ 1', 'Đợt đăng ký chính thức cho sinh viên', '2025-10-28T10:00:00Z', '2025-11-5T10:00:00Z', TRUE)