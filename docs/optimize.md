## 1. Phân tích vấn đề ban đầu

Mô hình cũ: `Request → Registration → (gRPC) Course (Read) → Check Logic → Registration (Write) → (gRPC) Course (Update +1)`

| Vấn đề | Mô tả |
|---|---|
| **Race Condition** | Check-Then-Act: SV A và B cùng đọc `49/50`, cả hai cùng ghi thành công → `51/50`. |
| **Network Latency** | gRPC blocking làm tăng RT; nếu Course Service chậm → cascading failure. |
| **DB Bottleneck** | Row lock trên bảng `class` khi update tuần tự → throughput giảm mạnh. |

---

## 2. Enrollment Flow tổng quan

```
Execute(ctx, req)
│
├── Phase 1 — Build Snapshot   [I/O bound]
│   ├── Phase 1a: FindByStudentIDAndPeriodID  (sequential, local DB)
│   └── Phase 1b: 3 goroutines in parallel  (errgroup)
│       ├── G1: Auth Service gRPC  → StudentType, MaxCredits, AcademicYear
│       ├── G2: CountByClass       → currentEnrollment  (local DB, graceful degradation)
│       └── G3: Course Service gRPC (Redis cache-aside, TTL=1h)
│               → ClassFact + prerequisite bitmasks
│
├── Phase 2 — Hard Rules   [CPU bound, fail-fast, fail-closed]
│   ├── PrerequisiteRule.Evaluate()  — O(1) bitmask AND
│   └── checkScheduleConflict()      — O(n) × O(1) bitset check
│       └── BitsetProvider fail → 503 SERVICE_UNAVAILABLE  (fail-closed)
│
├── Phase 3 — Soft Rules   [JDM / policy-based, fail-closed]
│   └── SoftRuleEvaluator.EvaluateSoftRules()  → ALLOW / DENY / ALLOW_WITH_WARNING
│       └── Evaluator error → 503 SERVICE_UNAVAILABLE  (fail-closed)
│
└── Phase 4 — DB Transaction với Redis primary gate
    ├── Phase 4a — Redis Slot Gate   [fast-reject TRƯỚC DB]
    │   ├── ReserveSlot() → ErrSlotsFull → 409 (không chạm DB)
    │   └── Redis unavailable → fallthrough sang DB gate
    ├── Phase 4b — Atomic DB Transaction
    │   ├── Tx: IncrementStudentCredits + AtomicIncrementRegistrationCount + CreateRegistration
    │   └── DB fail → ReleaseSlot() compensate Redis (INCR back)
    ├── asyncExecutor.Do()    (async cache invalidation)
    └── logChan <- log        (non-blocking audit log)
```

---

## 3. Phase 1 — EnrollmentSnapshotBuilder

`EnrollmentSnapshot` là một **immutable value object** chứa toàn bộ dữ liệu cần thiết cho pipeline ra quyết định. Nó được build một lần duy nhất, sau đó tất cả các phase tiếp theo chỉ đọc — không ghi.

### Tại sao dùng Snapshot pattern?

- **Immutability**: mỗi phase tạo ra kết quả riêng, không mutate dữ liệu chung → dễ test, dễ trace.
- **Pre-computation**: bitmask prerequisite, list class ID, v.v. được tính trước một lần → rule evaluation là pure CPU.
- **Separation of concerns**: Builder ở Infrastructure layer (làm I/O), Rule ở Domain layer (không đụng mạng/DB).

### Phase 1a — Sequential (bắt buộc chạy trước)

```go
existingRegs, err := b.regisRepo.FindByStudentIDAndPeriodID(ctx, req.StudentId, req.PeriodId)
```

Phải chạy trước vì `existingClassIDs` là input bắt buộc cho call Course Service ở Phase 1b
(để tính `RegisteringSubjectsMask` cho prerequisite song hành).

### Phase 1b — 3 goroutines song song (errgroup) ⚡

```
Tổng latency = max(auth_rtt, db_count_rtt, course_rtt)
             ≈ 1× RTT    (thay vì 3× RTT nếu chạy tuần tự)
```

| Goroutine | Nguồn dữ liệu | Kết quả | Fail policy |
|---|---|---|---|
| G1 — Auth gRPC | `auth-service` | `StudentType`, `MaxCredits`, `AcademicYear` | Fatal — trả error |
| G2 — Local DB | `go_registration_count` | `currentEnrollment` | Graceful — default `0` |
| G3 — Course gRPC | `course-service` (Redis cache TTL=1h) | `ClassFact` + bitmasks | Fatal — trả error |

**Graceful degradation của G2:** nếu `CountByClass` thất bại, `currentEnrollment = 0` và goroutine trả `nil`. `CapacityLeft` sẽ bằng `TheoryCapacity` — overestimate an toàn. Gate thực sự nằm ở transaction SQL trong Phase 4.

### Phase 1c — CPU-only assembly

