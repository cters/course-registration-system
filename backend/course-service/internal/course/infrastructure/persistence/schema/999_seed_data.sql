-- +goose Up
-- +goose StatementBegin
INSERT INTO
    go_department (department_code, department_name)
VALUES
    ('ME', 'Faculty of Mechanical Engineering'),
    ('MT', 'Faculty of Material Technology'),
    ('EE', 'Faculty of Electrical and Electronics Engineering'),
    ('AS', 'Faculty of Applied Science'),
    ('CS', 'Faculty of Computer Science and Engineering'),
    ('GP', 'Faculty of Geology and Petroleum Engineering'),
    ('TE', 'Faculty of Transportation Engineering'),
    ('CH', 'Faculty of Chemical Engineering'),
    ('CE', 'Faculty of Civil Engineering'),
    ('EN', 'Faculty of Environment and Natural Resources'),
    ('IM', 'Faculty of Industrial Management'),
    ('ISP', 'Office of International Study Programs'),
    ('HRD', 'Human Resource Development and Training Center'),
    ('IMT', 'Industrial Maintenance Training Center'),
    ('FLC', 'Foreign Language Center');
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_subject (subject_id, subject_title, subject_credit)
VALUES
    ('MT1003', 'Calculus 1', 4),
    ('MT1005', 'Calculus 2', 4),
    ('MT1007', 'Linear Algebra', 3),
    ('MT2013', 'Probability and Statistics', 4),
    ('CH1003', 'General Chemistry', 3),
    ('PH1003', 'General Physics 1', 4),
    ('PH1007', 'General Physics Labs', 1),
    ('CO1007', 'Introduction to Computing', 4),
    ('CO2011', 'Digital Systems', 3),
    ('SP1007', 'Professional Skills for Engineers', 2),
    ('SP1031', 'Programming Fundamentals', 3),
    ('SP1033', 'Advanced Programming', 2),
    (
        'SP1035',
        'Principles of Programming Languages',
        2
    ),
    ('SP1037', 'Computer Architecture', 2),
    ('SP1039', 'Data Structures and Algorithms', 2),
    ('CO1005', 'Mathematical Modeling', 3),
    (
        'IM1013',
        'Introduction to Artificial Intelligence',
        3
    ),
    ('IM1023', 'Machine Learning', 3),
    ('IM1025', 'Natural Language Processing', 3),
    ('IM1027', 'Data Mining', 3),
    ('IM3001', 'Capstone Project', 3),
    ('CO2001', 'Programming Integration Project', 3),
    ('LA1003', 'English 1', 2),
    ('LA1005', 'English 2', 2),
    ('LA1007', 'English 3', 2),
    ('LA1009', 'English 4', 2),
    ('CO1023', 'Operating Systems', 3),
    ('CO1027', 'Software Engineering', 3),
    ('CO2003', 'Computer Networks', 4),
    ('CO2007', 'Database Systems', 4),
    ('CO2013', 'Advanced Programming', 4),
    ('CO2039', 'Computer Architecture', 3),
    ('CO2017', 'Data Structures and Algorithms', 3),
    ('CO3001', 'Software Engineering', 3),
    ('CO3005', 'Programming Integration Project', 4),
    ('CO3093', 'Capstone Project', 3),
    ('CO3101', 'Internship', 1),
    ('CO3103', 'Specialized Project', 1),
    ('CO3105', 'Japanese 1', 1),
    ('CO3127', 'Japanese 2', 1),
    ('CO3107', 'Japanese 3', 1),
    ('CO3109', 'Japanese 4', 1),
    ('CO3111', 'Japanese 5', 1),
    (
        'CO3011',
        'Distributed and Object-Oriented Databases',
        3
    ),
    ('CO3013', 'Electronic Commerce', 3),
    (
        'CO3015',
        'Data Warehouses and Decision Support Systems',
        3
    ),
    ('CO3017', 'Information System Security', 3),
    ('CO3021', 'Systems Analysis and Design', 3),
    (
        'CO3023',
        'Big Data Analytics and Business Intelligence',
        3
    ),
    (
        'CO3027',
        'Enterprise Resource Planning Systems',
        3
    ),
    ('CO3029', 'Management Information Systems', 3),
    ('CO3031', 'Biometric Security', 3),
    ('CO3033', 'Software Project Management', 3),
    ('CO3035', 'Compiler Construction', 3),
    ('CO3037', 'Software Testing', 3),
    ('CO3041', 'Software Architecture', 3),
    ('CO3043', 'Advanced Software Engineering', 3),
    (
        'CO3045',
        'Selected Topics in High Performance Computing',
        3
    ),
    ('CO3047', 'Mobile Application Development', 3),
    ('CO3049', 'Game Programming', 3),
    ('CO3051', 'Web Programming', 3),
    ('CO3057', 'Advanced Computer Networks', 3),
    ('CO3059', 'Cryptography and Network Security', 3),
    ('CO3061', 'Distributed Systems', 3),
    (
        'CO3065',
        'Advance Cryptography and Coding Theory',
        3
    ),
    ('CO3067', 'Information and Social Networks', 3),
    (
        'CO3069',
        'Data Warehouses and Decision Support Systems',
        3
    ),
    (
        'CO3071',
        'Big Data Analytics and Business Intelligence',
        3
    ),
    (
        'CO3083',
        'Enterprise Resource Planning Systems',
        3
    ),
    ('CO3085', 'Management Information Systems', 3),
    ('CO3089', 'Biometric Security', 3),
    ('CO3115', 'Internship', 3),
    ('CO3117', 'Capstone Project', 3),
    ('CO3335', 'Japanese Culture', 2),
    ('CO4025', 'Military Training', 3),
    ('CO4031', 'Physical Education', 3),
    ('CO4033', 'Free Electives', 3),
    ('CO4035', 'Graduation Project', 3),
    ('CO4037', 'Specialized Project', 3),
    ('CO4039', 'Capstone Project', 3);
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_course (course_id, subject_id, semester_id, course_max_slot, course_current_slot)
VALUES
    (1, 'MT1003', 1, 200, 0),
    (2, 'CO1007', 1, 150, 0),
    (3, 'SP1031', 1, 100, 0);
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO 
    go_room (room_id, room_name, room_building, room_capacity)
