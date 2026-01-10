package usecase

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
)

// GetDecisionUseCase handles fetching a single decision
type GetDecisionUseCase struct {
	unitOfWork port.UnitOfWork
}

// NewGetDecisionUseCase creates a new GetDecisionUseCase
func NewGetDecisionUseCase(unitOfWork port.UnitOfWork) *GetDecisionUseCase {
	return &GetDecisionUseCase{
		unitOfWork: unitOfWork,
	}
}

// Execute retrieves a decision by ID
func (uc *GetDecisionUseCase) Execute(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
	// Begin transaction (read-only)
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("get_decision", err)
	}
	defer tx.Rollback()

	decision, err := tx.DecisionRepository().FindByID(ctx, query.ID)
	if err != nil {
		return nil, NewInternalError("failed to fetch decision", err)
	}
	if decision == nil {
		return nil, NewNotFoundError(fmt.Sprintf("id:%d", query.ID))
	}

	return dto.NewDecisionWithPayloadResult(decision), nil
}
