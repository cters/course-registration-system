package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/application/saga"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	domainerrors "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/errors"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	infraService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/service"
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
	validationService service.RegistrationValidationService
	dmnService        infraService.RegistrationDMNService
	cacheService      service.CacheService
	singleflightGroup singleflight.Group
	logChan           chan *entity.RegistrationLog
}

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
func (r *registrationService) Enroll(ctx context.Context, regisReq *dto.RegisterClassReq) error {
	// ════════════════════════════════════════════════════════════════════════
	// PHASE 1: INPUT VALIDATION
	// ════════════════════════════════════════════════════════════════════════
	if regisReq == nil {
		return response.NewValidationError("payload are required")
	}

	if regisReq.RegistrationDate.IsZero() {
		regisReq.RegistrationDate = time.Now()
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 2: PARALLEL DATA FETCHING (Period & Class Info)
	// ════════════════════════════════════════════════════════════════════════
	var (
		periodInfo *entity.RegistrationPeriods
		// registeredClassIDs []int32
		classResp *course.GetClassFactResponse
		// currentRegsSemester []*entity.Registration // dùng cho credit check
	)

	// 📞 Call 1: Lấy thông tin enrollment của sinh viên từ Auth Service
	// Dữ liệu cần thiết: academic year, student type, max credits, English certificate
	// Lỗi không thể recover → trả về lỗi internal server
		// enrollmentFacts, err := r.authClient.GetStudentEnrollmentFacts(ctx, &authproto.GetStudentEnrollmentFactsRequest{
	// 	StudentId: regisReq.StudentId,
	// })
	// if err != nil {
	// 	r.logger.Error("GetStudentEnrollmentFacts failed",
	// 		zap.String("student_id", regisReq.StudentId),
	// 		zap.Error(err),
	// 	)
	// 	return response.NewInternalServerError(fmt.Errorf("failed to get student enrollment facts: %w", err))
	// }

	// // Extract facts for later use
	// hasEnglishCertificate := enrollmentFacts.Facts.HasEnglishCertificate
	// studentAcademicYear := enrollmentFacts.Facts.AcademicYear
	// studentType := enrollmentFacts.Facts.StudentType
	// studentMaxCredits := enrollmentFacts.Facts.MaxCredits // Reserved for future use in credit validatio

	// Use singleflight to deduplicate requests
	// requestGroup := &singleflight.Group{}

	// Khởi tạo Error group
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		v, err, _ := r.singleflightGroup.Do(fmt.Sprintf("period: %d", regisReq.PeriodId), func() (interface{}, error) {
			// Use cache service to get period info with caching
			periodInfo, err := r.cacheService.GetPeriodInfo(gCtx, regisReq.PeriodId)
			if err != nil {
				return nil, fmt.Errorf("get period failed: %w", err)
			}
			return periodInfo, nil
		})
		if err != nil {
			return err
		}
		if v == nil {
			return fmt.Errorf("period info response is nil")
		}
		var ok bool
		periodInfo, ok = v.(*entity.RegistrationPeriods)
		if !ok {
			return fmt.Errorf("invalid period info response type: expected *entity.RegistrationPeriods, got %T", v)
		}
		return nil
	})

	g.Go(func() error {
		v, err, _ := r.singleflightGroup.Do(fmt.Sprintf("class:%d", regisReq.ClassId), func() (interface{}, error) {
			// Use cache service to get class fact with caching
			classResp, err := r.cacheService.GetClassFact(gCtx, regisReq.ClassId)
			if err != nil {
				return nil, fmt.Errorf("get class fact failed: %w", err)
			}
			return classResp, nil
		})
		if err != nil {
			return fmt.Errorf("get class fact: %w", err)
		}
		if v == nil {
			return fmt.Errorf("class fact response is nil")
		}
		var ok bool
		classResp, ok = v.(*course.GetClassFactResponse)
		if !ok {
			return fmt.Errorf("invalid class fact response type: expected *course.GetClassFactResponse, got %T", v)
		}
		return nil
	})

	if err := g.Wait(); err != nil {
		return err
	}

	if classResp == nil {
		return response.NewInternalServerError(fmt.Errorf("class information not available"))
	}
	if periodInfo == nil {
		return response.NewInternalServerError(fmt.Errorf("registration period not available"))
	}

	subjectCredits := int32(classResp.SubjectCredits)
	subjectID := classResp.SubjectID
	// subjectLevel := classResp.SubjectLevel

	// Get course prerequisite information via batch call to course service
	// prerequisiteInfo, err := r.courseClient.GetStudentPrerequisiteInfo(ctx, &course.GetStudentPrerequisiteInfoRequest{
	// 	StudentId: regisReq.StudentId,
	// 	SubjectId: subjectID,
	// })
	// if err != nil {
	// 	r.logger.Error("GetStudentPrerequisiteInfo failed",
	// 		zap.String("student_id", regisReq.StudentId),
	// 		zap.Error(err),
	// 	)
	// 	return response.NewInternalServerError(fmt.Errorf("failed to get prerequisite info: %w", err))
	// }

	// Calculate EnrollSameTerm: check if any corequisite is not yet completed
	// enrollSameTerm := calculateEnrollSameTerm(prerequisiteInfo, registeredClassIDs)

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 3: DMN
	// ════════════════════════════════════════════════════════════════════════
	// // Xây dựng DMN input template cơ bản
	// // Các trường này sẽ được điền vào DMN decision model
	// dmnInputBase := &infraService.EnrollmentDecisionInput{
	// 	StudentAcademicYear:           studentAcademicYear,                                                       // Khoá của sinh viên (e.g., 2021, 2022)
	// 	StudentType:                   studentType,                                                               // Loại sinh viên (chính quy, vừa làm vừa học, etc.)
	// 	AcademicStatus:                "GOOD",                                                                    // Tình trạng học tập (TODO: fetch from student data)
	// 	CourseLevel:                   subjectLevel,                                                              // Cấp độ môn học (1, 2, 3, 4, etc.)
	// 	CourseRelationType:            "",                                                                        // Loại quan hệ môn học (TODO: set based on course type)
	// 	TotalRegisteredCredits:        totalRegisteredCredits,                                                    // Tổng credits nếu thêm môn này
	// 	AccumulatedCreditRatio:        float32(prerequisiteInfo.TotalCreditsEarned) / float32(studentMaxCredits), // Tỉ lệ credits đã hoàn thành
	// 	ForeignLanguageRequirementMet: hasEnglishCertificate,                                                     // Đã có chứng chỉ ngoại ngữ?
	// 	DisciplineCompleted:           false,                                                                     // Đã hoàn thành kỉ luật? (TODO: fetch from data)
	// 	SpecialApproval:               true,                                                                      // Có phê duyệt đặc biệt? (TODO: fetch from data)
	// 	EnrollSameTerm:                enrollSameTerm,                                                            // Có thể đăng ký cùng kì với corequisite?
	// 	GraduationCourseType:          "",                                                                        // Loại môn tốt nghiệp? (TODO: set based on course)
	// }
	// // CASE 1: Nếu có tiên quyết - Evaluate từng cái với AND logic
	// // Logic: Tất cả tiên quyết phải được approved, 1 rejection → STOP
	// if len(prerequisiteInfo.PrerequisiteSubjects) > 0 {
	// 	finalApproved := true
	// 	finalReason := ""
	// 	// Duyệt qua từng tiên quyết
	// 	for _, prereq := range prerequisiteInfo.PrerequisiteSubjects {
	// 		// Tạo DMN input cho tiên quyết này
	// 		// Copy base template và fill thông tin tiên quyết cụ thể
	// 		dmnInput := *dmnInputBase
	// 		dmnInput.RequiredCourseTaken = prereq.HasTaken   // Sinh viên đã học tiên quyết chưa?
	// 		dmnInput.RequiredCoursePassed = prereq.HasPassed // Sinh viên đã pass tiên quyết chưa?
	// 		// Gọi DMN service để đánh giá
	// 		// DMN sẽ kiểm tra tất cả business rules và trả về decision
	// 		dmnResult, err := r.dmnService.EvaluateEnrollment(ctx, &dmnInput)
	// 		if err != nil {
	// 			r.logger.Error("DMN evaluation failed for prerequisite",
	// 				zap.String("student_id", regisReq.StudentId),
	// 				zap.String("subject_name", prereq.SubjectName),
	// 				zap.Error(err),
	// 			)
	// 			return err
	// 		}
	// 		// ❌ AND logic: Tất cả tiên quyết phải được approved
	// 		// Nếu 1 tiên quyết fail → reject luôn (không check tiếp)
	// 		if !dmnResult.Approved {
	// 			finalApproved = false
	// 			finalReason = fmt.Sprintf("Tiên quyết '%s' không được phép: %s", prereq.SubjectName, dmnResult.Reason)
	// 			r.logger.Warn("Prerequisite rejected by DMN",
	// 				zap.String("student_id", regisReq.StudentId),
	// 				zap.String("reason", finalReason),
	// 			)
	// 			break // Stop on first rejection
	// 		}
	// 	}
	// 	// ❌ Nếu có tiên quyết bị reject
	// 	if !finalApproved {
	// 		// return response.NewConflictError(map[string]any{
	// 		// 	"code":   "DMN_REJECTED",
	// 		// 	"reason": dmnResult.Reason,
	// 		// })
	// 		return response.NewConflictError(fmt.Sprintf("DMN rejected: %s", finalReason))
	// 	}
	// 	// Tất cả tiên quyết đã passed
	// 	r.logger.Info("All prerequisites approved by DMN",
	// 		zap.String("student_id", regisReq.StudentId),
	// 	)
	// } else {
	// 	// CASE 2: Không có tiên quyết - Evaluate một lần duy nhất
	// 	// Set RequiredCourseTaken/Passed = true (giả sử đã thỏa mãn)
	// 	// Vì không có tiên quyết → không cần check
	// 	dmnInputBase.RequiredCourseTaken = true
	// 	dmnInputBase.RequiredCoursePassed = true
	// 	// Gọi DMN service
	// 	dmnResult, err := r.dmnService.EvaluateEnrollment(ctx, dmnInputBase)
	// 	if err != nil {
	// 		r.logger.Error("DMN evaluation failed",
	// 			zap.String("student_id", regisReq.StudentId),
	// 			zap.Error(err),
	// 		)
	// 		return err
	// 	}
	// 	// ❌ Kiểm tra DMN decision
	// 	if !dmnResult.Approved {
	// 		r.logger.Warn("Enrollment rejected by DMN rules",
	// 			zap.String("student_id", regisReq.StudentId),
	// 			zap.String("reason", dmnResult.Reason),
	// 		)
	// 		// return response.NewConflictError(map[string]any{
	// 		// 	"code":   "DMN_REJECTED",
	// 		// 	"reason": dmnResult.Reason,
	// 		// })
	// 		return response.NewConflictError(fmt.Sprintf("DMN rejected: %s", dmnResult.Reason))
	// 	}
	// }
	// // Tất cả DMN rules đã passed - Có thể tiếp tục lưu dữ liệu
	// r.logger.Info("Enrollment approved by DMN",
	// 	zap.String("student_id", regisReq.StudentId),
	// )

	maxCredits := int32(21) // Default max credits / semester
	
	// TODO: Get max_credits from student profile (ví dụ: SV xuất sắc 25 tín chỉ)
	
	// Create saga input with capacity constraints from class fact
	sagaInput := &saga.EnrollSagaInput{
		StudentID:        regisReq.StudentId,
		ClassID:          regisReq.ClassId,
		CourseID:         regisReq.CourseId,
		PeriodID:         regisReq.PeriodId,
		SemesterID:       periodInfo.SemesterID,
		SubjectID:        subjectID,
		SubjectCredits:   subjectCredits,
		MaxCredits:       maxCredits,
		GroupClass:       regisReq.GroupClass,
		RegistrationDate: regisReq.RegistrationDate,
		TheoryCapacity:   int32(classResp.TheoryCapacity),
		PracticeCapacity: int32(classResp.PracticeCapacity),
	}

	// Create and execute saga
	enrollSaga := saga.NewEnrollSaga(r.logger, r.regisRepo, r.cacheService)
	sagaResult := enrollSaga.Execute(ctx, sagaInput)

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 4: HANDLE SAGA RESULT
	// ════════════════════════════════════════════════════════════════════════
	if !sagaResult.Success {
		// Saga failed - all completed steps were rolled back
		r.logger.Error(
			"Enrollment saga failed",
			zap.String("student_id", regisReq.StudentId),
			zap.String("failed_step", sagaResult.FailedStep.Name()),
			zap.Error(sagaResult.Error),
		)

		// Check for business logic errors
		if errors.Is(sagaResult.Error, domainerrors.ErrCreditLimitExceeded) {
			return response.NewConflictError("Student credit limit exceeded")
		}
		if errors.Is(sagaResult.Error, domainerrors.ErrClassFull) {
			return response.NewConflictError("Class is full or unavailable")
		}

		// Check if any compensation failed (system may be inconsistent)
		if len(sagaResult.RollbackErrors) > 0 {
			r.logger.Error(
				"Saga rollback incomplete - system may be in inconsistent state",
				zap.String("student_id", regisReq.StudentId),
				zap.Int("compensation_errors", len(sagaResult.RollbackErrors)),
			)
			return response.NewInternalServerError(
				fmt.Errorf("enrollment failed and rollback was incomplete: %w", sagaResult.Error),
			)
		}

		// All compensations succeeded - saga is consistent but enrollment failed
		return response.NewInternalServerError(fmt.Errorf("enrollment failed: %w", sagaResult.Error))
	}

	// ════════════════════════════════════════════════════════════════════════
	// PHASE 5: SUCCESS - LOGGING
	// ════════════════════════════════════════════════════════════════════════
	// Extract the registration ID from the last step's state
	var registrationID int32
	if lastStepName := "CreateRegistration"; lastStepName != "" {
		if state, ok := sagaResult.CompletedStates[lastStepName]; ok {
			if id, ok := state["registration_id"].(int32); ok {
				registrationID = id
			}
		}
	}

	// Non-blocking audit log
	select {
	case r.logChan <- &entity.RegistrationLog{
		RegistrationID: registrationID,
		Action:         fmt.Sprintf("Enroll %s (%d credits) - Class %d, Group %s", subjectID, subjectCredits, regisReq.ClassId, regisReq.GroupClass),
	}:
	default:
		// Drop log if channel is full to prevent blocking
		r.logger.Warn("Log channel full, dropping log", zap.Int32("registration_id", registrationID))
	}

	return nil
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

	// Since we don't have a batch insert query, we loop.
	// But we do it in a single goroutine, saving connections.
	// Ideally, we should use a transaction here.
	ctx := context.Background()
	for _, log := range logs {
		_, err := r.logRepo.CreateRegistrationLog(ctx, log)
		if err != nil {
			r.logger.Error("Failed to create registration log", zap.Error(err))
		}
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
	if studentID == "" || periodID == 0 {
		return nil, response.NewValidationError(map[string]string{
			"student_id": "required",
			"period_id":  "required",
		})
	}

	registrations, err := r.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, studentID, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registrations by student/period: %w", err))
	}
	if len(registrations) == 0 {
		// Không coi là lỗi; trả danh sách rỗng cho client/agent dễ xử lý
		return []*dto.DetailedClassInfo{}, nil
	}

	period_detail, err := r.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}
	if period_detail == nil {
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
				schedulesByClassID[sched.ClassID] = append(schedulesByClassID[sched.ClassID], dto.ScheduleInfo{
					ScheduleID:   sched.ScheduleID,
					DayOfWeek:    int16(sched.DayOfWeek),
					PeriodStart:  int16(sched.PeriodStart),
					PeriodEnd:    int16(sched.PeriodEnd),
					RoomID:       sched.RoomID,
					RoomName:     sched.RoomName,
					RoomBuilding: sched.RoomBuilding,
					Campus:       sched.Campus,
					Weeks:        sched.Weeks,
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

			// Period info (ổn định, gán một lần)
			PeriodID:          period_detail.PeriodID,
			SemesterID:        period_detail.SemesterID,
			PeriodName:        period_detail.PeriodName,
			PeriodDescription: period_detail.PeriodDescription,
			StartDate:         period_detail.StartDate,
			EndDate:           period_detail.EndDate,
			IsActive:          period_detail.IsActive,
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
			// Get enrollment count from database (pre-fetched above)
			item.CurrentEnrollment = enrollmentCountsByClassID[reg.ClassID]
			
			// Update schedules from gRPC response if available
				if len(cls.Schedules) > 0 {
					schedules := make([]dto.ScheduleInfo, 0, len(cls.Schedules))
					for _, sched := range cls.Schedules {
						schedules = append(schedules, dto.ScheduleInfo{
							ScheduleID:   sched.ScheduleID,
							DayOfWeek:    int16(sched.DayOfWeek),
							PeriodStart:  int16(sched.PeriodStart),
							PeriodEnd:    int16(sched.PeriodEnd),
							RoomID:       sched.RoomID,
							RoomName:     sched.RoomName,
							RoomBuilding: sched.RoomBuilding,
							Campus:       sched.Campus,
							Weeks:        sched.Weeks,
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
	validationService service.RegistrationValidationService,
	dmnService infraService.RegistrationDMNService,
	cacheService service.CacheService,
) RegistrationService {
	svc := &registrationService{
		regisRepo:         regisRepo,
		logRepo:           logRepo,
		periodRepo:        periodRepo,
		config:            config,
		logger:            logger,
		redisClient:       redisClient,
		courseClient:      courseClient,
		authClient:        authClient,
		validationService: validationService,
		dmnService:        dmnService,
		cacheService:      cacheService,
		logChan:           make(chan *entity.RegistrationLog, 1000), // Buffer 1000 logs
	}

	// Start log worker
	go svc.startLogWorker()

	return svc
}

// Logic:
// - If there are corequisite subjects, check if student has already taken/registered them
// - Returns true if student must enroll corequisites in the same term (not yet completed)
// - Returns false if all corequisites are already completed or no corequisites exist
func calculateEnrollSameTerm(prerequisiteInfo *course.GetStudentPrerequisiteInfoResponse, registeredClassIDs []int32) bool {
	// If there are no corequisite subjects, no need to enroll in same term
	if len(prerequisiteInfo.CorequisiteSubjects) == 0 {
		return false
	}

	// Check each corequisite subject
	for _, coreq := range prerequisiteInfo.CorequisiteSubjects {
		// If corequisite has already been taken and passed, skip
		if coreq.HasTaken && coreq.HasPassed {
			continue
		}

		// If corequisite hasn't been taken yet, it must be enrolled in same term
		if !coreq.HasTaken {
			return true
		}
	}

	// All corequisites are already completed or taken
	return false
}
