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
    ('20251', 'Đợt đăng ký cuối HK1-2025', 'Đợt đăng ký kéo dài 2 tuần cho sinh viên còn thiếu môn hoặc điều chỉnh lịch học', 
    TIMESTAMPTZ '2025-12-09 00:00:00+07', TIMESTAMPTZ '2025-12-22 23:59:59+07', true),
    ('20251','Đợt đăng ký chính HK1-2025','Đợt đăng ký chính thức cho sinh viên năm 3 và năm 4',
      TIMESTAMPTZ '2025-08-15 00:00:00+07', TIMESTAMPTZ '2025-08-30 23:59:59+07', true),
    ('20251','Đợt đăng ký bổ sung HK1-2025','Đợt đăng ký bổ sung cho sinh viên chưa đăng ký đủ môn',
      TIMESTAMPTZ '2025-09-01 00:00:00+07', TIMESTAMPTZ '2025-09-10 23:59:59+07', true),
    ('20252','Đợt đăng ký chính HK2-2025','Đợt đăng ký chính thức cho học kỳ 2',
      TIMESTAMPTZ '2025-12-15 00:00:00+07', TIMESTAMPTZ '2025-12-30 23:59:59+07', true),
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
  -- =========================
  -- PERIOD 1 — Main 20251
  -- =========================

  -- Student 2212001 đăng ký 2 lớp hợp lệ
  ('L01','2212001', 1, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 10:30:00+07', 'MT1003', 4),
  ('L02','2212001', 4, 1, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 11:30:00+07', 'MT1003', 4),

  -- Student 2212002 đăng ký lớp của course 2
  ('L01','2212002', 2, 2, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 10:45:00+07', 'CO1007', 4),
  ('L02','2212002', 5, 2, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-16 11:50:00+07', 'CO1007', 4),

  -- Student 2212003 đăng ký course 3
  ('L01','2212003', 3, 3, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 09:00:00+07', 'SP1031', 3),
  ('L02','2212003', 6, 3, 'success','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 09:40:00+07', 'SP1031', 3),

  -- Student 2212004 đăng ký course 1 (hủy sau đó)
  ('L03','2212004', 7, 1, 'canceled','20251','Đợt đăng ký chính HK1-2025', TIMESTAMPTZ '2025-08-17 14:20:00+07', 'MT1003', 4),

  -- =========================
  -- PERIOD 2 — Supplement 20251
  -- =========================

  -- Student 2212005
  ('L01','2212005', 1, 1, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 08:45:00+07', 'MT1003', 4),
  ('L02','2212005', 4, 1, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 09:30:00+07', 'MT1003', 4),

  -- Student 2212001 bổ sung 1 lớp course 2
  ('L03','2212001', 8, 2, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 11:00:00+07', 'CO1007', 4),

  -- Student 2212002 bổ sung 1 lớp của course 3 (L02)
  ('L02','2212002', 6, 3, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 09:15:00+07', 'SP1031', 3)
),
period_ids AS (
  SELECT p.period_id, p.period_name, s.semester_code
  FROM go_registration_periods p
  JOIN go_semester s ON s.semester_id = p.semester_id
  WHERE s.semester_code IN ('20251', '20252')
)
INSERT INTO go_registration (group_class, student_id, class_id, course_id, registration_status, period_id, registration_date, subject_id, subject_credits)
SELECT seed.group_class, seed.student_id, seed.class_id, seed.course_id, seed.registration_status, p.period_id, seed.reg_ts, seed.subject_id, seed.subject_credits
FROM registration_data AS seed(
  group_class        ,
  student_id         ,
  class_id           ,
  course_id          ,
  registration_status ,
  semester_code      ,
  period_name        ,
  reg_ts             ,
  subject_id         ,
  subject_credits    
)
JOIN period_ids p ON p.semester_code = seed.semester_code AND p.period_name = seed.period_name
ON CONFLICT DO NOTHING;

-- Registration Count (Initialize for atomic increment/decrement operations)
-- Class IDs 1-8 from course-service seed data
INSERT INTO go_registration_count (class_id, registration_count, created_at, updated_at)
VALUES
  -- Course 1 (MT1003) - Classes 1, 4, 7
  (1, 0, NOW(), NOW()),   -- MT1003 L01 - capacity 50
  (4, 0, NOW(), NOW()),   -- MT1003 L02 - capacity 50
  (7, 0, NOW(), NOW()),   -- MT1003 L03 - capacity 50
  
  -- Course 2 (CO1007) - Classes 2, 5, 8
  (2, 0, NOW(), NOW()),   -- CO1007 L01 - capacity 45
  (5, 0, NOW(), NOW()),   -- CO1007 L02 - capacity 45
  (8, 0, NOW(), NOW()),   -- CO1007 L03 - capacity 45
  
  -- Course 3 (SP1031) - Classes 3, 6
  (3, 0, NOW(), NOW()),   -- SP1031 L01 - capacity 40
  (6, 0, NOW(), NOW())    -- SP1031 L02 - capacity 40
ON CONFLICT (class_id) DO NOTHING;

-- Student Semester Credits (tính toán DISTINCT subject per semester)
-- Rule: Mỗi subject chỉ tính 1 lần / semester, không phụ thuộc period
WITH registration_valid AS (
  SELECT DISTINCT
    r.student_id,
    s.semester_id,
    r.subject_id,
    r.subject_credits
  FROM go_registration r
  JOIN go_registration_periods p ON p.period_id = r.period_id
  JOIN go_semester s ON s.semester_id = p.semester_id
  WHERE r.registration_status = 'success'
    AND s.semester_code IN ('20251', '20252')
),
student_semester_totals AS (
  SELECT 
    student_id,
    semester_id,
    SUM(subject_credits) as total_credits,
    21 as max_credits  -- Max credits per semester
  FROM registration_valid
  GROUP BY student_id, semester_id
)
INSERT INTO go_student_semester_credit (student_id, semester_id, total_credits, max_credits)
SELECT student_id, semester_id, total_credits, max_credits
FROM student_semester_totals
ON CONFLICT (student_id, semester_id) DO UPDATE
SET total_credits = EXCLUDED.total_credits,
    max_credits = EXCLUDED.max_credits,
    updated_at = NOW();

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

-- Xoá student semester credits
DELETE FROM go_student_semester_credit
WHERE semester_id IN (
  SELECT s.semester_id
  FROM go_semester s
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

-- Xoá registration count (classes 1-8)
DELETE FROM go_registration_count WHERE class_id IN (1, 2, 3, 4, 5, 6, 7, 8);

-- Xoá semesters seed
DELETE FROM go_semester WHERE semester_code IN ('20251','20252','20241');

-- +goose StatementEnd