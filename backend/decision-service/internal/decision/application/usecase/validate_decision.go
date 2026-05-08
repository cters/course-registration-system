package usecase

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	domainDecision "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

// ValidateDecisionUseCase handles decision payload validation
type ValidateDecisionUseCase struct {
	validator domainDecision.DecisionValidator
}

// NewValidateDecisionUseCase creates a new ValidateDecisionUseCase
func NewValidateDecisionUseCase(validator domainDecision.DecisionValidator) *ValidateDecisionUseCase {
	return &ValidateDecisionUseCase{
		validator: validator,
	}
}

// Execute validates a decision payload without persisting
func (uc *ValidateDecisionUseCase) Execute(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
	// Use domain service to validate
	result := uc.validator.ValidatePayload(cmd.Payload)

	return dto.NewValidationResult(result), nil
}
