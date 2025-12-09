-- +goose Up
-- +goose StatementBegin
INSERT INTO
    go_department (department_id, department_code, department_name)
VALUES
    (1, 'ME', 'Faculty of Mechanical Engineering'),
    (2, 'MT', 'Faculty of Material Technology'),
    (3, 'EE', 'Faculty of Electrical and Electronics Engineering'),
    (4, 'AS', 'Faculty of Applied Science'),
    (5, 'CS', 'Faculty of Computer Science and Engineering'),
    (6, 'GP', 'Faculty of Geology and Petroleum Engineering'),
    (7, 'TE', 'Faculty of Transportation Engineering'),
    (8, 'CH', 'Faculty of Chemical Engineering'),
    (9, 'CE', 'Faculty of Civil Engineering'),
    (10, 'EN', 'Faculty of Environment and Natural Resources'),
    (11, 'IM', 'Faculty of Industrial Management'),
    (12, 'ISP', 'Office of International Study Programs'),
    (13, 'HRD', 'Human Resource Development and Training Center'),
    (14, 'IMT', 'Industrial Maintenance Training Center'),
    (15, 'FLC', 'Foreign Language Center');
-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_user (
        user_account,
        user_password,
        user_email,
        user_name,
        user_phone,
        user_salt,
        user_gender,
        user_address,
        user_status,
        user_identity_card,
        user_nationality,
        user_ethnicity,
        user_religion,
        user_is_foreign
    )
VALUES
    (
        'student1',
        '35be8821d78848c2009b7fd75cdb74538a450902f5824f75ca49492c0e02f098',
        'student1@hcmut.edu.vn',
        'Nguyen Van Student1',
        '0000000001',
        '34c7c9a65171805513a47c0eb72ac19c',
        1,
        '123 Nguyen Hue, District 1, Ho Chi Minh City',
        'active',
        '001234567890',
        'Vietnamese',
        'Kinh',
        'Buddhist',
        FALSE
    ),
    (
        'student2',
        'a3e5d70a3bb6dc902e84a28ef8c466ac82c3cc0d23f64fb99bf1a0d20f2aae02',
        'student2@hcmut.edu.vn',
        'Nguyen Van Student2',
        '0000000002',
        '089129870e16ef98dd5d6cba558d54d5',
        1,
        '456 Le Loi, District 1, Ho Chi Minh City',
        'active',
        '001234567891',
        'Vietnamese',
        'Kinh',
        'None',
        FALSE
    ),
    (
        'student3',
        '093786c874910ecaf003a79dc70aa45102d434900e3628cfa239bf9da32613e4',
        'student3@hcmut.edu.vn',
        'Nguyen Van Student3',
        '0000000003',
        '92ce712f5df1f1be60b06b70eac073a3',
        0,
        '789 Dong Khoi, District 1, Ho Chi Minh City',
        'active',
        '001234567892',
        'Vietnamese',
        'Kinh',
        'Catholic',
        FALSE
    ),
    (
        'student4',
        '121b9b1a129e1d0177159cc3000def0cfb1dcb78badaa98bcfd5350e727117a8',
        'student4@hcmut.edu.vn',
        'Nguyen Van Student4',
        '0000000004',
        '800bf18f6f987ba5ca74ce386d7e286c',
        1,
        '321 Tran Hung Dao, District 1, Ho Chi Minh City',
        'active',
        '001234567893',
        'Vietnamese',
        'Tay',
        'None',
        FALSE
    ),
    (
        'student5',
        'fc698e2735eebab18bb1a7f3826c30c3229580618805c3858dda28ebb86f7d0e',
        'student5@hcmut.edu.vn',
        'Nguyen Van Student5',
        '0000000005',
        '222bab2b17b8d8f24df71bf09ab83177',
        0,
        '654 Nguyen Trai, District 1, Ho Chi Minh City',
        'active',
        '001234567894',
        'Vietnamese',
        'Kinh',
        'Buddhist',
        FALSE
    ),
    (
        'instructor1',
        'c97fb70a8b5cabe93b4058bc4c9a23611c8e80fc0f86f9815d400b98f95d31bf',
        'instructor1@hcmut.edu.vn',
        'Nguyen Van Instructor1',
        '0000000011',
        '5a8186b1170d41b027127638c64b0a73',
        1,
        '111 Vo Van Tan, District 3, Ho Chi Minh City',
        'active',
        '001234567901',
        'Vietnamese',
        'Kinh',
        'None',
        FALSE
    ),
    (
        'instructor2',
        '6c357c7511f2d7917609660eb4b0f90c2b71b91047547fcfb9ab271580c2b132',
        'instructor2@hcmut.edu.vn',
        'Nguyen Van Instructor2',
        '0000000012',
        '8db7bd46efc331b13ede255e6bea2db6',
        1,
        '222 Dinh Bo Linh, District 3, Ho Chi Minh City',
        'active',
        '001234567902',
        'Vietnamese',
        'Kinh',
        'Buddhist',
        FALSE
    ),
    (
        'instructor3',
        '577c7ebeae1766bc3a460992cb1a825a89adb94e69c074d47b37a4f4fd9ceefd',
        'instructor3@hcmut.edu.vn',
        'Nguyen Van Instructor3',
        '0000000013',
        '55df1fcb49089f35474b3d1876560e07',
        1,
        '333 Cong Quynh, District 1, Ho Chi Minh City',
        'active',
        '001234567903',
        'Vietnamese',
        'Kinh',
        'Catholic',
        FALSE
    ),
    (
        'instructor4',
        '63a5c666da40eca628e23616dd8402d578bd2a42f92cd579a21d8a00cded2948',
        'instructor4@hcmut.edu.vn',
        'Nguyen Van Instructor4',
        '0000000014',
        'f6d09bb810ba8d947af85b2e523ed4e1',
        1,
        '444 Hai Ba Trung, District 1, Ho Chi Minh City',
        'active',
        '001234567904',
        'Vietnamese',
        'Kinh',
        'None',
        FALSE
    ),
    (
        'instructor5',
        '6832d52807ec800479d6eea79253d7172738520176d95fdf33fa4de07f6f5e2b',
        'instructor5@hcmut.edu.vn',
        'Nguyen Van Instructor5',
        '0000000015',
        '9c4678cdef2db92910091d1286115e0c',
        0,
        '555 Pasteur, District 1, Ho Chi Minh City',
        'active',
        '001234567905',
        'Vietnamese',
        'Kinh',
        'Buddhist',
        FALSE
    ),
    (
        'operator1',
        'fba1c77bed2d1dacc14847e6444f88ef2236dbd1cc74f396f69d70f97dda90ea',
        'operator1@hcmut.edu.vn',
        'Nguyen Van Operator1',
        '0000000111',
        '7a49a4354144c23e2977ee0e47fb62bf',
        1,
        '666 Nguyen Hue, District 1, Ho Chi Minh City',
        'active',
        '001234567906',
        'Vietnamese',
        'Kinh',
        'None',
        FALSE
    ),
    (
        'operator2',
        '04bf963b18cfa41f9157f66d0691d26e050bd1c44c09b8b40e356494a2258195',
        'operator2@hcmut.edu.vn',
        'Nguyen Van Operator2',
        '0000000112',
        '3e3160b1fa6a4da19172d7e6e963a756',
        1,
        '777 Le Loi, District 1, Ho Chi Minh City',
        'active',
        '001234567907',
        'Vietnamese',
        'Kinh',
        'Buddhist',
        FALSE
    ),
    (
        'admin',
        'ccf3f3e32fadeeed0bdd5a2d2386fbb2e884b21dbd9cbcba93fa7a33c4b3b085',
        'admin@hcmut.edu.vn',
        'Nguyen Van Admin',
        '1111111111',
        '92cc5e67212a4e3690657b140e29ad19',
        1,
        '888 Dong Khoi, District 1, Ho Chi Minh City',
        'active',
        '001234567908',
        'Vietnamese',
        'Kinh',
        'None',
        FALSE
    );

