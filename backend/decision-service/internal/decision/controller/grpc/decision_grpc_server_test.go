package grpc_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/structpb"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/usecase"
	grpcController "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/grpc"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
	pb "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/proto/gen/decision"
	"go.uber.org/zap"
)

// ============================================================================
// Mock Decision Application Service
// ============================================================================

type MockDecisionApplicationService struct {
	CreateDecisionFunc      func(ctx context.Context, cmd dto.CreateDecisionCommand) (*dto.DecisionResult, error)
	UpdateDecisionFunc      func(ctx context.Context, cmd dto.UpdateDecisionCommand) (*dto.DecisionResult, error)
	ValidateDecisionFunc    func(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error)
	RollbackDecisionFunc    func(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error)
	DeleteDecisionFunc      func(ctx context.Context, cmd dto.DeleteDecisionCommand) error
	GetDecisionFunc         func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error)
	GetDecisionHistoryFunc  func(ctx context.Context, query dto.GetDecisionHistoryQuery) (*dto.DecisionHistoryResult, error)
	ListDecisionsFunc       func(ctx context.Context, query dto.ListDecisionsQuery) (*dto.ListDecisionsResult, error)
	ExecuteDecisionFunc     func(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error)
	TestDecisionFunc        func(ctx context.Context, cmd dto.TestDecisionCommand) (*dto.TestDecisionResult, error)
	PublishDecisionFunc     func(ctx context.Context, cmd dto.PublishDecisionCommand) (*dto.DecisionResult, error)
	DeactivateDecisionFunc  func(ctx context.Context, cmd dto.DeactivateDecisionCommand) (*dto.DecisionResult, error)
	CloneDecisionFunc       func(ctx context.Context, cmd dto.CloneDecisionCommand) (*dto.DecisionResult, error)
	GetRuleSnapshotFunc     func(ctx context.Context) (*dto.RuleSnapshotResult, error)
	RenameDecisionFunc            func(ctx context.Context, cmd dto.RenameDecisionCommand) (*dto.DecisionResult, error)
	ExecuteActiveDecisionsFunc func(ctx context.Context, cmd dto.ExecuteActiveDecisionsCommand) (*dto.ExecuteActiveDecisionsResult, error)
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