```
CapacityLeft   = TheoryCapacity − currentEnrollment
RemainingSlots = TheoryCapacity − currentEnrollment   (export sang JDM)
EnrolledCredit = Σ reg.SubjectCredits  (từ existing registrations)
```

### Các trường capacity trong Snapshot

| Field | Ý nghĩa | Authoritative? |
|---|---|---|
| `TheoryCapacity` | Sức chứa tối đa của lớp, từ course-service | Có |
| `CapacityLeft` | `TheoryCapacity − currentEnrollment` tại thời điểm build | Không (advisory) |
| `RemainingSlots` | Cùng giá trị với `CapacityLeft`, export sang JDM qua `ToJDMInput()` | Không (advisory) |

> **Quan trọng:** `CapacityLeft` và `RemainingSlots` chỉ dùng cho rule evaluation (informational).
> Gate thực sự là **Redis `ReserveSlot()` (Phase 4a)** — fast-reject không cần DB.
> Nếu Redis down, fallback gate là câu SQL `WHERE registration_count < $capacity` trong Phase 4b.

---

## 4. Phase 2 — Hard Rules (fail-fast)

Hard rules là các ràng buộc **không thể override**. Chúng được sắp xếp theo thứ tự **rẻ nhất trước** để thoát sớm nhất có thể.

### 4a. PrerequisiteRule — O(1) bitmask

Mỗi bit trong `uint64` tương ứng với một môn học. Mapping `subjectID → bit position` được tính sẵn bởi course-service tại lúc gRPC call.

**Tiên quyết bắt buộc (required):**
```
pass condition:  (StudentPassedMask & RequiresMask) == RequiresMask
violation mask:  RequiresMask &^ StudentPassedMask    (bit = môn còn thiếu)
```

**Tiên quyết song hành (parallel):**
```
combinedMask   := StudentPassedMask | RegisteringSubjectsMask
pass condition:  (combinedMask & ParallelMask) == ParallelMask
violation mask:  ParallelMask &^ combinedMask
```

Mỗi check là **một phép AND 64-bit + một phép so sánh** — zero I/O, zero allocation.
Bỏ qua nếu mask tương ứng = 0 (môn không có prerequisite).

### 4b. ScheduleConflict — O(n) × O(1) bitset

Với mỗi lớp đã đăng ký, kiểm tra xung đột với lớp candidate:

```
conflict = HasDayPeriodOverlap(other) && HasWeeksOverlap(other)
```

**ScheduleBitset encoding:**

```
DayPeriodMask [2]uint64   →  84 bits: 7 ngày × 12 tiết
                              bit_pos = (dayOfWeek - 2) * 12 + (period - 1)
                              word 0: bit 0–63, word 1: bit 64–83

WeeksMask uint64           →  64 bits: tuần 1–64
                              bit (week-1) = 1 nếu lịch áp dụng tuần đó
```

**HasConflict() algorithm:**
```
HasDayPeriodOverlap: (a.DayPeriodMask[0] & b.DayPeriodMask[0] != 0) ||
                     (a.DayPeriodMask[1] & b.DayPeriodMask[1] != 0)
HasWeeksOverlap:      a.WeeksMask & b.WeeksMask != 0
HasConflict:          HasDayPeriodOverlap && HasWeeksOverlap
```

Bitsets được lấy từ `ScheduleProvider`:
1. Thử Redis cache (`ScheduleCache`, TTL=1h) — thường là một Redis GET duy nhất.
2. Cache miss → gRPC `GetSchedulesByClassIDs` → back-fill cache theo batch.
3. Lỗi fetch → trả **fail** (**fail-closed**, 503 `SERVICE_UNAVAILABLE`): DB không có schedule constraint nên fail-open sẽ tạo ra overlap không thể tự phát hiện.

---

## 5. Phase 3 — Soft Rules (JDM)

Các policy có thể cấu hình động qua decision engine:
- Giới hạn tín chỉ: `enrolledCredit + subjectCredits ≤ maxAllowedCredits`
- Năm học: `subject_level` phù hợp với `student.academic_year`
- Loại sinh viên: `student_type` được phép đăng ký môn này không

Kết quả: `ALLOW` / `DENY` / `ALLOW_WITH_WARNING`.

Nếu evaluator trả lỗi → trả `503 SERVICE_UNAVAILABLE` (**fail-closed**). DB không có bất kỳ policy constraint nào, nên fail-open có thể cho phép enrollment vi phạm business rule mà không có cơ chế phát hiện. Client nên retry khi nhận 503.

---

## 6. Phase 4 — Atomic DB Transaction

### Các bước trong DB Transaction (ACID, fallback capacity gate)

**Bước 1 — IncrementStudentCredits**
```sql
INSERT INTO student_semester_credits(student_id, period_id, enrolled_credits)
VALUES ($1, $2, $3)
ON CONFLICT (student_id, period_id) DO UPDATE
  SET enrolled_credits = enrolled_credits + EXCLUDED.enrolled_credits
```
DB check constraint `enrolled_credits ≤ max_credits` là phòng thủ cuối cùng.

