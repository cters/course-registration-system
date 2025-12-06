# 0. Bảng DMN Tổng: Kết luận đăng ký môn học

**Tên:** Kết Quả Đăng Ký Môn

**Mục đích:** Bảng này tổng hợp kết quả từ các quyết định con để đưa ra kết luận cuối cùng về việc đăng ký môn học: **Thành công / Thất bại** và **Lý do Thất bại chính**.

## 📋 Input (Từ Các Quyết định Con)

| Tên Quyết định Con              | Kiểu Dữ liệu | Mô tả                                                    |
| ------------------------------- | ------------ | -------------------------------------------------------- |
| **Trạng_thái_sinh_viên_hợp_lệ** | Boolean      | Sinh viên có đang ở trạng thái được phép đăng ký không?  |
| **Đủ_tiên_quyết**               | Boolean      | Sinh viên đã hoàn thành các môn tiên quyết chưa?         |
| **Trong_giới_hạn_tín_chỉ**      | Boolean      | Số tín chỉ đăng ký có nằm trong giới hạn cho phép không? |
| **Không_vi_phạm_quy_định**      | Boolean      | Việc đăng ký này có vi phạm quy định không?              |
| **Không_bị_chặn_tài_chính**     | Boolean      | Sinh viên có bị chặn đăng ký vì lý do tài chính không?   |

## ⚙️ Output

| Tên Kết quả              | Kiểu Dữ liệu | Mô tả                                         |
| ------------------------ | ------------ | --------------------------------------------- |
| **Đăng_ký_thành_công**   | Boolean      | Kết luận cuối cùng: `true` nếu tất cả hợp lệ. |
| **Lý_do_thất_bại_chính** | Text         | Mô tả lý do thất bại đầu tiên được tìm thấy.  |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: First (F)

Vì đây là bảng tổng hợp, ta thường dùng **Hit Policy: First (F)**, nghĩa là quy tắc đầu tiên khớp và cho kết quả thất bại sẽ được trả về.

| #      | Trạng_thái_SV_hợp_lệ | Môn_còn_chỗ | Đủ_tiên_quyết | Không_trùng_lịch | Trong_giới_hạn_TC | Không_vi_phạm | Không_bị_chặn_TC | Đăng_ký_thành_công | Lý_do_thất_bại_chính                |
| ----- | -------------------- | ----------- | ------------- | ---------------- | ----------------- | ---------------- | ---------------- | ------------------ | ----------------------------------- |
| 2             | `false`              | -           | -             | -                | -                 | -                | -                | `false`            | "Trạng thái sinh viên không hợp lệ" |
| 3               | `true`               | `false`     | -             | -                | -                 | -                | -                | `false`            | "Lớp đã hết chỗ"                    |
| 4             | `true`               | `true`      | `false`       | -                | -                 | -                | -                | `false`            | "Chưa đủ điều kiện tiên quyết"      |
| 5               | `true`               | `true`      | `true`        | `false`          | -                 | -                | -                | `false`            | "Trùng lịch học"                    |
| 6               | `true`               | `true`      | `true`        | `true`           | `false`           | -                | -                | `false`            | "Vượt quá giới hạn tín chỉ"         |
| 7               | `true`               | `true`      | `true`        | `true`           | `true`            | `false`          | -                | `false`            | "Vi phạm quy định học lại"          |
| 8               | `true`               | `true`      | `true`        | `true`           | `true`            | `true`           | `false`          | `false`            | "Bị chặn vì lý do tài chính"        |
| **9** | **`true`**           | **`true`**  | **`true`**    | **`true`**       | **`true`**        | **`true`**       | **`true`**       | **`true`**         | **""**                              |

# 1. Bảng DMN: Kiểm tra thời gian đăng ký hợp lệ

**Tên:** Thời\_gian\_đăng\_ký\_hợp\_lệ

