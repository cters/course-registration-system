-- +goose Up
-- +goose StatementBegin

-- Semesters (DATE), có thể có >1 active (bạn muốn bỏ ràng buộc)
INSERT INTO go_semester (semester_code, semester_name, start_date, end_date, is_active) VALUES
  ('20251', 'Học kỳ 1 Năm học 2025-2026', '2025-07-01', '2026-01-15', true),
  ('20252', 'Học kỳ 2 Năm học 2025-2026', '2026-02-01', '2026-06-15', false),
  ('20241', 'Học kỳ 1 Năm học 2024-2025', '2024-09-01', '2025-01-15', false)
ON CONFLICT (semester_code) DO NOTHING;

-- Registration periods (TIMESTAMPTZ, luôn ghi offset +07:00)
-- Chèn trực tiếp với CTE để lấy ID đã insert
WITH inserted_semesters AS (
  SELECT semester_id, semester_code FROM go_semester 
  WHERE semester_code IN ('20251', '20252', '20241')
),
period_data AS (
  VALUES
    ('20251','Đợt đăng ký chính HK1-2025','Đợt đăng ký chính thức cho sinh viên năm 3 và năm 4',
      TIMESTAMPTZ '2025-08-15 00:00:00+07', TIMESTAMPTZ '2025-08-30 23:59:59+07', false),
    ('20251','Đợt đăng ký bổ sung HK1-2025','Đợt đăng ký bổ sung cho sinh viên chưa đăng ký đủ môn',
      TIMESTAMPTZ '2025-09-01 00:00:00+07', TIMESTAMPTZ '2025-09-10 23:59:59+07', false),
    ('20252','Đợt đăng ký chính HK2-2025','Đợt đăng ký chính thức cho học kỳ 2',
      TIMESTAMPTZ '2025-12-15 00:00:00+07', TIMESTAMPTZ '2025-12-30 23:59:59+07', false),
    ('20251','Đợt đăng ký test','Đợt đăng ký để test chức năng open/close',
      TIMESTAMPTZ '2025-07-01 00:00:00+07', TIMESTAMPTZ '2025-07-31 23:59:59+07', true)
)
INSERT INTO go_registration_periods (semester_id, period_name, period_description, start_date, end_date, is_active)
SELECT s.semester_id, p.period_name, p.period_description, p.start_ts, p.end_ts, p.is_active
FROM period_data AS p(
  semester_code      ,
  period_name        ,
  period_description ,
  start_ts           ,
  end_ts             ,
  is_active          
)
JOIN inserted_semesters s ON s.semester_code = p.semester_code
ON CONFLICT DO NOTHING;

-- Registrations (TIMESTAMPTZ, join để lấy period_id)
WITH registration_data AS (
  VALUES
  ('L01','2212001', 1, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 10:30:00+07'),
  ('L02','2212002', 2, 2, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 11:15:00+07'),
  ('L01','2212003', 3, 3, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 09:00:00+07'),
  ('L03','2212004', 4, 1, 'canceled','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 14:20:00+07'),

  -- Student 2212001 nhiều lớp (period 1)
  ('L02','2212001', 2, 2, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 11:30:00+07'),
  ('L03','2212001', 3, 3, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 12:00:00+07'),
  ('L01','2212001', 4, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 08:30:00+07'),

  -- Student 2212002 nhiều lớp (period 1)
  ('L01','2212002', 1, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 10:45:00+07'),
  ('L03','2212002', 3, 3, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 12:15:00+07'),
  ('L02','2212002', 4, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 09:15:00+07'),

  -- Student 2212003 nhiều lớp (period 1)
  ('L02','2212003', 2, 2, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 09:30:00+07'),
  ('L03','2212003', 4, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 10:00:00+07'),

  -- Period 2
  ('L01','2212005', 5, 2, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 08:45:00+07'),
  ('L02','2212001', 6, 3, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 10:30:00+07'),

  -- Student 2212005 nhiều lớp (period 2)
  ('L02','2212005', 6, 3, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 09:00:00+07'),
  ('L03','2212005', 1, 1, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 09:30:00+07'),
  ('L01','2212005', 2, 2, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-03 08:00:00+07'),

  -- Student 2212001 nhiều lớp (period 2)
  ('L01','2212001', 5, 2, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 08:30:00+07'),
  ('L03','2212001', 1, 1, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 11:00:00+07'),

  -- Bổ sung cho period 1
  ('L01','2212002', 1, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-18 09:00:00+07'),
  ('L02','2212002', 2, 2, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-18 09:30:00+07'),
  ('L03','2212002', 3, 3, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-18 10:00:00+07'),
  ('L01','2212002', 4, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-18 10:30:00+07'),

  ('L02','2212003', 2, 2, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-19 08:00:00+07'),
  ('L03','2212003', 3, 3, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-19 08:30:00+07'),
  ('L01','2212003', 4, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-19 09:00:00+07')
),
period_ids AS (
  SELECT p.period_id, p.period_name, s.semester_code
  FROM go_registration_periods p
  JOIN go_semester s ON s.semester_id = p.semester_id
  WHERE s.semester_code IN ('20251', '20252')
)
INSERT INTO go_registration (group_class, student_id, class_id, course_id, registration_status, period_id, registration_date)
SELECT seed.group_class, seed.student_id, seed.class_id, seed.course_id, seed.registration_status, p.period_id, seed.reg_ts
FROM registration_data AS seed(
  group_class        ,
  student_id         ,
  class_id           ,
  course_id          ,
  registration_status ,
  semester_code      ,
  period_name        ,
  reg_ts             
)
JOIN period_ids p ON p.semester_code = seed.semester_code AND p.period_name = seed.period_name
ON CONFLICT DO NOTHING;

-- Logs (tạo dựa trên các bản ghi vừa có, không hard-code id)
-- Sử dụng JOIN với các bảng đã có dữ liệu
INSERT INTO go_registration_logs (registration_id, action)
SELECT r.registration_id,
       'SV '|| r.student_id || ' đăng ký course '|| r.course_id || ' - class '|| r.class_id || ' - nhóm '|| r.group_class
FROM go_registration r
JOIN go_registration_periods p ON p.period_id = r.period_id
JOIN go_semester s ON s.semester_id = p.semester_id
WHERE s.semester_code IN ('20251','20252')
ON CONFLICT DO NOTHING;

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

-- Xoá logs liên quan các semester seed
DELETE FROM go_registration_logs
WHERE registration_id IN (
  SELECT r.registration_id
  FROM go_registration r
  JOIN go_registration_periods p ON p.period_id = r.period_id
  JOIN go_semester s ON s.semester_id = p.semester_id
  WHERE s.semester_code IN ('20251','20252')
);

-- Xoá registrations của các periods seed
DELETE FROM go_registration
WHERE period_id IN (
  SELECT p.period_id
  FROM go_registration_periods p
  JOIN go_semester s ON s.semester_id = p.semester_id
  WHERE s.semester_code IN ('20251','20252')
);

-- Xoá periods seed
DELETE FROM go_registration_periods
WHERE (semester_id, period_name) IN (
  ((SELECT semester_id FROM go_semester WHERE semester_code='20251'),'Đợt đăng ký chính HK1-2025'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20251'),'Đợt đăng ký bổ sung HK1-2025'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20251'),'Đợt đăng ký test'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20252'),'Đợt đăng ký chính HK2-2025')
);

-- Xoá semesters seed
DELETE FROM go_semester WHERE semester_code IN ('20251','20252','20241');

-- +goose StatementEnd