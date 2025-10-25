-- +goose Up
-- +goose StatementBegin

-- Insert test semesters
INSERT INTO go_semester (semester_code, semester_name, start_date, end_date, is_active) VALUES
('20251', 'Học kỳ 1 Năm học 2025-2026', '2025-09-01', '2026-01-15', true),
('20252', 'Học kỳ 2 Năm học 2025-2026', '2026-02-01', '2026-06-15', false),
('20241', 'Học kỳ 1 Năm học 2024-2025', '2024-09-01', '2025-01-15', false)
ON CONFLICT (semester_code) DO NOTHING;

-- Insert test registration periods
INSERT INTO go_registration_periods (semester_id, period_name, period_description, start_date, end_date, is_active) VALUES
(1, 'Đợt đăng ký chính HK1-2025', 'Đợt đăng ký chính thức cho sinh viên năm 3 và năm 4', '2025-08-15 00:00:00', '2025-08-30 23:59:59', false),
(1, 'Đợt đăng ký bổ sung HK1-2025', 'Đợt đăng ký bổ sung cho sinh viên chưa đăng ký đủ môn', '2025-09-01 00:00:00', '2025-09-10 23:59:59', false),
(2, 'Đợt đăng ký chính HK2-2025', 'Đợt đăng ký chính thức cho học kỳ 2', '2025-12-15 00:00:00', '2025-12-30 23:59:59', false),
(1, 'Đợt đăng ký test', 'Đợt đăng ký để test chức năng open/close', '2025-07-01 00:00:00', '2025-07-31 23:59:59', true)
ON CONFLICT DO NOTHING;

-- Insert test registrations (only if periods exist)
INSERT INTO go_registration (group_class, student_id, class_id, course_id, registration_status, period_id, registration_date) VALUES
-- Period 1 registrations (Đợt đăng ký chính HK1-2025)
('L01', 2212001, 1, 1, 'success', 1, '2025-08-16 10:30:00'),
('L02', 2212002, 2, 2, 'success', 1, '2025-08-16 11:15:00'),
('L01', 2212003, 3, 3, 'success', 1, '2025-08-17 09:00:00'),
('L03', 2212004, 4, 1, 'canceled', 1, '2025-08-17 14:20:00'),

-- Student 2212001 registers for multiple classes in period 1
('L02', 2212001, 2, 2, 'success', 1, '2025-08-16 11:30:00'),
('L03', 2212001, 3, 3, 'success', 1, '2025-08-16 12:00:00'),
('L01', 2212001, 4, 1, 'success', 1, '2025-08-17 08:30:00'),

-- Student 2212002 registers for multiple classes in period 1
('L01', 2212002, 1, 1, 'success', 1, '2025-08-16 10:45:00'),
('L03', 2212002, 3, 3, 'success', 1, '2025-08-16 12:15:00'),
('L02', 2212002, 4, 1, 'success', 1, '2025-08-17 09:15:00'),

-- Student 2212003 registers for multiple classes in period 1
('L02', 2212003, 2, 2, 'success', 1, '2025-08-17 09:30:00'),
('L03', 2212003, 4, 1, 'success', 1, '2025-08-17 10:00:00'),

-- Period 2 registrations (Đợt đăng ký bổ sung HK1-2025)
('L01', 2212005, 5, 2, 'success', 2, '2025-09-02 08:45:00'),
('L02', 2212001, 6, 3, 'success', 2, '2025-09-02 10:30:00'),

-- Student 2212005 registers for multiple classes in period 2
('L02', 2212005, 6, 3, 'success', 2, '2025-09-02 09:00:00'),
('L03', 2212005, 1, 1, 'success', 2, '2025-09-02 09:30:00'),
('L01', 2212005, 2, 2, 'success', 2, '2025-09-03 08:00:00'),

-- Student 2212001 registers for multiple classes in period 2
('L01', 2212001, 5, 2, 'success', 2, '2025-09-02 08:30:00'),
('L03', 2212001, 1, 1, 'success', 2, '2025-09-02 11:00:00'),

