package grpc

import (
	"encoding/json"

	appDto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	pb "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/proto/gen/decision"
	"google.golang.org/protobuf/types/known/structpb"
)

// ============================================================================
// gRPC Mapper - Maps between Protobuf and Application DTOs
// Pure mapping logic - transport adapter layer only
// ============================================================================

// ToExecuteDecisionCommand maps gRPC request to application command
func ToExecuteDecisionCommand(req *pb.ExecuteDecisionRequest) (appDto.ExecuteDecisionCommand, error) {
	// Convert protobuf Struct to map[string]interface{}
	input := make(map[string]interface{})
	if req.Input != nil {
		input = req.Input.AsMap()
	}

	return appDto.ExecuteDecisionCommand{
		DecisionID: int(req.DecisionId),
		Input:      input,
	}, nil
}

// ToExecuteDecisionResponse maps application result to gRPC response
func ToExecuteDecisionResponse(result *appDto.ExecuteDecisionResult) (*pb.ExecuteDecisionResponse, error) {
	// Convert map[string]interface{} to protobuf Struct
	resultStruct, err := structpb.NewStruct(result.Output)
	if err != nil {
		return nil, err
	}

	// Extract timestamp if available
	var executedAt int64
	if result.ExecutedAt != nil {
		// Try to convert executed_at to int64
		if ts, ok := result.ExecutedAt.(json.Number); ok {
			if val, err := ts.Int64(); err == nil {
				executedAt = val
			}
		}
	}

	return &pb.ExecuteDecisionResponse{
		Success:    true,
		Result:     resultStruct,
		Errors:     nil,
		ExecutedAt: executedAt,
	}, nil
}

// ToExecuteDecisionErrorResponse maps application error to gRPC error response
func ToExecuteDecisionErrorResponse(err error) *pb.ExecuteDecisionResponse {
	errorDetail := &pb.ErrorDetail{
		Code:    "EXECUTION_FAILED",
		Message: err.Error(),
	}

	return &pb.ExecuteDecisionResponse{
		Success: false,
		Errors:  []*pb.ErrorDetail{errorDetail},
	}
}

// ToExecuteActiveDecisionsCommand maps gRPC request to application command
func ToExecuteActiveDecisionsCommand(req *pb.ExecuteActiveDecisionsRequest) (appDto.ExecuteActiveDecisionsCommand, error) {
	// Convert protobuf Struct to map[string]interface{}
	input := make(map[string]interface{})
	if req.Input != nil {
		input = req.Input.AsMap()
	}

	return appDto.ExecuteActiveDecisionsCommand{
		Input:    input,
		Metadata: req.Metadata,
		Key:      req.Key,
	}, nil
}

// ToExecuteActiveDecisionsResponse maps application result to gRPC response
func ToExecuteActiveDecisionsResponse(result *appDto.ExecuteActiveDecisionsResult) (*pb.ExecuteActiveDecisionsResponse, error) {
	// Convert map[string]interface{} to protobuf Struct
	resultStruct, err := structpb.NewStruct(result.Output)
	if err != nil {
		return nil, err
	}

	// Convert decision results
	decisionResults := make([]*pb.DecisionExecutionResult, 0, len(result.Results))
	for _, dr := range result.Results {
		decisionOutput, err := structpb.NewStruct(dr.Output)
		if err != nil {
			return nil, err
		}

		decisionResults = append(decisionResults, &pb.DecisionExecutionResult{
			DecisionId:   int32(dr.DecisionID),
			DecisionName: dr.DecisionName,
			Success:      dr.Success,
			Result:       decisionOutput,
		})
	}

	// Extract timestamp if available
	var executedAt int64
	if result.ExecutedAt != nil {
		// Try to convert executed_at to int64
		if ts, ok := result.ExecutedAt.(int64); ok {
			executedAt = ts
		}
	}

	return &pb.ExecuteActiveDecisionsResponse{
		Success:    true,
		Result:     resultStruct,
		Decisions:  decisionResults,
		Errors:     nil,
		ExecutedAt: executedAt,
	}, nil
}

// ToValidateDecisionCommand maps gRPC request to application command
func ToValidateDecisionCommand(req *pb.ValidateDecisionRequest) appDto.ValidateDecisionCommand {
	return appDto.ValidateDecisionCommand{
		Payload: req.Payload,
	}
}

// ToValidateDecisionResponse maps application result to gRPC response
func ToValidateDecisionResponse(result *appDto.ValidationResult) *pb.ValidateDecisionResponse {
	errors := make([]*pb.ValidationError, 0, len(result.Errors))
	for _, err := range result.Errors {
		errors = append(errors, &pb.ValidationError{
			Field:   err.Field,
			Message: err.Message,
		})
	}

	return &pb.ValidateDecisionResponse{
		IsValid: result.IsValid,
		Errors:  errors,
		Hash:    result.Hash,
		Size:    int32(result.Size),
	}
}

// ToGetDecisionQuery maps gRPC request to application query
func ToGetDecisionQuery(req *pb.GetDecisionRequest) appDto.GetDecisionQuery {
	return appDto.GetDecisionQuery{
		ID: int(req.Id),
	}
}

// ToGetDecisionResponse maps application result to gRPC response
func ToGetDecisionResponse(result *appDto.DecisionWithPayloadResult) *pb.GetDecisionResponse {
	return &pb.GetDecisionResponse{
		Id:            int32(result.ID),
		Name:          result.Name,
		Description:   result.Description,
		Payload:       result.Payload,
		PayloadHash:   result.PayloadHash,
		Status:        result.Status.Value(),
		CreatedBy:     result.CreatedBy,
		CreatedAt:     result.CreatedAt.Unix(),
		LastUpdatedBy: result.LastUpdatedBy,
		LastUpdatedAt: result.LastUpdatedAt.Unix(),
	}
}
