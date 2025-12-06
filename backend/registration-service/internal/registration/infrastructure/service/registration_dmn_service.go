package service

import (
	"context"
	"fmt"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/internal/registration/infrastructure/flowable"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/registration-service/pkg/response"
	"go.uber.org/zap"
)

// RegistrationDMNService là wrapper service để gọi DMN decisions
// Nó act như adapter giữa Application layer và Infrastructure layer (Flowable)
type RegistrationDMNService interface {
	// EvaluateEnrollment đánh giá xem sinh viên có được phép đăng ký không
	// dựa vào các business rules định nghĩa trong Flowable DMN
	EvaluateEnrollment(
		ctx context.Context,
		input *EnrollmentDecisionInput,
	) (*EnrollmentDecisionOutput, error)
}

// EnrollmentDecisionInput là DTO từ Application layer
// Tách biệt từ flowable.RegistrationDecisionInput để không phụ thuộc vào Flowable
type EnrollmentDecisionInput struct {
	// Student info
	StudentID    string
	CourseID     int32
	ClassID      int32
	PeriodID     int32
	CurrentTime  time.Time

	// Student status
	StudentGPA            float64 // Điểm GPA của sinh viên
	CurrentCredits        int32   // Tín chỉ hiện tại của sinh viên
	DisciplinaryWarnings  int32   // Số lần cảnh cáo
	AccumulatedCredits    int32   // Tín chỉ đã tích lũy

	// Class info
	MaxCapacity      int32 // Sức chứa lớp
	CurrentEnrollment int32 // Số sinh viên đã đăng ký

	// Prerequisites
	CompletedPrerequisites []string // Môn học đã hoàn thành
	PrerequisiteGrades     []float64 // Điểm các môn tiên quyết

	// Schedule
	ClassSchedule       string   // Lịch học (ví dụ: "Monday 08:00-09:30")
	RegisteredSchedules []string // Lịch các môn đã đăng ký

	// Credit limits
	CourseCredits     int32   // Tín chỉ của môn đăng ký
	MaxCreditsAllowed int32   // Giới hạn tối đa tín chỉ
	MinCreditsNeeded  int32   // Tín chỉ tối thiểu cần

	// Financial
	TotalDebt      float64 // Tổng nợ
	DebtThreshold  float64 // Ngưỡng nợ cho phép
}

// EnrollmentDecisionOutput là DTO kết quả từ DMN
type EnrollmentDecisionOutput struct {
	Approved bool   // Kết quả: được phép hay không
	Reason   string // Lý do quyết định
	RuleName string // Tên rule đã được áp dụng
}

type registrationDMNService struct {
	dmnClient flowable.DecisionEvaluator
	logger    *zap.Logger
}

// NewRegistrationDMNService tạo DMN service wrapper
func NewRegistrationDMNService(
	dmnClient flowable.DecisionEvaluator,
	logger *zap.Logger,
) RegistrationDMNService {
	return &registrationDMNService{
		dmnClient: dmnClient,
		logger:    logger,
	}
}

// EvaluateEnrollment đánh giá yêu cầu đăng ký thông qua Flowable DMN
func (s *registrationDMNService) EvaluateEnrollment(
	ctx context.Context,
	input *EnrollmentDecisionInput,
) (*EnrollmentDecisionOutput, error) {
	if input == nil {
		return nil, response.NewValidationError("enrollment decision input is required")
	}

	// Validate required fields
	if input.StudentID == "" || input.CourseID == 0 || input.ClassID == 0 {
		return nil, response.NewValidationError("student_id, course_id, and class_id are required")
	}

	s.logger.Debug("Evaluating enrollment decision via DMN",
		zap.String("student_id", input.StudentID),
		zap.Int32("course_id", input.CourseID),
		zap.Int32("class_id", input.ClassID),
	)

	// Map từ Application DTO → Flowable DMN DTO
	dmnInput := s.mapToFlowableDMNInput(input)

	// Call Flowable DMN API
	result, err := s.dmnClient.EvaluateRegistration(ctx, dmnInput)
	if err != nil {
		s.logger.Error("Flowable DMN call failed",
			zap.String("student_id", input.StudentID),
			zap.Int32("course_id", input.CourseID),
			zap.Error(err),
		)
		return nil, response.NewInternalServerError(
			fmt.Errorf("DMN evaluation failed: %w", err),
		)
	}

	// Map từ Flowable result → Application DTO
	output := &EnrollmentDecisionOutput{
		Approved: result.Approved,
		Reason:   result.Reason,
		RuleName: result.RuleName,
	}

	s.logger.Info("DMN evaluation completed",
		zap.String("student_id", input.StudentID),
		zap.Bool("approved", output.Approved),
		zap.String("reason", output.Reason),
		zap.String("rule_name", output.RuleName),
	)

	return output, nil
}

// mapToFlowableDMNInput convert Application DTO → Flowable DMN DTO
// Đây là adapter layer giúp decouple Application từ Flowable infrastructure
func (s *registrationDMNService) mapToFlowableDMNInput(
	input *EnrollmentDecisionInput,
) *flowable.RegistrationDecisionInput {
	// Build Flowable DMN input từ Application input
	// Các field được organize theo DMN decision tables (Bảng 1, 2, 3, etc.)

	return &flowable.RegistrationDecisionInput{
		// Basic info
		StudentID:   input.StudentID,
		CourseID:    input.CourseID,
		ClassID:     input.ClassID,
		PeriodID:    input.PeriodID,
		CurrentTime: input.CurrentTime,

		// Student status
		StudentGPA:           input.StudentGPA,
		CurrentCredits:       input.CurrentCredits,
		DisciplinaryWarnings: input.DisciplinaryWarnings,

		// Class info
		MaxCapacity:       input.MaxCapacity,
		CurrentEnrollment: input.CurrentEnrollment,

		// Prerequisites
		CompletedPrerequisites: input.CompletedPrerequisites,
		PrerequisiteGrades:     input.PrerequisiteGrades,

		// Schedule
		ClassSchedule:       input.ClassSchedule,
		RegisteredSchedules: input.RegisteredSchedules,
		HasScheduleConflict: len(input.RegisteredSchedules) > 0, // Pre-calculated

		// Credit limits
		CourseCredits:     input.CourseCredits,
		MaxCreditsAllowed: input.MaxCreditsAllowed,
		MinCreditsRequired: input.MinCreditsNeeded,

		// Financial
		TotalDebt:     input.TotalDebt,
		DebtThreshold: input.DebtThreshold,

		// Accumulated credits
		StudentAccumulatedCredits: input.AccumulatedCredits,
	}
}
