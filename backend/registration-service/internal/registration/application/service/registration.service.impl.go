package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/enrollment"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/schedule"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	authproto "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/auth"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"
)

type registrationService struct {
	regisRepo         repository.RegistrationRepository
	logRepo           repository.LogRepository
	periodRepo        repository.RegistrationPeriodRepository
	config            setting.Config
	logger            *zap.Logger
	redisClient       *redis.Client
	courseClient      course.CourseServiceClient
	authClient        authproto.AuthServiceClient
	cacheService      service.CacheService
	singleflightGroup singleflight.Group
	logChan           chan *entity.RegistrationLog
	
	// Schedule Conflict Service - detects schedule conflicts
	conflictService   *schedule.ConflictService

	// Soft Rule Evaluator - evaluates policy-based rules via JDM
	softRuleEvaluator service.SoftRuleEvaluator
}

const logChannelBufferSize = 1000

// GetRegistrationResults implements RegistrationService.
func (r *registrationService) GetRegistrationResults(ctx context.Context, periodID int32) ([]*dto.RegistrationResult, error) {
	registrations, err := r.regisRepo.GetRegistrationResults(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration results: %w", err))
	}

	out := make([]*dto.RegistrationResult, 0, len(registrations))
	for _, reg := range registrations {
		out = append(out, &dto.RegistrationResult{
			ID:               reg.RegistrationID,
			StudentID:        reg.StudentID,
			ClassID:          reg.ClassID,
			RegistrationDate: reg.RegistrationDate,
			Status:           string(reg.RegistrationStatus),
			CreatedAt:        time.Now(), // nếu DB có field thì dùng field của DB
			UpdatedAt:        time.Now(),
		})
	}
	return out, nil
}

func (r *registrationService) CheckUserRegisteredClass(ctx context.Context, classId int32, studentId string) (int, error) {
	regisFound, err := r.regisRepo.CheckUserRegisteredClass(ctx, studentId, classId)
	if err != nil {
		return http.StatusInternalServerError, response.NewInternalServerError(fmt.Errorf("check registration: %w", err))
	}
	if regisFound {
		return http.StatusConflict, response.NewConflictError(fmt.Sprintf("student %s already registered class %d", studentId, classId))
	}
	return http.StatusOK, nil
}

// Enroll đăng ký một sinh viên vào một lớp học.
//
// ENROLLMENT FLOW:
// ┌─────────────────────────────────────────────────────────────────────────┐
// │ 1. Build Snapshot (I/O)                                                 │
// │    └── Fetch all data needed for decision making                        │
// │                                                                         │
// │ 2. Evaluate HARD RULES (Pure, Fast, Non-overridable)                   │
// │    ├── checkPrerequisite() - O(1) bitmask check                        │
// │    ├── checkScheduleConflict() - overlap detection                      │
// │    └── FAIL FAST if any hard rule violated                             │
// │                                                                         │
// │ 3. Evaluate SOFT RULES (JDM, Policy-based)                             │
// │    ├── Build DecisionContext                                            │
// │    ├── Call Decision Service (JDM)                                      │
// │    └── Return ALLOW / DENY / ALLOW_WITH_WARNING                        │
// │                                                                         │
// │ 4. Execute Saga (if approved)                                          │
// └─────────────────────────────────────────────────────────────────────────┘

