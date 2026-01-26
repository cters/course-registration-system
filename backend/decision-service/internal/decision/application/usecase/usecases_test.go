package usecase

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/mocks"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/testutil"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

// ============================================================================
// CreateDecision Tests
// ============================================================================

func TestCreateDecisionUseCase_Success(t *testing.T) {
	logger := zap.NewNop()
	cmd := dto.CreateDecisionCommand{
		Name:        "test-decision",
		Description: "Test",
		Payload:     testutil.ValidDecisionPayload(),
		CreatedBy:   "admin",
	}

	mockRepo := &mocks.MockDecisionRepository{
		ExistsByNameFunc: func(ctx context.Context, name string) (bool, error) {
			return false, nil
		},
		SaveFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			d.SetID(1)
			return nil
		},
	}

	mockTx := &mocks.MockTransaction{
		CommitFunc: func() error { return nil },
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{
				LogFunc: func(ctx context.Context, log *decision.DecisionAuditLog) error {
					return nil
				},
			}
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	validator := &decision.DecisionValidator{}
	uc := NewCreateDecisionUseCase(mockUoW, *validator, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)

	result, err := uc.Execute(context.Background(), cmd)

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "test-decision", result.Name)
}

func TestCreateDecisionUseCase_AlreadyExists(t *testing.T) {
	logger := zap.NewNop()
	cmd := dto.CreateDecisionCommand{
		Name:      "existing",
		Payload:   testutil.ValidDecisionPayload(),
		CreatedBy: "admin",
	}

	mockRepo := &mocks.MockDecisionRepository{
		ExistsByNameFunc: func(ctx context.Context, name string) (bool, error) {
			return true, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	validator := &decision.DecisionValidator{}
	uc := NewCreateDecisionUseCase(mockUoW, *validator, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)

	result, err := uc.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	useCaseErr, ok := err.(*UseCaseError)
	assert.True(t, ok)
	assert.Equal(t, ErrCodeAlreadyExists, useCaseErr.Code)
}

func TestCreateDecisionUseCase_ValidationFails(t *testing.T) {
	logger := zap.NewNop()
	cmd := dto.CreateDecisionCommand{
		Name:      "test",
		Payload:   testutil.InvalidDecisionPayload(),
		CreatedBy: "admin",
	}

	validator := &decision.DecisionValidator{}
	uc := NewCreateDecisionUseCase(&mocks.MockUnitOfWork{}, *validator, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)

	result, err := uc.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
}

// ============================================================================
// UpdateDecision Tests
// ============================================================================

func TestUpdateDecisionUseCase_Success(t *testing.T) {
	logger := zap.NewNop()
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1)
	existingDecision := decisionBuilder.Build()

	newDesc := "Updated"
	cmd := dto.UpdateDecisionCommand{
		ID:          1,
		Payload:     testutil.ValidDecisionPayload(),
		Description: &newDesc,
		UpdatedBy:   "admin",
	}

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		UpdateFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			return nil
		},
	}

	mockTx := &mocks.MockTransaction{
		CommitFunc: func() error { return nil },
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{}
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	validator := &decision.DecisionValidator{}
	uc := NewUpdateDecisionUseCase(mockUoW, *validator, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)

	result, err := uc.Execute(context.Background(), cmd)

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestUpdateDecisionUseCase_NotFound(t *testing.T) {
	logger := zap.NewNop()
	cmd := dto.UpdateDecisionCommand{
		ID:        999,
		UpdatedBy: "admin",
	}

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return nil, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	validator := &decision.DecisionValidator{}
	uc := NewUpdateDecisionUseCase(mockUoW, *validator, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)

	result, err := uc.Execute(context.Background(), cmd)

	assert.Error(t, err)
	assert.Nil(t, result)
	useCaseErr, ok := err.(*UseCaseError)
	assert.True(t, ok)
	assert.Equal(t, ErrCodeNotFound, useCaseErr.Code)
}

// ============================================================================
// GetDecision Tests
// ============================================================================

func TestGetDecisionUseCase_Success(t *testing.T) {
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1)
	existingDecision := decisionBuilder.Build()

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewGetDecisionUseCase(mockUoW)
	result, err := uc.Execute(context.Background(), dto.GetDecisionQuery{ID: 1})

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

func TestGetDecisionUseCase_NotFound(t *testing.T) {
	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return nil, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewGetDecisionUseCase(mockUoW)
	result, err := uc.Execute(context.Background(), dto.GetDecisionQuery{ID: 999})

	assert.Error(t, err)
	assert.Nil(t, result)
	useCaseErr, ok := err.(*UseCaseError)
	assert.True(t, ok)
	assert.Equal(t, ErrCodeNotFound, useCaseErr.Code)
}

// ============================================================================
// ListDecisions Tests
// ============================================================================

func TestListDecisionsUseCase_Success(t *testing.T) {
	decision1 := testutil.NewDecisionBuilder().WithID(1).WithName("dec1").Build()
	decision2 := testutil.NewDecisionBuilder().WithID(2).WithName("dec2").Build()

	mockRepo := &mocks.MockDecisionRepository{
		FindAllFunc: func(ctx context.Context, filter *decision.DecisionFilter) ([]*decision.DecisionDefinition, error) {
			return []*decision.DecisionDefinition{decision1, decision2}, nil
		},
		CountFunc: func(ctx context.Context) (int64, error) {
			return int64(2), nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewListDecisionsUseCase(mockUoW)
	result, err := uc.Execute(context.Background(), dto.ListDecisionsQuery{Limit: 10, Offset: 0})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2, result.Total)
}

// ============================================================================
// DeleteDecision Tests
// ============================================================================

func TestDeleteDecisionUseCase_Success(t *testing.T) {
	logger := zap.NewNop()
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1)
	existingDecision := decisionBuilder.Build()

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		DeleteFunc: func(ctx context.Context, id int, deletedBy string) error {
			return nil
		},
	}

	mockTx := &mocks.MockTransaction{
		CommitFunc: func() error { return nil },
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{}
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewDeleteDecisionUseCase(mockUoW, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)
	err := uc.Execute(context.Background(), dto.DeleteDecisionCommand{ID: 1, DeletedBy: "admin"})

	assert.NoError(t, err)
}

func TestDeleteDecisionUseCase_NotFound(t *testing.T) {
	logger := zap.NewNop()
	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return nil, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewDeleteDecisionUseCase(mockUoW, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)
	err := uc.Execute(context.Background(), dto.DeleteDecisionCommand{ID: 999, DeletedBy: "admin"})

	assert.Error(t, err)
	useCaseErr, ok := err.(*UseCaseError)
	assert.True(t, ok)
	assert.Equal(t, ErrCodeNotFound, useCaseErr.Code)
}

// ============================================================================
// ValidateDecision Tests
// ============================================================================

func TestValidateDecisionUseCase_Valid(t *testing.T) {
	validator := decision.DecisionValidator{}
	uc := NewValidateDecisionUseCase(validator)

	result, err := uc.Execute(context.Background(), dto.ValidateDecisionCommand{
		Payload: testutil.ValidDecisionPayload(),
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.True(t, result.IsValid)
}

func TestValidateDecisionUseCase_Invalid(t *testing.T) {
	validator := decision.DecisionValidator{}
	uc := NewValidateDecisionUseCase(validator)

	result, err := uc.Execute(context.Background(), dto.ValidateDecisionCommand{
		Payload: testutil.InvalidDecisionPayload(),
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.False(t, result.IsValid)
}

// ============================================================================
// PublishDecision Tests
// ============================================================================

func TestPublishDecisionUseCase_Success(t *testing.T) {
	logger := zap.NewNop()
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1)
	existingDecision := decisionBuilder.Build()

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		UpdateFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			return nil
		},
	}

	mockTx := &mocks.MockTransaction{
		CommitFunc: func() error { return nil },
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{}
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	validator := &decision.DecisionValidator{}
	uc := NewPublishDecisionUseCase(mockUoW, *validator, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)

	result, err := uc.Execute(context.Background(), dto.PublishDecisionCommand{
		ID:          1,
		Payload:     testutil.ValidDecisionPayload(),
		PublishedBy: "admin",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

// ============================================================================
// RollbackDecision Tests
// ============================================================================

func TestRollbackDecisionUseCase_Success(t *testing.T) {
	logger := zap.NewNop()
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1)
	existingDecision := decisionBuilder.Build()

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		UpdateFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			return nil
		},
	}

	mockRollbackRepo := &mocks.MockDecisionRollbackRepository{
		GetRollbackPointFunc: func(ctx context.Context, decisionID int, hash string) (*decision.DecisionRollbackLog, error) {
			return &decision.DecisionRollbackLog{Payload: string(testutil.ValidDecisionPayload())}, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		CommitFunc: func() error { return nil },
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
		RollbackRepositoryFunc: func() decision.DecisionRollbackRepository {
			return mockRollbackRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{}
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewRollbackDecisionUseCase(mockUoW, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)
	result, err := uc.Execute(context.Background(), dto.RollbackDecisionCommand{
		ID:          1,
		TargetHash:  "abc123",
		RolledBackBy: "admin",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

// ============================================================================
// DeactivateDecision Tests
// ============================================================================

func TestDeactivateDecisionUseCase_Success(t *testing.T) {
	logger := zap.NewNop()
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1)
	existingDecision := decisionBuilder.Build()

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		UpdateFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			return nil
		},
	}

	mockTx := &mocks.MockTransaction{
		CommitFunc: func() error { return nil },
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{}
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewDeactivateDecisionUseCase(mockUoW, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)
	result, err := uc.Execute(context.Background(), dto.DeactivateDecisionCommand{
		ID:            1,
		DeactivatedBy: "admin",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

// ============================================================================
// CloneDecision Tests
// ============================================================================

func TestCloneDecisionUseCase_Success(t *testing.T) {
	logger := zap.NewNop()
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1).WithName("original")
	existingDecision := decisionBuilder.Build()

	mockRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		ExistsByNameFunc: func(ctx context.Context, name string) (bool, error) {
			return false, nil
		},
		SaveFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			d.SetID(2)
			return nil
		},
	}

	mockTx := &mocks.MockTransaction{
		CommitFunc: func() error { return nil },
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{}
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	validator := decision.DecisionValidator{}
	uc := NewCloneDecisionUseCase(mockUoW, validator, &mocks.MockCacheManager{}, &mocks.MockEventPublisher{}, logger)
	result, err := uc.Execute(context.Background(), dto.CloneDecisionCommand{
		SourceID: 1,
		Name:     "cloned",
		ClonedBy: "admin",
	})

	assert.NoError(t, err)
	assert.NotNil(t, result)
}

// ============================================================================
// GetDecisionHistory Tests
// ============================================================================

func TestGetDecisionHistoryUseCase_Success(t *testing.T) {
	decisionBuilder := testutil.NewDecisionBuilder().WithID(1)
	existingDecision := decisionBuilder.Build()

	auditLogs := []*decision.DecisionAuditLog{
		{DecisionName: "test", Action: "CREATE", Actor: "admin"},
		{DecisionName: "test", Action: "UPDATE", Actor: "admin"},
	}

	mockDecisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
	}

	mockAuditRepo := &mocks.MockDecisionAuditRepository{
		FindByDecisionIDFunc: func(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error) {
			return auditLogs, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockDecisionRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return mockAuditRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewGetDecisionHistoryUseCase(mockUoW)
	result, err := uc.Execute(context.Background(), dto.GetDecisionHistoryQuery{ID: 1, Limit: 10})

	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, 2, result.Total)
}

// ============================================================================
// GetRuleSnapshot Tests
// ============================================================================

func TestGetRuleSnapshotUseCase_Success(t *testing.T) {
	logger := zap.NewNop()

	mockRepo := &mocks.MockDecisionRepository{
		FindAllFunc: func(ctx context.Context, filter *decision.DecisionFilter) ([]*decision.DecisionDefinition, error) {
			return []*decision.DecisionDefinition{}, nil
		},
	}

	mockTx := &mocks.MockTransaction{
		RollbackFunc: func() error { return nil },
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return mockRepo
		},
	}

	mockUoW := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return mockTx, nil
		},
	}

	uc := NewGetRuleSnapshotUseCase(mockUoW, logger)
	result, err := uc.Execute(context.Background())

	assert.NoError(t, err)
	assert.NotNil(t, result)
}
