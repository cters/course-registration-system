package dto

import (
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

// ============================================================================
// Command DTOs - Input for Use Cases
// ============================================================================

// CreateDecisionCommand contains data for creating a new decision
type CreateDecisionCommand struct {
	Name        string
	Description string
	Payload     []byte
	CreatedBy   string
}

// UpdateDecisionCommand contains data for updating an existing decision
type UpdateDecisionCommand struct {
	ID          int
	Description *string
	Payload     []byte
	UpdatedBy   string
}

// ValidateDecisionCommand contains data for validating a decision payload
type ValidateDecisionCommand struct {
	Payload []byte
}

// RollbackDecisionCommand contains data for rolling back a decision
type RollbackDecisionCommand struct {
	ID           int
	TargetHash   string
	Reason       string
	RolledBackBy string
}

// DeleteDecisionCommand contains data for deleting a decision
type DeleteDecisionCommand struct {
	ID        int
	DeletedBy string
}

// ExecuteDecisionCommand contains data for executing a decision
type ExecuteDecisionCommand struct {
	DecisionID int
	Input      map[string]interface{}
}

// GetDecisionQuery contains data for retrieving a decision
type GetDecisionQuery struct {
	ID int
}

// GetDecisionHistoryQuery contains data for retrieving decision history
type GetDecisionHistoryQuery struct {
	ID     int
	Limit  int
	Offset int
}

// ListDecisionsQuery contains data for listing decisions
type ListDecisionsQuery struct {
	Status *decision.DecisionStatus
	Limit  int
	Offset int
}

// ============================================================================
// Result DTOs - Output from Use Cases
// ============================================================================

// DecisionResult is the output DTO for decision operations
type DecisionResult struct {
	ID            int
	Name          string
	Description   string
	PayloadHash   string
	ContentHash   string
	PayloadSize   int
	VersionTS     time.Time
	ETag          string
	Status        decision.DecisionStatus
	LastUpdatedBy string
	LastUpdatedAt time.Time
	CreatedBy     string
	CreatedAt     time.Time
	CacheKey      string
}

// NewDecisionResult creates a DecisionResult from a domain DecisionDefinition
func NewDecisionResult(decisionDef *decision.DecisionDefinition) *DecisionResult {
	return &DecisionResult{
		ID:            decisionDef.ID(),
		Name:          decisionDef.Name(),
		Description:   decisionDef.Description(),
		PayloadHash:   decisionDef.FullPayloadHash(),
		ContentHash:   decisionDef.FullContentHash(),
		PayloadSize:   decisionDef.PayloadSize(),
		VersionTS:     decisionDef.VersionTS(),
		ETag:          decisionDef.ETag(),
		Status:        decisionDef.Status(),
		LastUpdatedBy: decisionDef.LastUpdatedBy(),
		LastUpdatedAt: decisionDef.LastUpdatedAt(),
		CreatedBy:     decisionDef.CreatedBy(),
		CreatedAt:     decisionDef.CreatedAt(),
		CacheKey:      decisionDef.CacheKey(),
	}
}

// DecisionWithPayloadResult includes the full payload
type DecisionWithPayloadResult struct {
	DecisionResult
	Payload []byte
}

// NewDecisionWithPayloadResult creates a DecisionWithPayloadResult from a domain DecisionDefinition
func NewDecisionWithPayloadResult(decisionDef *decision.DecisionDefinition) *DecisionWithPayloadResult {
	return &DecisionWithPayloadResult{
		DecisionResult: *NewDecisionResult(decisionDef),
		Payload:        decisionDef.Payload(),
	}
}

// ValidationResult is the output DTO for validation operations
type ValidationResult struct {
	IsValid bool
	Errors  []ValidationErrorDetail
	Hash    string
	Size    int
}

// ValidationErrorDetail contains details about a validation error
type ValidationErrorDetail struct {
	Field   string
	Message string
}

// NewValidationResult creates a ValidationResult from domain validation result
func NewValidationResult(result decision.ValidationResult) *ValidationResult {
	errors := make([]ValidationErrorDetail, 0, len(result.Errors))
	for _, err := range result.Errors {
		errors = append(errors, ValidationErrorDetail{
			Field:   err.Field,
			Message: err.Message,
		})
	}

	return &ValidationResult{
		IsValid: result.IsValid,
		Errors:  errors,
		Hash:    result.Hash,
		Size:    result.Size,
	}
}

// RollbackResult is the output DTO for rollback operations
type RollbackResult struct {
	Success      bool
	NewHash      string
	RollbackedAt time.Time
	Message      string
	Decision     *DecisionResult
}

// AuditLogResult is the output DTO for audit log entries
type AuditLogResult struct {
	ID           string
	DecisionName string
	Action       string
	Actor        string
	BeforeHash   string
	AfterHash    string
	Reason       string
	Metadata     map[string]interface{}
	CreatedAt    time.Time
}

// NewAuditLogResult creates an AuditLogResult from domain DecisionAuditLog
func NewAuditLogResult(log *decision.DecisionAuditLog) *AuditLogResult {
	return &AuditLogResult{
		ID:           log.ID,
		DecisionName: log.DecisionName,
		Action:       string(log.Action),
		Actor:        log.Actor,
		BeforeHash:   log.BeforeHash,
		AfterHash:    log.AfterHash,
		Reason:       log.Reason,
		Metadata:     log.Metadata,
		CreatedAt:    log.CreatedAt,
	}
}

// ListDecisionsResult is the output DTO for list operations
type ListDecisionsResult struct {
	Decisions []*DecisionResult
	Total     int
	Limit     int
	Offset    int
}

// DecisionHistoryResult is the output DTO for decision history
type DecisionHistoryResult struct {
	DecisionName string
	History      []*AuditLogResult
	Total        int
	Limit        int
	Offset       int
}

// ExecuteDecisionResult is the output DTO for decision execution
type ExecuteDecisionResult struct {
	DecisionID int
	Output     map[string]interface{}
	ExecutedAt interface{}
}
