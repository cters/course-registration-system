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
	Name         string
	Key          string // Optional: camelCase identifier, auto-generated from name if empty
	Description  string
	Payload      []byte
	CreatedBy    string
	InputSchema  []byte // Optional: JSON Schema for input validation
	OutputSchema []byte // Optional: JSON Schema for output validation
}

// UpdateDecisionCommand contains data for updating an existing decision
type UpdateDecisionCommand struct {
	ID           int
	Description  *string
	Payload      []byte
	UpdatedBy    string
	InputSchema  *[]byte // Optional: update input schema
	OutputSchema *[]byte // Optional: update output schema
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

// ExecuteActiveDecisionsCommand contains data for executing all active decisions
type ExecuteActiveDecisionsCommand struct {
	Input    map[string]interface{}
	Metadata map[string]string // Optional metadata for tracing, audit, etc.
	Key      string            // Optional: filter by decision key (e.g., "enroll")
}

// TestDecisionCommand contains data for testing a decision with a draft payload
// This allows users to test decision logic without persisting the decision
type TestDecisionCommand struct {
	Payload []byte                 // Raw decision payload (not base64 encoded at this layer)
	Input   map[string]interface{} // Test input data
	Trace   bool                   // Whether to include execution trace
}

// PublishDecisionCommand contains data for atomically saving and publishing a decision
// This combines save (payload update) + publish (status change to active) in one transaction
type PublishDecisionCommand struct {
	ID           int
	Name         *string // Optional: update name
	Description  *string // Optional: update description
	Payload      []byte  // Decision payload to save
	PublishedBy  string  // User performing the publish
	InputSchema  *[]byte // Optional: update input schema
	OutputSchema *[]byte // Optional: update output schema
}

// DeactivateDecisionCommand contains data for deactivating (soft-disabling) a decision
// This sets the status to inactive without deleting the decision
type DeactivateDecisionCommand struct {
	ID            int
	DeactivatedBy string // User performing the deactivation
}

// CloneDecisionCommand contains data for cloning an existing decision
// Creates a new decision with copied definition and a new identity
type CloneDecisionCommand struct {
	SourceID    int    // ID of the decision to clone
	Name        string // Optional: custom name for the clone (empty = "Original Name (Copy)")
	Key         string // Optional: custom key for the clone (empty = auto-generated from name)
	Description string // Optional: custom description (empty = copy original)
	ClonedBy    string // User performing the clone
}

// RenameDecisionCommand contains data for editing a decision's name
type RenameDecisionCommand struct {
	ID       int
	Name     string
	EditedBy string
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
	Status    *decision.DecisionStatus
	Search    *string
	Limit     int
	Offset    int
	SortBy    string // "name", "created_at", "updated_at" (default: "created_at")
	SortOrder string // "asc" or "desc" (default: "desc")
}

// ============================================================================
// Result DTOs - Output from Use Cases
// ============================================================================

// DecisionResult is the output DTO for decision operations
type DecisionResult struct {
	ID            int
	Name          string
	Key           string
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
	InputSchema   []byte
	OutputSchema  []byte
}

// NewDecisionResult creates a DecisionResult from a domain DecisionDefinition
func NewDecisionResult(decisionDef *decision.DecisionDefinition) *DecisionResult {
	return &DecisionResult{
		ID:            decisionDef.ID(),
		Name:          decisionDef.Name(),
		Key:           decisionDef.Key(),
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
		InputSchema:   decisionDef.InputSchema(),
		OutputSchema:  decisionDef.OutputSchema(),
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
	HasMore   bool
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

// ExecuteActiveDecisionsResult is the output DTO for executing all active decisions
type ExecuteActiveDecisionsResult struct {
	Results    []DecisionExecutionResultDTO   // Results from each executed decision
	Output     map[string]interface{}         // Combined output from all decisions
	ExecutedAt interface{}
}

// DecisionExecutionResultDTO contains the result of a single decision execution
type DecisionExecutionResultDTO struct {
	DecisionID   int
	DecisionName string
	Output       map[string]interface{}
	Success      bool
	Error        string
}

// TestDecisionResult is the output DTO for testing a draft decision
type TestDecisionResult struct {
	Output          map[string]interface{} // Execution output
	Trace           []TraceEntry           // Execution trace (if requested)
	ExecutionTimeMs int64                  // Execution time in milliseconds
	Valid           bool                   // Whether the payload was valid
	Error           string                 // Error message if execution failed
}

// TraceEntry represents a single step in the execution trace
type TraceEntry struct {
	NodeID   string                 `json:"node_id"`
	NodeType string                 `json:"node_type"`
	Input    map[string]interface{} `json:"input,omitempty"`
	Output   map[string]interface{} `json:"output,omitempty"`
}

// ============================================================================
// Rule Snapshot DTOs - For Registration Service Integration
// ============================================================================

// RuleSnapshotResult is the output DTO for rule snapshot operations
type RuleSnapshotResult struct {
	Version    string
	Checksum   string
	CompiledAt time.Time

	// Pre-compiled lookup tables
	// PrerequisiteLookup   map[uint64]bool
	// CreditLimitByProgram map[string]int32
	// LevelRestrictions    map[string]bool

	// Compiled decision payloads
	CompiledDecisions map[string][]byte

	// Rule definitions
	Rules []RuleDefinitionDTO

	// Global configuration
	GlobalConfig GlobalRuleConfigDTO
}

// RuleDefinitionDTO describes a rule
type RuleDefinitionDTO struct {
	ID          string
	Name        string
	Description string
	// Type        string // BITMASK, LOOKUP, COMPARISON, DMN, ZEN
	IsEnabled   bool
	// IsCritical  bool
}

// GlobalRuleConfigDTO contains global rule configuration
type GlobalRuleConfigDTO struct {
	DefaultMaxCredits     int32
	DefaultMinCredits     int32
}
