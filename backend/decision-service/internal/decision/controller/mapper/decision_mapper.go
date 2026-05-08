package mapper

import (
	"encoding/base64"
	"encoding/json"

	appDto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/application/dto"
	controllerdto "gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/controller/dto"
)

// ============================================================================
// Decision Mapper
// Converts between HTTP DTOs and Application DTOs
// Pure mapping logic - no side effects
// ============================================================================

// ToCreateDecisionCommand maps HTTP request to application command
func ToCreateDecisionCommand(req controllerdto.CreateDecisionRequest) appDto.CreateDecisionCommand {
	return appDto.CreateDecisionCommand{
		Name:        req.Name,
		Key:         req.Key,
		Description: req.Description,
		Payload:     req.Payload,
		CreatedBy:   req.CreatedBy,
	}
}

// ToUpdateDecisionCommand maps HTTP request to application command
func ToUpdateDecisionCommand(id int, req controllerdto.UpdateDecisionRequest, userID string) appDto.UpdateDecisionCommand {
	return appDto.UpdateDecisionCommand{
		ID:          id,
		Description: req.Description,
		Payload:     req.Payload,
		UpdatedBy:   userID,
	}
}

// ToValidateDecisionCommand maps HTTP request to application command
func ToValidateDecisionCommand(req controllerdto.ValidateDecisionRequest) appDto.ValidateDecisionCommand {
	return appDto.ValidateDecisionCommand{
		Payload: req.Payload,
	}
}

// ToDeleteDecisionCommand maps HTTP request to application command
func ToDeleteDecisionCommand(id int, userID string) appDto.DeleteDecisionCommand {
	return appDto.DeleteDecisionCommand{
		ID:        id,
		DeletedBy: userID,
	}
}

// ToRollbackDecisionCommand maps HTTP request to application command
func ToRollbackDecisionCommand(id int, req controllerdto.RollbackDecisionRequest, userID string) appDto.RollbackDecisionCommand {
	return appDto.RollbackDecisionCommand{
		ID:           id,
		TargetHash:   req.TargetHash,
		Reason:       req.Reason,
		RolledBackBy: userID,
	}
}

// ToExecuteDecisionCommand maps HTTP request to application command
func ToExecuteDecisionCommand(id int, req controllerdto.ExecuteDecisionRequest) appDto.ExecuteDecisionCommand {
	return appDto.ExecuteDecisionCommand{
		DecisionID: id,
		Input:      req.Input,
	}
}

// ToGetDecisionQuery creates a query for fetching a decision
func ToGetDecisionQuery(id int) appDto.GetDecisionQuery {
	return appDto.GetDecisionQuery{
		ID: id,
	}
}

// ToGetDecisionHistoryQuery creates a query for fetching decision history
func ToGetDecisionHistoryQuery(id int, limit, offset int) appDto.GetDecisionHistoryQuery {
	return appDto.GetDecisionHistoryQuery{
		ID:     id,
		Limit:  limit,
		Offset: offset,
	}
}

// ToDecisionResult maps application result to HTTP DTO
func ToDecisionResult(result *appDto.DecisionResult) *controllerdto.DecisionResult {
	statusStr := string(result.Status)
	return &controllerdto.DecisionResult{
		ID:            result.ID,
		Name:          result.Name,
		Key:           result.Key,
		Description:   result.Description,
		PayloadHash:   result.PayloadHash,
		ContentHash:   result.ContentHash,
		PayloadSize:   result.PayloadSize,
		VersionTS:     result.VersionTS,
		ETag:          result.ETag,
		Status:        &statusStr,
		LastUpdatedBy: result.LastUpdatedBy,
		LastUpdatedAt: result.LastUpdatedAt,
		CreatedBy:     result.CreatedBy,
		CreatedAt:     result.CreatedAt,
		CacheKey:      result.CacheKey,
	}
}

// ToDecisionWithPayloadResult maps application result to HTTP DTO with payload
func ToDecisionWithPayloadResult(result *appDto.DecisionWithPayloadResult) *controllerdto.DecisionWithPayloadResult {
	statusStr := string(result.DecisionResult.Status)
	
	// Parse InputSchema and OutputSchema from []byte to map
	var inputSchema map[string]interface{}
	var outputSchema map[string]interface{}
	
	if len(result.InputSchema) > 0 {
		_ = json.Unmarshal(result.InputSchema, &inputSchema)
	}
	if len(result.OutputSchema) > 0 {
		_ = json.Unmarshal(result.OutputSchema, &outputSchema)
	}
	
	return &controllerdto.DecisionWithPayloadResult{
		DecisionResult: controllerdto.DecisionResult{
			ID:            result.DecisionResult.ID,
			Name:          result.DecisionResult.Name,
			Key:           result.DecisionResult.Key,
			Description:   result.DecisionResult.Description,
			PayloadHash:   result.DecisionResult.PayloadHash,
			ContentHash:   result.DecisionResult.ContentHash,
			PayloadSize:   result.DecisionResult.PayloadSize,
			VersionTS:     result.DecisionResult.VersionTS,
			ETag:          result.DecisionResult.ETag,
			Status:        &statusStr,
			LastUpdatedBy: result.DecisionResult.LastUpdatedBy,
			LastUpdatedAt: result.DecisionResult.LastUpdatedAt,
			CreatedBy:     result.DecisionResult.CreatedBy,
			CreatedAt:     result.DecisionResult.CreatedAt,
			CacheKey:      result.DecisionResult.CacheKey,
		},
		Payload:      controllerdto.Base64String(result.Payload),
		InputSchema:  inputSchema,
		OutputSchema: outputSchema,
	}
}