-- Additional students with multiple registrations
('L01', 2212002, 1, 1, 'success', 1, '2025-08-18 09:00:00'),
('L02', 2212002, 2, 2, 'success', 1, '2025-08-18 09:30:00'),
('L03', 2212002, 3, 3, 'success', 1, '2025-08-18 10:00:00'),
('L01', 2212002, 4, 1, 'success', 1, '2025-08-18 10:30:00'),

('L02', 2212003, 2, 2, 'success', 1, '2025-08-19 08:00:00'),
('L03', 2212003, 3, 3, 'success', 1, '2025-08-19 08:30:00'),
('L01', 2212003, 4, 1, 'success', 1, '2025-08-19 09:00:00')
ON CONFLICT DO NOTHING;

-- Insert test registration logs
INSERT INTO go_registration_logs (registration_id, action) VALUES
-- Original logs
(1, 'SV đăng ký CS101 - Lập trình Cơ bản - Nhóm L01'),
(2, 'SV đăng ký CS102 - Cấu trúc dữ liệu - Nhóm L02'),
(3, 'SV đăng ký CS103 - Thuật toán - Nhóm L01'),
(4, 'SV hủy đăng ký CS104 - Cơ sở dữ liệu - Nhóm L03'),
(5, 'SV đăng ký CS105 - Mạng máy tính - Nhóm L01'),
(6, 'SV đăng ký CS106 - Hệ điều hành - Nhóm L02'),

-- Additional logs for multiple registrations
(7, 'SV đăng ký CS102 - Cấu trúc dữ liệu - Nhóm L02'),
(8, 'SV đăng ký CS103 - Thuật toán - Nhóm L03'),
(9, 'SV đăng ký CS104 - Cơ sở dữ liệu - Nhóm L01'),
(10, 'SV đăng ký CS101 - Lập trình Cơ bản - Nhóm L01'),
(11, 'SV đăng ký CS103 - Thuật toán - Nhóm L03'),
(12, 'SV đăng ký CS104 - Cơ sở dữ liệu - Nhóm L02'),
(13, 'SV đăng ký CS102 - Cấu trúc dữ liệu - Nhóm L02'),
(14, 'SV đăng ký CS104 - Cơ sở dữ liệu - Nhóm L03'),
(15, 'SV đăng ký CS106 - Hệ điều hành - Nhóm L02'),
(16, 'SV đăng ký CS107 - Phân tích thiết kế hệ thống - Nhóm L03'),
(17, 'SV đăng ký CS108 - Công nghệ phần mềm - Nhóm L01'),
(18, 'SV đăng ký CS105 - Mạng máy tính - Nhóm L01'),
(19, 'SV đăng ký CS107 - Phân tích thiết kế hệ thống - Nhóm L03'),
(20, 'SV đăng ký CS101 - Lập trình Cơ bản - Nhóm L01'),
(21, 'SV đăng ký CS102 - Cấu trúc dữ liệu - Nhóm L02'),
(22, 'SV đăng ký CS103 - Thuật toán - Nhóm L03'),
(23, 'SV đăng ký CS104 - Cơ sở dữ liệu - Nhóm L01'),
(24, 'SV đăng ký CS102 - Cấu trúc dữ liệu - Nhóm L02'),
(25, 'SV đăng ký CS103 - Thuật toán - Nhóm L03'),
(26, 'SV đăng ký CS104 - Cơ sở dữ liệu - Nhóm L01')
ON CONFLICT DO NOTHING;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Clean up test data
DELETE FROM go_registration_logs WHERE registration_id BETWEEN 1 AND 26;
DELETE FROM go_registration WHERE period_id IN (1, 2, 3, 4);
DELETE FROM go_registration_periods WHERE period_id IN (1, 2, 3, 4);
DELETE FROM go_semester WHERE semester_code IN ('20251', '20252', '20241');

-- +goose StatementEnd
