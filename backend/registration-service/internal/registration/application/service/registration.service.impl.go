package service

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/valueobject"
	infraService "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

type registrationService struct {
	regisRepo         repository.RegistrationRepository
	logRepo           repository.LogRepository
	periodRepo        repository.RegistrationPeriodRepository
	config            setting.Config
	logger            *zap.Logger
	redisClient       *redis.Client
	courseClient      course.CourseServiceClient
	validationService service.RegistrationValidationService
	dmnService        infraService.RegistrationDMNService
}

// AdjustRegistration implements RegistrationService.
func (r *registrationService) AdjustRegistration(ctx context.Context, resultID int32, classID int32, subjectID int32) (*dto.RegistrationResult, error) {
	panic("unimplemented")
}

// ConfirmRegistrationResults implements RegistrationService.
func (r *registrationService) ConfirmRegistrationResults(ctx context.Context, confirmationRequest *dto.ConfirmationRequest) error {
	panic("unimplemented")
}

// DeleteRegistrationResult implements RegistrationService.
func (r *registrationService) DeleteRegistrationResult(ctx context.Context, resultID int32, subjectCode string) error {
	panic("unimplemented")
}

// GetCurrentRegistrationResults implements RegistrationService.
func (r *registrationService) GetCurrentRegistrationResults(ctx context.Context, studentID string) ([]*dto.RegistrationResult, error) {
	panic("unimplemented")
}

// GetRegisteredSubjects implements RegistrationService.
func (r *registrationService) GetRegisteredSubjects(ctx context.Context, periodID int32, studentID string) ([]*dto.RegisteredSubject, error) {
	panic("unimplemented")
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
		return http.StatusConflict, response.NewConflictError(map[string]any{
			"class_id":   classId,
			"student_id": studentId,
			"reason":     "already registered",
		})
	}
	return http.StatusOK, nil
}

func (r *registrationService) getClassInfo(
	ctx context.Context,
	regisReq *dto.RegisterClassReq,
) (*course.Class, string, string, error) {
	if r.courseClient == nil {
		return nil, "", "", response.NewInternalServerError(
			fmt.Errorf("course client is not initialized"))
	}

	var subjectID, subjectTitle string

	// Get course info
	respCourse, err := r.courseClient.GetFullCourseInfoById(ctx, &course.GetCourseByIdRequest{
		Id: fmt.Sprintf("%d", regisReq.CourseId),
	})
	if err != nil {
		r.logger.Warn("get course info failed", zap.Error(err))
	} else if respCourse != nil && respCourse.Course != nil {
		subjectID = respCourse.Course.SubjectID
		subjectTitle = respCourse.Course.SubjectTitle
	}

	// Get class info
	respClass, err := r.courseClient.GetClassDetails(ctx, &course.GetClassDetailsRequest{
		ClassId: regisReq.ClassId,
	})
	if err != nil {
		return nil, "", "", response.NewInternalServerError(
			fmt.Errorf("get class details: %w", err))
	}

	if respClass == nil || respClass.Class == nil {
		return nil, "", "", response.NewNotFoundError("class details not found")
	}

	return respClass.Class, subjectID, subjectTitle, nil
}

