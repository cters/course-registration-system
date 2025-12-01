package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/entity"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/utils/auth"
	"go.uber.org/zap"
)

type registrationService struct {
	regisRepo    repository.RegistrationRepository
	config       setting.Config
	tokenManager *auth.TokenManager
	logger       *zap.Logger
	redisClient  *redis.Client
	courseClient course.CourseServiceClient
}

func dayBoundsUTC(semStart, semEnd time.Time, loc *time.Location) (time.Time, time.Time) {
    // semStart/semEnd đọc từ DATE → coi như local midnight
    sLocal := time.Date(semStart.Year(), semStart.Month(), semStart.Day(), 0, 0, 0, 0, loc)
    eLocal := time.Date(semEnd.Year(),   semEnd.Month(),   semEnd.Day(),   23, 59, 59, 999_999_999, loc)
    return sLocal.UTC(), eLocal.UTC()
}

// CreateSemester implements RegistrationService.
func (r *registrationService) CreateSemester(ctx context.Context, req *dto.CreateSemesterReq) (*dto.CreateSemesterRes, error) {
	if req == nil {
		return nil, response.NewValidationError("payload is required")
	}

	startUTC := req.StartDate.UTC()
	endUTC := req.EndDate.UTC()
	if !endUTC.After(startUTC) {
		return nil, response.NewValidationError(map[string]string{
			"end_date": "must be after start_date",
		})
	}

	createdSemester, err := r.regisRepo.CreateSemester(ctx, &entity.Semester{
		SemesterCode: req.SemesterCode,
		SemesterName: req.SemesterName,
		StartDate:    startUTC, 
		EndDate:      endUTC, 
		IsActive:     req.IsActive,
	})
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create semester: %w", err))
	}

	return &dto.CreateSemesterRes{
		SemesterID:   createdSemester.SemesterID,
		SemesterCode: createdSemester.SemesterCode,
		SemesterName: createdSemester.SemesterName,
		StartDate:    createdSemester.StartDate,
		EndDate:      createdSemester.EndDate,
		IsActive:     createdSemester.IsActive,
		CreatedAt:    createdSemester.CreatedAt,
		UpdatedAt:    createdSemester.UpdatedAt,
	}, nil
}

// CreateRegistrationPeriod implements RegistrationService.
func (r *registrationService) CreateRegistrationPeriod(ctx context.Context, req *dto.CreateRegistrationPeriodReq) (*dto.RegistrationPeriodsRes, error) {
	sem, err := r.regisRepo.GetSemesterById(ctx, req.SemesterID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, response.NewValidationError(map[string]string{"semester_id": "not found"})
	} else if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get semester: %w", err))
	}

	loc, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	semesterStartUTC, semesterEndUTC := dayBoundsUTC(sem.StartDate, sem.EndDate, loc)

	startUTC := req.StartDate.UTC().Truncate(time.Second)
	endUTC := req.EndDate.UTC().Truncate(time.Second)

	if !endUTC.After(startUTC) {
		return nil, response.NewValidationError(map[string]string{
			"end_date": "must be after start_date",
		})
	}

	if startUTC.Before(semesterStartUTC) || endUTC.After(semesterEndUTC) {
        return nil, response.NewValidationError(map[string]string{
            "date_range": "must be within the semester date range",
        })
    }

	 if endUTC.Before(time.Now().UTC()) {
        return nil, response.NewValidationError(map[string]string{
            "end_date": "cannot be in the past",
        })
    }

	createdPeriod, err := r.regisRepo.CreateRegistrationPeriod(ctx, &entity.RegistrationPeriods{
		SemesterID:        req.SemesterID,
		PeriodName:        req.PeriodName,
		PeriodDescription: req.PeriodDescription,
		StartDate:         startUTC,
		EndDate:           endUTC,
		IsActive:          req.IsActive,
	})
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("create registration period: %w", err))
	}

	return &dto.RegistrationPeriodsRes{
		PeriodID:          createdPeriod.PeriodID,
		SemesterID:        createdPeriod.SemesterID,
		PeriodName:        createdPeriod.PeriodName,
		PeriodDescription: createdPeriod.PeriodDescription,
		StartDate:         createdPeriod.StartDate,
		EndDate:           createdPeriod.EndDate,
		IsActive:          createdPeriod.IsActive,
	}, nil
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

