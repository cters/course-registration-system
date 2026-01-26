package mocks

import (
	"context"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/infrastructure/engine"
)

// ============================================================================
// Mock UnitOfWork & Transaction
// ============================================================================

type MockUnitOfWork struct {
	BeginFunc func(ctx context.Context) (port.Transaction, error)
}

func (m *MockUnitOfWork) Begin(ctx context.Context) (port.Transaction, error) {
	if m.BeginFunc != nil {
		return m.BeginFunc(ctx)
	}
	return &MockTransaction{}, nil
}

type MockTransaction struct {
	CommitFunc              func() error
	RollbackFunc            func() error
	DecisionRepositoryFunc  func() decision.DecisionRepository
	AuditRepositoryFunc     func() decision.DecisionAuditRepository
	RollbackRepositoryFunc  func() decision.DecisionRollbackRepository
}

func (m *MockTransaction) Commit() error {
	if m.CommitFunc != nil {
		return m.CommitFunc()
	}
	return nil
}

func (m *MockTransaction) Rollback() error {
	if m.RollbackFunc != nil {
		return m.RollbackFunc()
	}
	return nil
}

func (m *MockTransaction) DecisionRepository() decision.DecisionRepository {
	if m.DecisionRepositoryFunc != nil {
		return m.DecisionRepositoryFunc()
	}
	return &MockDecisionRepository{}
}

func (m *MockTransaction) AuditRepository() decision.DecisionAuditRepository {
	if m.AuditRepositoryFunc != nil {
		return m.AuditRepositoryFunc()
	}
	return &MockDecisionAuditRepository{}
}

func (m *MockTransaction) RollbackRepository() decision.DecisionRollbackRepository {
	if m.RollbackRepositoryFunc != nil {
		return m.RollbackRepositoryFunc()
	}
	return &MockDecisionRollbackRepository{}
}

// ============================================================================
// Mock DecisionRepository
// ============================================================================

type MockDecisionRepository struct {
	SaveFunc            func(ctx context.Context, decision *decision.DecisionDefinition) error
	UpdateFunc          func(ctx context.Context, decision *decision.DecisionDefinition) error
	FindByIDFunc        func(ctx context.Context, id int) (*decision.DecisionDefinition, error)
	FindByNameFunc      func(ctx context.Context, name string) (*decision.DecisionDefinition, error)
	FindAllFunc         func(ctx context.Context, filter *decision.DecisionFilter) ([]*decision.DecisionDefinition, error)
	DeleteFunc          func(ctx context.Context, id int, deletedBy string) error
	ExistsByNameFunc    func(ctx context.Context, name string) (bool, error)
	ExistsByIDFunc      func(ctx context.Context, id int) (bool, error)
	GetVersionHistoryFunc func(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error)
	CountFunc           func(ctx context.Context) (int64, error)
}

func (m *MockDecisionRepository) Save(ctx context.Context, d *decision.DecisionDefinition) error {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, d)
	}
	// Default behavior: set ID
	d.SetID(1)
	return nil
}

func (m *MockDecisionRepository) Update(ctx context.Context, d *decision.DecisionDefinition) error {
	if m.UpdateFunc != nil {
		return m.UpdateFunc(ctx, d)
	}
	return nil
}