**Bước 2 — AtomicIncrementRegistrationCount ⚡ (kỹ thuật then chốt)**
```sql
INSERT INTO go_registration_count(class_id, registration_count)
VALUES ($1, 1)
ON CONFLICT (class_id) DO UPDATE
  SET registration_count = go_registration_count.registration_count + 1
WHERE go_registration_count.registration_count < $2   -- capacity guard
```
- `rowsAffected == 0` → lớp đầy → trả `ErrClassFull`.
- Câu SQL này vừa là counter increment, vừa là capacity gate trong **một atomic operation**.
- Không cần row lock riêng, không có TOCTOU window.

**Bước 3 — CreateRegistration**
INSERT bản ghi đăng ký. Nếu fail → rollback tất cả bước trên.

### Redis Slot Gate — Primary capacity gate (TRƯỚC DB transaction)

`ReserveSlot()` chạy Lua script atomic trên Redis **trước** khi mở DB transaction:

```lua
if EXISTS key then
  if GET key > 0 then DECR key; return 1   -- success
  else return 0                             -- full  (ErrSlotsFull)
end
return -1                                   -- key missing (cold cache)
```

- Một round-trip duy nhất, không có TOCTOU giữa GET và DECR.
- Kết quả `0` → trả `service.ErrSlotsFull` → caller map thành **409** ngay lập tức, **không chạm DB**.
- Kết quả `1` → slot được reserved; caller tiến vào DB transaction.
- Kết quả `-1` (cold cache) → kích hoạt **singleflight** để tải lại counter từ DB:

```go
// Singleflight dedup: N goroutines cùng miss → chỉ 1 DB query
_, err, _ = cs.slotLoadGroup.Do(fmt.Sprintf("slot_load:%d", classID), func() (any, error) {
    currentCount, _ := cs.regisRepo.CountByClass(ctx, classID)
    remaining := capacity - currentCount
    cs.redisClient.SetNX(ctx, key, remaining, SlotTTL)  // chỉ set nếu chưa có
    return nil, nil
})
// Sau đó retry Lua script
```

`singleflight` ngăn **thundering herd**: với 50.000 concurrent requests cùng gặp cold cache, chỉ **1 DB query** được thực thi, các goroutine còn lại block và nhận kết quả chung.

**Compensation khi DB transaction thất bại:**
```go
if slotReserved {
    _ = uc.cacheService.ReleaseSlot(ctx, req.ClassId)  // INCR back
}
```
Nếu DB fail sau khi Redis đã DECR → `ReleaseSlot` INCR lại slot để Redis và DB nhất quán.

**Fallback khi Redis unavailable:**
Nếu `ReserveSlot` trả lỗi infrastructure (không phải `ErrSlotsFull`) → fallthrough sang DB transaction. DB vẫn có `AtomicIncrementRegistrationCount WHERE count < capacity` làm capacity gate cuối.

### Post-commit side effects (non-blocking, best-effort)

**a) Async cache invalidation ⚡**
```go
uc.asyncExecutor.Do(ctx, func(asyncCtx context.Context) error {
    return uc.cacheService.InvalidateClassFact(asyncCtx, req.ClassId)
})
```
`asyncExecutor.Do()` submit task vào goroutine pool (fire-and-forget). Hot path không bị block chờ cache write.
Lần `GetEnrollmentFacts` tiếp theo sẽ repopulate cache với enrollment count mới (TTL=1h, cache-aside pattern).

**c) Non-blocking audit log ⚡**
```go
select {
case uc.logChan <- &entity.RegistrationLog{...}:
default:
    uc.logger.Warn("Log channel full, dropping log")
}
```
`select { case: default: }` — nếu buffered channel đầy (back-pressure) thì drop log entry thay vì block response.
Channel được drain bởi background worker ghi batch vào audit table.

---

## 7. Bảng tổng hợp kỹ thuật tối ưu

