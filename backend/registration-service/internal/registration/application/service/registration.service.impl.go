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
}

var requestGroup singleflight.Group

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
		// return http.StatusConflict, response.NewConflictError(map[string]any{
		// 	"class_id":   classId,
		// 	"student_id": studentId,
		// 	"reason":     "already registered",
		// })
		return http.StatusConflict, response.NewConflictError(fmt.Sprintf("student %s already registered class %d", studentId, classId))
	}
	return http.StatusOK, nil
}

func (r *registrationService) getClassInfo(ctx context.Context, regisReq *dto.RegisterClassReq) (*course.Class, int32, string, string, error) {
	if r.courseClient == nil {
		return nil, 0, "", "", response.NewInternalServerError(
			fmt.Errorf("course client is not initialized"))
	}

	var subjectID, subjectTitle string
	var subjectLevel int32

	// Get course info
	respCourse, err := r.courseClient.GetFullCourseInfoById(ctx, &course.GetCourseByIdRequest{
		Id: fmt.Sprintf("%d", regisReq.CourseId),
	})
	if err != nil {
		r.logger.Warn("get course info failed", zap.Error(err))
	} else if respCourse != nil && respCourse.Course != nil {
		subjectID = respCourse.Course.SubjectID
		subjectTitle = respCourse.Course.SubjectTitle
		subjectLevel = respCourse.Course.SubjectLevel
	}

	// Get class info
	respClass, err := r.courseClient.GetClassDetails(ctx, &course.GetClassDetailsRequest{
		ClassId: regisReq.ClassId,
	})
	if err != nil {
		return nil, 0, "", "", response.NewInternalServerError(
			fmt.Errorf("get class details: %w", err))
	}

	if respClass == nil || respClass.Class == nil {
		return nil, 0, "", "", response.NewNotFoundError("class details not found")
	}

	return respClass.Class, subjectLevel, subjectID, subjectTitle, nil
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
	requestGroup := &singleflight.Group{}

	// Khởi tạo Error group
	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		v, err, _ := requestGroup.Do(fmt.Sprintf("period: %d", regisReq.PeriodId), func() (interface{}, error) {
			periodInfo, err := r.periodRepo.GetRegistrationPeriodById(gCtx, regisReq.PeriodId)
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
		v, err, _ := requestGroup.Do(fmt.Sprintf("class:%d", regisReq.ClassId), func() (interface{}, error) {
			if r.courseClient == nil {
				return nil, fmt.Errorf("course client is not initialized")
			}
			classResp, err := r.courseClient.GetClassFact(gCtx, &course.GetClassFactRequest{ClassID: regisReq.ClassId})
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
	// PHASE 3: SAGA ORCHESTRATION
	// ════════════════════════════════════════════════════════════════════════
	// Mục đích: Sử dụng DMN (Decision Model Notation) để đánh giá việc đăng ký
	// có phù hợp với các quy tắc kinh doanh không
	//
	// DMN evaluation bao gồm:
	//   - Kiểm tra tiên quyết (prerequisites): tất cả phải pass (AND logic)
	//   - Kiểm tra các điều kiện khác: academic status, credit limit, etc.
	//
	// Logic:
	//   - Nếu có tiên quyết: Evaluate từng cái, tất cả phải approved
	//   - Nếu không tiên quyết: Evaluate một lần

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
	// maxCredits = r.getStudentMaxCredits(ctx, regisReq.StudentId)
	
	// Create saga input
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
	}

	// Create and execute saga
	enrollSaga := saga.NewEnrollSaga(r.logger, r.regisRepo, r.courseClient)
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
	go func() {
		action := fmt.Sprintf(
			"Enroll %s (%d credits) - Class %d, Group %s",
			subjectID,
			subjectCredits,
			regisReq.ClassId,
			regisReq.GroupClass,
		)
		_, _ = r.logRepo.CreateRegistrationLog(context.Background(), &entity.RegistrationLog{
			RegistrationID: registrationID,
			Action:         action,
		})
	}()

	r.logger.Info(
		"Enrollment completed successfully via saga",
		zap.String("student_id", regisReq.StudentId),
		zap.Int32("class_id", regisReq.ClassId),
		zap.Int32("registration_id", registrationID),
	)

	return nil
}

// ════════════════════════════════════════════════════════════════════════════

func (r *registrationService) enrollLegacy(ctx context.Context, regisReq *dto.RegisterClassReq) error {
	// Legacy implementation kept for reference / migration purposes
	// DO NOT USE - maintained only for backward compatibility during gradual rollout

	if regisReq == nil {
		return response.NewValidationError("payload are required")
	}

	if regisReq.RegistrationDate.IsZero() {
		regisReq.RegistrationDate = time.Now()
	}

	var (
		periodInfo *entity.RegistrationPeriods
		classResp  *course.GetClassFactResponse
	)

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		v, err, _ := requestGroup.Do(fmt.Sprintf("period: %d", regisReq.PeriodId), func() (interface{}, error) {
			return r.periodRepo.GetRegistrationPeriodById(gCtx, regisReq.PeriodId)
		})
		if err != nil {
			return err
		}
		periodInfo = v.(*entity.RegistrationPeriods)
		return nil
	})

	g.Go(func() error {
		v, err, _ := requestGroup.Do(fmt.Sprintf("class:%d", regisReq.ClassId), func() (interface{}, error) {
			return r.courseClient.GetClassFact(gCtx, &course.GetClassFactRequest{ClassID: regisReq.ClassId})
		})
		if err != nil {
			return fmt.Errorf("get class fact: %w", err)
		}
		classResp = v.(*course.GetClassFactResponse)
		return nil
	})

	if err := g.Wait(); err != nil {
		return err
	}

	subjectCredits := int32(classResp.SubjectCredits)
	subjectID := classResp.SubjectID

	maxCredits := int32(21)

	// TODO: Get max_credits from student profile (ví dụ: SV xuất sắc 25 tín chỉ)
	// maxCredits = r.getStudentMaxCredits(ctx, regisReq.StudentId)
	rowsAffected, err := r.regisRepo.AtomicIncrementStudentCredits(
        ctx, 
        regisReq.StudentId, 
        periodInfo.SemesterID, 
        int32(classResp.SubjectCredits),
        maxCredits,
    )

	if err != nil {
		return response.NewInternalServerError(err)
	}

	if rowsAffected == 0 {
		return response.NewConflictError("Credit limit exceeded")
	}

	_, err = r.courseClient.UpdateClassAddOneEnrollment(ctx, &course.UpdateClassAddOneEnrollmentRequest{
		ClassID: regisReq.ClassId,
	})
	if err != nil {
		_, _ = r.regisRepo.AtomicDecrementStudentCredits(
			context.Background(),
			regisReq.StudentId,
			periodInfo.SemesterID,
			int32(classResp.SubjectCredits),
		)
		return response.NewConflictError(fmt.Sprintf("Class full or unavailable: %s", err))
	}

	registrationID, err := r.regisRepo.CreateRegistrationWithTx(
		ctx, &entity.Registration{
			StudentID:          regisReq.StudentId,
			ClassID:            regisReq.ClassId,
			PeriodID:           regisReq.PeriodId,
			CourseID:           regisReq.CourseId,
			GroupClass:         regisReq.GroupClass,
			RegistrationStatus: valueobject.StatusApproved,
			RegistrationDate:   regisReq.RegistrationDate,
			SubjectID:          subjectID,
			SubjectCredits:     subjectCredits,
			Version:            0,
		},
	)
	if err != nil {
		ctxRollback, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = r.regisRepo.AtomicDecrementStudentCredits(ctxRollback, regisReq.StudentId, periodInfo.SemesterID, subjectCredits)
		_, _ = r.courseClient.UpdateClassRemoveOneEnrollment(ctxRollback, &course.UpdateClassRemoveOneEnrollmentRequest{ClassID: regisReq.ClassId})

		return response.NewInternalServerError(fmt.Errorf("failed to create registration record: %w", err))
	}

	go func() {
		action := fmt.Sprintf(
			"Enroll %s (%d credits) - Class %d, Group %s",
			subjectID,
			subjectCredits,
			regisReq.ClassId,
			regisReq.GroupClass,
		)

		r.logRepo.CreateRegistrationLog(context.Background(), &entity.RegistrationLog{
			RegistrationID: registrationID,
			Action:         action,
		})
	}()

	return nil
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

	// Extract class IDs to fetch schedules
	classIDs := make([]int32, 0, len(registrations))
	for _, reg := range registrations {
		classIDs = append(classIDs, reg.ClassID)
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
			qctx, cancel := context.WithTimeout(ctx, 800*time.Millisecond)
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
				item.SubjectCode = cls.SubjectCode
				item.SubjectName = cls.SubjectName
				item.Language = cls.Language
				item.GroupClass = cls.GroupClass
				item.TheoryLecturer = cls.TheoryLecturer
				item.PracticeLecturer = cls.PracticeLecturer
				item.TheoryCapacity = cls.TheoryCapacity
				item.PracticeCapacity = cls.PracticeCapacity
				item.CurrentEnrollment = int32(cls.CurrentEnrollment)
				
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
) RegistrationService {
	return &registrationService{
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
	}
}

// calculateEnrollSameTerm checks if student needs to enroll corequisite courses in the same term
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
