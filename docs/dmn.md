# HỆ THỐNG QUY TẮC DMN ĐĂNG KÝ HỌC PHẦN

---

# B. Nhóm quy tắc tải học tập (Credit Load Validation)

## 1. Bảng DMN: check_credit_load_constraint

**Tên quyết định:** `check_credit_load_constraint`

**Mục đích:**  
Xác định tải học tập đăng ký có hợp lệ theo quy định học vụ hay không.

---

### 1.1. Input

| Tên Input | Kiểu | Mô tả |
|---|---|---|
| student_type | String | Loại hình sinh viên |
| academic_status | String | Tình trạng học vụ |
| total_registered_credits | Number | Tổng tín chỉ đăng ký |
| special_approval | Boolean | Có phê duyệt đặc biệt |

---

### 1.2. Output

| Tên Kết quả | Kiểu | Mô tả |
|---|---|---|
| thoa_dieu_kien_tin_chi | Boolean | `true` nếu tải học tập hợp lệ |

---

### 1.3. Decision Table – Hit Policy: **First (F)**

| # | student_type | academic_status | total_registered_credits | special_approval | thoa_dieu_kien_tin_chi |
|---|---|---|---|---|---|
| 1 | CQ | GOOD | <=21 | - | true |
| 2 | CQ | EXCELLENT | <=25 | true | true |
| 3 | CQ | - | >21 | false | false |
| 4 | VLVH | - | <=17 | - | true |
| 5 | - | - | - | - | false |

---

# C. Nhóm quy tắc tương thích năm học – cấp độ học phần

## 1. Bảng DMN: check_academic_year_course_level

**Tên quyết định:** `check_academic_year_course_level`

**Mục đích:**  
Đánh giá sự phù hợp giữa năm học sinh viên và cấp độ học phần.

---

### 1.1. Input

| Tên Input | Kiểu | Mô tả |
|---|---|---|
| student_academic_year | Number | Năm học hiện tại |
| course_level | Number | Cấp độ học phần |

---

### 1.2. Output

| Tên Kết quả | Kiểu | Mô tả |
|---|---|---|
| thoa_dieu_kien_chuan_sinh_vien_nam_hoc | Boolean | `true` nếu phù hợp lộ trình |

---

### 1.3. Decision Table – Hit Policy: **First (F)**

| # | student_academic_year | course_level | thoa_dieu_kien_chuan_sinh_vien_nam_hoc |
|---|---|---|---|
| 1 | 1 | 1 | true |
| 2 | 1 | >1 | false |
| 3 | 2 | <=2 | true |
| 4 | 2 | >2 | false |
| 5 | >=3 | <=5 | true |
| 6 | - | - | false |

---

# D. Nhóm quy tắc điều kiện đăng ký học phần tốt nghiệp

## 1. Bảng DMN: check_graduation_course_eligibility

**Tên quyết định:** `check_graduation_course_eligibility`

**Mục đích:**  
Xác định sinh viên có đủ điều kiện đăng ký học phần tốt nghiệp hay không.

---

### 1.1. Input

| Tên Input | Kiểu | Mô tả |
|---|---|---|
| graduation_course_type | String | Loại học phần tốt nghiệp |
| accumulated_credit_ratio | Number | Tỷ lệ tín chỉ tích lũy |
| foreign_language_requirement_met | Boolean | Đạt chuẩn ngoại ngữ |
| discipline_completed | Boolean | Hoàn thành học phần bắt buộc |

---

### 1.2. Output

| Tên Kết quả | Kiểu | Mô tả |
|---|---|---|
| thoa_dieu_kien_hoc_phan_tot_nghiep | Boolean | `true` nếu đủ điều kiện |

---

### 1.3. Decision Table – Hit Policy: **First (F)**

| # | graduation_course_type | accumulated_credit_ratio | foreign_language_requirement_met | discipline_completed | thoa_dieu_kien_hoc_phan_tot_nghiep |
|---|---|---|---|---|---|
| 1 | INTERNSHIP | >=0.65 | - | - | true |
| 2 | CAPSTONE | >=0.70 | - | - | true |
| 3 | THESIS | >=0.85 | true | true | true |
| 4 | THESIS | <0.85 | - | - | false |
| 5 | THESIS | >=0.85 | false | - | false |
| 6 | - | - | - | - | false |

---