| # | Kỹ thuật | Áp dụng ở đâu | Lợi ích |
|---|---|---|---|
| 1 | **Parallel I/O (errgroup)** | `EnrollmentSnapshotBuilder.Build()` Phase 1b | Latency = max(RTTs) thay vì sum |
| 2 | **O(1) bitmask prerequisite** | `PrerequisiteRule.Evaluate()` | Zero I/O, zero allocation per check |
| 3 | **O(1) bitset schedule conflict** | `ScheduleBitset.HasConflict()` | 2 AND ops thay vì nested loop |
| 4 | **Fail-fast hard rules** | `HardRuleEvaluator.Evaluate()` | Thoát sớm trước khi làm I/O nặng |
| 5 | **Atomic SQL counter** | `AtomicIncrementRegistrationCount` | Capacity gate + increment trong 1 SQL, không row lock |
| 6 | **Redis Lua script** | `ReserveSlot()` | Atomic DECR, 1 round-trip, không TOCTOU |
| 7 | **Singleflight (golang.org/x/sync)** | `ReserveSlot()` cold-cache path | N goroutines cùng miss → chỉ 1 DB query, không thundering herd |
| 8 | **Async cache invalidation** | `asyncExecutor.Do()` post-commit | Hot path không block chờ cache write |
| 9 | **Non-blocking audit log** | `select { case: default: }` | Back-pressure không làm chậm response |
| 10 | **Cache-aside + TTL hierarchy** | `GetEnrollmentFacts`, `ScheduleCache` | ClassFact=1h, Slot=24h, PeriodInfo=24h |
| 11 | **Read/Write DB split** | Repository layer | Read replica cho query, write replica cho transaction |
| 12 | **Graceful degradation** | G2 (`CountByClass`) trong errgroup | Slot count failure không block enrollment |
| 13 | **Redis primary capacity gate** | `executeEnrollmentTx()` Phase 4a | Lớp full → 409 mà không mở DB transaction; giảm DB load |
| 14 | **Compensation pattern** | Post-DB-fail `ReleaseSlot()` | Redis và DB luôn nhất quán dù request fail ở bước nào |
| 15 | **Soft rule fail-closed** | Phase 3 — evaluator error | 503 thay vì fail-open; tránh enroll thiếu policy check |
| 16 | **Schedule conflict fail-closed** | Phase 2 — bitset provider error | 503 thay vì pass-through; DB không có schedule constraint |
| 17 | **Slot reconciliation worker** | Background worker (5 phút/lần) | Sửa ghost slot từ crash window giữa DB commit và Redis update |

---

## 8. Error handling map

| Phase | Lỗi | HTTP response |
|---|---|---|
| Phase 1 (snapshot) | Bất kỳ | `500 InternalServerError` |
| Phase 2 (hard rules) | Vi phạm prerequisite / schedule conflict | `409 ConflictError` — prefix: tên rule |
| Phase 2 (hard rules) | BitsetProvider unavailable | `503 ServiceUnavailableError` — fail-closed |
| Phase 3 (soft rules) | Bị từ chối bởi policy | `409 ConflictError` — prefix: `POLICY_VIOLATION` |
| Phase 3 (soft rules) | Evaluator lỗi | `503 ServiceUnavailableError` — fail-closed |
| Phase 4a (Redis gate) | `ErrSlotsFull` | `409 ConflictError` — `CAPACITY_FULL` (không hit DB) |
| Phase 4a (Redis gate) | Redis unavailable | Fallthrough sang DB transaction |
| Phase 4b (transaction) | `ErrClassFull` | `409 ConflictError` (DB fallback gate) |
| Phase 4b (transaction) | DB error khác | `500 InternalServerError` |

---

---

# ChangeClass Flow & Performance Optimization

> **Scope:** `registration-service` — hàm `ChangeClassUsecase.Execute()` và các thành phần liên quan.
>
> **Source files được đề cập:**
> - `internal/registration/application/usecase/registration/change_class.go`
> - `internal/registration/infrastructure/persistence/repository/registration.repository.go`
> - `internal/registration/infrastructure/cache/cache.service.go`
> - `internal/registration/infrastructure/cache/async_executor.go`
> - `internal/registration/domain/schedule/schedule.conflict.policy.go`
> - `internal/registration/domain/schedule/bitset.go`

---

## 1. ChangeClass Flow tổng quan

```
Execute(ctx, classID, studentID, changeReq)
│
├── Phase 1 — Input Validation          [O(1), no I/O]
│   └── Idempotency guard: classID == newClassID → return nil
│
├── Phase 2 — Fetch Current Registration   [1× DB read]
│   ├── FindByStudentIDAndClassID()
│   ├── Không tìm thấy   → 404 NotFound
│   └── status ≠ approved → 409 Conflict
│
├── Phase 3 — Fetch New Class Facts     [Redis → gRPC fallback]
│   └── GetClassFact()  (cache-aside, TTL=1h)
│
├── Phase 4 — Business Rules Validation  [3 guards, fail-fast, fail-closed]
│   ├── Phase 4a: Subject mismatch check   [in-memory, sử dụng data đã có]
│   ├── Phase 4b: Schedule conflict check   [bitset O(1)]
│   │   └── BitsetProvider fail → 503 SERVICE_UNAVAILABLE  (fail-closed)
│   └── Phase 4b': Redis Slot Gate         [fast-reject TRƯỚC DB]
│       ├── ReserveSlot(newClassID) → ErrSlotsFull → 409 (không mở DB tx)
│       └── Redis unavailable → fallthrough sang DB gate
│
├── Phase 5 — Atomic DB Transaction     [với server-side OCC retry, tối đa 2 lần]
│   ├── Tx-Step 1: AtomicIncrementRegistrationCount (new class, capacity guard)
│   ├── Tx-Step 2: UpdateRegistrationChangeClass (OCC: WHERE version = $old_version)
│   ├── Tx-Step 3: AtomicDecrementRegistrationCount (old class)
│   └── DB fail → ReleaseSlot(newClassID) để compensate Redis
│
├── Phase 6 — Slot Management           [post-commit, best-effort]
│   ├── ReleaseSlot(oldClassID)   (Redis Lua script INCR)
│   └── asyncExecutor.Do()        (async invalidate ClassFact cho cả 2 lớp)
│
└── Phase 7 — Audit Log                 [non-blocking channel]
    └── logChan <- log  (select { case: default: })
```

