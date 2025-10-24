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
func (r *registrationService) GetCourseRegistrationFormData(ctx context.Context, studentID int32) (*dto.RegistrationForm, error) {
	panic("unimplemented")
}

// GetCurrentRegistrationResults implements RegistrationService.
func (r *registrationService) GetCurrentRegistrationResults(ctx context.Context, studentID int32) ([]*dto.RegistrationResult, error) {
	panic("unimplemented")
}

// GetProvisionalSchedule implements RegistrationService.
// func (r *registrationService) GetProvisionalSchedule(ctx context.Context, studentID int32) ([]*dto.ScheduleItem, error) {
// 	panic("unimplemented")
// }

// GetRegisteredSubjects implements RegistrationService.
func (r *registrationService) GetRegisteredSubjects(ctx context.Context, periodID int32, studentID int32) ([]*dto.RegisteredSubject, error) {
	panic("unimplemented")
}

// GetRegistrationAdjustmentFormData implements RegistrationService.
func (r *registrationService) GetRegistrationAdjustmentFormData(ctx context.Context, resultID int32) (*dto.RegistrationAdjustmentForm, error) {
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
func (r *registrationService) GetRegistrationSchedule(ctx context.Context, periodID int32, studentID int32) (*dto.RegistrationSchedule, error) {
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

func (r *registrationService) CheckUserRegisteredCourse(ctx context.Context, classId int32, studentId int32) (int, error) {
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

func (r *registrationService) Withdraw(ctx context.Context, classID int32, studentID int32) (int, error) {
	if classID == 0 || studentID == 0 {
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

func (r *registrationService) ChangeCourse(ctx context.Context, courseID int32, studentId int32, changeReq *dto.ChangeCourseReq) (int, error) {
	if courseID == 0 {
		return http.StatusBadRequest, errors.New("course ID is required")
	}

	if err := r.regisRepo.ChangeCourse(ctx, courseID, studentId, changeReq.NewCourseID); err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to change course: %w", err)
	}

	return http.StatusOK, nil
}

func (r *registrationService) CheckCanChangeCourse(ctx context.Context, courseID int32, studentId int32, changeReq *dto.ChangeCourseReq) (int, error) {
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

func (r *registrationService) GetRegistrationsByStudentId(ctx context.Context, studentID int32) ([]*dto.RegistrationRes, error) {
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
