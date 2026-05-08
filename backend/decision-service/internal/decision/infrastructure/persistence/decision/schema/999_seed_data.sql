-- +goose Up
-- +goose StatementBegin
INSERT INTO decision_definitions (
    name,
    key,
    description,
    payload,
    payload_hash,
    payload_size,
    etag,
    last_updated_by,
    created_by,
    status,
    input_schema,
    output_schema
) VALUES
(
    'enroll',
    'enroll',
    'Enrollment eligibility decision with comprehensive student and course validation',
    ' {"edges": [{"id": "e32124bb-38a9-49a0-a340-bb90977926fa", "type": "edge", "sourceId": "b596b2ba-f188-4b3b-94d9-ced042642c20", "targetId": "a4c4c6e6-f49f-4bad-8157-d601c33c17cd"}, {"id": "8d2be801-fefc-47ab-b520-80adcff782cd", "type": "edge", "sourceId": "e4131cbf-71de-4760-b151-1849629393b7", "targetId": "6603fcb1-df2e-4b58-af02-332795a12d9d"}, {"id": "0f283a94-6e46-4e12-ab23-f4de154adb04", "type": "edge", "sourceId": "6603fcb1-df2e-4b58-af02-332795a12d9d", "targetId": "b596b2ba-f188-4b3b-94d9-ced042642c20"}], "nodes": [{"id": "e4131cbf-71de-4760-b151-1849629393b7", "name": "request", "type": "inputNode", "content": {"schema": ""}, "position": {"x": 15, "y": 80}}, {"id": "a4c4c6e6-f49f-4bad-8157-d601c33c17cd", "name": "response", "type": "outputNode", "content": {"schema": ""}, "position": {"x": 835, "y": 205}}, {"id": "b596b2ba-f188-4b3b-94d9-ced042642c20", "name": "tín chỉ tối đa", "type": "decisionTableNode", "content": {"rules": [{"_id": "9887ce38-ecc8-47be-9b96-47067e178ee3", "44033959-2178-4080-ba77-7ac0e40319d5": "true", "5702f0a0-a369-42d3-8330-0842abd698b7": "\"GOOD\"", "c171e373-ea21-4ec2-9ea3-8bd5591a3357": "\"CQ\"", "f9208f87-f5e1-479a-bd3d-76ce655e1746": "<= 21"}, {"_id": "24b57204-821c-4396-a1e1-535841a18938", "44033959-2178-4080-ba77-7ac0e40319d5": "true", "5702f0a0-a369-42d3-8330-0842abd698b7": "\"EXCELLENT\"", "c171e373-ea21-4ec2-9ea3-8bd5591a3357": "\"CQ\"", "f9208f87-f5e1-479a-bd3d-76ce655e1746": "<= 25"}, {"_id": "06fe841e-0953-457b-93a8-62f41df3c5e7", "44033959-2178-4080-ba77-7ac0e40319d5": "false", "5702f0a0-a369-42d3-8330-0842abd698b7": "", "c171e373-ea21-4ec2-9ea3-8bd5591a3357": "\"CQ\"", "f9208f87-f5e1-479a-bd3d-76ce655e1746": "> 21"}, {"_id": "e08f21b2-a694-4ccc-a8e3-377937283af0", "44033959-2178-4080-ba77-7ac0e40319d5": "true", "5702f0a0-a369-42d3-8330-0842abd698b7": "", "c171e373-ea21-4ec2-9ea3-8bd5591a3357": "\"VLVH\"", "f9208f87-f5e1-479a-bd3d-76ce655e1746": "<= 17"}, {"_id": "8b982fb5-7f43-44a0-ac74-fc861ea23b21", "_description": "\"Không tìm được rule tương ứng\"", "44033959-2178-4080-ba77-7ac0e40319d5": "false", "5702f0a0-a369-42d3-8330-0842abd698b7": "", "c171e373-ea21-4ec2-9ea3-8bd5591a3357": "", "f9208f87-f5e1-479a-bd3d-76ce655e1746": ""}], "inputs": [{"id": "c171e373-ea21-4ec2-9ea3-8bd5591a3357", "name": "Loại hình sinh viên", "field": "student_type"}, {"id": "5702f0a0-a369-42d3-8330-0842abd698b7", "name": "Tình trạng học vụ", "field": "academic_status"}, {"id": "f9208f87-f5e1-479a-bd3d-76ce655e1746", "name": "Tổng số tín chỉ đăng ký", "field": "total_registered_credits"}], "outputs": [{"id": "44033959-2178-4080-ba77-7ac0e40319d5", "name": "Kết quả", "field": "output"}], "hitPolicy": "first", "inputField": null, "outputPath": null, "passThrough": true, "executionMode": "single"}, "position": {"x": 535, "y": 85}}, {"id": "6603fcb1-df2e-4b58-af02-332795a12d9d", "name": "Tính tổng số tín chỉ", "type": "expressionNode", "content": {"inputField": null, "outputPath": null, "expressions": [{"id": "df98416a-3ba8-4243-aec6-9ddae301e73b", "key": "total_registered_credits", "value": "registered_credits + subject_credits"}], "passThrough": true, "executionMode": "single"}, "position": {"x": 275, "y": 195}}]}',
    '5c628486c9696ca0aa95b77b10c8d39b37d6b5b550dfb5b7a5f542f6514dc241',
    3058,
    '115ad6012f0d2ea9ae8a6edb4925afc5f31dc51426d68e7a2948d2aa96e32022',
    'system',
    'system',
    'active',
    '{"type": "object", "properties": {"student_id": {"type": "string", "description": "Mã số sinh viên (MSSV)"}, "student_type": {"type": "string", "description": "Loại hình đào tạo (CQ, VLVH...)"}, "academic_status": {"type": "string", "description": "Tình trạng học vụ (GOOD, EXCELLENT, WARNING...)"}, "total_credits": {"type": "integer", "description": "Tổng số tín chỉ tích lũy"}, "registered_credits": {"type": "integer", "description": "Tổng số tín chỉ đã đăng ký trong kỳ"}, "max_credits": {"type": "integer", "description": "Giới hạn số tín chỉ tối đa được phép đăng ký"}, "academic_year": {"type": "integer", "description": "Khoá học/Năm nhập học"}, "department_code": {"type": "string", "description": "Mã khoa quản lý sinh viên"}, "department_name": {"type": "string", "description": "Tên khoa"}, "student_academic_level": {"type": "string", "description": "Bậc đào tạo (UNIVERSITY, COLLEGE...)"}, "has_english_certificate": {"type": "boolean", "description": "Đạt chuẩn ngoại ngữ tiếng Anh"}, "has_it_certificate": {"type": "boolean", "description": "Đạt chuẩn kỹ năng tin học"}, "student_gpa": {"type": "number", "description": "Điểm trung bình tích luỹ (GPA)"}, "warning_count": {"type": "integer", "description": "Số kỳ bị cảnh báo học vụ"}, "priority_group": {"type": "integer", "description": "Nhóm sinh viên ưu tiên"}, "has_military_education": {"type": "boolean", "description": "Đã có chứng chỉ GD Quốc phòng"}, "has_physical_education": {"type": "boolean", "description": "Đã có chứng chỉ GD Thể chất"}, "user_is_foreign": {"type": "boolean", "description": "Là sinh viên/người dùng quốc tế"}, "user_status": {"type": "string", "description": "Trạng thái tài khoản người dùng"}, "student_program": {"type": "string", "description": "Chương trình đào tạo"}, "subject_id": {"type": "string", "description": "Mã môn học đăng ký"}, "class_id": {"type": "integer", "description": "Mã lớp học phần"}, "subject_credits": {"type": "integer", "description": "Số tín chỉ của môn học"}, "capacity_left": {"type": "integer", "description": "Số lượng chỗ trống còn lại trong lớp"}, "subject_level": {"type": "integer", "description": "Cấp độ môn học (1=Đại cương, 2=Cơ sở, 3=Chuyên ngành)"}}, "required": ["student_id", "student_type", "subject_id", "class_id", "subject_credits"]}',
    '{"type": "object", "properties": {"decision": {"type": "string", "description": "Kết quả quyết định", "enum": ["ALLOW", "DENY", "ALLOW_WITH_WARNING"]}, "reasons": {"type": "array", "items": {"type": "string"}, "description": "Danh sách lý do từ chối (nếu có)"}, "warnings": {"type": "array", "items": {"type": "string"}, "description": "Danh sách cảnh báo (nếu có)"}}, "required": ["decision"]}'
)
-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DELETE FROM decision_definitions WHERE key = 'enroll';
-- +goose StatementEnd