**Mục đích:** Bảng này kiểm tra xem thời điểm hiện tại của sinh viên có nằm trong khoảng thời gian đăng ký được phép cho học kỳ và loại sinh viên cụ thể hay không.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Mô tả |
|-------------------------------------|--------------|---------------------------------------------|
| **Thời\_điểm\_hiện\_tại** | Date | Thời gian hệ thống hoặc thời điểm sinh viên thực hiện đăng ký. |
| **Học\_kỳ** | String | Mã học kỳ (ví dụ: `251`, `252`). |
| **Loại\_sinh\_viên** | String | Phân loại sinh viên (ví dụ: `chính_quy`, `liên_thông`, `cao_học`). |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|-----------------------------|--------------|---------------------------------------|
| **Thời\_gian\_hợp\_lệ** | Boolean | Kết luận: `true` nếu nằm trong thời gian cho phép. |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: Unique (U)

| # | Loại\_sinh\_viên | Học\_kỳ | Thời\_điểm\_hiện\_tại | Thời\_gian\_hợp\_lệ |
|---|------------------------|--------------|-------------------------------------------|----------------------|
| 1 | `"chính_quy"` | `"251"` | $\in [2024-12-01, 2024-12-15]$ | `true` |
| 2 | `"chính_quy"` | `"251"` | **otherwise** | `false` |
| 3 | `"cao_học"` | `"251"` | $\in [2024-12-05, 2024-12-20]$ | `true` |
| 4 | `"cao_học"` | `"251"` | **otherwise** | `false` |
| 5 | `"liên_thông"` | `"251"` | $\in [2024-12-10, 2024-12-25]$ | `true` |
| 6 | `"liên_thông"` | `"251"` | **otherwise** | `false` |
| 7 | **-** | **-** | **-** | `false` |

# 2. Bảng DMN: Kiểm tra trạng thái sinh viên hợp lệ

**Tên:** Trạng\_thái\_sinh\_viên\_hợp\_lệ

**Mục đích:** Bảng này xác định liệu một sinh viên có đang ở trạng thái **hoạt động (active)** và **đủ điều kiện** để thực hiện đăng ký môn học hay không.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Mô tả |
|-------------------------------------|--------------|---------------------------------------------|
| **Trạng\_thái\_học\_tập** | String | Trạng thái chính thức của sinh viên (ví dụ: `đang_học`, `đình_chỉ`, `buộc_thôi_học`, `tạm_dừng`). |
| **Số_lần_cảnh_cáo_học_vụ** | Number | Cho biết sinh viên có đang bị cảnh cáo học vụ không. |
| **Có\_hồ\_sơ\_hợp\_lệ** | Boolean | Cho biết sinh viên đã hoàn thành đầy đủ các thủ tục và hồ sơ cần thiết không. |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|-----------------------------|--------------|---------------------------------------|
| **Trạng\_thái\_sinh\_viên\_hợp\_lệ** | Boolean | Kết luận: `true` nếu sinh viên được phép đăng ký. |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: First (F)

| # | Trạng\_thái\_học\_tập | Số\_lần\_cảnh\_cáo\_học\_vụ | Có\_hồ\_sơ\_hợp\_lệ | Trạng\_thái\_sinh\_viên\_hợp\_lệ |
|---|------------------------|------------------------------------|-----------------------|-----------------------------------|
| 1 | `"đình_chỉ"` | **-** | **-** | `false` |
| 2 | `"buộc_thôi_học"` | **-** | **-** | `false` |
| 3 | `"tạm_dừng"` | **-** | **-** | `false` |
| 4 | `"đang_học"` | 3 | **-** | `false` |
| 5 | `"đang_học"` | 0 | `false` | `false` |
| **6** | **`"đang_học"`** | 0 | **`true`** | **`true`** |

# 3. Bảng DMN: Kiểm tra môn còn chỗ (Sức chứa lớp)

**Tên:** Số\_lượng\_sinh\_viên\_trong\_lớp 

**Mục đích:** Bảng này xác định liệu còn chỗ trống trong lớp học cho môn đăng ký hay không.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Mô tả |
|-------------------------------------|--------------|---------------------------------------------|
| **Sĩ\_số\_tối\_đa** | Number | Số lượng sinh viên tối đa mà lớp học cho phép. |
| **Sĩ\_số\_hiện\_tại** | Number | Số lượng sinh viên đã đăng ký tính đến thời điểm hiện tại. |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|-----------------------------|--------------|---------------------------------------|
| **Môn\_còn\_chỗ** | Boolean | Kết luận: `true` nếu sinh viên có thể đăng ký vào môn học này. |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: First (F)