// GetCourseRegistrationFormData implements RegistrationService.
func (r *registrationService) GetCourseRegistrationFormData(ctx context.Context, studentID string) (*dto.RegistrationForm, error) {
	panic("unimplemented")
}

// GetCurrentRegistrationResults implements RegistrationService.
func (r *registrationService) GetCurrentRegistrationResults(ctx context.Context, studentID string) ([]*dto.RegistrationResult, error) {
	panic("unimplemented")
}

// GetProvisionalSchedule implements RegistrationService.
// func (r *registrationService) GetProvisionalSchedule(ctx context.Context, studentID int32) ([]*dto.ScheduleItem, error) {
// 	panic("unimplemented")
// }

// GetRegisteredSubjects implements RegistrationService.
func (r *registrationService) GetRegisteredSubjects(ctx context.Context, periodID int32, studentID string) ([]*dto.RegisteredSubject, error) {
	panic("unimplemented")
}

// GetRegistrationHistory implements RegistrationService.
// func (r *registrationService) GetRegistrationHistory(ctx context.Context, studentID int32) ([]*dto.RegistrationHistoryItem, error) {
// 	panic("unimplemented")
// }

// GetRegistrationPeriods implements RegistrationService.
func (r *registrationService) GetRegistrationPeriods(ctx context.Context) ([]*dto.RegistrationPeriodsRes, error) {
	registrations, err := r.regisRepo.GetRegistrationPeriods(ctx)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration periods: %w", err))
	}

	out := make([]*dto.RegistrationPeriodsRes, 0, len(registrations))
	for _, it := range registrations {
		out = append(out, &dto.RegistrationPeriodsRes{
			PeriodID:          it.PeriodID,
			SemesterID:        it.SemesterID,
			SemesterCode:      it.SemesterCode,
			SemesterName:      it.SemesterName,
			PeriodName:        it.PeriodName,
			PeriodDescription: it.PeriodDescription,
			StartDate:         it.StartDate,
			EndDate:           it.EndDate,
			IsActive:          it.IsActive,
		})
	}
	return out, nil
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
			Status:           reg.RegistrationStatus,
			CreatedAt:        time.Now(), // nếu DB có field thì dùng field của DB
			UpdatedAt:        time.Now(),
		})
	}
	return out, nil
}


// GetRegistrationSchedule implements RegistrationService.
func (r *registrationService) GetRegistrationSchedule(ctx context.Context, periodID int32, studentID string) (*dto.RegistrationSchedule, error) {
	panic("unimplemented")
}


// GetRegistrationScheduleById implements RegistrationService.
func (r *registrationService) GetRegistrationScheduleById(ctx context.Context, periodID int32) ([]*dto.RegistrationScheduleRes, error) {
	panic("unimplemented")
}


func (r *registrationService) CheckUserRegisteredCourse(ctx context.Context, classId int32, studentId string) (int, error) {
	regisFound, err := r.regisRepo.CheckUserRegisteredCourse(ctx, studentId, classId)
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


func (r *registrationService) Enroll(ctx context.Context, regisReq *dto.RegisterCourseReq) (error) {
	// 1. Tạo bảng ghi đăng ký trong DB
	result, err := r.regisRepo.CreateRegistrationWithTx(ctx, regisReq.StudentId, regisReq.ClassId, regisReq.PeriodId, regisReq.CourseId, regisReq.GroupClass)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("create registration: %w", err))	
	}

	// 2. Gọi gRPC lấy thông tin Course
	subjectID, subjectTitle := "", ""
	if r.courseClient != nil {
		resp, err := r.courseClient.GetFullCourseInfoById(ctx, &course.GetCourseByIdRequest{
			Id: fmt.Sprintf("%d", regisReq.CourseId),
		})
		if err != nil {
			r.logger.Warn("grpc course GetFullCourseInfoById failed",
				zap.Int32("course_id", regisReq.CourseId), zap.Error(err))
		} else if resp != nil && resp.Course != nil {
			subjectID = resp.Course.SubjectID
			subjectTitle = resp.Course.SubjectTitle
		}
	}

	// 3. Xử lý thông tin course trả về
	action := "Enroll class"
	if subjectID != "" || subjectTitle != "" {
		action = fmt.Sprintf("Enroll %s - %s - Group %s", subjectID, subjectTitle, regisReq.GroupClass)
	}
	if _, e := r.regisRepo.CreateRegistrationLog(ctx, &entity.RegistrationLog{
		RegistrationID: result.RegistrationID,
		Action:         action,
	}); e != nil {
		r.logger.Warn("create registration log failed", zap.Error(e))
	}

	// 5. Log kết quả
	r.logger.Info("Course registered successfully", zap.Int32("classID", regisReq.ClassId))

	return nil
}


