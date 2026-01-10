package usecase

import (
	"context"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
)

// GetDecisionHistoryUseCase handles fetching decision audit history
type GetDecisionHistoryUseCase struct {
	unitOfWork port.UnitOfWork
}

// NewGetDecisionHistoryUseCase creates a new GetDecisionHistoryUseCase
func NewGetDecisionHistoryUseCase(unitOfWork port.UnitOfWork) *GetDecisionHistoryUseCase {
	return &GetDecisionHistoryUseCase{
		unitOfWork: unitOfWork,
	}
}

// Execute retrieves the audit history for a decision
func (uc *GetDecisionHistoryUseCase) Execute(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error) {
	if query.ID <= 0 {
		return nil, NewInvalidInputError("id", "id must be a positive integer")
	}

	// Set defaults
	limit := query.Limit
	if limit <= 0 {
		limit = 20
	}
	offset := query.Offset
	if offset < 0 {
		offset = 0
	}

	// Begin transaction (read-only)
	tx, err := uc.unitOfWork.Begin(ctx)
	if err != nil {
		return nil, NewTransactionError("get_decision_history", err)
	}
	defer tx.Rollback()

	// Check if decision exists and get its name
	decision, err := tx.DecisionRepository().FindByID(ctx, query.ID)
	if err != nil {
		return nil, NewInternalError("failed to fetch decision", err)
	}
	if decision == nil {
		return nil, NewNotFoundError(fmt.Sprintf("id:%d", query.ID))
	}

	// Fetch audit logs by decision name
	logs, err := tx.AuditRepository().FindByDecisionID(ctx, query.ID)
	if err != nil {
		return nil, NewInternalError("failed to fetch audit logs", err)
	}

	// Convert to results
	history := make([]*dto.AuditLogResult, 0, len(logs))
	for _, log := range logs {
		history = append(history, dto.NewAuditLogResult(log))
	}

	return &dto.DecisionHistoryResult{
		DecisionName: decision.Name(),
		History:      history,
		Total:        len(history), // TODO: Get actual total count
		Limit:        limit,
		Offset:       offset,
	}, nil
}