---

## 2. Phase 1 — Input Validation & Idempotency Guard

```go
if classID == changeReq.NewClassID {
    return nil  // no-op
}
```

Kiểm tra idempotency **trước mọi I/O**. Tránh toàn bộ pipeline cho trường hợp SV gọi API trùng lặp (ví dụ: double-click, retry). Đây là optimization rẻ nhất: O(1) và zero I/O.

---

## 3. Phase 3 — Cache-first Class Facts

`GetClassFact()` sử dụng pattern **cache-aside**:

```
Redis GET class_fact:{classID}
  │
  ├── Hit  → deserialize JSON → return
  └── Miss → gRPC GetClassFact (course-service) → SET cache (TTL=1h) → return
```

Nếu Redis down: fallback trực tiếp sang gRPC. ClassFact (`TheoryCapacity`, `SubjectID`) là read-heavy và ít thay đổi — TTL 1h là hợp lý.

---

## 4. Phase 4 — Business Rules (2 guards, fail-fast)

### Tối ưu so với phiên bản cũ

**Phiên bản cũ (anti-pattern)** có 4 guards:
- 4a. Subject mismatch ✅ giữ nguyên
- 4b. `Exists()` — 1× DB round-trip ❌ **đã xóa**
- 4c. `CountByClass()` — 1× DB round-trip ❌ **đã xóa**
- 4d. Schedule conflict ✅ giữ nguyên → đổi thành 4b

**Lý do xóa 4b và 4c:**

| Guard cũ | Vấn đề | Xử lý thay thế |
|---|---|---|
| `Exists()` | +1 DB round-trip, UNIQUE constraint trong transaction sẽ từ chối duplicate anyway | DB UNIQUE constraint trong Tx Phase 5 |
| `CountByClass()` | +1 DB round-trip, race condition TOCTOU: nhiều requests pass check rồi race vào Tx | `AtomicIncrementRegistrationCount` WHERE clause trong Tx Phase 5 |

Dưới tải cao, mỗi DB round-trip tiết kiệm được = giảm trực tiếp tail latency.

### 4a. Subject mismatch — in-memory, zero I/O

```go
if reg.SubjectID != newClassFacts.SubjectID {
    return response.NewConflictError("SUBJECT_MISMATCH: ...")
}
```

Dữ liệu đã có sẵn từ Phase 2 (`reg`) và Phase 3 (`newClassFacts`) → zero I/O thêm.

### 4b. Schedule Conflict — O(n) × O(1) bitset với ExcludeClassID

Điểm đặc thù của ChangeClass so với Enroll: phải **loại trừ lớp cũ** đang bị thay thế khỏi conflict check.

```go
policy := schedule.NewScheduleConflictPolicy().
    WithExistingSchedules(existingBitsets).
    WithCandidateSchedules(candidateBitsets).
    WithExcludeClassID(oldClassID)     // ← bỏ qua lớp đang thay thế

if policy.HasConflict() { ... }
```

`HasConflict()` duyệt existing bitsets, skip khi `existing.ClassID == ExcludeClassID`:
```
for each existing:
    if existing.ClassID == excludeID → skip
    if candidate.HasConflict(existing) → conflict!
```

Mỗi `HasConflict()` = 3 bitwise ops (AND + AND + AND), không loop qua từng slot.

**Fail-closed khi gRPC schedule provider unavailable:**

Phiên bản cũ: log `"assuming no conflict"` rồi `return nil` (**fail-open** — nguy hiểm).

Phiên bản hiện tại: **fail-closed** — trả `503 SERVICE_UNAVAILABLE`:
```go
c.logger.Error("ChangeClass: schedule conflict check BLOCKED — bitset provider unavailable",
    zap.String("student_id", studentID),
    zap.Int32("old_class_id", oldClassID),
    zap.Int32("new_class_id", newClassID),
    zap.Error(err),
)
return response.NewServiceUnavailableError(
    "Schedule conflict check temporarily unavailable, please retry",
)
```

