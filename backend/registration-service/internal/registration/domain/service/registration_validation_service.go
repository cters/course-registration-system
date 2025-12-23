package service

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/domain/repository"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/proto/gen/course"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
)

// RegistrationValidationService là Domain Service kiểm tra các yêu cầu đăng ký học phần
// theo các quy tắc về thời gian, sức chứa lớp, xung đột lịch học, v.v.
type RegistrationValidationService interface {
	// ValidateRegistrationDateInPeriod kiểm tra thời điểm đăng ký có nằm trong khoảng
	// thời gian cho phép của đợt đăng ký hay không
	ValidateRegistrationDateInPeriod(ctx context.Context, periodID int32, registrationDate time.Time) error

	// // ValidateClassHasAvailableSlot kiểm tra lớp học có còn chỗ trống không
	// ValidateClassHasAvailableSlot(ctx context.Context, classInfo *course.Class) error

	// // ValidateNoScheduleConflict kiểm tra lớp học mới có xung đột với lịch học
	// // các lớp đã đăng ký của sinh viên không
	// ValidateNoScheduleConflict(
	// 	ctx context.Context,
	// 	studentID string,
	// 	periodID int32,
	// 	newClassInfo *course.Class,
	// ) error
}

type registrationValidationService struct {
	periodRepo       repository.RegistrationPeriodRepository
	regisRepo        repository.RegistrationRepository
	courseClient     course.CourseServiceClient
	scheduleDetector ScheduleConflictDetector
}

// NewRegistrationValidationService tạo một domain service mới cho validation
func NewRegistrationValidationService(
	periodRepo repository.RegistrationPeriodRepository,
	regisRepo repository.RegistrationRepository,
	courseClient course.CourseServiceClient,
	scheduleDetector ScheduleConflictDetector,
) RegistrationValidationService {
	return &registrationValidationService{
		periodRepo:       periodRepo,
		regisRepo:        regisRepo,
		courseClient:     courseClient,
		scheduleDetector: scheduleDetector,
	}
}

// ValidateRegistrationDateInPeriod kiểm tra ngày hiện tại có nằm trong khoảng
// thời gian cho phép của period không (4.1)
func (s *registrationValidationService) ValidateRegistrationDateInPeriod(
	ctx context.Context,
	periodID int32,
	registrationDate time.Time,
) error {
	if periodID == 0 {
		return response.NewValidationError("period_id is required")
	}

	// Lấy thông tin period
	period, err := s.periodRepo.GetRegistrationPeriodById(ctx, periodID)
	if err != nil {
		return response.NewInternalServerError(fmt.Errorf("get registration period: %w", err))
	}
	if period == nil {
		return response.NewNotFoundError("registration period not found")
	}

	// Kiểm tra đợt đăng ký có đang hoạt động không
	if !period.IsActive {
		// return response.NewConflictError(map[string]any{
		// 	"period_id": periodID,
		// 	"reason":    "registration period is not active",
		// })
		return response.NewConflictError(fmt.Sprintf("registration period %d is not active", periodID))
	}

	// Kiểm tra thời gian hiện tại có nằm trong khoảng StartDate -> EndDate không
	if registrationDate.Before(period.StartDate) {
		return response.NewConflictError("registration period has not started yet")
	}

	if registrationDate.After(period.EndDate) {
		return response.NewConflictError("registration period has ended")
	}

	return nil
}

// // ValidateClassHasAvailableSlot kiểm tra lớp học có còn chỗ trống không (4.2)
// // So sánh CurrentEnrollment với TheoryCapacity
// func (s *registrationValidationService) ValidateClassHasAvailableSlot(
// 	ctx context.Context,
// 	classInfo *course.Class,
// ) error {
// 	if classInfo == nil {
// 		return response.NewValidationError("class info is required")
// 	}

// 	// Kiểm tra sức chứa
// 	if classInfo.CurrentEnrollment >= classInfo.TheoryCapacity {
// 		return response.NewConflictError(map[string]any{
// 			"class_id":        classInfo.ClassId,
// 			"reason":          "class is full",
// 			"current_slots":   classInfo.CurrentEnrollment,
// 			"max_slots":       classInfo.TheoryCapacity,
// 		})
// 	}

// 	return nil
// }

// // ValidateNoScheduleConflict kiểm tra xung đột lịch học (4.3)
// // Lấy danh sách các lớp đã đăng ký của sinh viên trong period này,
// // rồi kiểm tra xem lớp mới có bị xung đột không
// func (s *registrationValidationService) ValidateNoScheduleConflict(
// 	ctx context.Context,
// 	studentID string,
// 	periodID int32,
// 	newClassInfo *course.Class,
// ) error {
// 	if studentID == "" {
// 		return response.NewValidationError("student_id is required")
// 	}
// 	if periodID == 0 {
// 		return response.NewValidationError("period_id is required")
// 	}
// 	if newClassInfo == nil {
// 		return response.NewValidationError("class info is required")
// 	}

// 	// Lấy danh sách các lớp sinh viên đã đăng ký trong period này
// 	registrations, err := s.regisRepo.GetRegistrationsByStudentIdAndPeriodId(ctx, studentID, periodID)
// 	if err != nil {
// 		return response.NewInternalServerError(fmt.Errorf("get registrations: %w", err))
// 	}

// 	// Nếu chưa đăng ký lớp nào, không có xung đột
// 	if len(registrations) == 0 {
// 		return nil
// 	}

// 	// Lấy thông tin lớp đã đăng ký từ gRPC course-service
// 	registeredClasses := make([]*course.Class, 0, len(registrations))
// 	for _, reg := range registrations {
// 		if s.courseClient != nil {
// 			resp, err := s.courseClient.GetClassDetails(ctx, &course.GetClassDetailsRequest{
// 				ClassId: reg.ClassID,
// 			})
// 			if err != nil {
// 				// Log warning, không fail - dùng thông tin partial đã có
// 				continue
// 			}
// 			if resp != nil && resp.Class != nil {
// 				registeredClasses = append(registeredClasses, resp.Class)
// 			}
// 		}
// 	}

// 	// Kiểm tra xung đột bằng schedule detector
// 	if len(registeredClasses) > 0 {
// 		hasConflict := s.scheduleDetector.DetectConflict(newClassInfo, registeredClasses)
// 		if hasConflict {
// 			return response.NewConflictError(map[string]any{
// 				"class_id": newClassInfo.ClassId,
// 				"reason":   "schedule conflict with registered classes",
// 			})
// 		}
// 	}

// 	return nil
// }
