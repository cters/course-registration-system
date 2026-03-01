package grpc

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/port"
	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/usecase"
	pb "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/proto/gen/decision"
	"go.uber.org/zap"
)

// ============================================================================
// gRPC Server - Inbound Adapter (Transport Layer)
// ============================================================================

// DecisionGrpcServer implements the gRPC DecisionService interface
// This is a thin adapter that delegates to application layer ports
type DecisionGrpcServer struct {
	pb.UnimplementedDecisionServiceServer
	service port.DecisionApplicationService
	logger  *zap.Logger
}

// NewDecisionGrpcServer creates a new gRPC server instance
func NewDecisionGrpcServer(service port.DecisionApplicationService, logger *zap.Logger) *DecisionGrpcServer {
	return &DecisionGrpcServer{
		service: service,
		logger:  logger,
	}
}

// ExecuteDecision handles the gRPC ExecuteDecision request
// Thin adapter - maps gRPC request to application command, delegates to service
func (s *DecisionGrpcServer) ExecuteDecision(ctx context.Context, req *pb.ExecuteDecisionRequest) (*pb.ExecuteDecisionResponse, error) {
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

	s.logger.Debug("gRPC ExecuteDecision completed successfully", zap.Int32("decision_id", req.DecisionId))
	return response, nil
}

// ExecuteActiveDecisions handles the gRPC ExecuteActiveDecisions request
// Executes all active decisions with provided input
func (s *DecisionGrpcServer) ExecuteActiveDecisions(ctx context.Context, req *pb.ExecuteActiveDecisionsRequest) (*pb.ExecuteActiveDecisionsResponse, error) {
	if req.Input == nil {
		return nil, status.Error(codes.InvalidArgument, "input is required")
	}

	// Map gRPC request to application command
	cmd, err := ToExecuteActiveDecisionsCommand(req)
	if err != nil {
		s.logger.Error("Failed to map request to command", zap.Error(err))
		return nil, status.Error(codes.InvalidArgument, "invalid input format")
	}

	// Delegate to application service
	result, err := s.service.ExecuteActiveDecisions(ctx, cmd)
	if err != nil {
		s.logger.Warn("Active decisions execution failed", zap.Error(err))
		return nil, mapApplicationErrorToGrpcStatus(err)
	}

	// Map application result to gRPC response
	response, err := ToExecuteActiveDecisionsResponse(result)
	if err != nil {
		s.logger.Error("Failed to map result to response", zap.Error(err))
		return nil, status.Error(codes.Internal, "failed to format response")
	}

	s.logger.Debug("gRPC ExecuteActiveDecisions completed successfully")
	return response, nil
}

// ValidateDecision handles the gRPC ValidateDecision request
func (s *DecisionGrpcServer) ValidateDecision(ctx context.Context, req *pb.ValidateDecisionRequest) (*pb.ValidateDecisionResponse, error) {
	s.logger.Debug("gRPC ValidateDecision called")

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

	s.logger.Debug("gRPC ValidateDecision completed", zap.Bool("is_valid", result.IsValid))
	return response, nil
}

// GetDecision handles the gRPC GetDecision request
func (s *DecisionGrpcServer) GetDecision(ctx context.Context, req *pb.GetDecisionRequest) (*pb.GetDecisionResponse, error) {
	s.logger.Debug("gRPC GetDecision called", zap.Int32("id", req.Id))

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

	s.logger.Debug("gRPC GetDecision completed successfully", zap.Int32("id", req.Id))
	return response, nil
}

// GetRuleSnapshot handles the gRPC GetRuleSnapshot request
// Used by Registration Service to get pre-compiled rules for fast evaluation
func (s *DecisionGrpcServer) GetRuleSnapshot(ctx context.Context, req *pb.GetRuleSnapshotRequest) (*pb.GetRuleSnapshotResponse, error) {
	s.logger.Debug("gRPC GetRuleSnapshot called",
		zap.String("current_version", req.CurrentVersion),
		zap.Bool("include_payloads", req.IncludePayloads))

	// Get the current rule snapshot from service
	snapshot, err := s.service.GetRuleSnapshot(ctx)
	if err != nil {
		s.logger.Error("Failed to get rule snapshot", zap.Error(err))
		return nil, mapApplicationErrorToGrpcStatus(err)
	}

	// Check if client already has the latest version
	isModified := snapshot.Version != req.CurrentVersion || req.CurrentVersion == ""

	// Build response
	response := &pb.GetRuleSnapshotResponse{
		Version:    snapshot.Version,
		Checksum:   snapshot.Checksum,
		CompiledAt: snapshot.CompiledAt.Unix(),
		IsModified: isModified,

		// Pre-compiled lookup tables
		// PrerequisiteLookup:    snapshot.PrerequisiteLookup,
		// CreditLimitByProgram:  snapshot.CreditLimitByProgram,
		// LevelRestrictions:     snapshot.LevelRestrictions,

		// Global config
		GlobalConfig: &pb.GlobalRuleConfig{
			DefaultMaxCredits:     snapshot.GlobalConfig.DefaultMaxCredits,
			DefaultMinCredits:     snapshot.GlobalConfig.DefaultMinCredits,
		},
	}

	// Include compiled payloads if requested
	if req.IncludePayloads && isModified {
		response.CompiledDecisions = snapshot.CompiledDecisions
	}

	// Map rule definitions
	response.Rules = make([]*pb.RuleDefinition, 0, len(snapshot.Rules))
	for _, rule := range snapshot.Rules {
		response.Rules = append(response.Rules, &pb.RuleDefinition{
			Id:          rule.ID,
			Name:        rule.Name,
			Description: rule.Description,
			// Type:        rule.Type,
			IsEnabled:   rule.IsEnabled,
			// IsCritical:  rule.IsCritical,
		})
	}

	s.logger.Debug("gRPC GetRuleSnapshot completed",
		zap.String("version", snapshot.Version),
		zap.Bool("is_modified", isModified))

	return response, nil
}

// StreamRuleUpdates streams rule updates to subscribers
func (s *DecisionGrpcServer) StreamRuleUpdates(req *pb.StreamRuleUpdatesRequest, stream pb.DecisionService_StreamRuleUpdatesServer) error {
	s.logger.Debug("gRPC StreamRuleUpdates started",
		zap.String("service_id", req.ServiceId),
		zap.String("current_version", req.CurrentVersion))

	// TODO: Implement streaming logic using Redis pub/sub or similar
	// For now, this is a placeholder that returns an unimplemented error
	return status.Error(codes.Unimplemented, "streaming rule updates not yet implemented")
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