**Lý do fail-closed:**
1. DB **không có** bất kỳ schedule constraint nào — nếu allow-through, overlap sẽ tạo ra và không có cơ chế tự phát hiện.
2. Transient gRPC failure thường ngắn (< 1s); client retry sau vài giây là đủ.
3. Fail-open ở đây nghĩa là dữ liệu corrupted vĩnh viễn, không phải chỉ UX concern.

---

## 5. Phase 5 — Atomic DB Transaction với OCC Retry

### Transaction 3 bước (ACID, no row lock)

**Bước 1 — Giữ slot mới (AtomicIncrementRegistrationCount)**
```sql
INSERT INTO go_registration_count (class_id, registration_count) VALUES ($1, 1)
ON CONFLICT (class_id) DO UPDATE
  SET registration_count = go_registration_count.registration_count + 1
WHERE go_registration_count.registration_count < $2   -- capacity guard
```
- `rowsAffected == 0` → lớp mới đầy → rollback → trả `ErrClassFull`.
- Vừa là capacity gate, vừa là increment trong **một atomic SQL operation**.
- Không cần `SELECT FOR UPDATE`, không tạo row lock → throughput cao hơn.

**Bước 2 — Cập nhật registration (Optimistic Concurrency Control)**
```sql
UPDATE go_registration
SET class_id = $2, version = version + 1, updated_at = NOW()
WHERE registration_id = $1 AND version = $3   -- OCC guard
RETURNING registration_id
```
- `rowsAffected == 0` → version mismatch (concurrent modification) → `ErrOptimisticLock`.
- Không dùng pessimistic lock (`SELECT FOR UPDATE`) → nhiều goroutine có thể chạy song song.

**Bước 3 — Trả slot cũ (AtomicDecrementRegistrationCount)**
```sql
UPDATE go_registration_count
  SET registration_count = registration_count - 1
WHERE class_id = $1 AND registration_count > 0   -- safe guard, không đi âm
```

### Server-side OCC Retry (tối đa 2 lần)

Dưới tải cao, nhiều students có thể trigger `ErrOptimisticLock` trên cùng một registration.
Thay vì trả `409 CONCURRENT_MODIFICATION` cho client ngay (buộc client retry), server tự retry:

```
attempt 0 → Tx thất bại (ErrOptimisticLock)
    ↓
Re-fetch registration từ DB (lấy version mới nhất)
    ↓
attempt 1 → Tx thất bại (ErrOptimisticLock)
    ↓
Re-fetch registration từ DB
    ↓
attempt 2 → Tx thành công  ✓  (hoặc trả lỗi cho client nếu vẫn fail)
```

```go
for attempt := 0; attempt <= maxRetries; attempt++ {
    txErr = c.regisRepo.ChangeClass(ctx, &repository.ChangeClassInput{
        ...,
        OldVersion: currentReg.Version,  // luôn dùng version mới nhất
    })
    if txErr == nil { break }
    if !errors.Is(txErr, domainerrors.ErrOptimisticLock) { break }

    // Re-fetch để lấy version hiện tại sau conflict
    currentReg, err = c.regisRepo.FindByStudentIDAndClassID(ctx, classID, studentID)
}
```

**Tại sao không retry vô hạn?** Giới hạn 2 retries ngăn request chiếm goroutine quá lâu. Sau 3 lần thất bại, lỗi trả về client với message `CONCURRENT_MODIFICATION`.

---

## 6. Phase 6 — Slot Management (post-commit)

> **Lưu ý:** `ReserveSlot(newClassID)` đã được thực hiện ở **Phase 4b'** (trước DB) như primary gate.
> Phase 6 chỉ còn `ReleaseSlot(oldClassID)` sau khi DB transaction đã thành công.

### Release slot lớp cũ (post-DB-commit)

```lua
-- ReleaseSlot: chỉ INCR nếu key tồn tại
if redis.call("EXISTS", KEYS[1]) == 1 then
    return redis.call("INCR", KEYS[1])
else
    return 0  -- key missing, không tạo key mới để tránh phantom counter
end
```

Khi `ReleaseSlot` thất bại → chỉ log WARN, không fail request. DB đã consistent từ Phase 5. Redis slot counter được coi là **approximate** — `SlotReconciliationWorker` sẽ sửa drift định kỳ.

### Compensation khi DB transaction fail (Phase 5)

Nếu DB transaction thất bại sau khi slot đã được reserved ở Phase 4b', `ReleaseSlot` được gọi để INCR lại:
```go
if newSlotReserved {
    _ = c.cacheService.ReleaseSlot(ctx, changeReq.NewClassID)  // INCR back
}
```

### Async cache invalidation cho cả 2 lớp

```go
c.asyncExecutor.Do(ctx, func(asyncCtx context.Context) error {
    _ = c.cacheService.InvalidateClassFact(asyncCtx, classID)         // lớp cũ
    return c.cacheService.InvalidateClassFact(asyncCtx, changeReq.NewClassID)  // lớp mới
})
```

Cả hai lớp bị invalidate trong một task async — các request tiếp theo sẽ repopulate cache với enrollment count mới.

