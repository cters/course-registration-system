package service

import (
	"context"
	"fmt"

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
	StudentAcademicYear int32
	CourseLevel int32
	StudentType string
	AcademicStatus string
	TotalRegisteredCredits int32
	SpecialApproval bool
	CourseRelationType string
	RequiredCoursePassed bool
	RequiredCourseTaken bool
	EnrollSameTerm bool
	GraduationCourseType string
	AccumulatedCreditRatio float32
	ForeignLanguageRequirementMet bool
	DisciplineCompleted bool
}

// EnrollmentDecisionOutput là DTO kết quả từ DMN
type EnrollmentDecisionOutput struct {
	Approved bool   // Kết quả: được phép hay không
	Reason   string // Lý do quyết định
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

	// Map từ Application DTO → Flowable DMN DTO
	dmnInput := s.mapToFlowableDMNInput(input)

	// Call Flowable DMN API
	result, err := s.dmnClient.EvaluateRegistration(ctx, dmnInput)
	if err != nil {
		s.logger.Error("Flowable DMN call failed",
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
	}

	s.logger.Info("DMN evaluation completed",
		zap.Bool("approved", output.Approved),
		zap.String("reason", output.Reason),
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
		StudentAcademicYear:              input.StudentAcademicYear,
		CourseLevel:                      input.CourseLevel,
		StudentType:                      input.StudentType,
		AcademicStatus:                   input.AcademicStatus,
		TotalRegisteredCredits:           input.TotalRegisteredCredits,
		SpecialApproval:                  input.SpecialApproval,
		CourseRelationType:               input.CourseRelationType,
		RequiredCoursePassed:             input.RequiredCoursePassed,
		RequiredCourseTaken:              input.RequiredCourseTaken,
		EnrollSameTerm:                   input.EnrollSameTerm,
		GraduationCourseType:             input.GraduationCourseType,
		AccumulatedCreditRatio:           input.AccumulatedCreditRatio,
		ForeignLanguageRequirementMet:    input.ForeignLanguageRequirementMet,
		DisciplineCompleted:              input.DisciplineCompleted,
	}
}
