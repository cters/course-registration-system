package service_test

import (
	"context"
	"errors"
	"testing"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/mocks"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/testutil"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/usecase"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	setting "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg"
	"go.uber.org/zap"
)

// ============================================================================
// Test Helpers
// ============================================================================

// setupService creates a test instance of the DecisionApplicationService with mocks
func setupService(
	unitOfWork port.UnitOfWork,
	validator decision.DecisionValidator,
	eventPublisher port.EventPublisher,
	cacheManager port.CacheManager,
) *service.DecisionApplicationService {
	logger, _ := zap.NewDevelopment()
	config := setting.Config{} // Use default config for tests
	mockZenExecutor := &mocks.MockZenEngineExecutor{} // Add mock executor

	return service.NewDecisionApplicationService(
		unitOfWork,
		validator,
		eventPublisher,
		cacheManager,
		mockZenExecutor,
		config,
		logger,
	)
}

// assertNoError fails the test if err is not nil
func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
}

// assertError fails the test if err is nil
func assertError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

// assertEqual fails if expected != actual
func assertEqual(t *testing.T, expected, actual interface{}) {
	t.Helper()
	if expected != actual {
		t.Fatalf("expected %v, got %v", expected, actual)
	}
}

// assertNotNil fails if value is nil
func assertNotNil(t *testing.T, value interface{}) {
	t.Helper()
	if value == nil {
		t.Fatal("expected non-nil value")
	}
}

// ============================================================================
// CreateDecision Tests
// ============================================================================

func TestDecisionService_CreateDecision_WhenValid_ShouldCreateSuccessfully(t *testing.T) {
	// Arrange
	var savedDecision *decision.DecisionDefinition
	var auditLogged bool
	var eventsPublished []decision.DomainEvent

	decisionRepo := &mocks.MockDecisionRepository{
		ExistsByNameFunc: func(ctx context.Context, name string) (bool, error) {
			return false, nil
		},
		SaveFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			savedDecision = d
			d.SetID(42) // Simulate DB auto-increment
			return nil
		},
	}

	auditRepo := &mocks.MockDecisionAuditRepository{
		LogFunc: func(ctx context.Context, audit *decision.DecisionAuditLog) error {
			auditLogged = true
			assertEqual(t, "CREATE", audit.Action)
			assertEqual(t, "test-decision", audit.DecisionName)
			assertEqual(t, "admin", audit.Actor)
			return nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return auditRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	eventPublisher := &mocks.MockEventPublisher{
		PublishBatchFunc: func(events []decision.DomainEvent) error {
			eventsPublished = events
			return nil
		},
	}

	cacheManager := &mocks.MockCacheManager{}
	validator := decision.DecisionValidator{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.CreateDecisionCommand{
		Name:        "test-decision",
		Description: "A test decision",
		Payload:     testutil.ValidDecisionPayload(),
		CreatedBy:   "admin",
	}

	// Act
	result, err := svc.CreateDecision(context.Background(), cmd)

	// Assert
	assertNoError(t, err)
	assertNotNil(t, result)
	assertEqual(t, "test-decision", result.Name)
	assertEqual(t, "A test decision", result.Description)
	assertEqual(t, "admin", result.CreatedBy)
	assertEqual(t, 42, result.ID)

	if savedDecision == nil {
		t.Fatal("expected decision to be saved")
	}
	if !auditLogged {
		t.Error("expected audit log to be created")
	}
	if len(eventsPublished) == 0 {
		t.Error("expected domain events to be published")
	}
}

func TestDecisionService_CreateDecision_WhenPayloadEmpty_ShouldReturnValidationError(t *testing.T) {
	// Arrange
	unitOfWork := &mocks.MockUnitOfWork{}
	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.CreateDecisionCommand{
		Name:        "test-decision",
		Description: "Test",
		Payload:     []byte{}, // Invalid: empty payload
		CreatedBy:   "admin",
	}

	// Act
	result, err := svc.CreateDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result on validation error")
	}

	if !usecase.IsValidationError(err) {
		t.Errorf("expected ValidationError, got %T: %v", err, err)
	}
}

func TestDecisionService_CreateDecision_WhenAlreadyExists_ShouldReturnConflictError(t *testing.T) {
	// Arrange
	decisionRepo := &mocks.MockDecisionRepository{
		ExistsByNameFunc: func(ctx context.Context, name string) (bool, error) {
			return true, nil // Decision already exists
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.CreateDecisionCommand{
		Name:        "existing-decision",
		Description: "Test",
		Payload:     testutil.ValidDecisionPayload(),
		CreatedBy:   "admin",
	}

	// Act
	result, err := svc.CreateDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result when decision already exists")
	}

	if !usecase.IsAlreadyExistsError(err) {
		t.Errorf("expected AlreadyExistsError, got %T: %v", err, err)
	}
}

func TestDecisionService_CreateDecision_WhenTransactionFails_ShouldReturnError(t *testing.T) {
	// Arrange
	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return nil, errors.New("connection failed")
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.CreateDecisionCommand{
		Name:        "test-decision",
		Description: "Test",
		Payload:     testutil.ValidDecisionPayload(),
		CreatedBy:   "admin",
	}

	// Act
	result, err := svc.CreateDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result on transaction error")
	}
}

func TestDecisionService_CreateDecision_WhenSaveFails_ShouldReturnError(t *testing.T) {
	// Arrange
	decisionRepo := &mocks.MockDecisionRepository{
		ExistsByNameFunc: func(ctx context.Context, name string) (bool, error) {
			return false, nil
		},
		SaveFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			return errors.New("database error")
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return &mocks.MockDecisionAuditRepository{}
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.CreateDecisionCommand{
		Name:        "test-decision",
		Description: "Test",
		Payload:     testutil.ValidDecisionPayload(),
		CreatedBy:   "admin",
	}

	// Act
	result, err := svc.CreateDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result on save error")
	}
}

// ============================================================================
// UpdateDecision Tests
// ============================================================================

func TestDecisionService_UpdateDecision_WhenValid_ShouldUpdateSuccessfully(t *testing.T) {
	// Arrange
	existingDecision := testutil.NewDecisionBuilder().
		WithID(1).
		WithName("test-decision").
		WithCreatedBy("admin").
		Build()

	var updatedDecision *decision.DecisionDefinition
	newDescription := "Updated description"

	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		UpdateFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			updatedDecision = d
			return nil
		},
	}

	auditRepo := &mocks.MockDecisionAuditRepository{
		LogFunc: func(ctx context.Context, audit *decision.DecisionAuditLog) error {
			assertEqual(t, "UPDATE", audit.Action)
			return nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return auditRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.UpdateDecisionCommand{
		ID:          1,
		Description: &newDescription,
		Payload:     testutil.ComplexDecisionPayload(),
		UpdatedBy:   "admin",
	}

	// Act
	result, err := svc.UpdateDecision(context.Background(), cmd)

	// Assert
	assertNoError(t, err)
	assertNotNil(t, result)
	assertEqual(t, "test-decision", result.Name)
	assertEqual(t, newDescription, result.Description)

	if updatedDecision == nil {
		t.Fatal("expected decision to be updated")
	}
}

func TestDecisionService_UpdateDecision_WhenNotFound_ShouldReturnNotFoundError(t *testing.T) {
	// Arrange
	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return nil, nil // Not found
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.UpdateDecisionCommand{
		ID:        999,
		Payload:   testutil.ValidDecisionPayload(),
		UpdatedBy: "admin",
	}

	// Act
	result, err := svc.UpdateDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result when decision not found")
	}

	if !usecase.IsNotFoundError(err) {
		t.Errorf("expected NotFoundError, got %T: %v", err, err)
	}
}

