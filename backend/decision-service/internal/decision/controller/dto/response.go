package controllerdto

import (
	"encoding/base64"
	"encoding/json"
	"time"
)

// ============================================================================
// Base64String - Custom type that marshals []byte as base64 string
// ============================================================================

type Base64String []byte

// MarshalJSON encodes the bytes to base64 string for JSON output
func (b Base64String) MarshalJSON() ([]byte, error) {
	return json.Marshal(base64.StdEncoding.EncodeToString(b))
}

// UnmarshalJSON decodes a base64 string to bytes
func (b *Base64String) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	decoded, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return err
	}
	*b = Base64String(decoded)
	return nil
}

// ============================================================================
// HTTP Response DTOs
// These are returned to clients via HTTP
// ============================================================================

// DecisionResult is the output DTO for decision operations
type DecisionResult struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	Key           string    `json:"key"`
	Description   string    `json:"description"`
	PayloadHash   string    `json:"payload_hash"`
	ContentHash   string    `json:"content_hash"`
	PayloadSize   int       `json:"payload_size"`
	VersionTS     time.Time `json:"version_ts"`
	ETag          string    `json:"etag"`
	Status        *string   `json:"status,omitempty"`
	LastUpdatedBy string    `json:"last_updated_by"`
	LastUpdatedAt time.Time `json:"last_updated_at"`
	CreatedBy     string    `json:"created_by"`
	CreatedAt     time.Time `json:"created_at"`
	CacheKey      string    `json:"cache_key"`
}

// DecisionWithPayloadResult includes the full payload as base64 encoded string
type DecisionWithPayloadResult struct {
	DecisionResult
	Payload      Base64String           `json:"payload"`
	InputSchema  map[string]interface{} `json:"input_schema"`
	OutputSchema map[string]interface{} `json:"output_schema"`
}

// ValidationResult is the output DTO for validation operations
type ValidationResult struct {
	IsValid bool                    `json:"is_valid"`
	Errors  []ValidationErrorDetail `json:"errors,omitempty"`
	Hash    string                  `json:"hash,omitempty"`
	Size    int                     `json:"size,omitempty"`
}

// ValidationErrorDetail contains details about a validation error
type ValidationErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// RollbackResult is the output DTO for rollback operations
type RollbackResult struct {
	Success      bool            `json:"success"`
	NewHash      string          `json:"new_hash"`
	RollbackedAt time.Time       `json:"rollbackedAt"`
	Message      string          `json:"message"`
	Decision     *DecisionResult `json:"decision,omitempty"`
}

// AuditLogResult is the output DTO for audit log entries
type AuditLogResult struct {
	ID           string                 `json:"id"`
	DecisionName string                 `json:"decision_name"`
	Action       string                 `json:"action"`
	Actor        string                 `json:"actor"`
	BeforeHash   string                 `json:"before_hash,omitempty"`
	AfterHash    string                 `json:"after_hash,omitempty"`
	Reason       string                 `json:"reason,omitempty"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
}

// ListDecisionsResult is the output DTO for list operations
type ListDecisionsResult struct {
	Decisions []*DecisionResult `json:"decisions"`
	Total     int               `json:"total"`
	Limit     int               `json:"limit"`
	Offset    int               `json:"offset"`
	HasMore   bool              `json:"has_more"`
}

// DecisionHistoryResult is the output DTO for decision history
type DecisionHistoryResult struct {
	DecisionName string            `json:"decision_name"`
	History      []*AuditLogResult `json:"history"`
	Total        int               `json:"total"`
	Limit        int               `json:"limit"`
	Offset       int               `json:"offset"`
}

// ExecuteDecisionResult is the output DTO for decision execution
type ExecuteDecisionResult struct {
	DecisionID int                    `json:"decision_id"`
	Output     map[string]interface{} `json:"output"`
	ExecutedAt interface{}            `json:"executed_at"`
}

// TestDecisionResult is the output DTO for testing a draft decision
type TestDecisionResult struct {
	Output          map[string]interface{} `json:"output,omitempty"`
	Trace           []TraceEntry           `json:"trace,omitempty"`
	ExecutionTimeMs int64                  `json:"execution_time_ms"`
	Valid           bool                   `json:"valid"`
	Error           string                 `json:"error,omitempty"`
}

// TraceEntry represents a single step in the execution trace
type TraceEntry struct {
	NodeID   string                 `json:"node_id"`
	NodeType string                 `json:"node_type"`
	Input    map[string]interface{} `json:"input,omitempty"`
	Output   map[string]interface{} `json:"output,omitempty"`
}