| # | Sĩ\_số\_hiện\_tại $\le$ Sĩ\_số\_tối\_đa | Môn\_còn\_chỗ |
|---|------------------------------------------------|----------------|
| **1** | **`true`** | **`true`** |
| 2 | `false` | `true` |
| 3 | `false` | `false` |

# 4. Bảng DMN: Kiểm tra Đủ Tiên Quyết (Prerequisite)

**Tên:** Đủ\_tiên\_quyết

**Mục đích:** Bảng này xác định sinh viên đã hoàn thành thành công tất cả các môn học **tiên quyết** (prerequisite) với **điểm tối thiểu** theo yêu cầu để đăng ký môn học hiện tại hay chưa.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Mô tả |
|---------------------------------------------|--------------|---------------------------------------------|
| **Danh\_sách\_môn\_tiên\_quyết\_của\_môn\_X** | List (String) | Tập hợp các mã môn tiên quyết bắt buộc. |
| **Danh\_sách\_môn\_đã\_đạt\_của\_sinh\_viên** | List (String) | Tập hợp các mã môn sinh viên đã hoàn thành. |
| **Điểm\_các\_môn\_tiên\_quyết** | List (Number) | Điểm số của sinh viên trong các môn tiên quyết (dùng để so sánh với điểm tối thiểu). |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|-----------------------------|--------------|---------------------------------------|
| **Đủ\_tiên\_quyết** | Boolean | Kết luận: `true` nếu tất cả yêu cầu tiên quyết đã được đáp ứng. |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: Unique (U)

| # | Có\_môn\_tiên\_quyết\_cần\_đạt? | Tất\_cả\_môn\_tiên\_quyết\_đều\_đã\_đạt\_điểm\_tối\_thiểu | Đủ\_tiên\_quyết |
|---|------------------------------------------|---------------------------------------------------------------|-----------------|
| 1 | `false` | **-** | `true` |
| **2** | **`true`** | **`true`** | **`true`** |
| 3 | `true` | `false` | `false` |

# 5. Bảng DMN: Kiểm tra Trùng lịch

**Tên:** Không\_trùng\_lịch

**Mục đích:** Bảng này xác định liệu môn học sinh viên đang cố gắng đăng ký có **trùng thời gian** (ngày, giờ, ca học) với bất kỳ môn học nào mà sinh viên đã đăng ký trước đó hay không.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Mô tả |
|---------------------------------------------|--------------|---------------------------------------------|
| **Lịch\_môn\_đăng\_ký** | Object/String | Chi tiết lịch học của môn hiện tại (ví dụ: `Thứ 2 - Ca 1, Thứ 4 - Ca 3`). |
| **Danh\_sách\_lịch\_các\_môn\_đã\_đăng\_ký** | List (Object) | Danh sách tất cả lịch học của các môn sinh viên đã đăng ký. |
| **Có\_trùng\_lịch** | Boolean | (Kết quả tiền xử lý) `true` nếu có bất kỳ sự trùng lặp nào giữa hai lịch. |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|-----------------------------|--------------|---------------------------------------|
| **Không\_trùng\_lịch** | Boolean | Kết luận: `true` nếu không có sự trùng lịch nào xảy ra. |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: Unique (U)

| # | Có\_trùng\_lịch | Không\_trùng\_lịch |
|---|---------------------|----------------------|
| 1 | `true` | `false` |
| 2 | `false` | `true` |

# 6. Bảng DMN: Kiểm tra Trong Giới hạn Tín chỉ

**Tên:** Trong\_giới\_hạn\_tín\_chỉ