func (r *registrationService) Withdraw(ctx context.Context, classID int32, studentID string) (error) {
	if classID == 0 || studentID == "" {
		return response.NewValidationError(map[string]string{
			"class_id":   "required",
			"student_id": "required",
		})
	}

	// 1. Update trạng thái đăng ký
	_, err := r.regisRepo.UpdateRegistrationStatusByClassIDAndStudentID(ctx, classID, studentID, "canceled")
	if err != nil {
		r.logger.Error("Failed to update registration status", zap.Error(err))
		return response.NewInternalServerError(fmt.Errorf("update registration status: %w", err))
	}

	r.logger.Info("Class unregistered successfully", zap.Int32("classID", classID))
	return nil
}


func (r *registrationService) ChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (error) {
	if courseID == 0 || studentId == "" || changeReq == nil {
		return response.NewValidationError("course_id, student_id and payload are required")
	}

	if err := r.CheckCanChangeCourse(ctx, courseID, studentId, changeReq); err != nil {
		return err
	}

	if err := r.regisRepo.ChangeCourse(ctx, courseID, studentId, changeReq.NewCourseID); err != nil {
		return response.NewInternalServerError(fmt.Errorf("change course: %w", err))
	}	

	return nil
}


func (r *registrationService) CheckCanChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (error) {
	if courseID == 0 || studentId == "" || changeReq == nil {
		return response.NewValidationError("course_id, student_id and payload are required")
	}
	if changeReq.NewCourseID == 0 {
		return response.NewValidationError(map[string]string{"new_course_id": "required"})
	}
	if changeReq.NewCourseID == courseID {
		return response.NewConflictError("new course must be different from current course")
	}

	regisFound, err := r.regisRepo.CheckUserRegisteredCourse(ctx, studentId, courseID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("check current course registration: %w", err))
	}
	if !regisFound {
		return response.NewNotFoundError("current course not registered")
	}

	regisFound, err = r.regisRepo.CheckUserRegisteredCourse(ctx, studentId, changeReq.NewCourseID)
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


// OpenRegistrationPeriod implements RegistrationService.
func (r *registrationService) OpenRegistrationPeriod(ctx context.Context, periodID int32) error {
    if periodID == 0 {
		return response.NewValidationError("period_id is required")
    }
    if err := r.regisRepo.SetRegistrationPeriodActive(ctx, periodID, true); err != nil {
		return response.NewInternalServerError(fmt.Errorf("open registration period: %w", err))
    }
    return nil
}


// CloseRegistrationPeriod implements RegistrationService.
func (r *registrationService) CloseRegistrationPeriod(ctx context.Context, periodID int32) error {
	if periodID == 0 {
		return response.NewValidationError("period_id is required")
	}
	if err := r.regisRepo.SetRegistrationPeriodActive(ctx, periodID, false); err != nil {
		return response.NewInternalServerError(fmt.Errorf("close registration period: %w", err))
	}
	return nil
}

// GetRegistrationPeriodById implements RegistrationService.
func (r *registrationService) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error) {
	if periodID == 0 {
		return nil, response.NewValidationError("period_id is required")
	}

	period, err := r.regisRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get period by id: %w", err))
	}

	return &dto.RegistrationPeriodsRes{
		PeriodID:          period.PeriodID,
		SemesterID:        period.SemesterID,
		PeriodName:        period.PeriodName,
		PeriodDescription: period.PeriodDescription,
		StartDate:         period.StartDate,
		EndDate:           period.EndDate,
		IsActive:          period.IsActive,
	}, nil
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

	period_detail, err := r.regisRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}
	if period_detail == nil {
		return nil, response.NewNotFoundError("registration period")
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


func NewRegistrationService(
	regisRepo repository.RegistrationRepository,
	config setting.Config,
	tokenManager *auth.TokenManager,
	logger *zap.Logger,
	redisClient *redis.Client,
	courseClient course.CourseServiceClient,
) RegistrationService {
	return &registrationService{
		regisRepo:    regisRepo,
		config:       config,
		tokenManager: tokenManager,
		logger:       logger,
		redisClient:  redisClient,
		courseClient: courseClient,
	}
}