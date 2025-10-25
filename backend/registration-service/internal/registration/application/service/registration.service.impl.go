package service

import (
	"context"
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

// CreateSemester implements RegistrationService.
func (r *registrationService) CreateSemester(ctx context.Context, req *dto.CreateSemesterReq) (*dto.CreateSemesterRes, error) {
	createdSemester, err := r.regisRepo.CreateSemester(ctx, &entity.Semester{
		SemesterCode: req.SemesterCode,
		SemesterName: req.SemesterName,
		StartDate:    req.StartDate,
		EndDate:      req.EndDate,
		IsActive:     req.IsActive,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create semester: %w", err)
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
	createdPeriod, err := r.regisRepo.CreateRegistrationPeriod(ctx, &entity.RegistrationPeriods{
		SemesterID:        req.SemesterID,
		PeriodName:        req.PeriodName,
		PeriodDescription: req.PeriodDescription,
		StartDate:         req.StartDate,
		EndDate:           req.EndDate,
		IsActive:          req.IsActive,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create registration period: %w", err)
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
		return nil, fmt.Errorf("failed to get registration periods: %w", err)
	}

	var res []*dto.RegistrationPeriodsRes
	for _, result := range registrations {
		res = append(res, &dto.RegistrationPeriodsRes{
			PeriodID:          result.PeriodID,
			SemesterID:        result.SemesterID,
			SemesterCode:      result.SemesterCode,
			SemesterName:      result.SemesterName,
			PeriodName:        result.PeriodName,
			PeriodDescription: result.PeriodDescription,
			StartDate:         result.StartDate,
			EndDate:           result.EndDate,
			IsActive:          result.IsActive,
		})
	}

	return res, nil
}

// GetRegistrationResults implements RegistrationService.
func (r *registrationService) GetRegistrationResults(ctx context.Context, periodID int32) ([]*dto.RegistrationResult, error) {
	registrations, err := r.regisRepo.GetRegistrationResults(ctx, periodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration results: %w", err)
	}

	var res []*dto.RegistrationResult
	for _, reg := range registrations {
		res = append(res, &dto.RegistrationResult{
			ID:               reg.RegistrationID,
			StudentID:        reg.StudentID,
			ClassID:          reg.ClassID,
			RegistrationDate: reg.RegistrationDate,
			Status:           reg.RegistrationStatus,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		})
	}

	return res, nil
}

// GetRegistrationSchedule implements RegistrationService.
func (r *registrationService) GetRegistrationSchedule(ctx context.Context, periodID int32, studentID string) (*dto.RegistrationSchedule, error) {
	panic("unimplemented")
}

// GetRegistrationScheduleById implements RegistrationService.
func (r *registrationService) GetRegistrationScheduleById(ctx context.Context, periodID int32) ([]*dto.RegistrationScheduleRes, error) {
	panic("unimplemented")
}

// RegisterForClass implements RegistrationService.
// func (r *registrationService) RegisterForClass(ctx context.Context, studentID int32, classID int32, subjectID int32) (*dto.RegistrationResult, error) {
// 	panic("unimplemented")
// }

func (r *registrationService) CheckUserRegisteredCourse(ctx context.Context, classId int32, studentId string) (int, error) {
	regisFound, err := r.regisRepo.CheckUserRegisteredCourse(ctx, studentId, classId)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to check registration: %w", err)
	}
	if regisFound {
		return http.StatusConflict, fmt.Errorf("user already registered for this course")
	}
	return http.StatusAccepted, nil
}

func (r *registrationService) Enroll(ctx context.Context, regisReq *dto.RegisterCourseReq) (int, error) {
	// 1. Tạo bảng ghi đăng ký trong DB
	result, err := r.regisRepo.CreateRegistrationWithTx(ctx, regisReq.StudentId, regisReq.ClassId, regisReq.PeriodId, regisReq.CourseId, regisReq.GroupClass)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to create registration: %w", err)
	}

	// 2. Gọi gRPC lấy thông tin Course
	resp, err := r.courseClient.GetFullCourseInfoById(ctx, &course.GetCourseByIdRequest{
		Id: fmt.Sprintf("%d", regisReq.CourseId),
	})
	if err != nil {
		return http.StatusBadGateway, fmt.Errorf("failed to get course info: %w", err)
	}

	// 3. Xử lý thông tin course trả về (ở đây demo log)
	if resp != nil && resp.Course != nil {
		r.logger.Info("Fetched course info via gRPC",
			zap.Int32("courseID", resp.Course.CourseID),
			zap.String("subjectID", resp.Course.SubjectID),
			zap.String("semester", resp.Course.CourseSemester),
		)
	}
	logParams := &entity.RegistrationLog{
		RegistrationID: result.RegistrationID,
		Action:         fmt.Sprintf("SV đăng ký %s - %s - Nhóm %s", resp.Course.SubjectID, resp.Course.SubjectTitle, regisReq.GroupClass),
	}
	_, err = r.regisRepo.CreateRegistrationLog(ctx, logParams)
	if err != nil {
		r.logger.Error("Failed to create registration log", zap.Error(err))
		return http.StatusInternalServerError, fmt.Errorf("failed to create registration log: %w", err)
	}

	// 4. (Optional) Simulate successful registration
	time.Sleep(2 * time.Second)

	// 5. Log kết quả
	r.logger.Info("Course registered successfully", zap.Int32("classID", regisReq.ClassId))

	return http.StatusCreated, nil
}

func (r *registrationService) Withdraw(ctx context.Context, classID int32, studentID string) (int, error) {
	if classID == 0 || studentID == "" {
		return http.StatusBadRequest, errors.New("class ID and student ID is required")
	}

	// 1. Update trạng thái đăng ký
	_, err := r.regisRepo.UpdateRegistrationStatusByClassIDAndStudentID(ctx, classID, studentID, "canceled")
	if err != nil {
		r.logger.Error("Failed to update registration status", zap.Error(err))
		return http.StatusInternalServerError, fmt.Errorf("failed to update registration status: %w", err)
	}

	// err = r.regisRepo.DeleteRegistrationLogsByRegistrationID(ctx, result.RegistrationID)
	// if err != nil {
	// 	r.logger.Error("Failed to delete registration logs", zap.Error(err))
	// }

	time.Sleep(2 * time.Second)
	r.logger.Info("Class unregistered successfully", zap.Int32("classID", classID))
	return http.StatusOK, nil
}

func (r *registrationService) ChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (int, error) {
	if courseID == 0 {
		return http.StatusBadRequest, errors.New("course ID is required")
	}

	if err := r.regisRepo.ChangeCourse(ctx, courseID, studentId, changeReq.NewCourseID); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to change course: %w", err)
	}

	return http.StatusOK, nil
}

func (r *registrationService) CheckCanChangeCourse(ctx context.Context, courseID int32, studentId string, changeReq *dto.ChangeCourseReq) (int, error) {
	if courseID == 0 {
		return http.StatusBadRequest, errors.New("course ID is required")
	}
	if changeReq.NewCourseID == 0 {
		return http.StatusBadRequest, errors.New("new course ID is required")
	}
	if changeReq.NewCourseID == courseID {
		return http.StatusConflict, errors.New("new course ID cannot be the same as current course ID")
	}

	regisFound, err := r.regisRepo.CheckUserRegisteredCourse(ctx, studentId, courseID)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to check registration: %w",
			err)
	}
	if !regisFound {
		return http.StatusNotFound, errors.New("user not registered for this course")

	}

	regisFound, err = r.regisRepo.CheckUserRegisteredCourse(ctx, studentId, changeReq.NewCourseID)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to check new course registration: %w", err)
	}
	if regisFound {
		return http.StatusConflict, errors.New("user already registered for the new course")
	}

	return http.StatusAccepted, nil
}