func (r *registrationService) Enroll(ctx context.Context, req *dto.RegisterClassReq) error {
	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1 — SNAPSHOT CONSTRUCTION (I/O Allowed)
	// ════════════════════════════════════════════════════════════════════════
	snapshot, err := r.buildEnrollmentSnapshot(ctx, req)
	if err != nil {
		return err 
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 2 — HARD RULES EVALUATION (Pure, Deterministic, Non-overridable)
	// Hard rules are system invariants that CANNOT be bypassed by JDM
	// ════════════════════════════════════════════════════════════════════════
	hardResult := r.evaluateHardRules(ctx, snapshot, req)
	if !hardResult.Passed {
		return r.buildHardRuleError(hardResult)
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 3 — SOFT RULES EVALUATION (JDM)
	// ════════════════════════════════════════════════════════════════════════
	var softResult enrollment.SoftRuleResult
	
	if r.softRuleEvaluator == nil {
		// Soft rule evaluator not configured - bypass soft rules, just ALLOW
		r.logger.Debug("Soft rule evaluator not configured - skipping soft rules evaluation")
		softResult = enrollment.NewSoftRuleResultAllow()
	} else {
		// Soft rule evaluator configured - evaluate via JDM
		var err error
		softResult, err = r.evaluateSoftRules(ctx, snapshot, req)
		if err != nil {
			r.logger.Error("Soft rule evaluation failed",
				zap.String("student_id", snapshot.StudentID),
				zap.Error(err),
			)
			// Graceful degradation: allow enrollment if JDM evaluation fails
			softResult = enrollment.NewSoftRuleResultAllow()
		}
	}

	if softResult.IsDenied() {
		return r.buildSoftRuleError(softResult)
	}

	// Return warnings if any
	// if softResult.HasWarnings() {}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 4 — EXECUTION (DB Transaction)
	// Only reached if both hard and soft rules pass
	// ════════════════════════════════════════════════════════════════════════
	return r.executeEnrollmentTx(ctx, snapshot, req)
}

// executeEnrollmentTx performs the actual enrollment using a single DB transaction
func (r *registrationService) executeEnrollmentTx(ctx context.Context, snapshot *enrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) error {
	// Get period info for transaction input
	periodInfo, err := r.cacheService.GetPeriodInfo(ctx, req.PeriodId)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get period info: %w", err))
	}

	// Execute enrollment in single ACID transaction
	txInput := &repository.EnrollmentTxInput{
		StudentID:      req.StudentId,
		ClassID:        req.ClassId,
		CourseID:       req.CourseId,
		PeriodID:       req.PeriodId,
		SemesterID:     periodInfo.SemesterID,
		SubjectID:      snapshot.CourseID,
		SubjectCredits: int32(snapshot.SubjectCredits),
		MaxCredits:     int32(snapshot.MaxAllowedCredits),
		GroupClass:     req.GroupClass,
		TheoryCapacity: int32(snapshot.TheoryCapacity),
	}

	txResult, err := r.regisRepo.ExecuteEnrollmentTx(ctx, txInput)
	if err != nil {
		r.logger.Error(
			"Enrollment transaction failed",
			zap.String("student_id", req.StudentId),
			zap.Int32("class_id", req.ClassId),
			zap.Error(err),
		)

		// Map domain errors to HTTP responses
		if errors.Is(err, domainerrors.ErrClassFull) {
			return response.NewConflictError("Class is full or unavailable")
		}

		return response.NewInternalServerError(fmt.Errorf("enrollment failed: %w", err))
	}

	// Success - audit log
	select {
	case r.logChan <- &entity.RegistrationLog{
		RegistrationID: txResult.RegistrationID,
		Action:         fmt.Sprintf("Enroll %s - Class %d, Group %s", snapshot.CourseID, req.ClassId, req.GroupClass),
	}:
	default:
		r.logger.Warn("Log channel full, dropping log", zap.Int32("registration_id", txResult.RegistrationID))
	}

	return nil
}

// buildEnrollmentSnapshot builds an immutable EnrollmentSnapshot from external services
// This is PHASE 1 - I/O is allowed here
func (r *registrationService) buildEnrollmentSnapshot(ctx context.Context, req *dto.RegisterClassReq) (*enrollment.EnrollmentSnapshot, error) {
	r.logger.Debug("=== SNAPSHOT BUILD START ===",
		zap.String("student_id", req.StudentId),
		zap.Int32("class_id", req.ClassId),
		zap.Int32("period_id", req.PeriodId),
	)
	
	if req.RegistrationDate.IsZero() {
		req.RegistrationDate = time.Now()
	}

	var (
		enrollmentFacts  *course.GetEnrollmentFactsResponse
		studentFacts     *authproto.GetStudentEnrollmentFactsResponse
		existingClassIDs []int32
	)

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1a: Fetch existing registrations FIRST (local DB, fast)
	// This is needed as input for GetEnrollmentFacts
	// ════════════════════════════════════════════════════════════════════════
	r.logger.Debug("Phase 1a: Fetching existing registrations from DB")
	existingRegs, err := r.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, req.StudentId, req.PeriodId)
	if err != nil {
		r.logger.Error("Phase 1a FAILED: GetRegistrationsByStudentIdAndPeriodId failed",
			zap.String("student_id", req.StudentId),
			zap.Int32("period_id", req.PeriodId),
			zap.Error(err),
		)
		return nil, fmt.Errorf("get existing registrations: %w", err)
	}
	r.logger.Debug("Phase 1a SUCCESS: Fetched existing registrations",
		zap.Int("count", len(existingRegs)),
		zap.Any("existing_class_ids", existingClassIDs),
	)
	
	existingClassIDs = make([]int32, 0, len(existingRegs))
	for _, reg := range existingRegs {
		existingClassIDs = append(existingClassIDs, reg.ClassID)
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1b: Parallel fetch external services (now we have existingClassIDs)
	// ════════════════════════════════════════════════════════════════════════
	r.logger.Debug("Phase 1b: Starting parallel fetch from Auth & Course services")
	g, gCtx := errgroup.WithContext(ctx)

	// Fetch student facts from Auth Service (gRPC)
	g.Go(func() error {
		r.logger.Debug("Phase 1b-Auth: Fetching from Auth Service",
			zap.String("student_id", req.StudentId),
		)
		resp, fetchErr := r.authClient.GetStudentEnrollmentFacts(gCtx, &authproto.GetStudentEnrollmentFactsRequest{
			StudentId: req.StudentId,
		})
		if fetchErr != nil {
			r.logger.Error("Phase 1b-Auth FAILED",
				zap.String("student_id", req.StudentId),
				zap.Error(fetchErr),
			)
			return response.NewInternalServerError(fmt.Errorf("failed to get student enrollment facts: %w", fetchErr))
		}
		r.logger.Debug("Phase 1b-Auth SUCCESS",
			zap.String("student_type", resp.Facts.StudentType),
			zap.Int32("max_credits", resp.Facts.MaxCredits),
		)
		studentFacts = resp
		return nil
	})

	// Combines: ClassFact + StudentPassedMask + SubjectPrereqMask + RegisteringSubjectsMask
	g.Go(func() error {
		r.logger.Debug("Phase 1b-Course: Fetching from Course Service",
			zap.String("student_id", req.StudentId),
			zap.Int32("class_id", req.ClassId),
			zap.Int("existing_class_count", len(existingClassIDs)),
		)
		resp, fetchErr := r.courseClient.GetEnrollmentFacts(gCtx, &course.GetEnrollmentFactsRequest{
			StudentId:        req.StudentId,
			ClassId:          req.ClassId,
			ExistingClassIds: existingClassIDs, // Pass existing registrations for RegisteringSubjectsMask
		})
		if fetchErr != nil {
			r.logger.Error("Phase 1b-Course FAILED",
				zap.String("student_id", req.StudentId),
				zap.Int32("class_id", req.ClassId),
				zap.Error(fetchErr),
			)
			return fmt.Errorf("get enrollment facts: %w", fetchErr)
		}
		r.logger.Debug("Phase 1b-Course SUCCESS",
			zap.String("subject_id", resp.SubjectId),
			zap.Int32("subject_credits", resp.SubjectCredits),
			zap.Uint64("required_mask", resp.RequiredMask),
			zap.Uint64("parallel_mask", resp.ParallelMask),
		)
		enrollmentFacts = resp
		return nil
	})

	if err := g.Wait(); err != nil {
		r.logger.Error("Phase 1b FAILED: Parallel fetch failed", zap.Error(err))
		return nil, err
	}
	r.logger.Debug("Phase 1b SUCCESS: All parallel fetches completed")

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 2: Build snapshot (CPU only, no I/O)
	// ════════════════════════════════════════════════════════════════════════
	r.logger.Debug("Phase 2: Building snapshot from fetched data")
	
	// Pre-compute prerequisite check results for JDM
	meetsRequired := enrollmentFacts.RequiredMask == 0 || 
		(enrollmentFacts.PassedSubjectsMask&enrollmentFacts.RequiredMask) == enrollmentFacts.RequiredMask
	
	meetsParallel := enrollmentFacts.ParallelMask == 0 ||
		((enrollmentFacts.PassedSubjectsMask|enrollmentFacts.RegisteringSubjectsMask)&enrollmentFacts.ParallelMask) == enrollmentFacts.ParallelMask

	// Calculate enrolled credits from existing registrations
	enrolledCredits := 0
	for _, reg := range existingRegs {
		// Use SubjectCredits from each registration if available
		enrolledCredits += int(reg.SubjectCredits)
	}

	r.logger.Debug("Phase 2: Computed prerequisites",
		zap.Bool("meets_required", meetsRequired),
		zap.Bool("meets_parallel", meetsParallel),
		zap.Int("enrolled_credits", enrolledCredits),
	)

	// Build the immutable snapshot
	snapshot := &enrollment.EnrollmentSnapshot{
		// Student facts
		StudentID:         req.StudentId,
		StudentType:       studentFacts.Facts.StudentType,
		AcademicStatus:    "GOOD", // Default, can be fetched from auth service if needed
		TotalCredits:      int(enrollmentFacts.TotalCreditsEarned),
		EnrolledCredit:    enrolledCredits,
		MaxAllowedCredits: int(studentFacts.Facts.MaxCredits),
		AcademicYear:      int(studentFacts.Facts.AcademicYear),

		// Course & Class facts
		CourseID:       enrollmentFacts.SubjectId,
		ClassID:        req.ClassId,
		SubjectCredits: int(enrollmentFacts.SubjectCredits),
		CapacityLeft:   int(enrollmentFacts.TheoryCapacity),
		SubjectLevel:   int(enrollmentFacts.SubjectLevel),
		TheoryCapacity: int(enrollmentFacts.TheoryCapacity),

		// Pre-computed bitmasks for O(1) prerequisite checking (internal)
		RequiresMask:            enrollmentFacts.RequiredMask,
		ParallelMask:            enrollmentFacts.ParallelMask,
		StudentPassedMask:       enrollmentFacts.PassedSubjectsMask,
		RegisteringSubjectsMask: enrollmentFacts.RegisteringSubjectsMask,
		ExistingClassIDs:        existingClassIDs,

		// Derived fields for JDM (computed booleans)
		MeetsPrerequisites: meetsRequired,
		MeetsCorequisites:  meetsParallel,
	}

	r.logger.Debug("=== SNAPSHOT BUILD SUCCESS ===",
		zap.String("student_id", snapshot.StudentID),
		zap.String("course_id", snapshot.CourseID),
		zap.Int("subject_level", snapshot.SubjectLevel),
	)

	return snapshot, nil
}

// ============================================================================
// HARD RULES EVALUATION
// ============================================================================
func (r *registrationService) evaluateHardRules(ctx context.Context, snapshot *enrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) enrollment.HardRuleResult {
	// 1. Check prerequisites (O(1) bitmask check)
	prereqResult := enrollment.CheckPrerequisiteHardRule(snapshot)
	if !prereqResult.Passed {
		return prereqResult
	}

	// 2. Check schedule conflicts
	hasConflict, conflictDetail := r.checkScheduleConflictInternal(ctx, snapshot, req)
	
	scheduleResult := enrollment.CheckScheduleConflictHardRule(hasConflict, conflictDetail)
	if !scheduleResult.Passed {
		return scheduleResult
	}

	return enrollment.NewHardRuleResultPass()
}

// checkScheduleConflictInternal checks for schedule conflicts and returns structured result
// This is called by evaluateHardRules()
func (r *registrationService) checkScheduleConflictInternal(ctx context.Context, snapshot *enrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) (bool, *enrollment.ScheduleConflictDetail) {
	// Skip if conflict service is not configured
	if r.conflictService == nil {
		return false, nil
	}

	// No existing registrations = no conflict possible
	if len(snapshot.ExistingClassIDs) == 0 {
		return false, nil
	}

	// Check conflicts using ConflictService
	conflictResult, err := r.conflictService.CheckConflict(ctx, schedule.ConflictCheckRequest{
		CandidateClassIDs: []int32{req.ClassId},
		ExistingClassIDs:  snapshot.ExistingClassIDs,
	})
	if err != nil {
		r.logger.Warn("Schedule conflict check failed, assuming no conflict",
			zap.Error(err),
		)
		return false, nil
	}

	if !conflictResult.HasConflict {
		return false, nil
	}

	// Build conflict detail
	var detail *enrollment.ScheduleConflictDetail
	if d := conflictResult.ConflictDetails; d != nil {
		detail = &enrollment.ScheduleConflictDetail{
			CandidateClassID: d.CandidateClassID,
			ExistingClassID:  d.ConflictClassID,
			DayOfWeek:        d.DayOfWeek,
		}
		if len(d.CandidatePeriods) >= 2 {
			detail.CandidateStart = d.CandidatePeriods[0]
			detail.CandidateEnd = d.CandidatePeriods[1]
		}
		if len(d.ConflictPeriods) >= 2 {
			detail.ExistingStart = d.ConflictPeriods[0]
			detail.ExistingEnd = d.ConflictPeriods[1]
		}
	}

	return true, detail
}

// buildHardRuleError converts HardRuleResult to HTTP error response
func (r *registrationService) buildHardRuleError(result enrollment.HardRuleResult) error {
	if result.Passed {
		return nil
	}

	violation := result.FirstViolation()
	if violation == nil {
		return response.NewConflictError("HARD_RULE_VIOLATION: Unknown violation")
	}

	// Build error message with rule type prefix
	return response.NewConflictError(fmt.Sprintf("%s: %s", violation.Rule, violation.Message))
}

// ============================================================================
// SOFT RULES EVALUATION (JDM)
// ============================================================================
func (r *registrationService) evaluateSoftRules(ctx context.Context, snapshot *enrollment.EnrollmentSnapshot, req *dto.RegisterClassReq) (enrollment.SoftRuleResult, error) {
	return r.softRuleEvaluator.EvaluateSoftRules(ctx, snapshot)
}

// buildSoftRuleError converts SoftRuleResult to HTTP error response
func (r *registrationService) buildSoftRuleError(result enrollment.SoftRuleResult) error {
	if result.IsAllowed() {
		return nil
	}

	message := "POLICY_VIOLATION: Enrollment denied by policy"
	if len(result.Reasons) > 0 {
		message = fmt.Sprintf("POLICY_VIOLATION: %s", result.Reasons[0])
	}

	return response.NewConflictError(message)
}

func (r *registrationService) startLogWorker() {
	const batchSize = 100
	const flushInterval = 1 * time.Second

	batch := make([]*entity.RegistrationLog, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case log := <-r.logChan:
			batch = append(batch, log)
			if len(batch) >= batchSize {
				r.flushLogs(batch)
				batch = make([]*entity.RegistrationLog, 0, batchSize)
			}
		case <-ticker.C:
			if len(batch) > 0 {
				r.flushLogs(batch)
				batch = make([]*entity.RegistrationLog, 0, batchSize)
			}
		}
	}
}

