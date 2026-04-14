package validation

import "strings"

// Error codes for graph validation
const (
	CodeCycleDetected      = "CYCLE_DETECTED"
	CodeSelfLoop           = "SELF_LOOP"
	CodeDanglingEdgeSource = "DANGLING_EDGE_SOURCE"
	CodeDanglingEdgeTarget = "DANGLING_EDGE_TARGET"
	CodeDuplicateEdge      = "DUPLICATE_EDGE"
	CodeMissingInputNode   = "MISSING_INPUT_NODE"
	CodeMissingOutputNode  = "MISSING_OUTPUT_NODE"
	CodeOrphanedNode       = "ORPHANED_NODE"
	CodeUnreachableNode    = "UNREACHABLE_NODE"
)

// ValidationError represents a single validation problem found in the graph.
type ValidationError struct {
	Code    string
	Message string
	NodeIDs []string
}

// ValidationResult aggregates all validation errors found during graph analysis.
type ValidationResult struct {
	Errors []ValidationError
}

// NewValidationResult creates an empty validation result.
func NewValidationResult() *ValidationResult {
	return &ValidationResult{}
}

// AddError appends a new error to the result.
func (r *ValidationResult) AddError(code, message string, nodeIDs []string) {
	r.Errors = append(r.Errors, ValidationError{
		Code:    code,
		Message: message,
		NodeIDs: nodeIDs,
	})
}

// IsValid returns true if no errors were found.
func (r *ValidationResult) IsValid() bool {
	return len(r.Errors) == 0
}

// Merge combines errors from another ValidationResult into this one.
func (r *ValidationResult) Merge(other *ValidationResult) {
	if other == nil {
		return
	}
	r.Errors = append(r.Errors, other.Errors...)
}

// Error returns a summary of all validation errors.
func (r *ValidationResult) Error() string {
	if len(r.Errors) == 0 {
		return ""
	}
	msgs := make([]string, len(r.Errors))
	for i, e := range r.Errors {
		msgs[i] = e.Message
	}
	return strings.Join(msgs, "; ")
}
