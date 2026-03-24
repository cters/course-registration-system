-- +goose Up
-- +goose StatementBegin

-- Semesters (DATE)
INSERT INTO go_semester (semester_code, semester_name, start_date, end_date, is_active) VALUES
  ('20251', 'Học kỳ 1 Năm học 2025-2026', '2025-07-01', '2026-01-15', false),
  ('20252', 'Học kỳ 2 Năm học 2025-2026', '2026-01-13', '2026-06-15', true),
  ('20241', 'Học kỳ 1 Năm học 2024-2025', '2024-09-01', '2025-01-15', false),
  ('20253', 'Học kỳ hè 2026', '2026-05-15', '2026-08-31', false)
ON CONFLICT (semester_code) DO NOTHING;

-- Registration periods (TIMESTAMPTZ, luôn ghi offset +07:00)
WITH inserted_semesters AS (
  SELECT semester_id, semester_code FROM go_semester 
  WHERE semester_code IN ('20251', '20252', '20241', '20253')
),
period_data AS (
  VALUES
    ('20251', 'Đợt đăng ký cuối HK1-2025', 'Đợt đăng ký kéo dài 2 tuần cho sinh viên còn thiếu môn hoặc điều chỉnh lịch học', 
    TIMESTAMPTZ '2025-12-09 00:00:00+07', TIMESTAMPTZ '2025-12-22 23:59:59+07', false),
    ('20251','Đợt đăng ký chính HK1-2025','Đợt đăng ký chính thức cho sinh viên năm 3 và năm 4',
      TIMESTAMPTZ '2025-08-15 00:00:00+07', TIMESTAMPTZ '2025-08-30 23:59:59+07', false),
    ('20251','Đợt đăng ký bổ sung HK1-2025','Đợt đăng ký bổ sung cho sinh viên chưa đăng ký đủ môn',
      TIMESTAMPTZ '2025-09-01 00:00:00+07', TIMESTAMPTZ '2025-09-10 23:59:59+07', false),
    ('20252','Đợt đăng ký chính HK2-2025','Đợt đăng ký chính thức cho học kỳ 2',
      TIMESTAMPTZ '2025-12-15 00:00:00+07', TIMESTAMPTZ '2025-12-30 23:59:59+07', false),
    ('20251','Đợt đăng ký test','Đợt đăng ký để test chức năng open/close',
      TIMESTAMPTZ '2025-07-01 00:00:00+07', TIMESTAMPTZ '2025-07-31 23:59:59+07', false),
    ('20252','Đợt đăng ký chính hè 2026','Đợt đăng ký chính thức cho học kỳ hè 20253',
      TIMESTAMPTZ '2026-01-26 00:00:00+07', TIMESTAMPTZ '2026-05-31 23:59:59+07', false),
    ('20253','Đợt đăng ký chính hè 2026','Đợt đăng ký chính thức cho học kỳ hè',
      TIMESTAMPTZ '2026-04-01 00:00:00+07', TIMESTAMPTZ '2026-05-14 23:59:59+07', true),
    ('20253','Đợt đăng ký bổ sung hè 2026','Đợt đăng ký bổ sung cho sinh viên chưa đủ số tín',
      TIMESTAMPTZ '2026-05-15 00:00:00+07', TIMESTAMPTZ '2026-05-31 23:59:59+07', false)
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

  -- Student 2212001 đã đăng ký class 1 ở đợt bổ sung (test case: already registered)
  ('L03','2212001', 1, 1, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 08:00:00+07', 'MT1003', 4),

  -- Student 2212005
  ('L01','2212005', 1, 1, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 08:45:00+07', 'MT1003', 4),
  ('L02','2212005', 4, 1, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 09:30:00+07', 'MT1003', 4),

  -- Student 2212001 bổ sung 1 lớp course 2
  ('L03','2212001', 8, 2, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 11:00:00+07', 'CO1007', 4),

  -- Student 2212002 bổ sung 1 lớp của course 3 (L02)
  ('L02','2212002', 6, 3, 'success','20251','Đợt đăng ký bổ sung HK1-2025', TIMESTAMPTZ '2025-09-02 09:15:00+07', 'SP1031', 3),

  -- =========================
  -- SEMESTER 253 (SUMMER 2026) — Main period
  -- =========================

  -- Student 2212001 - Summer courses
  ('L01','2212001', 1, 1, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-02 08:00:00+07', 'MT1003', 4),

  -- Student 2212002 - Summer courses
  ('L01','2212002', 1, 1, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-02 09:00:00+07', 'MT1003', 4),
  ('L02','2212002', 2, 2, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-02 10:00:00+07', 'CO1007', 4),

  -- Student 2212003 - Summer courses
  ('L01','2212003', 1, 1, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-03 08:30:00+07', 'MT1003', 4),
  ('L01','2212003', 3, 3, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-03 09:00:00+07', 'SP1031', 3),

  -- Student 2212004 - Summer courses
  ('L02','2212004', 2, 2, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-03 10:30:00+07', 'CO1007', 4),

  -- Student 2212005 - Summer courses
  ('L02','2212005', 2, 2, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-04 08:00:00+07', 'CO1007', 4),
  ('L02','2212005', 4, 1, 'success','20253','Đợt đăng ký chính hè 2026', TIMESTAMPTZ '2026-04-04 09:00:00+07', 'MT1003', 4)
),
period_ids AS (
  SELECT p.period_id, p.period_name, s.semester_code
  FROM go_registration_periods p
  JOIN go_semester s ON s.semester_id = p.semester_id
  WHERE s.semester_code IN ('20251', '20252', '20253')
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

-- Registration Count Shards (5 shards per class, capacity distributed evenly)
-- Shard capacities: base = floor(theory_capacity / 5), first (capacity % 5) shards get +1
-- Note: registration_count starts at 0; actual distribution across shards happens at runtime via Go code
-- Class capacities from course.go_class:
--   class_id 1,4,7,9,12: theory_capacity=50 → [10,10,10,10,10]
--   class_id 2,5,8,10,13: theory_capacity=45 → [9,9,9,9,9]
--   class_id 3,6,11: theory_capacity=40 → [8,8,8,8,8]
WITH class_shard_data AS (
  VALUES
    (1, 5, 0, 10), (1, 5, 1, 10), (1, 5, 2, 10), (1, 5, 3, 10), (1, 5, 4, 10),
    (2, 5, 0, 9),  (2, 5, 1, 9),  (2, 5, 2, 9),  (2, 5, 3, 9),  (2, 5, 4, 9),
    (3, 5, 0, 8),  (3, 5, 1, 8),  (3, 5, 2, 8),  (3, 5, 3, 8),  (3, 5, 4, 8),
    (4, 5, 0, 10), (4, 5, 1, 10), (4, 5, 2, 10), (4, 5, 3, 10), (4, 5, 4, 10),
    (5, 5, 0, 9),  (5, 5, 1, 9),  (5, 5, 2, 9),  (5, 5, 3, 9),  (5, 5, 4, 9),
    (6, 5, 0, 8),  (6, 5, 1, 8),  (6, 5, 2, 8),  (6, 5, 3, 8),  (6, 5, 4, 8),
    (7, 5, 0, 10), (7, 5, 1, 10), (7, 5, 2, 10), (7, 5, 3, 10), (7, 5, 4, 10),
    (8, 5, 0, 9),  (8, 5, 1, 9),  (8, 5, 2, 9),  (8, 5, 3, 9),  (8, 5, 4, 9)
)
INSERT INTO go_registration_count (class_id, shard_id, registration_count, max_capacity)
SELECT 
  csd.class_id,
  csd.shard_id,
  0 as registration_count,
  csd.max_capacity
FROM class_shard_data AS csd(class_id, num_shards, shard_id, max_capacity)
ON CONFLICT (class_id, shard_id) DO UPDATE
SET registration_count = 0,
    max_capacity = EXCLUDED.max_capacity;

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
    AND s.semester_code IN ('20251', '20252', '20253')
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
WHERE s.semester_code IN ('20251','20252','20253')
ON CONFLICT DO NOTHING;

-- Đồng bộ lại registration_count theo số lượng registration thực tế trong seed
WITH actual_counts AS (
  SELECT class_id, COUNT(*) as cnt
  FROM go_registration
  WHERE registration_status = 'success'
  GROUP BY class_id
)
UPDATE go_registration_count grc
SET registration_count = ac.cnt
FROM actual_counts ac
WHERE grc.class_id = ac.class_id
AND grc.shard_id = 0; -- just put all count into shard 0 for seed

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
  WHERE s.semester_code IN ('20251','20252','20253')
);

-- Xoá student semester credits
DELETE FROM go_student_semester_credit
WHERE semester_id IN (
  SELECT s.semester_id
  FROM go_semester s
  WHERE s.semester_code IN ('20251','20252','20253')
);

-- Xoá registrations của các periods seed
DELETE FROM go_registration
WHERE period_id IN (
  SELECT p.period_id
  FROM go_registration_periods p
  JOIN go_semester s ON s.semester_id = p.semester_id
  WHERE s.semester_code IN ('20251','20252','20253')
);

-- Xoá periods seed
DELETE FROM go_registration_periods
WHERE (semester_id, period_name) IN (
  ((SELECT semester_id FROM go_semester WHERE semester_code='20251'),'Đợt đăng ký chính HK1-2025'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20251'),'Đợt đăng ký bổ sung HK1-2025'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20251'),'Đợt đăng ký test'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20252'),'Đợt đăng ký chính HK2-2025'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20253'),'Đợt đăng ký chính hè 2026'),
  ((SELECT semester_id FROM go_semester WHERE semester_code='20253'),'Đợt đăng ký bổ sung hè 2026')
);

-- Xoá registration count (classes 1-8)
DELETE FROM go_registration_count WHERE class_id IN (1, 2, 3, 4, 5, 6, 7, 8);

-- Xoá semesters seed
DELETE FROM go_semester WHERE semester_code IN ('20251','20252','20241','20253');

-- +goose StatementEnd