func (r *registrationService) GetRegistrationsByStudentId(ctx context.Context, studentID string) ([]*dto.RegistrationRes, error) {
	registrations, err := r.regisRepo.GetRegistrationsByStudentId(ctx, studentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations: %w", err)
	}

	var res []*dto.RegistrationRes
	for _, reg := range registrations {
		res = append(res, &dto.RegistrationRes{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),
		})
	}

	return res, nil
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

// OpenRegistrationPeriod implements RegistrationService.
func (r *registrationService) OpenRegistrationPeriod(ctx context.Context, periodID int32) error {
    if periodID == 0 {
        return fmt.Errorf("invalid period ID")
    }
    if err := r.regisRepo.SetRegistrationPeriodActive(ctx, periodID, true); err != nil {
        return fmt.Errorf("failed to open registration period: %w", err)
    }
    return nil
}

// CloseRegistrationPeriod implements RegistrationService.
func (r *registrationService) CloseRegistrationPeriod(ctx context.Context, periodID int32) error {
	if periodID == 0 {
		return fmt.Errorf("invalid period ID")
	}
	if err := r.regisRepo.SetRegistrationPeriodActive(ctx, periodID, false); err != nil {
		return fmt.Errorf("failed to close registration period: %w", err)
	}
	return nil
}