---

## 7. Bảng tổng hợp kỹ thuật tối ưu

| # | Kỹ thuật | Áp dụng ở đâu | Lợi ích |
|---|---|---|---|
| 1 | **Idempotency guard** | Phase 1 — `classID == newClassID` | O(1), thoát trước mọi I/O |
| 2 | **Cache-aside (Redis → gRPC)** | Phase 3 — `GetClassFact()` | Giảm gRPC call cho read-heavy data |
| 3 | **Loại bỏ pre-check duplicate (4b cũ)** | Phase 4 | Tiết kiệm 1 DB round-trip; UNIQUE constraint xử lý |
| 4 | **Loại bỏ pre-check capacity (4c cũ)** | Phase 4 | Tiết kiệm 1 DB round-trip; atomic SQL xử lý |
| 5 | **O(1) bitset conflict với ExcludeClassID** | Phase 4b — `ScheduleConflictPolicy` | Bỏ qua lớp cũ đúng cách, zero loop per slot |
| 6 | **Atomic SQL counter (UPSERT + WHERE)** | Phase 5 — Bước 1 & 3 | Capacity gate + increment trong 1 SQL, không row lock |
| 7 | **Optimistic Concurrency Control (OCC)** | Phase 5 — Bước 2 (`WHERE version = $x`) | No row lock, high concurrency |
| 8 | **Server-side OCC retry (max 2×)** | Phase 5 — retry loop | Giảm 409 trả về client dưới tải cao |
| 9 | **Redis Lua script** | Phase 4b' & Phase 6 — `ReserveSlot`, `ReleaseSlot` | Atomic INCR/DECR, 1 round-trip, không TOCTOU |
| 10 | **Async cache invalidation (2 lớp)** | Phase 6 — `asyncExecutor.Do()` | Hot path không block chờ cache write |
| 11 | **Non-blocking audit log** | Phase 7 — `select { case: default: }` | Back-pressure không làm chậm response |
| 12 | **Redis primary capacity gate** | Phase 4b' — `ReserveSlot()` trước DB tx | Lớp full → 409 không mở DB transaction; giảm DB load |
| 13 | **Compensation pattern** | Post-DB-fail `ReleaseSlot()` | Redis và DB nhất quán dù request fail ở bất kỳ bước nào |
| 14 | **Schedule conflict fail-closed** | Phase 4b — bitset provider error | 503 thay vì pass-through; DB không có schedule constraint |
| 15 | **Singleflight (golang.org/x/sync)** | `ReserveSlot()` cold-cache path | N goroutines cùng miss → chỉ 1 DB query |
| 16 | **Slot reconciliation worker** | Background worker (5 phút/lần) | Sửa ghost slot do crash giữa DB commit và Redis update |

---

## 8. Error handling map

| Phase | Lỗi | HTTP response |
|---|---|---|
| Phase 1 | Invalid input | `400 ValidationError` |
| Phase 2 | Registration not found | `404 NotFoundError` |
| Phase 2 | Status ≠ approved | `409 ConflictError` |
| Phase 3 | GetClassFact fail | `500 InternalServerError` |
| Phase 4a | Subject mismatch | `409 ConflictError` — `SUBJECT_MISMATCH` |
| Phase 4b | Schedule conflict | `409 ConflictError` — `SCHEDULE_CONFLICT` |
| Phase 4b | BitsetProvider unavailable | `503 ServiceUnavailableError` — **fail-closed** |
| Phase 4b' | `ErrSlotsFull` (Redis gate) | `409 ConflictError` — `CAPACITY_FULL` (không hit DB) |
| Phase 4b' | Redis unavailable | Fallthrough sang DB transaction |
| Phase 5 | `ErrClassFull` (DB fallback gate) | `409 ConflictError` — `CAPACITY_FULL` |
| Phase 5 | `ErrOptimisticLock` (sau 3 lần retry) | `409 ConflictError` — `CONCURRENT_MODIFICATION` |
| Phase 5 | DB fail (sau slot reserved) | `500 InternalServerError` + `ReleaseSlot()` compensate |

---

## 9. So sánh ChangeClass vs Enroll