func (m *MockDecisionApplicationService) ValidateDecision(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
	if m.ValidateDecisionFunc != nil {
		return m.ValidateDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) RollbackDecision(ctx context.Context, cmd dto.RollbackDecisionCommand) (*dto.RollbackResult, error) {
	if m.RollbackDecisionFunc != nil {
		return m.RollbackDecisionFunc(ctx, cmd)
	}
	return nil, nil
}

func (m *MockDecisionApplicationService) DeleteDecision(ctx context.Context, cmd dto.DeleteDecisionCommand) error {
	if m.DeleteDecisionFunc != nil {
		return m.DeleteDecisionFunc(ctx, cmd)
	}
	return nil
}

func (m *MockDecisionApplicationService) GetDecision(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
	if m.GetDecisionFunc != nil {
		return m.GetDecisionFunc(ctx, query)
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

func (m *MockDecisionApplicationService) GetRuleSnapshot(ctx context.Context) (*dto.RuleSnapshotResult, error) {
	if m.GetRuleSnapshotFunc != nil {
		return m.GetRuleSnapshotFunc(ctx)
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

// ============================================================================
// Test Cases
// ============================================================================

func TestDecisionGrpcServer_ExecuteDecision_Success(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		ExecuteDecisionFunc: func(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error) {
			if cmd.DecisionID != 1 {
				t.Errorf("expected decision_id=1, got %d", cmd.DecisionID)
			}
			return &dto.ExecuteDecisionResult{
				DecisionID: 1,
				Output: map[string]interface{}{
					"result": "success",
					"value":  42,
				},
				ExecutedAt: int64(0),
			}, nil
		},
	}

	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	inputStruct, _ := structpb.NewStruct(map[string]interface{}{
		"input_value": 10,
	})

	req := &pb.ExecuteDecisionRequest{
		DecisionId: 1,
		Input:      inputStruct,
	}

	// Act
	resp, err := server.ExecuteDecision(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if !resp.Success {
		t.Error("expected success=true")
	}

	if resp.Result == nil {
		t.Fatal("expected result to be non-nil")
	}

	resultMap := resp.Result.AsMap()
	if resultMap["result"] != "success" {
		t.Errorf("expected result.result='success', got %v", resultMap["result"])
	}
}

func TestDecisionGrpcServer_ExecuteDecision_InvalidDecisionID(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{}
	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	inputStruct, _ := structpb.NewStruct(map[string]interface{}{
		"test": "value",
	})

	req := &pb.ExecuteDecisionRequest{
		DecisionId: 0, // Invalid
		Input:      inputStruct,
	}

	// Act
	_, err := server.ExecuteDecision(context.Background(), req)

	// Assert
	if err == nil {
		t.Fatal("expected error for invalid decision_id")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Code() != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument code, got %v", st.Code())
	}
}

func TestDecisionGrpcServer_ExecuteDecision_MissingInput(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{}
	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	req := &pb.ExecuteDecisionRequest{
		DecisionId: 1,
		Input:      nil, // Missing
	}

	// Act
	_, err := server.ExecuteDecision(context.Background(), req)

	// Assert
	if err == nil {
		t.Fatal("expected error for missing input")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Code() != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument code, got %v", st.Code())
	}
}

func TestDecisionGrpcServer_ExecuteDecision_DecisionNotFound(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		ExecuteDecisionFunc: func(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error) {
			return nil, &usecase.UseCaseError{
				Code:    usecase.ErrCodeNotFound,
				Message: "decision not found",
			}
		},
	}

	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	inputStruct, _ := structpb.NewStruct(map[string]interface{}{
		"test": "value",
	})

	req := &pb.ExecuteDecisionRequest{
		DecisionId: 999,
		Input:      inputStruct,
	}

	// Act
	_, err := server.ExecuteDecision(context.Background(), req)

	// Assert
	if err == nil {
		t.Fatal("expected error for not found")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Code() != codes.NotFound {
		t.Errorf("expected NotFound code, got %v", st.Code())
	}
}

func TestDecisionGrpcServer_ValidateDecision_Success(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		ValidateDecisionFunc: func(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
			return &dto.ValidationResult{
				IsValid: true,
				Errors:  []dto.ValidationErrorDetail{},
				Hash:    "abc123",
				Size:    100,
			}, nil
		},
	}

	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	req := &pb.ValidateDecisionRequest{
		Payload: []byte(`{"test": "payload"}`),
	}

	// Act
	resp, err := server.ValidateDecision(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if !resp.IsValid {
		t.Error("expected is_valid=true")
	}

	if resp.Hash != "abc123" {
		t.Errorf("expected hash='abc123', got %s", resp.Hash)
	}

	if resp.Size != 100 {
		t.Errorf("expected size=100, got %d", resp.Size)
	}
}

func TestDecisionGrpcServer_ValidateDecision_Invalid(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		ValidateDecisionFunc: func(ctx context.Context, cmd dto.ValidateDecisionCommand) (*dto.ValidationResult, error) {
			return &dto.ValidationResult{
				IsValid: false,
				Errors: []dto.ValidationErrorDetail{
					{Field: "payload", Message: "invalid format"},
				},
				Hash: "",
				Size: 0,
			}, nil
		},
	}

	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	req := &pb.ValidateDecisionRequest{
		Payload: []byte(`invalid`),
	}

	// Act
	resp, err := server.ValidateDecision(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if resp.IsValid {
		t.Error("expected is_valid=false")
	}

	if len(resp.Errors) != 1 {
		t.Errorf("expected 1 error, got %d", len(resp.Errors))
	}

	if resp.Errors[0].Field != "payload" {
		t.Errorf("expected error field='payload', got %s", resp.Errors[0].Field)
	}
}

func TestDecisionGrpcServer_GetDecision_Success(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		GetDecisionFunc: func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
			return &dto.DecisionWithPayloadResult{
				DecisionResult: dto.DecisionResult{
					ID:          1,
					Name:        "test-decision",
					Description: "Test description",
					PayloadHash: "hash123",
					Status:      decision.Active,
					CreatedBy:   "admin",
					CreatedAt:   time.Now(),
				},
				Payload: []byte(`{"test": "payload"}`),
			}, nil
		},
	}

	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	req := &pb.GetDecisionRequest{
		Id: 1,
	}

	// Act
	resp, err := server.GetDecision(context.Background(), req)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if resp.Id != 1 {
		t.Errorf("expected id=1, got %d", resp.Id)
	}

	if resp.Name != "test-decision" {
		t.Errorf("expected name='test-decision', got %s", resp.Name)
	}

	if resp.Status != "active" {
		t.Errorf("expected status='active', got %s", resp.Status)
	}
}

func TestDecisionGrpcServer_GetDecision_NotFound(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		GetDecisionFunc: func(ctx context.Context, query dto.GetDecisionQuery) (*dto.DecisionWithPayloadResult, error) {
			return nil, &usecase.UseCaseError{
				Code:    usecase.ErrCodeNotFound,
				Message: "decision not found",
			}
		},
	}

	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	req := &pb.GetDecisionRequest{
		Id: 999,
	}

	// Act
	_, err := server.GetDecision(context.Background(), req)

	// Assert
	if err == nil {
		t.Fatal("expected error for not found")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Code() != codes.NotFound {
		t.Errorf("expected NotFound code, got %v", st.Code())
	}
}

func TestDecisionGrpcServer_GetDecision_InvalidID(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{}
	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	req := &pb.GetDecisionRequest{
		Id: -1, // Invalid
	}

	// Act
	_, err := server.GetDecision(context.Background(), req)

	// Assert
	if err == nil {
		t.Fatal("expected error for invalid id")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Code() != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument code, got %v", st.Code())
	}
}

func TestDecisionGrpcServer_ExecuteDecision_InternalError(t *testing.T) {
	// Arrange
	mockService := &MockDecisionApplicationService{
		ExecuteDecisionFunc: func(ctx context.Context, cmd dto.ExecuteDecisionCommand) (*dto.ExecuteDecisionResult, error) {
			return nil, errors.New("unexpected internal error")
		},
	}

	logger := zap.NewNop()
	server := grpcController.NewDecisionGrpcServer(mockService, logger)

	inputStruct, _ := structpb.NewStruct(map[string]interface{}{
		"test": "value",
	})

	req := &pb.ExecuteDecisionRequest{
		DecisionId: 1,
		Input:      inputStruct,
	}

	// Act
	_, err := server.ExecuteDecision(context.Background(), req)

	// Assert
	if err == nil {
		t.Fatal("expected error")
	}

	st, ok := status.FromError(err)
	if !ok {
		t.Fatal("expected gRPC status error")
	}

	if st.Code() != codes.Internal {
		t.Errorf("expected Internal code, got %v", st.Code())
	}
}
