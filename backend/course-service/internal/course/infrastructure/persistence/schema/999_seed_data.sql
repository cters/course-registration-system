-- +goose Up
-- +goose StatementBegin
INSERT INTO
    go_subject (subject_id, subject_title, subject_credit, subject_type, subject_level)
VALUES
    -- Languages
    ('LA1003', 'English 1', 2, 'NORMAL', 1),
    ('LA1005', 'English 2', 2, 'NORMAL', 2),
    ('LA1007', 'English 3', 2, 'NORMAL', 3),
    ('LA1009', 'English 4', 2, 'NORMAL', 4),
    
    -- Mathematics
    ('MT1003', 'Calculus 1', 4, 'NORMAL', 1),
    ('MT1005', 'Calculus 2', 4, 'NORMAL', 2),
    ('MT1007', 'Linear Algebra', 3, 'NORMAL', 2),
    ('MT2013', 'Probability and Statistics', 4, 'NORMAL', 4),
    
    -- Physics & Chemistry
    ('PH1003', 'General Physics 1', 4, 'NORMAL', 1),
    ('PH1007', 'General Physics Labs', 1, 'NORMAL', 2),
    ('CH1003', 'General Chemistry', 3, 'NORMAL', 5),
    
    -- Core Computing
    ('CO1005', 'Introduction to Computing', 4, 'NORMAL', 1),
    ('CO1023', 'Digital Systems', 3, 'NORMAL', 1),
    ('CO1007', 'Discrete Structures for Computing', 4, 'NORMAL', 2),
    ('CO1027', 'Programming Fundamentals', 3, 'NORMAL', 2),
    ('CO2003', 'Data Structures and Algorithms', 4, 'NORMAL', 3),
    ('CO2007', 'Computer Architecture', 4, 'NORMAL', 3),
    ('CO2011', 'Mathematical Modeling', 3, 'NORMAL', 3),
    ('CO2017', 'Operating Systems', 3, 'NORMAL', 4),
    ('CO2039', 'Advanced Programming', 3, 'NORMAL', 4),
    ('CO2013', 'Software Engineering', 4, 'NORMAL', 5),
    ('CO2001', 'Programming Integration Project', 3, 'NORMAL', 5),
    ('CO3001', 'Database Systems', 4, 'NORMAL', 5),
    ('CO3005', 'Principles of Programming Languages', 4, 'NORMAL', 6),
    ('CO3093', 'Computer Networks', 4, 'NORMAL', 5),
    ('CO3335', 'Internship', 3, 'INTERSHIP', 6),
    ('CO4029', 'Specialized Project', 3, 'NORMAL', 7),
    ('CO4337', 'Capstone Project (Computer Science)', 6, 'GRADUATION', 8),
    
    -- Political/Ideology Courses
    ('SP1031', 'Marxist - Leninist Philosophy', 3, 'NORMAL', 3),
    ('SP1033', 'Marxist - Leninist Political Economy', 2, 'NORMAL', 4),
    ('SP1035', 'Scientific Socialism', 2, 'NORMAL', 5),
    ('SP1039', 'History of Vietnamese Communist Party', 2, 'NORMAL', 6),
    ('SP1037', 'Ho Chi Minh Ideology', 2, 'NORMAL', 7),
    ('SP1007', 'Professional Skills for Engineers', 2, 'NORMAL', 6),
    
    -- Military & PE
    ('MI1003', 'Military Training', 0, 'NORMAL', 2),
    ('CO4031', 'Physical Education', 3, 'NORMAL', 1),
    
    -- Elective Courses (Semester 7)
    ('CO3033', 'Software Project Management', 3, 'NORMAL', 7),
    ('CO3035', 'Compiler Construction', 3, 'NORMAL', 7),
    ('CO3037', 'Software Testing', 3, 'NORMAL', 7),
    ('CO3041', 'Software Architecture', 3, 'NORMAL', 7),
    ('CO3043', 'Advanced Software Engineering', 3, 'NORMAL', 7),
    ('CO3045', 'Selected Topics in High Performance Computing', 3, 'NORMAL', 7),
    ('CO3047', 'Mobile Application Development', 3, 'NORMAL', 7),
    ('CO3049', 'Game Programming', 3, 'NORMAL', 7),
    ('CO3051', 'Web Programming', 3, 'NORMAL', 7),
    ('CO3057', 'Advanced Computer Networks', 3, 'NORMAL', 7),
    ('CO3059', 'Cryptography and Network Security', 3, 'NORMAL', 7),
    ('CO3061', 'Distributed Systems', 3, 'NORMAL', 7),
    ('CO3065', 'Advance Cryptography and Coding Theory', 3, 'NORMAL', 7),
    ('CO3067', 'Information and Social Networks', 3, 'NORMAL', 7),
    ('CO3069', 'Data Warehouses and Decision Support Systems', 3, 'NORMAL', 7),
    ('CO3071', 'Big Data Analytics and Business Intelligence', 3, 'NORMAL', 7),
    ('CO3083', 'Enterprise Resource Planning Systems', 3, 'NORMAL', 7),
    ('CO3085', 'Management Information Systems', 3, 'NORMAL', 7),
    ('CO3089', 'Biometric Security', 3, 'NORMAL', 7),
    ('CO3011', 'Distributed and Object-Oriented Databases', 3, 'NORMAL', 7),
    ('CO3013', 'Electronic Commerce', 3, 'NORMAL', 7),
    ('CO3015', 'Data Warehouses and Decision Support Systems', 3, 'NORMAL', 7),
    ('CO3017', 'Information System Security', 3, 'NORMAL', 7),
    ('CO3021', 'Systems Analysis and Design', 3, 'NORMAL', 7),
    ('CO3023', 'Big Data Analytics and Business Intelligence', 3, 'NORMAL', 7),
    ('CO3027', 'Enterprise Resource Planning Systems', 3, 'NORMAL', 7),
    ('CO3029', 'Management Information Systems', 3, 'NORMAL', 7),
    ('CO3031', 'Biometric Security', 3, 'NORMAL', 7)