| Khía cạnh | Enroll | ChangeClass |
|---|---|---|
| **Snapshot build** | `EnrollmentSnapshotBuilder` (3 parallel goroutines) | Không có snapshot — data lấy on-demand |
| **Hard rules** | Prerequisite (bitmask) + ScheduleConflict | ScheduleConflict + `ExcludeClassID` (lớp cũ) + Subject mismatch |
| **Soft rules** | `LocalSoftRuleEvaluator` (Zen Engine in-process) | Không áp dụng |
| **Capacity pre-check** | Không (chỉ advisory trong snapshot) | Không (bị loại bỏ, transaction xử lý) |
| **DB Transaction** | IncrementCredits + IncrementCount + CreateReg | IncrementCount (lớp mới) + UpdateReg (OCC) + DecrementCount (lớp cũ) |
| **OCC retry** | Không (dùng UPSERT, không cần OCC) | Có — tối đa 2 lần server-side retry |
| **Redis slot** | ReserveSlot trước DB (Phase 4a gate); compensation ReleaseSlot nếu DB fail | ReserveSlot trước DB (Phase 4b' gate); ReleaseSlot sau DB commit (Phase 6); compensation nếu DB fail |
| **Async cache** | InvalidateClassFact (lớp mới) | InvalidateClassFact (lớp cũ + lớp mới) |
| **Fail-closed policy** | Soft rule error → 503; Schedule conflict provider error → 503 | Schedule conflict provider error → 503 |

---

---

# Cross-cutting Concerns

## Slot Counter Consistency

### Vấn đề: Ghost Slot

Khi Redis là **primary gate**, xuất hiện một crash window nhỏ:

```
1. DB commit thành công        (registration saved)
2. ← process crash ở đây →
3. ReleaseSlot / ReserveSlot   (KHÔNG được gọi)
```

Kết quả: Redis slot counter lệch so với DB truth. Đây gọi là **ghost slot** — Redis nghĩ còn slot (hoặc ít slot hơn thực tế), trong khi DB đã ghi thực tế ngược lại.

### Giải pháp A: ErrSlotsFull + Compensation Pattern

```go
// Domain sentinel — phân biệt "class full" vs lỗi infrastructure
var ErrSlotsFull = errors.New("no available slots")  // service.ErrSlotsFull
```

**Enroll flow:**
```
ReserveSlot() → ErrSlotsFull → 409 ngay (không hit DB)
             → infrastructure error → fallthrough to DB
             → success (slotReserved = true)
                   ↓ DB transaction
               success → slot stays reserved ✓
               fail    → ReleaseSlot() compensate
```

**ChangeClass flow (Phase 4b'):**
```
ReserveSlot(newClassID) → ErrSlotsFull → 409 ngay
                        → success (newSlotReserved = true)
                              ↓ DB transaction
                          success → ReleaseSlot(oldClassID) in Phase 6 ✓
                          fail    → ReleaseSlot(newClassID) compensate
```

Compensation **giảm thiểu** ghost slot nhưng không loại bỏ hoàn toàn (crash sau DB commit, trước `ReleaseSlot` call).

### Giải pháp B: SlotReconciliationWorker (background)

**File:** `infrastructure/worker/slot_reconciliation_worker.go`

Worker chạy mỗi 5 phút, so sánh Redis counter với DB truth và tự động sửa drift:

```
Tick mỗi 5 phút:
│
├── 1. SCAN Redis: class:remaining_slots:*    [tìm tất cả slot keys đang tồn tại]
├── 2. CountByClasses(DB)                     [batch query, 1 round-trip cho N class]
├── 3. GetClassFact(classID) per class        [lấy capacity từ Redis cache (TTL=1h)]
├── 4. So sánh: correctRemaining = capacity - dbCount
└── 5. Nếu Redis ≠ correctRemaining → SET key correctRemaining (giữ TTL cũ)
```

**Chi tiết implementation:**
- Dùng `redis.Scan` với batch size 100 để tránh blocking Redis
- `CountByClasses` là batch query IN ($1::int[]) — 1 DB round-trip cho toàn bộ N class
- `GetClassFact` dùng Redis-cached response (gần như free)
- Chỉ ghi Redis nếu có drift thực sự → không tạo write pressure khi system stable
- Giữ TTL gốc của key khi overwrite (`TTL` command trước khi `SET`)

**Logging:**
```go
// Mỗi drift được log với đầy đủ context
logger.Info("Slot reconciliation: corrected drift",
    zap.Int32("class_id", classID),
    zap.Int("redis_was", currentVal),
    zap.Int32("redis_now", correctRemaining),
    zap.Int32("db_count", dbCount),
    zap.Int32("capacity", capacity),
)
```

### Singleflight — Thundering Herd Protection

**File:** `infrastructure/cache/cache.service.go` — field `slotLoadGroup singleflight.Group`

Khi Redis key missing (cold cache hoặc TTL hết hạn), nhiều goroutines cùng thấy `result == -1`:

**Trước (thundering herd):**
```
50.000 goroutines cùng miss → 50.000 calls CountByClass(DB) → DB quá tải
```

**Sau (singleflight):**
```
50.000 goroutines cùng miss
    │
    └── singleflight.Do("slot_load:123", func() { CountByClass + SetNX })
        ├── Goroutine #1 (winner) → thực thi query DB
        └── Goroutines #2-50000  → block, đợi #1 xong → dùng chung kết quả
            ↓
        Tất cả retry Lua script với key đã có → chỉ 1 DB query
```

`singleflight.Group` được embed trực tiếp vào `cacheService` struct (không shared state phức tạp, không lock thủ công).