**Mục đích:** Bảng này kiểm tra tổng số tín chỉ mà sinh viên dự kiến đăng ký (tín chỉ hiện tại + tín chỉ môn mới) có nằm trong phạm vi cho phép (tối đa và tối thiểu) của quy định hiện hành hay không.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Mô tả |
|---------------------------------------------|--------------|---------------------------------------------|
| **Tổng\_tín\_chỉ\_hiện\_tại** | Number | Tổng số tín chỉ sinh viên đã đăng ký thành công. |
| **Tín\_chỉ\_môn\_đăng\_ký** | Number | Số tín chỉ của môn học đang muốn đăng ký. |
| **Giới\_hạn\_tối\_đa\_theo\_quy\_định** | Number | Số tín chỉ tối đa cho phép đăng ký theo quy định chung. |
| **Giới\_hạn\_tối\_đa\_đặc\_biệt** | Number | Giới hạn tối đa riêng biệt (ví dụ: cho sinh viên xuất sắc), nếu có. |
| **Mức\_tín\_chỉ\_tối\_thiểu** | Number | Mức tín chỉ tối thiểu bắt buộc phải đăng ký (nếu có). |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|-----------------------------|--------------|---------------------------------------|
| **Trong\_giới\_hạn\_tín\_chỉ** | Boolean | Kết luận: `true` nếu tổng số tín chỉ nằm trong phạm vi cho phép. |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: Unique (U)

Để đơn giản hóa, ta giả định có một giá trị đầu vào tính toán trước là **Giới\_hạn\_tối\_đa\_hiệu\_lực** (Lấy giá trị lớn nhất giữa `Giới_hạn_tối_đa_theo_quy_định` và `Giới_hạn_tối_đa_đặc_biệt`).

| # | (Tổng\_TC\_hiện\_tại + TC\_môn\_mới) $\le$ Giới\_hạn\_tối\_đa\_hiệu\_lực | (Tổng\_TC\_hiện\_tại + TC\_môn\_mới) $\ge$ Mức\_tín\_chỉ\_tối\_thiểu | Trong\_giới\_hạn\_tín\_chỉ |
|---|---------------------------------------------------------------------------------|---------------------------------------------------------------------------------|-----------------------------|
| **1** | **`true`** | **-** | **`true`** |
| 2 | `false` | **-** | `false` |
| 3 | **-** | `false` | `false` |


# 7. Bảng DMN: Kiểm tra Không bị chặn Tài chính

**Tên:** Không\_bị\_chặn\_tài\_chính

**Mục đích:** Bảng này xác định liệu sinh viên có đang nợ các khoản phí (học phí, thư viện,...) vượt quá **ngưỡng cho phép** mà dẫn đến việc bị chặn chức năng đăng ký môn học hay không, có xem xét trường hợp được **mở khóa tạm thời**.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Mô tả |
|--------------------------------------------|--------------|---------------------------------------------|
| **Tổng\_số\_tiền\_nợ** | Number | Tổng số tiền sinh viên đang nợ hệ thống (ví dụ: học phí, phí ký túc xá). |
| **Ngưỡng\_nợ\_cho\_phép\_đăng\_ký** | Number | Mức nợ tối đa (VND/USD) được phép để sinh viên vẫn có thể đăng ký môn học. |
| **Có\_phê\_duyệt\_mở\_khoá\_tạm\_thời** | Boolean | Có sự phê duyệt đặc biệt (ví dụ: đã cam kết trả nợ) để bỏ qua lệnh chặn không. |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|--------------------------------------|--------------|---------------------------------------|
| **Không\_bị\_chặn\_tài\_chính** | Boolean | Kết luận: `true` nếu sinh viên không bị chặn đăng ký vì lý do tài chính. |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: First (F)

| # | Tổng\_số\_tiền\_nợ $\le$ Ngưỡng\_nợ\_cho\_phép\_đăng\_ký | Có\_phê\_duyệt\_mở\_khoá\_tạm\_thời | Không\_bị\_chặn\_tài\_chính |
|---|---------------------------------------------------------------|--------------------------------------|-------------------------------|
| **1** | **`true`** | **-** | **`true`** |
| 2 | `false` | `true` | `true` |
| 3 | `false` | `false` | `false` |


# 8. Bảng DMN: Đủ Điều kiện Đặc thù Môn

**Tên:** Đủ\_điều\_kiện\_đặc\_thù\_môn