-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_student (
        student_id,
        student_enrollment_year,
        student_type,
        student_program,
        student_admission_date,
        student_graduation_date,
        student_status,
        student_credit,
        student_gpa,
        student_training_level,
        student_english_level,
        student_english_certificate_score,
        student_english_certificate_expiry,
        student_it_certificate,
        student_military_education,
        student_physical_education,
        student_warning_count,
        student_max_credit_per_semester,
        student_min_credit_per_semester,
        student_priority_group,
        student_department_id,
        user_id
    )
VALUES
    ('2212001', 2022, 'CHINH_QUY', 'DAI_TRA', '2022-09-01', '2026-06-30', 'DANG_HOC', 81, 2.1, 'NAM_3', 'DAT_NAM_3', 7.5, '2025-12-09', TRUE, TRUE, TRUE, 0, 21, 11, 'A', 5, 1),
    ('2212002', 2022, 'CHINH_QUY', 'DAI_TRA', '2022-09-01', '2026-06-30', 'DANG_HOC', 82, 2.2, 'NAM_3', 'DAT_NAM_3', 7.0, '2025-12-09', TRUE, TRUE, TRUE, 0, 21, 11, 'A', 5, 2),
    ('2212003', 2022, 'CHINH_QUY', 'DAI_TRA', '2022-09-01', '2026-06-30', 'DANG_HOC', 83, 2.3, 'NAM_3', 'DAT_NAM_2', 6.5, '2024-12-09', TRUE, FALSE, TRUE, 0, 21, 11, 'B', 5, 3),
    ('2212004', 2022, 'CHINH_QUY', 'DAI_TRA', '2022-09-01', '2026-06-30', 'DANG_HOC', 84, 2.4, 'NAM_3', 'DAT_NAM_3', 8.0, '2025-12-09', TRUE, TRUE, TRUE, 0, 21, 11, 'A', 5, 4),
    ('2212005', 2022, 'CHINH_QUY', 'DAI_TRA', '2022-09-01', '2026-06-30', 'DANG_HOC', 85, 2.5, 'NAM_3', 'DAT_NAM_3', 7.5, '2025-12-09', TRUE, TRUE, FALSE, 0, 21, 11, 'A', 5, 5);

-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_instructor (
        instructor_id,
        instructor_department_id,
        instructor_hire_date,
        instructor_title,
        user_id
    )
VALUES
    ('INST001', 5, '2020-01-15', 'Associate Professor', 6),
    ('INST002', 5, '2019-03-20', 'Assistant Professor', 7),
    ('INST003', 5, '2021-08-10', 'Professor', 8),
    ('INST004', 5, '2018-09-05', 'Lecturer', 9),
    ('INST005', 5, '2022-02-14', 'Senior Lecturer', 10);

-- +goose StatementEnd
-- +goose StatementBegin
INSERT INTO
    go_operator (
        operator_id,
        operator_hire_date,
        operator_unit_name,
        user_id
    )
VALUES
    ('OP001', '2020-06-01', 'System Administrator', 11),
    ('OP002', '2021-01-15', 'Database Administrator', 12);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
TRUNCATE go_operator CASCADE;
TRUNCATE go_instructor CASCADE;
TRUNCATE go_student CASCADE;
TRUNCATE go_user CASCADE;
TRUNCATE go_department CASCADE;
-- +goose StatementEnd