func (r *registrationService) flushLogs(logs []*entity.RegistrationLog) {
	if len(logs) == 0 {
		return
	}

	// Use batch insert for better performance
	ctx := context.Background()
	err := r.logRepo.CreateRegistrationLogsBatch(ctx, logs)
	if err != nil {
		r.logger.Error("Failed to create registration logs batch", zap.Error(err))
	}
}

func (r *registrationService) Withdraw(ctx context.Context, classID int32, studentID string) error {
	if classID == 0 || studentID == "" {
		return response.NewValidationError(map[string]string{
			"class_id":   "required",
			"student_id": "required",
		})
	}

	// 1. Update trạng thái đăng ký (domain value object -> string)
	_, err := r.regisRepo.UpdateRegistrationStatusByClassIDAndStudentID(
		ctx,
		classID,
		studentID,
		valueobject.StatusCanceled.String(),
	)
	if err != nil {
		r.logger.Error("Failed to update registration status", zap.Error(err))
		return response.NewInternalServerError(fmt.Errorf("update registration status: %w", err))
	}

	// r.logger.Info("Class unregistered successfully", zap.Int32("classID", classID))
	return nil
}

func (r *registrationService) ChangeClass(ctx context.Context, classID int32, studentId string, changeReq *dto.ChangeClassReq) error {
	if classID == 0 || studentId == "" || changeReq == nil {
		return response.NewValidationError("course_id, student_id and payload are required")
	}

	if err := r.CheckCanChangeClass(ctx, classID, studentId, changeReq); err != nil {
		return err
	}

	if err := r.regisRepo.ChangeClass(ctx, classID, studentId, changeReq.NewClassID); err != nil {
		return response.NewInternalServerError(fmt.Errorf("change course: %w", err))
	}

	return nil
}