func (m *MockDecisionRepository) FindByID(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
	if m.FindByIDFunc != nil {
		return m.FindByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *MockDecisionRepository) FindByName(ctx context.Context, name string) (*decision.DecisionDefinition, error) {
	if m.FindByNameFunc != nil {
		return m.FindByNameFunc(ctx, name)
	}
	return nil, nil
}

func (m *MockDecisionRepository) FindAll(ctx context.Context, filter *decision.DecisionFilter) ([]*decision.DecisionDefinition, error) {
	if m.FindAllFunc != nil {
		return m.FindAllFunc(ctx, filter)
	}
	return []*decision.DecisionDefinition{}, nil
}

func (m *MockDecisionRepository) Delete(ctx context.Context, id int, deletedBy string) error {
	if m.DeleteFunc != nil {
		return m.DeleteFunc(ctx, id, deletedBy)
	}
	return nil
}

func (m *MockDecisionRepository) ExistsByName(ctx context.Context, name string) (bool, error) {
	if m.ExistsByNameFunc != nil {
		return m.ExistsByNameFunc(ctx, name)
	}
	return false, nil
}

func (m *MockDecisionRepository) ExistsByID(ctx context.Context, id int) (bool, error) {
	if m.ExistsByIDFunc != nil {
		return m.ExistsByIDFunc(ctx, id)
	}
	return false, nil
}

func (m *MockDecisionRepository) GetVersionHistory(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error) {
	if m.GetVersionHistoryFunc != nil {
		return m.GetVersionHistoryFunc(ctx, decisionID)
	}
	return []*decision.DecisionAuditLog{}, nil
}

func (m *MockDecisionRepository) Count(ctx context.Context) (int64, error) {
	if m.CountFunc != nil {
		return m.CountFunc(ctx)
	}
	return 0, nil
}

// ============================================================================
// Mock DecisionAuditRepository
// ============================================================================

type MockDecisionAuditRepository struct {
	LogFunc                         func(ctx context.Context, audit *decision.DecisionAuditLog) error
	FindByDecisionIDFunc            func(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error)
	FindByUserFunc                  func(ctx context.Context, userID int) ([]*decision.DecisionAuditLog, error)
	DeleteAuditLogsByDecisionIDFunc func(ctx context.Context, decisionID int) error
}

func (m *MockDecisionAuditRepository) Log(ctx context.Context, audit *decision.DecisionAuditLog) error {
	if m.LogFunc != nil {
		return m.LogFunc(ctx, audit)
	}
	return nil
}

func (m *MockDecisionAuditRepository) FindByDecisionID(ctx context.Context, decisionID int) ([]*decision.DecisionAuditLog, error) {
	if m.FindByDecisionIDFunc != nil {
		return m.FindByDecisionIDFunc(ctx, decisionID)
	}
	return []*decision.DecisionAuditLog{}, nil
}

func (m *MockDecisionAuditRepository) FindByUser(ctx context.Context, userID int) ([]*decision.DecisionAuditLog, error) {
	if m.FindByUserFunc != nil {
		return m.FindByUserFunc(ctx, userID)
	}
	return []*decision.DecisionAuditLog{}, nil
}

func (m *MockDecisionAuditRepository) DeleteAuditLogsByDecisionID(ctx context.Context, decisionID int) error {
	if m.DeleteAuditLogsByDecisionIDFunc != nil {
		return m.DeleteAuditLogsByDecisionIDFunc(ctx, decisionID)
	}
	return nil
}

// ============================================================================
// Mock DecisionRollbackRepository
// ============================================================================

type MockDecisionRollbackRepository struct {
	SaveRollbackPointFunc               func(ctx context.Context, rollback *decision.DecisionRollbackLog) error
	GetRollbackPointsFunc               func(ctx context.Context, decisionID int) ([]*decision.DecisionRollbackLog, error)
	CanRollbackFunc                     func(ctx context.Context, decisionID int, targetHash string) (bool, error)
	GetRollbackPointFunc                func(ctx context.Context, decisionID int, hash string) (*decision.DecisionRollbackLog, error)
	DeleteRollbackLogsByDecisionIDFunc  func(ctx context.Context, decisionID int) error
}

func (m *MockDecisionRollbackRepository) SaveRollbackPoint(ctx context.Context, rollback *decision.DecisionRollbackLog) error {
	if m.SaveRollbackPointFunc != nil {
		return m.SaveRollbackPointFunc(ctx, rollback)
	}
	return nil
}

func (m *MockDecisionRollbackRepository) GetRollbackPoints(ctx context.Context, decisionID int) ([]*decision.DecisionRollbackLog, error) {
	if m.GetRollbackPointsFunc != nil {
		return m.GetRollbackPointsFunc(ctx, decisionID)
	}
	return []*decision.DecisionRollbackLog{}, nil
}

func (m *MockDecisionRollbackRepository) CanRollback(ctx context.Context, decisionID int, targetHash string) (bool, error) {
	if m.CanRollbackFunc != nil {
		return m.CanRollbackFunc(ctx, decisionID, targetHash)
	}
	return true, nil
}

func (m *MockDecisionRollbackRepository) GetRollbackPoint(ctx context.Context, decisionID int, hash string) (*decision.DecisionRollbackLog, error) {
	if m.GetRollbackPointFunc != nil {
		return m.GetRollbackPointFunc(ctx, decisionID, hash)
	}
	return nil, nil
}

func (m *MockDecisionRollbackRepository) DeleteRollbackLogsByDecisionID(ctx context.Context, decisionID int) error {
	if m.DeleteRollbackLogsByDecisionIDFunc != nil {
		return m.DeleteRollbackLogsByDecisionIDFunc(ctx, decisionID)
	}
	return nil
}

// ============================================================================
// Mock EventPublisher
// ============================================================================

type MockEventPublisher struct {
	PublishFunc      func(event decision.DomainEvent) error
	PublishBatchFunc func(events []decision.DomainEvent) error
	SubscribeFunc    func(topic string, handler func(decision.DomainEvent) error) error
}

func (m *MockEventPublisher) Publish(event decision.DomainEvent) error {
	if m.PublishFunc != nil {
		return m.PublishFunc(event)
	}
	return nil
}

func (m *MockEventPublisher) PublishBatch(events []decision.DomainEvent) error {
	if m.PublishBatchFunc != nil {
		return m.PublishBatchFunc(events)
	}
	return nil
}

func (m *MockEventPublisher) Subscribe(topic string, handler func(decision.DomainEvent) error) error {
	if m.SubscribeFunc != nil {
		return m.SubscribeFunc(topic, handler)
	}
	return nil
}

// ============================================================================
// Mock CacheManager
// ============================================================================

type MockCacheManager struct {
	SetPayloadFunc           func(decision *decision.DecisionDefinition) error
	SetCurrentReferenceFunc  func(decision *decision.DecisionDefinition) error
	GetPayloadFunc           func(decisionName string, hash string) ([]byte, error)
	GetCurrentReferenceFunc  func(decisionName string) (string, error)
	InvalidateCacheFunc      func(decisionName string) error
}

func (m *MockCacheManager) SetPayload(d *decision.DecisionDefinition) error {
	if m.SetPayloadFunc != nil {
		return m.SetPayloadFunc(d)
	}
	return nil
}

func (m *MockCacheManager) SetCurrentReference(d *decision.DecisionDefinition) error {
	if m.SetCurrentReferenceFunc != nil {
		return m.SetCurrentReferenceFunc(d)
	}
	return nil
}

func (m *MockCacheManager) GetPayload(decisionName string, hash string) ([]byte, error) {
	if m.GetPayloadFunc != nil {
		return m.GetPayloadFunc(decisionName, hash)
	}
	return nil, nil
}

func (m *MockCacheManager) GetCurrentReference(decisionName string) (string, error) {
	if m.GetCurrentReferenceFunc != nil {
		return m.GetCurrentReferenceFunc(decisionName)
	}
	return "", nil
}

func (m *MockCacheManager) InvalidateCache(decisionName string) error {
	if m.InvalidateCacheFunc != nil {
		return m.InvalidateCacheFunc(decisionName)
	}
	return nil
}

// ============================================================================
// Mock ZenEngineExecutor
// ============================================================================

type MockZenEngineExecutor struct {
	ExecuteDecisionFunc     func(ctx context.Context, payload []byte, input engine.ExecutionInput) (*engine.ExecutionOutput, error)
	ValidatePayloadFunc     func(payload []byte) error
	GetDecisionMetadataFunc func(payload []byte) (map[string]interface{}, error)
}

func (m *MockZenEngineExecutor) ExecuteDecision(ctx context.Context, payload []byte, input engine.ExecutionInput) (*engine.ExecutionOutput, error) {
	if m.ExecuteDecisionFunc != nil {
		return m.ExecuteDecisionFunc(ctx, payload, input)
	}
	return &engine.ExecutionOutput{
		Result: make(map[string]interface{}),
	}, nil
}

func (m *MockZenEngineExecutor) ValidatePayload(payload []byte) error {
	if m.ValidatePayloadFunc != nil {
		return m.ValidatePayloadFunc(payload)
	}
	return nil
}

func (m *MockZenEngineExecutor) GetDecisionMetadata(payload []byte) (map[string]interface{}, error) {
	if m.GetDecisionMetadataFunc != nil {
		return m.GetDecisionMetadataFunc(payload)
	}
	return make(map[string]interface{}), nil
}

// ============================================================================
// Mock DecisionValidator
// ============================================================================

type MockDecisionValidator struct {
	ValidateForCreateFunc   func(name, description string, payload []byte) decision.ValidationResult
	ValidatePayloadFunc     func(payload []byte) decision.ValidationResult
	ValidateForUpdateFunc   func(payload []byte) decision.ValidationResult
}

func (m *MockDecisionValidator) ValidateForCreate(name, description string, payload []byte) decision.ValidationResult {
	if m.ValidateForCreateFunc != nil {
		return m.ValidateForCreateFunc(name, description, payload)
	}
	return decision.ValidationResult{IsValid: true}
}

func (m *MockDecisionValidator) ValidatePayload(payload []byte) decision.ValidationResult {
	if m.ValidatePayloadFunc != nil {
		return m.ValidatePayloadFunc(payload)
	}
	return decision.ValidationResult{IsValid: true}
}

func (m *MockDecisionValidator) ValidateForUpdate(payload []byte) decision.ValidationResult {
	if m.ValidateForUpdateFunc != nil {
		return m.ValidateForUpdateFunc(payload)
	}
	return decision.ValidationResult{IsValid: true}
}