func TestDecisionService_UpdateDecision_WhenPayloadInvalid_ShouldReturnValidationError(t *testing.T) {
	// Arrange
	existingDecision := testutil.NewDecisionBuilder().
		WithID(1).
		Build()

	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.UpdateDecisionCommand{
		ID:        1,
		Payload:   []byte{}, // Invalid: empty payload
		UpdatedBy: "admin",
	}

	// Act
	result, err := svc.UpdateDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result on validation error")
	}

	if !usecase.IsValidationError(err) {
		t.Errorf("expected ValidationError, got %T: %v", err, err)
	}
}

// ============================================================================
// ValidateDecision Tests
// ============================================================================

func TestDecisionService_ValidateDecision_WhenValidPayload_ShouldReturnValid(t *testing.T) {
	// Arrange
	validator := decision.DecisionValidator{}
	unitOfWork := &mocks.MockUnitOfWork{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.ValidateDecisionCommand{
		Payload: testutil.ValidDecisionPayload(),
	}

	// Act
	result, err := svc.ValidateDecision(context.Background(), cmd)

	// Assert
	assertNoError(t, err)
	assertNotNil(t, result)

	if !result.IsValid {
		t.Error("expected valid result")
	}
	if result.Hash == "" {
		t.Error("expected hash to be computed")
	}
	if result.Size == 0 {
		t.Error("expected size to be computed")
	}
}

func TestDecisionService_ValidateDecision_WhenInvalidPayload_ShouldReturnInvalid(t *testing.T) {
	// Arrange
	validator := decision.DecisionValidator{}
	unitOfWork := &mocks.MockUnitOfWork{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.ValidateDecisionCommand{
		Payload: testutil.InvalidDecisionPayload(),
	}

	// Act
	result, err := svc.ValidateDecision(context.Background(), cmd)

	// Assert
	assertNoError(t, err) // Validation itself doesn't error, returns result
	assertNotNil(t, result)

	if result.IsValid {
		t.Error("expected invalid result")
	}
	if len(result.Errors) == 0 {
		t.Error("expected validation errors")
	}
}

// ============================================================================
// DeleteDecision Tests
// ============================================================================

func TestDecisionService_DeleteDecision_WhenValid_ShouldDeleteSuccessfully(t *testing.T) {
	// Arrange
	existingDecision := testutil.NewDecisionBuilder().
		WithID(1).
		WithName("to-delete").
		Build()

	var deleted bool

	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		DeleteFunc: func(ctx context.Context, id int, deletedBy string) error {
			deleted = true
			assertEqual(t, 1, id)
			assertEqual(t, "admin", deletedBy)
			return nil
		},
	}

	auditRepo := &mocks.MockDecisionAuditRepository{
		LogFunc: func(ctx context.Context, audit *decision.DecisionAuditLog) error {
			assertEqual(t, "DELETE", audit.Action)
			return nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return auditRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.DeleteDecisionCommand{
		ID:        1,
		DeletedBy: "admin",
	}

	// Act
	err := svc.DeleteDecision(context.Background(), cmd)

	// Assert
	assertNoError(t, err)
	if !deleted {
		t.Error("expected decision to be deleted")
	}
}

func TestDecisionService_DeleteDecision_WhenNotFound_ShouldReturnNotFoundError(t *testing.T) {
	// Arrange
	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return nil, nil // Not found
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.DeleteDecisionCommand{
		ID:        999,
		DeletedBy: "admin",
	}

	// Act
	err := svc.DeleteDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)

	if !usecase.IsNotFoundError(err) {
		t.Errorf("expected NotFoundError, got %T: %v", err, err)
	}
}

// ============================================================================
// GetDecision Tests
// ============================================================================

func TestDecisionService_GetDecision_WhenExists_ShouldReturnDecision(t *testing.T) {
	// Arrange
	existingDecision := testutil.NewDecisionBuilder().
		WithID(1).
		WithName("get-test").
		Build()

	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			if id == 1 {
				return existingDecision, nil
			}
			return nil, nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	query := dto.GetDecisionQuery{
		ID: 1,
	}

	// Act
	result, err := svc.GetDecision(context.Background(), query)

	// Assert
	assertNoError(t, err)
	assertNotNil(t, result)
	assertEqual(t, "get-test", result.Name)
	assertNotNil(t, result.Payload)
}

func TestDecisionService_GetDecision_WhenNotFound_ShouldReturnNotFoundError(t *testing.T) {
	// Arrange
	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return nil, nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	query := dto.GetDecisionQuery{
		ID: 999,
	}

	// Act
	result, err := svc.GetDecision(context.Background(), query)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result when decision not found")
	}

	if !usecase.IsNotFoundError(err) {
		t.Errorf("expected NotFoundError, got %T: %v", err, err)
	}
}

// ============================================================================
// RollbackDecision Tests
// ============================================================================

func TestDecisionService_RollbackDecision_WhenValid_ShouldRollbackSuccessfully(t *testing.T) {
	// Arrange
	existingDecision := testutil.NewDecisionBuilder().
		WithID(1).
		WithPayload(testutil.ComplexDecisionPayload()).
		Build()

	targetHash := testutil.GetDecisionHash(testutil.ValidDecisionPayload())

	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return existingDecision, nil
		},
		UpdateFunc: func(ctx context.Context, d *decision.DecisionDefinition) error {
			return nil
		},
	}

	auditRepo := &mocks.MockDecisionAuditRepository{
		LogFunc: func(ctx context.Context, audit *decision.DecisionAuditLog) error {
			assertEqual(t, "ROLLBACK", audit.Action)
			return nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
		AuditRepositoryFunc: func() decision.DecisionAuditRepository {
			return auditRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.RollbackDecisionCommand{
		ID:           1,
		TargetHash:   targetHash,
		Reason:       "Reverting to stable version",
		RolledBackBy: "admin",
	}

	// Act
	result, err := svc.RollbackDecision(context.Background(), cmd)

	// Assert
	assertNoError(t, err)
	assertNotNil(t, result)
	if !result.Success {
		t.Error("expected successful rollback")
	}
}

func TestDecisionService_RollbackDecision_WhenNotFound_ShouldReturnNotFoundError(t *testing.T) {
	// Arrange
	decisionRepo := &mocks.MockDecisionRepository{
		FindByIDFunc: func(ctx context.Context, id int) (*decision.DecisionDefinition, error) {
			return nil, nil
		},
	}

	tx := &mocks.MockTransaction{
		DecisionRepositoryFunc: func() decision.DecisionRepository {
			return decisionRepo
		},
	}

	unitOfWork := &mocks.MockUnitOfWork{
		BeginFunc: func(ctx context.Context) (port.Transaction, error) {
			return tx, nil
		},
	}

	validator := decision.DecisionValidator{}
	eventPublisher := &mocks.MockEventPublisher{}
	cacheManager := &mocks.MockCacheManager{}

	svc := setupService(unitOfWork, validator, eventPublisher, cacheManager)

	cmd := dto.RollbackDecisionCommand{
		ID:           999,
		TargetHash:   "abc123",
		Reason:       "Test",
		RolledBackBy: "admin",
	}

	// Act
	result, err := svc.RollbackDecision(context.Background(), cmd)

	// Assert
	assertError(t, err)
	if result != nil {
		t.Error("expected nil result when decision not found")
	}

	if !usecase.IsNotFoundError(err) {
		t.Errorf("expected NotFoundError, got %T: %v", err, err)
	}
}