func (r *registrationService) CheckCanChangeClass(ctx context.Context, classID int32, studentId string, changeReq *dto.ChangeClassReq) error {
	if classID == 0 || studentId == "" || changeReq == nil {
		return response.NewValidationError("course_id, student_id and payload are required")
	}
	if changeReq.NewClassID == 0 {
		return response.NewValidationError(map[string]string{"new_course_id": "required"})
	}
	if changeReq.NewClassID == classID {
		return response.NewConflictError("new course must be different from current course")
	}

	regisFound, err := r.regisRepo.CheckUserRegisteredClass(ctx, studentId, classID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("check current course registration: %w", err))
	}
	if !regisFound {
		return response.NewNotFoundError("current course not registered")
	}

	regisFound, err = r.regisRepo.CheckUserRegisteredClass(ctx, studentId, changeReq.NewClassID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("check new course registration: %w", err))
	}
	if regisFound {
		return response.NewConflictError("new class already registered")
	}

	return nil
}

func (r *registrationService) GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*dto.RegistrationRes, error) {
	registrations, err := r.regisRepo.GetRegistrationsByStudentId(ctx, studentID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student: %w", err))
	}

	out := make([]*dto.RegistrationRes, 0, len(registrations))
	for _, reg := range registrations {
		out = append(out, &dto.RegistrationRes{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),
		})
	}

	return out, nil
}