// ToValidationResult maps application result to HTTP DTO
func ToValidationResult(result *appDto.ValidationResult) *controllerdto.ValidationResult {
	errors := make([]controllerdto.ValidationErrorDetail, 0, len(result.Errors))
	for _, err := range result.Errors {
		errors = append(errors, controllerdto.ValidationErrorDetail{
			Field:   err.Field,
			Message: err.Message,
		})
	}

	return &controllerdto.ValidationResult{
		IsValid: result.IsValid,
		Errors:  errors,
		Hash:    result.Hash,
		Size:    result.Size,
	}
}

// ToRollbackResult maps application result to HTTP DTO
func ToRollbackResult(result *appDto.RollbackResult) *controllerdto.RollbackResult {
	var decision *controllerdto.DecisionResult
	if result.Decision != nil {
		decision = ToDecisionResult(result.Decision)
	}

	return &controllerdto.RollbackResult{
		Success:      result.Success,
		NewHash:      result.NewHash,
		RollbackedAt: result.RollbackedAt,
		Message:      result.Message,
		Decision:     decision,
	}
}

// ToListDecisionsResult maps application result to HTTP DTO
func ToListDecisionsResult(result *appDto.ListDecisionsResult) *controllerdto.ListDecisionsResult {
	decisions := make([]*controllerdto.DecisionResult, 0, len(result.Decisions))
	for _, d := range result.Decisions {
		decisions = append(decisions, ToDecisionResult(d))
	}

	return &controllerdto.ListDecisionsResult{
		Decisions: decisions,
		Total:     result.Total,
		Limit:     result.Limit,
		Offset:    result.Offset,
		HasMore:   result.HasMore,
	}
}

// ToDecisionHistoryResult maps application result to HTTP DTO
func ToDecisionHistoryResult(result *appDto.DecisionHistoryResult) *controllerdto.DecisionHistoryResult {
	history := make([]*controllerdto.AuditLogResult, 0, len(result.History))
	for _, log := range result.History {
		history = append(history, &controllerdto.AuditLogResult{
			ID:           log.ID,
			DecisionName: log.DecisionName,
			Action:       log.Action,
			Actor:        log.Actor,
			BeforeHash:   log.BeforeHash,
			AfterHash:    log.AfterHash,
			Reason:       log.Reason,
			Metadata:     log.Metadata,
			CreatedAt:    log.CreatedAt,
		})
	}

	return &controllerdto.DecisionHistoryResult{
		DecisionName: result.DecisionName,
		History:      history,
		Total:        result.Total,
		Limit:        result.Limit,
		Offset:       result.Offset,
	}
}

// ToExecuteDecisionResult maps application result to HTTP DTO
func ToExecuteDecisionResult(result *appDto.ExecuteDecisionResult) *controllerdto.ExecuteDecisionResult {
	return &controllerdto.ExecuteDecisionResult{
		DecisionID: result.DecisionID,
		Output:     result.Output,
		ExecutedAt: result.ExecutedAt,
	}
}

// ToTestDecisionCommand maps HTTP request to application command
func ToTestDecisionCommand(req controllerdto.TestDecisionRequest) appDto.TestDecisionCommand {
	// Decode base64 payload to bytes
	decodedPayload, err := base64.StdEncoding.DecodeString(req.Payload)
	if err != nil {
		// If decoding fails, use the raw string as fallback (will fail validation later)
		decodedPayload = []byte(req.Payload)
	}

	return appDto.TestDecisionCommand{
		Payload: decodedPayload,
		Input:   req.Input,
		Trace:   req.Trace,
	}
}

// ToTestDecisionResult maps application result to HTTP DTO
func ToTestDecisionResult(result *appDto.TestDecisionResult) *controllerdto.TestDecisionResult {
	var trace []controllerdto.TraceEntry
	if result.Trace != nil {
		trace = make([]controllerdto.TraceEntry, 0, len(result.Trace))
		for _, t := range result.Trace {
			trace = append(trace, controllerdto.TraceEntry{
				NodeID:   t.NodeID,
				NodeType: t.NodeType,
				Input:    t.Input,
				Output:   t.Output,
			})
		}
	}

	return &controllerdto.TestDecisionResult{
		Output:          result.Output,
		Trace:           trace,
		ExecutionTimeMs: result.ExecutionTimeMs,
		Valid:           result.Valid,
		Error:           result.Error,
	}
}

// ToPublishDecisionCommand maps HTTP request to application command
func ToPublishDecisionCommand(id int, req controllerdto.PublishDecisionRequest, userID string) appDto.PublishDecisionCommand {
	return appDto.PublishDecisionCommand{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Payload:     req.Payload,
		PublishedBy: userID,
	}
}

// ToDeactivateDecisionCommand maps HTTP request to application command
func ToDeactivateDecisionCommand(id int, userID string) appDto.DeactivateDecisionCommand {
	return appDto.DeactivateDecisionCommand{
		ID:            id,
		DeactivatedBy: userID,
	}
}

// ToCloneDecisionCommand maps HTTP request to application command
func ToCloneDecisionCommand(sourceID int, req controllerdto.CloneDecisionRequest, userID string) appDto.CloneDecisionCommand {
	clonedBy := req.ClonedBy
	if clonedBy == "" {
		clonedBy = userID
	}
	return appDto.CloneDecisionCommand{
		SourceID:    sourceID,
		Name:        req.Name,
		Key:         req.Key,
		Description: req.Description,
		ClonedBy:    clonedBy,
	}
}

// ToRenameDecisionCommand maps HTTP request to application command
func ToRenameDecisionCommand(id int, req controllerdto.RenameDecisionRequest, userID string) appDto.RenameDecisionCommand {
	editedBy := req.EditedBy
	if editedBy == "" {
		editedBy = userID
	}
	return appDto.RenameDecisionCommand{
		ID:       id,
		Name:     req.Name,
		EditedBy: editedBy,
	}
}