VALUES
    (1, '101', 'BK.B6', 45),
    (2, '102', 'BK.B6', 45),
    (3, '103', 'BK.B6', 80);

-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO 
    go_class (course_id, semester_id, class_semester, group_class, room_id, language, theory_lecturer, practice_lecturer, practice_room_id, theory_capacity, practice_capacity, theory_instructor_id, practice_instructor_id)
VALUES
    (1, 1, '251', 'L01', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001'),
    (2, 1, '251', 'L01', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002'),
    (3, 1, '251', 'L01', 3, 'English', 'Dr. Smith John', 'MSc. Brown Mary', 3, 40, 20, 'INST003', 'INST003'),
    (1, 1, '251', 'L02', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001'),
    (2, 1, '251', 'L02', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002'),
    (3, 1, '251', 'L02', 3, 'English', 'Dr. Smith John', 'MSc. Brown Mary', 3, 40, 20, 'INST003', 'INST003'),
    (1, 1, '251', 'L03', 1, 'Vietnamese', 'Dr. Nguyen Van A', 'MSc. Tran Thi B', 1, 50, 30, 'INST001', 'INST001'),
    (2, 1, '251', 'L03', 2, 'Vietnamese', 'Dr. Le Van C', 'MSc. Pham Van D', 2, 45, 25, 'INST002', 'INST002');
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO 
    go_period (period_id, period_start, period_end)
VALUES
    (1,  '06:00', '06:50'),
    (2,  '07:00', '07:50'),
    (3,  '08:00', '08:50'),
    (4,  '09:00', '09:50'),
    (5,  '10:00', '10:50'),
    (6,  '11:00', '11:50'),
    (7,  '12:30', '13:20'),
    (8,  '13:30', '14:20'),
    (9,  '14:30', '15:20'),
    (10, '15:30', '16:20'),
    (11, '16:30', '17:20'),
    (12, '17:30', '18:20');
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
-- INSERT INTO 
--     go_class_schedule (schedule_id, week_no, start_time, end_time)
-- VALUES
--     (1, 35, '10:00', '11:50'),
--     (1, 36, '10:00', '11:50'),
--     (1, 37, '10:00', '11:50'),
--     (1, 38, '10:00', '11:50'),
--     (1, 39, '10:00', '11:50'),
--     (1, 40, '10:00', '11:50'),
--     (1, 41, '10:00', '11:50'),
--     (1, 42, '10:00', '11:50'),
--     (1, 44, '10:00', '11:50'),
--     (1, 45, '10:00', '11:50'),
--     (1, 46, '10:00', '11:50'),
--     (1, 47, '10:00', '11:50'),
--     (1, 48, '10:00', '11:50'),
--     (1, 49, '10:00', '11:50'),
--     (1, 50, '10:00', '11:50');
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
TRUNCATE go_schedule, go_class, go_course,  go_room, go_subject, go_department RESTART IDENTITY CASCADE;
-- +goose StatementEnd