// GetStudentRegisteredClassesInPeriod implements RegistrationService.
func (r *registrationService) GetStudentRegisteredClassesInPeriod(ctx context.Context, studentID string, periodID int32) ([]*dto.DetailedClassInfo, error) {
	registrations, err := r.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, studentID, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student/period: %w", err))
	}
	if len(registrations) == 0 {
		// Không coi là lỗi; trả danh sách rỗng cho client/agent dễ xử lý
		return []*dto.DetailedClassInfo{}, nil
	}

	periodDetail, err := r.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}
	if periodDetail == nil {
		return nil, response.NewNotFoundError("registration period")
	}

	// Extract class IDs to fetch schedules and enrollment counts
	classIDs := make([]int32, 0, len(registrations))
	for _, reg := range registrations {
		classIDs = append(classIDs, reg.ClassID)
	}

	// Get enrollment counts from registration repository (database)
	var enrollmentCountsByClassID map[int32]int32
	if len(classIDs) > 0 {
		counts, err := r.regisRepo.GetRegistrationCounts(ctx, classIDs)
		if err != nil {
			r.logger.Warn("GetRegistrationCounts failed", zap.Error(err))
			enrollmentCountsByClassID = make(map[int32]int32)
		} else {
			enrollmentCountsByClassID = counts
		}
	} else {
		enrollmentCountsByClassID = make(map[int32]int32)
	}

	// Get schedules for all classes
	var schedulesByClassID map[int32][]dto.ScheduleInfo
	if len(classIDs) > 0 && r.courseClient != nil {
		qctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
		schedResp, err := r.courseClient.GetSchedulesByClassIDs(qctx, &course.GetSchedulesByClassIDsRequest{
			ClassIDs: classIDs,
		})
		cancel()

		if err != nil {
			r.logger.Warn("course.GetSchedulesByClassIDs failed", zap.Error(err))
			schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
		} else if schedResp != nil {
			// Group schedules by class ID
			schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
			for _, sched := range schedResp.Schedules {
				weeks := ""
				if sched.GetScheduleWeeks() != nil {
					weeks = sched.GetScheduleWeeks().GetWeeksString()
				}
				schedulesByClassID[sched.ClassID] = append(schedulesByClassID[sched.ClassID], dto.ScheduleInfo{
					ScheduleID:   sched.ScheduleID,
					DayOfWeek:    int16(sched.DayOfWeek),
					PeriodStart:  int16(sched.PeriodStart),
					PeriodEnd:    int16(sched.PeriodEnd),
					RoomID:       sched.RoomID,
					RoomName:     sched.RoomName,
					RoomBuilding: sched.RoomBuilding,
					Campus:       sched.Campus,
					Weeks:        weeks,
				})
			}
		} else {
			schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
		}
	} else {
		schedulesByClassID = make(map[int32][]dto.ScheduleInfo)
	}

	out := make([]*dto.DetailedClassInfo, 0, len(registrations))

	for _, reg := range registrations {
		item := &dto.DetailedClassInfo{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			CourseID:           reg.CourseID,
			GroupClass:         reg.GroupClass,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),

			// Period info
			PeriodID:          periodDetail.PeriodID,
			SemesterID:        periodDetail.SemesterID,
			PeriodName:        periodDetail.PeriodName,
			PeriodDescription: periodDetail.PeriodDescription,
			StartDate:         periodDetail.StartDate,
			EndDate:           periodDetail.EndDate,
			IsActive:          periodDetail.IsActive,
			Schedules:         schedulesByClassID[reg.ClassID],
		}

		// Enrich: gọi gRPC với timeout ngắn; thất bại thì giữ dữ liệu base
		if r.courseClient != nil {
			qctx, cancel := context.WithTimeout(ctx, 1*time.Second)
			resp, e := r.courseClient.GetClassDetails(qctx, &course.GetClassDetailsRequest{
				ClassId: reg.ClassID,
			})
			cancel()

			if e != nil {
				r.logger.Warn("course.GetClassDetails failed",
					zap.Int32("class_id", reg.ClassID),
					zap.Error(e))
			} else if resp != nil && resp.Class != nil {
				cls := resp.Class
				item.SubjectCode = cls.SubjectId
				item.SubjectName = cls.SubjectName
				item.Language = cls.Language
				item.GroupClass = cls.GroupClass
				item.TheoryLecturer = cls.TheoryLecturer
				item.PracticeLecturer = cls.PracticeLecturer
				item.TheoryCapacity = cls.TheoryCapacity
				item.PracticeCapacity = cls.PracticeCapacity
				item.CurrentEnrollment = enrollmentCountsByClassID[reg.ClassID]

				// Update schedules from gRPC response if available
				if len(cls.Schedules) > 0 {
					schedules := make([]dto.ScheduleInfo, 0, len(cls.Schedules))
					for _, sched := range cls.Schedules {
						weeks := ""
						if sched.GetScheduleWeeks() != nil {
							weeks = sched.GetScheduleWeeks().GetWeeksString()
						}
						schedules = append(schedules, dto.ScheduleInfo{
							ScheduleID:   sched.ScheduleID,
							DayOfWeek:    int16(sched.DayOfWeek),
							PeriodStart:  int16(sched.PeriodStart),
							PeriodEnd:    int16(sched.PeriodEnd),
							RoomID:       sched.RoomID,
							RoomName:     sched.RoomName,
							RoomBuilding: sched.RoomBuilding,
							Campus:       sched.Campus,
							Weeks:        weeks,
						})
					}
					item.Schedules = schedules
				}
			}
		}

		out = append(out, item)
	}

	return out, nil
}