**Mục đích:** Quyết định này so sánh các yêu cầu đầu vào đặc thù của môn học (như điểm rèn luyện, GPA, hoặc số tín chỉ tích lũy) với hồ sơ của sinh viên để xác định sinh viên có đủ điều kiện đặc thù để đăng ký môn học hay không.

---

## 📋 Input (Các Yếu tố Đầu vào)

| Tên Input | Kiểu Dữ liệu | Nguồn | Mô tả |
|-------------------------------------|--------------|-----------|--------------------------------------------------------|
| **Mã\_môn** | String | Môn học | Mã của môn học |
| **Yêu\_cầu\_điểm\_rèn\_luyện?** | Boolean | Môn học | Môn học này có yêu cầu điểm rèn luyện tối thiểu không? |
| **Ngưỡng\_điểm\_rèn\_luyện\_tối\_thiểu** | Number | Môn học | Mức điểm rèn luyện tối thiểu bắt buộc. |
| **Điểm\_rèn\_luyện\_của\_sinh\_viên** | Number | Sinh viên | Điểm rèn luyện hiện tại của sinh viên. |
| **Yêu\_cầu\_GPA?** | Boolean | Môn học | Môn học này có yêu cầu GPA tối thiểu không? |
| **Ngưỡng\_GPA\_tối\_thiểu** | Number | Môn học | Mức GPA tối thiểu bắt buộc. |
| **GPA\_của\_sinh\_viên** | Number | Sinh viên | GPA tích lũy hiện tại của sinh viên. |
| **Yêu\_cầu\_số\_tín\_chỉ\_tối\_thiểu?** | Boolean | Môn học | Môn học này có yêu cầu tích lũy tín chỉ tối thiểu không? |
| **Ngưỡng\_tín\_chỉ\_tối\_thiểu** | Number | Môn học | Mức tín chỉ tích lũy tối thiểu bắt buộc. |
| **Số\_tín\_chỉ\_đã\_tích\_lũy** | Number | Sinh viên | Tổng số tín chỉ sinh viên đã tích lũy. |

---

## ⚙️ Output

| Tên Kết quả | Kiểu Dữ liệu | Mô tả |
|--------------------------------------|--------------|---------------------------------------------|
| **Đủ\_điều\_kiện\_đặc\_thù\_môn** | Boolean | Kết luận: `true` nếu sinh viên đáp ứng tất cả các yêu cầu đặc thù. |
| **Lý\_do\_đặc\_thù** | Text | Mô tả lý do thất bại đặc thù (nếu có). |

---

## 📝 Bảng Quyết định (Decision Table) - Hit Policy: First (F)

| #  | Mã\_môn   | Yêu\_cầu\_ĐRL? | ĐRL\_SV $\ge$ Ngưỡng\_ĐRL | Yêu\_cầu\_GPA? | GPA\_SV $\ge$ Ngưỡng\_GPA | Yêu\_cầu\_TC? | TC\_SV $\ge$ Ngưỡng\_TC | Đủ\_điều\_kiện\_đặc\_thù\_môn | Lý\_do\_đặc\_thù                         |
|----|------------|-----------------|----------------------------|----------------|--------------------------|----------------|--------------------------|----------------------------------|-----------------------------------------|
| 1  | "CS101"    | `true`          | `false`                    | -              | -                        | -              | -                        | `false`                         | "Thiếu điểm rèn luyện tối thiểu"       |
| 2  | "MATH202"  | -               | -                          | `true`         | `false`                   | -              | -                        | `false`                         | "Thiếu GPA tối thiểu"                   |
| 3  | "PHYS303"  | -               | -                          | -              | -                        | `true`         | `false`                   | `false`                         | "Thiếu số tín chỉ tích lũy tối thiểu"  |
| 4  | "CS104"    | `false`         | -                          | `false`        | -                        | `false`        | -                        | **`true`**                       | ""                                      |
| 5  | "MATH101"  | **`true`**      | **`true`**                 | **`true`**     | **`true`**                | **`true`**     | **`true`**                | **`true`**                       | **""**                                  |
