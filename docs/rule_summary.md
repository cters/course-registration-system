# Các lớp logic nghiệp vụ
## 1. Logic tĩnh, if-then rõ ràng --> DMN
Các rule kiểu
- Điều kiện tiên quyết (prerequisite)
- Song hành (co-requisite)
- Giới hạn tín chỉ tối đa / tối thiể
- Điều kiện theo khoa / khóa / chương trình đào tạo

## 2. Logic động phức tạp --> Custom Algorithm
Các bài toán: 
- Conflict detection (time-slot overlap)
- Capacity allocation
- Optimization / matching
- Graph / interval / bitmask / heuristic

## 3. Quy trình có human tasks --> Workflow Engine (BPMN)
Các case phù hợp:
- Đăng ký vượt tín chỉ → chờ cố vấn duyệt
- Ngoại lệ chương trình
- Khiếu nại / override rule

## 4. Tham số cấu hình đơn giản --> Configuration Table
Phù hợp cho:
- Max tín chỉ / học kỳ
- Thời gian mở đăng ký
- Ngưỡng cảnh báo
- Feature flag (enable/disable rule)

# Rule Evaluation Pipeline
Pipeline đảm bảo:
1. Fail fast (loại sớm các case chắc chắn sai)
2. Phân tầng đúng loại rule
3. Chịu tải cao (peak registration)
4. Giải thích được kết quả cho SV & phòng đào tạo
5. Dễ mở rộng (thêm rule, workflow sau này)

## Configuration Gate (Hard Stop)
Loại rule:
- Thời gian đăng ký còn mở không?
- SV có bị khóa học vụ không?

## DMN Pre-Filter (Declarative Rules)
Rule điển hình:
- Prerequisite
- Corequisite
- Giới hạn tín chỉ

## Algorithmic Validation (Domain Logic)
Rule điển hình:
- Xung đột lịch học
- Trùng ca học
- Capacity allocation

## Conditional / Human Workflow (Optional)

## Commit / Reject + Explanation
Nếu pass tất cả hard rules:
- Commit enrollment
- Emit success event

# Phân loại tiền kiểm / hậu kiểm
## Tiền kiểm (Pre-check / Hard rule)
**Đặc điểm**
- Deterministic
- Không có ngoại lệ
- Không cần con người
- Không nên async
- Thường là DMN / Config / Algorithm

## Hậu kiểm (Post-check/ Soft rule)
**Đặc điểm**
- Có thể override
- Có thể async
- Có thể involve human
- Có thể batch xử lý
- Thường là Workflow / Job / Audit

## Implement
```text
[Config Gate]
   ↓
[DMN Pre-check]      ← TIỀN KIỂM
   ↓
[Algorithm Check]
   ↓
[Enroll Tentative]   ← Ghi trạng thái PENDING
   ↓
[Post-check Jobs]    ← HẬU KIỂM
   ↓
[Confirm / Revoke]
```

# Overall Flow Enroll()
```text
Request
  ↓
[Static & Config Gate]
  ↓
[Time Window]
  ↓
[Student + Finance]
  ↓
[Program Scope]
  ↓
[Prerequisite]
  ↓
[Credit Load]
  ↓
[Class Section]
  ↓
[Retake / Advance]
  ↓
[Admin Exception]
  ↓
Commit | Pending | Reject
```

## CONFIG + SYSTEM GATE (Hard stop – O(1))
Rule áp dụng
- STU-01: đang học
- STU-03: không buộc thôi học
- STU-04: đã nhập học
- SEM-02: học kỳ active

Kỹ thuật:
- Static code
- Cache TTL dài
- Không branch phức tạp

## TIME WINDOW & PHASE GATE (Hot-path)
Rule áp dụng
- SEM-01: trong thời gian đăng ký
- SEM-03: đúng phase

Kỹ thuật:
- In-memory cache
- Config-driven
- Volatile → TTL ngắn

## STUDENT ELIGIBILITY FILTER
Rule áp dụng
- STU-02: không đình chỉ
- FIN-01, FIN-02: tài chính

Kỹ thuật:
- Cache + async sync
- External data nhưng snapshot

## PROGRAM & COURSE SCOPE CHECK
Rule áp dụng
- PRG-01: môn thuộc CTĐT
- PRG-02: môn tự chọn
- PRG-03: ngoài khoa

Kỹ thuật:
- Indexed lookup
- Decision table / OPA

## PREREQUISITE / COREQUISITE (DMN / Policy)
Rule áp dụng
- PRE-01: đạt tiên quyết
- PRE-02: song hành
- PRE-03: không đạt → deny
- EXC-02: miễn điều kiện (override)

Kỹ thuật:
- Policy engine (OPA/WASM)
- Cache theo (student, course)

## CREDIT LOAD CHECK (Conditional)
Rule áp dụng
- CRD-01: ≥ min
- CRD-02: ≤ max
- CRD-03: học vụ yếu
- CRD-04: năm cuối vượt trần

Kỹ thuật:
- Aggregation
- Decision table
- Có thể soft-fail

## CLASS SECTION CHECK (Algorithmic)
Rule áp dụng
- CLS-01: còn chỗ
- CLS-02: không trùng lịch
- CLS-03: lớp riêng

Kỹ thuật:
- Interval / bitmask
- Atomic capacity check
- Redis / DB CAS

## ADMIN EXCEPTION OVERRIDE (Chưa làm)
Rule áp dụng
- EXC-01: quyết định đặc biệt

## COMMIT / PENDING / REJECT