// GetRegistrationPeriodById implements RegistrationService.
func (r *registrationService) GetRegistrationPeriodById(ctx context.Context, periodID int32) (*dto.RegistrationPeriodsRes, error) {
	if periodID == 0 {
		return nil, fmt.Errorf("invalid period ID")
	}

	period, err := r.regisRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration period: %w", err)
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
	if studentID == "" {
		return nil, fmt.Errorf("student ID is required")
	}
	if periodID == 0 {
		return nil, fmt.Errorf("period ID is required")
	}

	registrations, err := r.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, studentID, periodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registrations by student ID and period ID: %w", err)
	}

	period_detail, err := r.regisRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return nil, fmt.Errorf("failed to get registration period details: %w", err)
	}

	var res []*dto.DetailedClassInfo
	for _, reg := range registrations {
		// Lấy thông tin chi tiết lớp học từ course service
		courseResp, err := r.courseClient.GetClassDetails(ctx, &course.GetClassDetailsRequest{
			ClassId: reg.ClassID,
		})
		if err != nil {
			r.logger.Error("Failed to get class details from course service", 
				zap.Int32("classID", reg.ClassID), 
				zap.Error(err))
			// Nếu không lấy được thông tin chi tiết, vẫn trả về thông tin cơ bản
			res = append(res, &dto.DetailedClassInfo{
				RegistrationID:     reg.RegistrationID,
				StudentID:          reg.StudentID,
				ClassID:            reg.ClassID,
				CourseID:           reg.CourseID,
				GroupClass:         reg.GroupClass,
				RegistrationStatus: string(reg.RegistrationStatus),
				RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),
				SubjectCode:        "N/A",
				SubjectName:        "N/A",
				Language:           "N/A",
				TheoryLecturer:     "N/A",
				PracticeLecturer:   "N/A",
				TheoryCapacity:     0,
				PracticeCapacity:   0,
				CurrentEnrollment:  0,
				DayOfWeek:          "N/A",
				TimeSlot:           "N/A",
				Room:               "N/A",
				Campus:             "N/A",
				PracticeRoom:       "N/A",
				StudyWeek:          "N/A",
				PeriodID: 		period_detail.PeriodID,
				SemesterID: 	period_detail.SemesterID,
				PeriodName: 	period_detail.PeriodName,
				PeriodDescription: period_detail.PeriodDescription,
				StartDate:   period_detail.StartDate,
				EndDate:     period_detail.EndDate,
				IsActive:    period_detail.IsActive,
			})
			continue
		}

		// Tạo DetailedClassInfo với thông tin đầy đủ
		detailedInfo := &dto.DetailedClassInfo{
			RegistrationID:     reg.RegistrationID,
			StudentID:          reg.StudentID,
			ClassID:            reg.ClassID,
			CourseID:           reg.CourseID,
			GroupClass:         reg.GroupClass,
			RegistrationStatus: string(reg.RegistrationStatus),
			RegistrationDate:   reg.RegistrationDate.Format(time.RFC3339),
		}

		// Điền thông tin từ course service response
		if courseResp != nil && courseResp.Class != nil {
			detailedInfo.SubjectCode = courseResp.Class.SubjectCode
			detailedInfo.SubjectName = courseResp.Class.SubjectName
			detailedInfo.Language = courseResp.Class.Language
			detailedInfo.GroupClass = courseResp.Class.GroupClass
			detailedInfo.TheoryLecturer = courseResp.Class.TheoryLecturer
			detailedInfo.PracticeLecturer = courseResp.Class.PracticeLecturer
			detailedInfo.TheoryCapacity = courseResp.Class.TheoryCapacity
			detailedInfo.PracticeCapacity = courseResp.Class.PracticeCapacity
			detailedInfo.CurrentEnrollment = courseResp.Class.CurrentEnrollment
			detailedInfo.DayOfWeek = courseResp.Class.DayOfWeek
			detailedInfo.TimeSlot = courseResp.Class.TimeSlot
			detailedInfo.Room = courseResp.Class.Room
			detailedInfo.Campus = courseResp.Class.Campus
			detailedInfo.PracticeRoom = courseResp.Class.PracticeRoom
			detailedInfo.StudyWeek = courseResp.Class.StudyWeek
		}

		// Điền thông tin đợt đăng ký
		detailedInfo.PeriodID = period_detail.PeriodID
		detailedInfo.SemesterID = period_detail.SemesterID
		detailedInfo.PeriodName = period_detail.PeriodName
		detailedInfo.PeriodDescription = period_detail.PeriodDescription
		detailedInfo.StartDate = period_detail.StartDate
		detailedInfo.EndDate = period_detail.EndDate
		detailedInfo.IsActive = period_detail.IsActive

		res = append(res, detailedInfo)
	}

	return res, nil
}
