package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/controller/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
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
}

func (r *registrationService) CheckUserRegisteredCourse(ctx context.Context, courseId int32, studentId int32) (int, error) {
	regisFound, err := r.regisRepo.CheckUserRegisteredCourse(ctx, studentId, courseId)
	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to check registration: %w", err)
	}
	if regisFound {
		return http.StatusConflict, fmt.Errorf("user already registered for this course")
	}
	return http.StatusAccepted, nil
}

func (r *registrationService) Enroll(ctx context.Context, studentID int32, regisReq *dto.RegisterCourseReq) (int, error) {
	_, err := r.regisRepo.CreateRegistrationWithTx(ctx, studentID, regisReq.CourseId, regisReq.CourseTerm)

	if err != nil {
		return http.StatusInternalServerError, fmt.Errorf("failed to create registration: %w", err)
	}

	// Simulate successful registration
	time.Sleep(10 * time.Second)
	r.logger.Info("Course registered successfully", zap.Int32("courseID", regisReq.CourseId))
	return http.StatusCreated, nil
}

func (r *registrationService) Withdraw(ctx context.Context, courseID int32, studentID int32) (int, error) {
	if courseID == 0 {
		return http.StatusBadRequest, errors.New("course ID is required")
	}

	r.regisRepo.UpdateRegistrationStatusByCourseIDAndStudentID(ctx, courseID, studentID, "canceled")
	time.Sleep(10 * time.Second)
	r.logger.Info("Course unregistered successfully", zap.Int32("courseID", courseID))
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
			CourseID:           reg.CourseID,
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
) RegistrationService {
	return &registrationService{
		regisRepo:    regisRepo,
		config:       config,
		tokenManager: tokenManager,
		logger:       logger,
		redisClient:  redisClient,
	}
}
