package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/service"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/usecase"
	pb "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/proto"
	"go.uber.org/zap"
)

// ============================================================================
// gRPC Server - Inbound Adapter (Transport Layer)
// ============================================================================

// DecisionGrpcServer implements the gRPC DecisionService interface
// This is a thin adapter that delegates to application layer ports
type DecisionGrpcServer struct {
	pb.UnimplementedDecisionServiceServer
	service service.DecisionService
	logger  *zap.Logger
}

// NewDecisionGrpcServer creates a new gRPC server instance
func NewDecisionGrpcServer(service service.DecisionService, logger *zap.Logger) *DecisionGrpcServer {
	return &DecisionGrpcServer{
		service: service,
		logger:  logger,
	}
}

// ExecuteDecision handles the gRPC ExecuteDecision request
// Thin adapter - maps gRPC request to application command, delegates to service
func (s *DecisionGrpcServer) ExecuteDecision(ctx context.Context, req *pb.ExecuteDecisionRequest) (*pb.ExecuteDecisionResponse, error) {
	s.logger.Info("gRPC ExecuteDecision called", zap.Int32("decision_id", req.DecisionId))

	// Validate request
	if req.DecisionId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "decision_id must be positive")
	}

	if req.Input == nil {
		return nil, status.Error(codes.InvalidArgument, "input is required")
	}

	// Map gRPC request to application command
	cmd, err := ToExecuteDecisionCommand(req)
	if err != nil {
		s.logger.Error("Failed to map request to command", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, "invalid input format")
	}

	// Delegate to application service
	result, err := s.service.ExecuteDecision(ctx, cmd)
	if err != nil {
		s.logger.Warn("Decision execution failed",
			zap.Int32("decision_id", req.DecisionId),
			zap.Error(err),
		)
		return nil, mapApplicationErrorToGrpcStatus(err)
	}

	// Map application result to gRPC response
	response, err := ToExecuteDecisionResponse(result)
	if err != nil {
		s.logger.Error("Failed to map result to response", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to format response")
	}

	s.logger.Info("gRPC ExecuteDecision completed successfully", zap.Int32("decision_id", req.DecisionId))
	return response, nil
}

// ValidateDecision handles the gRPC ValidateDecision request
func (s *DecisionGrpcServer) ValidateDecision(ctx context.Context, req *pb.ValidateDecisionRequest) (*pb.ValidateDecisionResponse, error) {
	s.logger.Info("gRPC ValidateDecision called")

	// Validate request
	if len(req.Payload) == 0 {
		return nil, status.Error(codes.InvalidArgument, "payload is required")
	}

	// Map gRPC request to application command
	cmd := ToValidateDecisionCommand(req)

	// Delegate to application service
	result, err := s.service.ValidateDecision(ctx, cmd)
	if err != nil {
		s.logger.Warn("Decision validation failed", zap.Error(err))
		return nil, mapApplicationErrorToGrpcStatus(err)
	}

	// Map application result to gRPC response
	response := ToValidateDecisionResponse(result)

	s.logger.Info("gRPC ValidateDecision completed", zap.Bool("is_valid", result.IsValid))
	return response, nil
}

// GetDecision handles the gRPC GetDecision request
func (s *DecisionGrpcServer) GetDecision(ctx context.Context, req *pb.GetDecisionRequest) (*pb.GetDecisionResponse, error) {
	s.logger.Info("gRPC GetDecision called", zap.Int32("id", req.Id))

	// Validate request
	if req.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id must be positive")
	}

	// Map gRPC request to application query
	query := ToGetDecisionQuery(req)

	// Delegate to application service
	result, err := s.service.GetDecision(ctx, query)
	if err != nil {
		s.logger.Warn("Get decision failed", zap.Int32("id", req.Id), zap.Error(err))
		return nil, mapApplicationErrorToGrpcStatus(err)
	}

	// Map application result to gRPC response
	response := ToGetDecisionResponse(result)

	s.logger.Info("gRPC GetDecision completed successfully", zap.Int32("id", req.Id))
	return response, nil
}

// ============================================================================
// Error Mapping - Application errors to gRPC status codes
// ============================================================================

// mapApplicationErrorToGrpcStatus maps application layer errors to appropriate gRPC status codes
func mapApplicationErrorToGrpcStatus(err error) error {
	if appErr, ok := err.(*usecase.UseCaseError); ok {
		switch appErr.Code {
		case usecase.ErrCodeNotFound:
			return status.Error(codes.NotFound, appErr.Message)
		case usecase.ErrCodeAlreadyExists:
			return status.Error(codes.AlreadyExists, appErr.Message)
		case usecase.ErrCodeValidationFailed:
			return status.Error(codes.InvalidArgument, appErr.Message)
		case usecase.ErrCodeInvalidInput:
			return status.Error(codes.InvalidArgument, appErr.Message)
		case usecase.ErrCodeRollbackFailed:
			return status.Error(codes.FailedPrecondition, appErr.Message)
		case usecase.ErrCodeTransactionFailed:
			return status.Error(codes.Aborted, appErr.Message)
		default:
			return status.Error(codes.Internal, appErr.Message)
		}
	}

	// Unknown error
	return status.Error(codes.Internal, err.Error())
}
