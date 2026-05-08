# Inventory Rules – Hệ thống đăng ký môn học

> Nguồn: **Quy định về học vụ và đào tạo – Phiên bản hợp nhất, Trường ĐH Bách Khoa – ĐHQG TP.HCM**.

Tài liệu này liệt kê **các rule nghiệp vụ** liên quan trực tiếp/gián tiếp đến **đăng ký môn học**, được chuẩn hoá để phục vụ thiết kế hệ thống microservice hiệu năng cao (P95 < 10ms, P99 < 100ms).

---

## 1. Nhóm điều kiện tư cách sinh viên (Student Eligibility)

| Rule ID | Mô tả rule | Input chính | Output | Tần suất | Volatility | Ghi chú kỹ thuật |
|-------|------------|-------------|--------|----------|------------|------------------|
| STU-01 | Sinh viên còn tình trạng **đang học** | student.status | allow/deny | Rất cao | Thấp | Cache dài TTL (>=5m) |
| STU-02 | Không bị **đình chỉ học tập** trong học kỳ | student.discipline | deny | Cao | Trung | Pre-filter |
| STU-03 | Không thuộc diện **buộc thôi học** | student.academic_status | deny | Trung | Thấp | Static rule |
| STU-04 | Đã hoàn tất **nhập học chính thức** | student.enrollment_status | allow/deny | Trung | Thấp | One-time flag |

---

## 2. Nhóm điều kiện học kỳ & thời gian (Semester & Time Window)

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| SEM-01 | Chỉ được đăng ký trong **thời gian cho phép** | now, semester.reg_window | allow/deny | Rất cao | Cao | Hot-path, cache ngắn |
| SEM-02 | Đúng **học kỳ đang hoạt động** | semester.status | allow/deny | Cao | Thấp | Static per semester |
| SEM-03 | Tuân thủ đợt đăng ký (chính thức / điều chỉnh) | reg.phase | allow/deny | Cao | Trung | Config-driven |

---

## 3. Nhóm điều kiện khối lượng học tập (Credit Load)

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| CRD-01 | Tổng số tín chỉ ≥ mức tối thiểu học kỳ | sum(credits) | deny | Cao | Thấp | Aggregation |
| CRD-02 | Tổng số tín chỉ ≤ mức tối đa cho phép | sum(credits) | deny | Cao | Trung | Depends GPA |
| CRD-03 | SV học vụ yếu bị giới hạn tín chỉ | gpa, warning_count | deny | Trung | Trung | Conditional rule |
| CRD-04 | SV năm cuối được phép vượt trần | year, graduation_flag | allow | Thấp | Trung | Exception rule |

---

## 4. Nhóm điều kiện tiên quyết & song hành (Prerequisite / Corequisite)

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| PRE-01 | Đã **đạt** môn tiên quyết | transcript | allow/deny | Rất cao | Thấp | Hot-path, index by course |
| PRE-02 | Được học **song hành** nếu cho phép | course.policy | allow/deny | Cao | Trung | Policy-based |
| PRE-03 | Không đạt thì không được đăng ký | grade | deny | Cao | Thấp | Static logic |

---

## 5. Nhóm điều kiện học lại / cải thiện / học vượt

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| RET-01 | Học lại khi điểm < đạt | transcript | allow | Trung | Thấp | Simple check |
| RET-02 | Học cải thiện khi điểm trong ngưỡng cho phép | grade | allow/deny | Trung | Trung | Configurable |
| ADV-01 | Học vượt khi đáp ứng điều kiện GPA | gpa | allow/deny | Thấp | Trung | Exception-based |

---

## 6. Nhóm điều kiện lớp học phần (Class Section)

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| CLS-01 | Lớp chưa **đủ sĩ số tối đa** | capacity, enrolled | allow/deny | Rất cao | Cao | Cache + atomic update |
| CLS-02 | Không trùng lịch học | timetable | deny | Rất cao | Thấp | Interval check |
| CLS-03 | Lớp dành riêng (CT đặc biệt, Khoa) | student.program | allow/deny | Trung | Trung | Attribute-based |

---

## 7. Nhóm điều kiện tài chính & nghĩa vụ

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| FIN-01 | Hoàn tất học phí kỳ trước | finance.status | allow/deny | Cao | Trung | Cache TTL ngắn |
| FIN-02 | Không bị khóa do nợ học phí | finance.lock | deny | Trung | Trung | External sync |

---

## 8. Nhóm điều kiện chương trình & ngành

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| PRG-01 | Môn thuộc CTĐT của SV | program.courses | allow/deny | Cao | Thấp | Indexed lookup |
| PRG-02 | Môn tự chọn được phép | elective_policy | allow/deny | Trung | Trung | Decision table |
| PRG-03 | Giới hạn môn ngoài khoa | faculty_policy | deny | Thấp | Trung | Configurable |

---

## 9. Nhóm rule ngoại lệ & quyết định hành chính

| Rule ID | Mô tả rule | Input | Output | Tần suất | Volatility | Ghi chú |
|-------|------------|-------|--------|----------|------------|--------|
| EXC-01 | Có quyết định cho phép đặc biệt | admin_decision | allow | Thấp | Cao | Manual override |
| EXC-02 | Miễn kiểm tra điều kiện tiên quyết | exemption | allow | Rất thấp | Cao | Audit required |

---

## 10. Phân loại kỹ thuật để triển khai

- **Static code (Go)**: STU-01, STU-03, SEM-02, PRE-03
- **Config / Decision table**: CRD-02, RET-02, PRG-02
- **Policy engine (OPA / WASM)**: PRE-01, CLS-03, EXC-01
- **Hot-path + cache mạnh**: SEM-01, CLS-01, PRE-01

---

## 11. Gợi ý bước tiếp theo

1. Chuẩn hoá mỗi rule thành schema:
   ```json
   {
     "rule_id": "PRE-01",
     "inputs": ["student_id", "course_id"],
     "cost": "HIGH",
     "expected_latency_ms": "<1",
     "cacheable": true
   }
   ```
2. Vẽ flow đăng ký môn → map rule vào từng stage.
3. Chọn 5 rule tốn kém nhất để tối ưu đầu tiên.

---

> Tài liệu này dùng làm **rule inventory nền** cho thiết kế kiến trúc, cache strategy, policy engine và load test.