ON CONFLICT (subject_id) DO NOTHING;
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_course (subject_id, semester_id)
VALUES
    ('MT1003', 1),
    ('CO1007', 1),
    ('SP1031', 1),
    ('MT1003', 4),
    ('CO1007', 4),
    ('SP1031', 4);
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO 
    go_room (room_name, room_building, room_capacity)
VALUES
    ('101', 'BK.B6', 45),
    ('102', 'BK.B6', 45),
    ('103', 'BK.B6', 80);

-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO 
    go_class (course_id, semester_id, class_semester, group_class, room_id, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id, subject_id)
VALUES
    (1, 1, '251', 'L01', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001', 'MT1003'),
    (2, 1, '251', 'L01', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002', 'CO1007'),
    (3, 1, '251', 'L01', 3, 'English', 'Dr. Smith John', 'MSc. Brown Mary', 3, 40, 20, 'INST003', 'INST003', 'SP1031'),
    (1, 1, '251', 'L02', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001', 'MT1003'),
    (2, 1, '251', 'L02', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002', 'CO1007'),
    (3, 1, '251', 'L02', 3, 'English', 'Dr. Smith John', 'MSc. Brown Mary', 3, 40, 20, 'INST003', 'INST003', 'SP1031'),
    (1, 1, '251', 'L03', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001', 'MT1003'),
    (2, 1, '251', 'L03', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002', 'CO1007'),
    (4, 4, '253', 'L01', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001', 'MT1003'),
    (5, 4, '253', 'L01', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002', 'CO1007'),
    (6, 4, '253', 'L01', 3, 'English', 'Dr. Smith John', 'MSc. Brown Mary', 3, 40, 20, 'INST003', 'INST003', 'SP1031'),
    (4, 4, '253', 'L02', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001', 'MT1003'),
    (5, 4, '253', 'L02', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002', 'CO1007');
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO 
    go_period (period_start, period_end)
VALUES
    ( '06:00', '06:50'),
    ( '07:00', '07:50'),
    ( '08:00', '08:50'),
    ( '09:00', '09:50'),
    ( '10:00', '10:50'),
    ( '11:00', '11:50'),
    ( '12:30', '13:20'),
    ( '13:30', '14:20'),
    ( '14:30', '15:20'),
    ( '15:30', '16:20'),
    ( '16:30', '17:20'),
    ( '17:30', '18:20');
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_schedule (class_id, subject_id, class_group, day_of_week, period_start, period_end, room_id, campus, weeks, time_slot, room_name, building, day_of_week_name)
VALUES
    (1, 'MT1003', 'L01', 2, 5, 6, 1, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '13:30-15:30', 'A101', 'Building A', 'Monday'),
    (2, 'CO1007', 'L01', 3, 3, 4, 2, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '9:30-11:30', 'A102', 'Building A', 'Tuesday'),
    (3, 'SP1031', 'L01', 4, 7, 8, 3, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '15:30-17:30', 'A103', 'Building A', 'Wednesday'),
    (4, 'MT1003', 'L02', 5, 5, 6, 1, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '13:30-15:30', 'B101', 'Building B', 'Thursday'),
    (5, 'CO1007', 'L02', 6, 3, 4, 2, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '9:30-11:30', 'B102', 'Building B', 'Friday'),
    (6, 'SP1031', 'L02', 7, 7, 8, 3, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '15:30-17:30', 'B103', 'Building B', 'Saturday'),
    (7, 'MT1003', 'L03', 2, 1, 2, 1, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '7:00-8:50', 'C101', 'Building C', 'Monday'),
    (8, 'CO1007', 'L03', 3, 9, 10, 2, 'BK-DiAn', '35|36|37|38|39|40|41|42|44|45|46|47|48|49|50', '16:30-18:20', 'C102', 'Building C', 'Tuesday');
-- +goose StatementEnd
-- +goose StatementBegin
-- Seed data cho go_student_course_term (các môn học từ những kì trước)
INSERT INTO go_student_course_term (student_id, course_id, subject_id, class_id, semester_id, registration_date, grade, status, subject_credits)
VALUES
    -- Student 2212001 - các môn học kì trước
    ('2212001', 1, 'MT1003', 1, 1, '2024-09-15'::TIMESTAMP, 8.5, 'completed', 4.0),
    ('2212001', 2, 'CO1007', 2, 1, '2024-09-15'::TIMESTAMP, 7.8, 'completed', 4.0),
    ('2212001', 3, 'SP1031', 3, 1, '2024-09-15'::TIMESTAMP, 8.2, 'completed', 3.0),
    
    -- Student 2212002 - các môn học kì trước
    ('2212002', 1, 'MT1003', 1, 1, '2024-09-15'::TIMESTAMP, 7.5, 'completed', 4.0),
    ('2212002', 2, 'CO1007', 2, 1, '2024-09-15'::TIMESTAMP, 6.8, 'completed', 4.0),
    ('2212002', 3, 'SP1031', 3, 1, '2024-09-15'::TIMESTAMP, 5.5, 'failed', 0.0),
    
    -- Student 2212003 - các môn học kì trước
    ('2212003', 1, 'MT1003', 1, 1, '2024-09-15'::TIMESTAMP, 9.0, 'completed', 4.0),
    ('2212003', 2, 'CO1007', 2, 1, '2024-09-15'::TIMESTAMP, 8.5, 'completed', 4.0),
    ('2212003', 3, 'SP1031', 3, 1, '2024-09-15'::TIMESTAMP, 9.2, 'completed', 3.0),
    
    -- Student 2212004 - các môn học kì trước
    ('2212004', 1, 'MT1003', 1, 1, '2024-09-15'::TIMESTAMP, 6.5, 'completed', 4.0),
    ('2212004', 2, 'CO1007', 2, 1, '2024-09-15'::TIMESTAMP, 7.2, 'completed', 4.0),
    
    -- Student 2212005 - các môn học kì trước
    ('2212005', 1, 'MT1003', 1, 1, '2024-09-15'::TIMESTAMP, 8.0, 'completed', 4.0),
    ('2212005', 2, 'CO1007', 2, 1, '2024-09-15'::TIMESTAMP, 7.5, 'completed', 4.0),
    ('2212005', 3, 'SP1031', 3, 1, '2024-09-15'::TIMESTAMP, 6.8, 'completed', 3.0);
-- +goose StatementEnd

-- +goose StatementBegin
-- Thêm các môn còn thiếu cho prerequisite
INSERT INTO go_subject (subject_id, subject_title, subject_credit, subject_type, subject_level)
VALUES
    ('CO4029', 'Specialized Project', 3, 'NORMAL', 4),
    ('CO4337', 'Graduation Project (Computer Science)', 6, 'GRADUATION', 5)
ON CONFLICT (subject_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Prerequisite seed data
-- TQ = Tiên quyết (prerequisite) - phải hoàn thành trước
-- KN = Khuyến nghị (recommendation) - khuyến nghị học trước
-- SH = Song hành (corequisite) - có thể học cùng lúc
INSERT INTO go_prerequisite (subject_id, prerequisite_id, prerequisite_type)
VALUES
    -- Anh văn 2 (LA1005): Anh văn 1 (LA1003 - TQ)
    ('LA1005', 'LA1003', 'prerequisite'),
    
    -- Giải tích 2 (MT1005): Giải tích 1 (MT1003 - KN)
    ('MT1005', 'MT1003', 'recommendation'),
    
    -- Anh văn 3 (LA1007): Anh văn 2 (LA1005 - TQ)
    ('LA1007', 'LA1005', 'prerequisite'),
    
    -- Kiến trúc máy tính (CO2007): Nhập môn điện toán (CO1005 - KN), Hệ thống số (CO1023 - KN)
    ('CO2007', 'CO1005', 'recommendation'),
    ('CO2007', 'CO1023', 'recommendation'),
    
    -- Mô hình hoá toán học (CO2011): Cấu trúc rời rạc cho KHMT (CO1007 - KN)
    ('CO2011', 'CO1007', 'recommendation'),
    
    -- Cấu trúc dữ liệu và giải thuật (CO2003): Cấu trúc rời rạc cho KHMT (CO1007 - KN), Kỹ thuật lập trình (CO1027 - KN)
    ('CO2003', 'CO1007', 'recommendation'),
    ('CO2003', 'CO1027', 'recommendation'),
    
    -- Anh văn 4 (LA1009): Anh văn 3 (LA1007 - TQ)
    ('LA1009', 'LA1007', 'prerequisite'),
    
    -- Kinh tế chính trị Mác-Lênin (SP1033): Triết học Mác-Lênin (SP1031 - KN)
    ('SP1033', 'SP1031', 'recommendation'),
    
    -- Xác suất thống kê (MT2013): Giải tích 1 (MT1003 - KN), Đại số tuyến tính (MT1007 - KN)
    ('MT2013', 'MT1003', 'recommendation'),
    ('MT2013', 'MT1007', 'recommendation'),
    
    -- Chủ nghĩa xã hội khoa học (SP1035): Kinh tế chính trị Mác-Lênin (SP1033 - KN)
    ('SP1035', 'SP1033', 'recommendation'),
    
    -- Lịch sử đảng cộng sản Việt Nam (SP1039): Chủ nghĩa xã hội khoa học (SP1035 - KN)
    ('SP1039', 'SP1035', 'recommendation'),
    
    -- Nguyên lý ngôn ngữ lập trình (CO3005): Cấu trúc dữ liệu và giải thuật (CO2003 - TQ)
    ('CO3005', 'CO2003', 'prerequisite'),
    
    -- Tư tưởng Hồ Chí Minh (SP1037): Lịch sử đảng cộng sản Việt Nam (SP1039 - KN)
    ('SP1037', 'SP1039', 'recommendation'),
    
    -- Đồ án chuyên ngành (CO4029): Thực tập ngoài trường (CO3335 - SH)
    ('CO4029', 'CO3335', 'corequisite'),
    
    -- Đồ án tốt nghiệp KHMT (CO4337): Thực tập ngoài trường (CO3335 - TQ), Đồ án chuyên ngành (CO4029 - TQ)
    ('CO4337', 'CO3335', 'prerequisite'),
    ('CO4337', 'CO4029', 'prerequisite')
ON CONFLICT (subject_id, prerequisite_id) DO NOTHING;
-- +goose StatementEnd

-- +goose StatementBegin
-- Assign bitmask_index to subjects that are referenced as prerequisites
-- This is done after seed data is inserted so that all prerequisite relationships are known
DO $$
DECLARE
    subject_rec RECORD;
    current_index SMALLINT := 0;
BEGIN
    -- ONLY assign indices to subjects that ARE REFERENCED as prerequisites
    -- Ordered by reference count (most referenced first for cache efficiency)
    FOR subject_rec IN 
        SELECT p.prerequisite_id as subject_id, COUNT(*) as ref_count
        FROM go_prerequisite p
        JOIN go_subject s ON s.subject_id = p.prerequisite_id
        WHERE s.bitmask_index IS NULL
        GROUP BY p.prerequisite_id
        ORDER BY COUNT(*) DESC, p.prerequisite_id  -- Most referenced first
    LOOP
        IF current_index < 64 THEN
            UPDATE go_subject 
            SET bitmask_index = current_index 
            WHERE subject_id = subject_rec.subject_id;
            current_index := current_index + 1;
        ELSE
            RAISE WARNING 'Exceeded 64 prerequisite subjects! Subject % not indexed.', 
                subject_rec.subject_id;
        END IF;
    END LOOP;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Delete prerequisite seed data first (due to FK constraints)
DELETE FROM go_prerequisite WHERE subject_id IN (
    'LA1005', 'MT1005', 'LA1007', 'CO2007', 'CO2011', 'CO2003', 
    'LA1009', 'SP1033', 'MT2013', 'SP1035', 'SP1039', 'CO3005', 
    'SP1037', 'CO4029', 'CO4337'
);
-- +goose StatementEnd

-- +goose StatementBegin
DELETE FROM go_student_course_term 
WHERE student_id IN ('2212001', '2212002', '2212003', '2212004', '2212005')
  AND registration_date <= '2024-09-15'::TIMESTAMP;

TRUNCATE go_schedule, go_class, go_course,  go_room, go_subject, go_period RESTART IDENTITY CASCADE;
-- +goose StatementEnd