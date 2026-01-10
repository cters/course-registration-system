package usecase

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	domainDecision "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

// ListDecisionsUseCase handles listing decisions with filters
type ListDecisionsUseCase struct {
	unitOfWork port.UnitOfWork
}

// NewListDecisionsUseCase creates a new ListDecisionsUseCase
func NewListDecisionsUseCase(unitOfWork port.UnitOfWork) *ListDecisionsUseCase {
	return &ListDecisionsUseCase{
		unitOfWork: unitOfWork,
	}
}

// Execute retrieves all decisions with optional filters
func (uc *ListDecisionsUseCase) Execute(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error) {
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
		return nil, NewTransactionError("list_decisions", err)
	}
	defer tx.Rollback()

	var statusStr *string
	if query.Status != nil {
		val := query.Status.Value()
		statusStr = &val
	}

	filter := &domainDecision.DecisionFilter{
		StatusEquals: statusStr,
		Limit:        limit,
		Offset:       offset,
	}

	decisions, err := tx.DecisionRepository().FindAll(ctx, filter)
	if err != nil {
		return nil, NewInternalError("failed to fetch decisions", err)
	}

	// Convert to results
	results := make([]*dto.DecisionResult, 0, len(decisions))
	for _, decision := range decisions {
		results = append(results, dto.NewDecisionResult(decision))
	}

	return &dto.ListDecisionsResult{
		Decisions: results,
		Total:     len(results), // TODO: Get actual total count
		Limit:     limit,
		Offset:    offset,
	}, nil
}