func (r *registrationService) Enroll(ctx context.Context, regisReq *dto.RegisterClassReq) error {
	// ────────────────────────────────────────────────────────────────────────
	// PHASE 1: INPUT VALIDATION
	// ────────────────────────────────────────────────────────────────────────
	if regisReq == nil || regisReq.StudentId == "" || regisReq.ClassId == 0 || regisReq.PeriodId == 0 {
		return response.NewValidationError("student_id, class_id, and period_id are required")
	}

	if regisReq.RegistrationDate.IsZero() {
		regisReq.RegistrationDate = time.Now()
	}

	// ────────────────────────────────────────────────────────────────────────
	// PHASE 2: BASIC VALIDATIONS (Fast, no external calls)
	// ────────────────────────────────────────────────────────────────────────

	if err := r.validationService.ValidateRegistrationDateInPeriod(ctx, regisReq.PeriodId, regisReq.RegistrationDate); err != nil {
		return err
	}

	// ────────────────────────────────────────────────────────────────────────
	// PHASE 3: GET EXTERNAL DATA (gRPC calls)
	// ────────────────────────────────────────────────────────────────────────
	registeredClassIDs, err := r.regisRepo.GetSuccessfulRegistrationsClassIdsByStudentId(ctx, regisReq.StudentId)
	if err != nil {
		return response.NewNotFoundError("failed to get student registrations")
	}

	res, err := r.courseClient.ValidateClassAvailabilityAndGetVersion(ctx,
		&course.ValidateClassAvailabilityAndGetVersionRequest{
			NewClassID:         regisReq.ClassId,
			RegisteredClassIDs: registeredClassIDs,
			HasSchedules:       regisReq.HasSchedules,
		})

	if err != nil {
		r.logger.Error("ValidateClassAvailabilityAndGetVersion failed",
			zap.String("student_id", regisReq.StudentId),
			zap.Int32("class_id", regisReq.ClassId),
			zap.Error(err),
		)
		return response.NewConflictError(fmt.Errorf("validate class availability: %w", err))
	}

	if !res.IsAvailable {
		return response.NewConflictError("class is not available for registration")
	}

	// ────────────────────────────────────────────────────────────────────────
	// PHASE 4: ADVANCED BUSINESS RULES (DMN evaluation)
	// ────────────────────────────────────────────────────────────────────────
	// classInfo, subjectID, subjectTitle, err := r.getClassInfo(ctx, regisReq)
	// _, subjectID, subjectTitle, err := r.getClassInfo(ctx, regisReq)
	// if err != nil {
	// 	return err
	// }

	// // Build DMN input with data collected so far
	// dmnInput := &infraService.EnrollmentDecisionInput{
	// 	StudentID:         regisReq.StudentId,
	// 	CourseID:          regisReq.CourseId,
	// 	ClassID:           regisReq.ClassId,
	// 	PeriodID:          regisReq.PeriodId,
	// 	CurrentTime:       regisReq.RegistrationDate,
	// 	MaxCapacity:       classInfo.TheoryCapacity,
	// 	CurrentEnrollment: int32(classInfo.CurrentEnrollment),

	// 	// TODO: Get from student service or DB
	// 	StudentGPA:           3.5, // Fetch from student-service
	// 	CurrentCredits:       45,  // Calculate from registrations
	// 	DisciplinaryWarnings: 0,   // Fetch from student record
	// 	AccumulatedCredits:   90,  // Fetch from student record

	// 	// TODO: Get from course service
	// 	CourseCredits:     3,  // From course info
	// 	MaxCreditsAllowed: 24, // From academic rules
	// 	MinCreditsNeeded:  12, // From academic rules

	// 	// TODO: Calculate schedule
	// 	ClassSchedule:       classInfo.DayOfWeek + " " + classInfo.TimeSlot,
	// 	RegisteredSchedules: []string{}, // Get from GetStudentRegisteredClassesInPeriod

	// 	// TODO: Get from student account service
	// 	TotalDebt:     0.0,    // Student balance
	// 	DebtThreshold: 1000.0, // Academic policy
	// }

	// dmnResult, err := r.dmnService.EvaluateEnrollment(ctx, dmnInput)
	// if err != nil {
	// 	r.logger.Error("DMN evaluation failed",
	// 		zap.String("student_id", regisReq.StudentId),
	// 		zap.Error(err),
	// 	)
	// 	return err
	// }

	// // Check DMN decision
	// if !dmnResult.Approved {
	// 	r.logger.Warn("Enrollment rejected by DMN rules",
	// 		zap.String("student_id", regisReq.StudentId),
	// 		zap.String("reason", dmnResult.Reason),
	// 		zap.String("rule_name", dmnResult.RuleName),
	// 	)
	// 	return response.NewConflictError(map[string]any{
	// 		"code":      "DMN_REJECTED",
	// 		"reason":    dmnResult.Reason,
	// 		"rule_name": dmnResult.RuleName,
	// 	})
	// }

	// r.logger.Info("Enrollment approved by DMN",
	// 	zap.String("student_id", regisReq.StudentId),
	// 	zap.String("rule_name", dmnResult.RuleName),
	// )

	// ────────────────────────────────────────────────────────────────────────
	// PHASE 5: PERSISTENCE (Only if all validations pass)
	// ────────────────────────────────────────────────────────────────────────
	_, err = r.courseClient.UpdateClassAddOneEnrollment(ctx, &course.UpdateClassAddOneEnrollmentRequest{
		ClassID: regisReq.ClassId,
	})
	if err != nil {
		// Class is likely full
		return response.NewConflictError(fmt.Errorf("update class enrollment: %w", err))
	}

	result, err := r.regisRepo.CreateRegistrationWithTx(
		ctx,
		regisReq.StudentId,
		regisReq.ClassId,
		regisReq.PeriodId,
		regisReq.CourseId,
		regisReq.GroupClass,
	)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("create registration: %w", err))
	}

	// ────────────────────────────────────────────────────────────────────────
	// PHASE 6: LOGGING
	// ────────────────────────────────────────────────────────────────────────
	action := "Enroll class"
	// if subjectID != "" || subjectTitle != "" {
	// 	action = fmt.Sprintf("Enroll %s - %s - Group %s", subjectID, subjectTitle, regisReq.GroupClass)
	// }
	action = fmt.Sprintf("Enroll class ID %d - Group %s", regisReq.ClassId, regisReq.GroupClass)
	if _, e := r.logRepo.CreateRegistrationLog(ctx, &entity.RegistrationLog{
		RegistrationID: result.RegistrationID,
		Action:         action,
	}); e != nil {
		r.logger.Warn("create registration log failed", zap.Error(e))
	}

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

	if err := r.regisRepo.ChangeCourse(ctx, classID, studentId, changeReq.NewClassID); err != nil {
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
		return response.NewConflictError("new course already registered")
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
				item.DayOfWeek = cls.DayOfWeek
				item.TimeSlot = cls.TimeSlot
				item.Room = cls.Room
				item.Campus = cls.Campus
				item.PracticeRoom = cls.PracticeRoom
				item.StudyWeek = cls.StudyWeek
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
	validationService service.RegistrationValidationService,
) RegistrationService {
	return &registrationService{
		regisRepo:         regisRepo,
		logRepo:           logRepo,
		periodRepo:        periodRepo,
		config:            config,
		logger:            logger,
		redisClient:       redisClient,
		courseClient:      courseClient,
		validationService: validationService,
	}
}
