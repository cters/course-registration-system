package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/testutil"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/usecase"
	httpHandler "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/http"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/pkg/response"
)

// ============================================================================
// Test Helpers
// ============================================================================

// MockDecisionApplicationService mocks the DecisionApplicationService interface
type MockDecisionApplicationService struct {
	CreateDecisionFunc         func(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error)
	UpdateDecisionFunc         func(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error)
	GetDecisionFunc            func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error)
	ValidateDecisionFunc       func(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error)
	DeleteDecisionFunc         func(ctx context.Context, cmd dto.DeleteDecisionCommand) error
	RollbackDecisionFunc       func(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error)
	GetDecisionHistoryFunc     func(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error)
	ListDecisionsFunc          func(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error)
	ExecuteDecisionFunc        func(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error)
	ExecuteActiveDecisionsFunc func(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error)
	TestDecisionFunc           func(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error)
	PublishDecisionFunc        func(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error)
	DeactivateDecisionFunc     func(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error)
	CloneDecisionFunc          func(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error)
	RenameDecisionFunc         func(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error)
	GetRuleSnapshotFunc        func(ctx context.Context) (*dto.RuleSnapshotResult, error)
	PatchGraphFunc             func(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error)
}

func (m *MockDecisionApplicationService) CreateDecision(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error) {
	if m.CreateDecisionFunc != nil {
		return m.CreateDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) UpdateDecision(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error) {
	if m.UpdateDecisionFunc != nil {
		return m.UpdateDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) GetDecision(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
	if m.GetDecisionFunc != nil {
		return m.GetDecisionFunc(ctx, query)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) ValidateDecision(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
	if m.ValidateDecisionFunc != nil {
		return m.ValidateDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) DeleteDecision(ctx context.Context, cmd dto.DeleteDecisionCommand) error {
	if m.DeleteDecisionFunc != nil {
		return m.DeleteDecisionFunc(ctx, cmd)
	}
	return nil
}

func (m *MockDecisionApplicationService) RollbackDecision(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error) {
	if m.RollbackDecisionFunc != nil {
		return m.RollbackDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) GetDecisionHistory(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error) {
	if m.GetDecisionHistoryFunc != nil {
		return m.GetDecisionHistoryFunc(ctx, query)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) ListDecisions(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error) {
	if m.ListDecisionsFunc != nil {
		return m.ListDecisionsFunc(ctx, query)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) ExecuteDecision(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error) {
	if m.ExecuteDecisionFunc != nil {
		return m.ExecuteDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) GetRuleSnapshot(ctx context.Context) (*dto.RuleSnapshotResult, error) {
	if m.GetRuleSnapshotFunc != nil {
		return m.GetRuleSnapshotFunc(ctx)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) TestDecision(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error) {
	if m.TestDecisionFunc != nil {
		return m.TestDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) PublishDecision(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error) {
	if m.PublishDecisionFunc != nil {
		return m.PublishDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) DeactivateDecision(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error) {
	if m.DeactivateDecisionFunc != nil {
		return m.DeactivateDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) CloneDecision(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error) {
	if m.CloneDecisionFunc != nil {
		return m.CloneDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) RenameDecision(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error) {
	if m.RenameDecisionFunc != nil {
		return m.RenameDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) ExecuteActiveDecisions(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error) {
	if m.ExecuteActiveDecisionsFunc != nil {
		return m.ExecuteActiveDecisionsFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) PatchGraph(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error) {
	if m.PatchGraphFunc != nil {
		return m.PatchGraphFunc(ctx, cmd)
	}
	return nil, nil
}

// setupTestRouter creates a test Gin router with the handler
func setupTestRouter(handler *httpHandler.DecisionHandler) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	rg := router.Group("")
	httpHandler.RegisterDecisionRoutes(rg, handler)
	return router
}

// assertHTTPStatus fails if response status doesn't match expected
func assertHTTPStatus(t *testing.T, expected, actual int) {
	t.Helper()
	if expected != actual {
		t.Fatalf("expected status %d, got %d", expected, actual)
	}
}

// ============================================================================
// CreateDecision Handler Tests
// ============================================================================

func TestDecisionHandler_CreateDecision_WhenValid_ShouldReturn201(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		CreateDecisionFunc: func(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error) {
			return &dto.DecisionResult{
				ID:          1,
				Name:        "test-decision",
				Description: "Test decision",
				CreatedBy:   "admin",
			}, nil
		},
		GetDecisionFunc: func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
			return &dto.DecisionWithPayloadResult{
				DecisionResult: dto.DecisionResult{
					ID:          1,
					Name:        "test-decision",
					Description: "Test decision",
					CreatedBy:   "admin",
				},
				Payload: testutil.ValidDecisionPayload(),
			}, nil
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := map[string]interface{}{
		"name":        "test-decision",
		"description": "Test decision",
		"payload":     testutil.ValidDecisionPayload(),
		"created_by":  "admin",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/decisions", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusCreated, w.Code)

	var resp response.StatusResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Status != http.StatusCreated {
		t.Errorf("expected status %d in response body, got %d", http.StatusCreated, resp.Status)
	}
}

func TestDecisionHandler_CreateDecision_WhenInvalidJSON_ShouldReturn400(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{}
	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodPost, "/decisions", bytes.NewBufferString("invalid json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusBadRequest, w.Code)
}

func TestDecisionHandler_CreateDecision_WhenServiceReturnsValidationError_ShouldReturn400(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		CreateDecisionFunc: func(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error) {
			return nil, usecase.NewValidationError(decision.ValidationResult{
				IsValid: false,
				Errors: []decision.ValidationError{
					{Field: "payload", Message: "payload cannot be empty"},
				},
			})
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := map[string]interface{}{
		"name":        "test-decision",
		"description": "Test",
		"payload":     []byte{},
		"created_by":  "admin",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/decisions", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusBadRequest, w.Code)
}

func TestDecisionHandler_CreateDecision_WhenServiceReturnsAlreadyExistsError_ShouldReturn409(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		CreateDecisionFunc: func(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error) {
			return nil, usecase.NewAlreadyExistsError("test-decision")
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := map[string]interface{}{
		"name":        "test-decision",
		"description": "Test",
		"payload":     testutil.ValidDecisionPayload(),
		"created_by":  "admin",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/decisions", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusConflict, w.Code)
}

func TestDecisionHandler_CreateDecision_WhenServiceReturnsInternalError_ShouldReturn500(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		CreateDecisionFunc: func(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error) {
			return nil, usecase.NewInternalError("database error", errors.New("connection failed"))
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := map[string]interface{}{
		"name":        "test-decision",
		"description": "Test",
		"payload":     testutil.ValidDecisionPayload(),
		"created_by":  "admin",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/decisions", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusInternalServerError, w.Code)
}

// ============================================================================
// GetDecision Handler Tests
// ============================================================================

func TestDecisionHandler_GetDecision_WhenExists_ShouldReturn200(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		GetDecisionFunc: func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
			return &dto.DecisionWithPayloadResult{
				DecisionResult: dto.DecisionResult{
					ID:          1,
					Name:        "test-decision",
					Description: "Test decision",
				},
				Payload: testutil.ValidDecisionPayload(),
			}, nil
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/decisions/1", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusOK, w.Code)

	var resp response.StatusResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Status != http.StatusOK {
		t.Errorf("expected status %d in response body, got %d", http.StatusOK, resp.Status)
	}
}

func TestDecisionHandler_GetDecision_WhenNotFound_ShouldReturn404(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		GetDecisionFunc: func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
			return nil, usecase.NewNotFoundError("test-decision")
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/decisions/999", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusNotFound, w.Code)
}

func TestDecisionHandler_GetDecision_WhenInvalidID_ShouldReturn400(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{}
	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodGet, "/decisions/invalid", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusBadRequest, w.Code)
}

// ============================================================================
// UpdateDecision Handler Tests
// ============================================================================

func TestDecisionHandler_UpdateDecision_WhenValid_ShouldReturn200(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		UpdateDecisionFunc: func(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error) {
			return &dto.DecisionResult{
				ID:          1,
				Name:        "test-decision",
				Description: "Updated description",
			}, nil
		},
		GetDecisionFunc: func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
			return &dto.DecisionWithPayloadResult{
				DecisionResult: dto.DecisionResult{
					ID:          1,
					Name:        "test-decision",
					Description: "Updated description",
				},
				Payload: testutil.ValidDecisionPayload(),
			}, nil
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	newDesc := "Updated description"
	reqBody := map[string]interface{}{
		"name":        "test-decision",
		"description": &newDesc,
		"payload":     testutil.ValidDecisionPayload(),
		"updated_by":  "admin",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPut, "/decisions/1", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusOK, w.Code)
}

func TestDecisionHandler_UpdateDecision_WhenNotFound_ShouldReturn404(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		UpdateDecisionFunc: func(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error) {
			return nil, usecase.NewNotFoundError("test-decision")
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := map[string]interface{}{
		"name":       "test-decision",
		"payload":    testutil.ValidDecisionPayload(),
		"updated_by": "admin",
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPut, "/decisions/999", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusNotFound, w.Code)
}

// ============================================================================
// DeleteDecision Handler Tests
// ============================================================================

func TestDecisionHandler_DeleteDecision_WhenExists_ShouldReturn204(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		DeleteDecisionFunc: func(ctx context.Context, cmd dto.DeleteDecisionCommand) error {
			return nil
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodDelete, "/decisions/1", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusNoContent, w.Code)
}

func TestDecisionHandler_DeleteDecision_WhenNotFound_ShouldReturn404(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		DeleteDecisionFunc: func(ctx context.Context, cmd dto.DeleteDecisionCommand) error {
			return usecase.NewNotFoundError("test-decision")
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	req := httptest.NewRequest(http.MethodDelete, "/decisions/999", nil)
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusNotFound, w.Code)
}

// ============================================================================
// ValidateDecision Handler Tests
// ============================================================================

func TestDecisionHandler_ValidateDecision_WhenValid_ShouldReturn200(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		ValidateDecisionFunc: func(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
			return &dto.ValidationResult{
				IsValid: true,
				Hash:    "abc123",
				Size:    100,
				Errors:  []dto.ValidationErrorDetail{},
			}, nil
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := map[string]interface{}{
		"payload": testutil.ValidDecisionPayload(),
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/decisions/validate", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusOK, w.Code)

	var resp response.StatusResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	if resp.Status != http.StatusOK {
		t.Errorf("expected status %d in response body, got %d", http.StatusOK, resp.Status)
	}
}

func TestDecisionHandler_ValidateDecision_WhenInvalid_ShouldReturn200WithErrors(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		ValidateDecisionFunc: func(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
			return &dto.ValidationResult{
				IsValid: false,
				Errors: []dto.ValidationErrorDetail{
					{Field: "payload", Message: "payload cannot be empty"},
				},
			}, nil
		},
	}

	handler := httpHandler.NewDecisionHandler(mockService)
	router := setupTestRouter(handler)

	reqBody := map[string]interface{}{
		"payload": []byte{},
	}
	bodyBytes, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/decisions/validate", bytes.NewBuffer(bodyBytes))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	// Act
	router.ServeHTTP(w, req)

	// Assert
	assertHTTPStatus(t, http.StatusOK, w.Code)

	var resp response.StatusResponse
	json.Unmarshal(w.Body.Bytes(), &resp)

	// The validation endpoint should return 200 even when validation fails
	// The actual validation result is in the data field
	if resp.Status != http.StatusOK {
		t.Errorf("expected status %d in response, got %d", http.StatusOK, resp.Status)
	}
}