func (r *registrationService) GetClassIDsByPeriodID(ctx context.Context, studentID string, periodID int32) ([]int32, error) {
	registrationIDs, err := r.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, studentID, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student: %w", err))
	}

	// Lấy danh sách lớp đã đăng ký trong học kỳ
	classIDs := []int32{}
	for _, reg := range registrationIDs {
		classIDs = append(classIDs, reg.ClassID)
	}

	return classIDs, nil
}

func (r *registrationService) GetClassEnrollmentCounts(ctx context.Context, classIDs []int32) (map[int32]int32, error) {
	counts, err := r.regisRepo.GetRegistrationCounts(ctx, classIDs)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get class enrollment counts: %w", err))
	}
	return counts, nil
}

func NewRegistrationService(
	regisRepo repository.RegistrationRepository,
	logRepo repository.LogRepository,
	periodRepo repository.RegistrationPeriodRepository,
	config setting.Config,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
	authClient authproto.AuthServiceClient,
	cacheService service.CacheService,
	conflictService *schedule.ConflictService,
	softRuleEvaluator service.SoftRuleEvaluator,
) RegistrationService {
	// Initialize engine with default rules
	
	svc := &registrationService{
		regisRepo:         regisRepo,
		logRepo:           logRepo,
		periodRepo:        periodRepo,
		config:            config,
		logger:            logger,
		redisClient:       redisClient,
		courseClient:      courseClient,
		authClient:        authClient,
		cacheService:      cacheService,
		conflictService:   conflictService,
		logChan:           make(chan *entity.RegistrationLog, logChannelBufferSize), // Buffer 1000 logs
		softRuleEvaluator: softRuleEvaluator,
	}

	// Start log worker
	go svc.startLogWorker()

	logger.Info("Registration service initialized with default rule engine",
		zap.Bool("soft_rule_evaluator_enabled", softRuleEvaluator != nil),
		zap.Bool("conflict_service_enabled", conflictService != nil),
	)

	return svc
}