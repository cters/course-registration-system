package usecase

import (
	"errors"
	"fmt"

	"gitlab.com/dacn9315724/course-registration-ddd/backend/decision-service/internal/decision/domain/decision"
)

// ============================================================================
// Use Case Errors
// ============================================================================

var (
	// ErrDecisionNotFound is returned when a decision does not exist
	ErrDecisionNotFound = errors.New("decision not found")

	// ErrDecisionAlreadyExists is returned when trying to create a decision that already exists
	ErrDecisionAlreadyExists = errors.New("decision with this name already exists")

	// ErrValidationFailed is returned when validation fails
	ErrValidationFailed = errors.New("validation failed")

	// ErrRollbackFailed is returned when rollback operation fails
	ErrRollbackFailed = errors.New("rollback operation failed")

	// ErrTargetHashNotFound is returned when the target hash for rollback is not found
	ErrTargetHashNotFound = errors.New("target hash not found in audit history")

	// ErrTransactionFailed is returned when a database transaction fails
	ErrTransactionFailed = errors.New("transaction failed")

	// ErrInvalidCommand is returned when command data is invalid
	ErrInvalidCommand = errors.New("invalid command")
)

// UseCaseError wraps domain and infrastructure errors with context
type UseCaseError struct {
	Code      string                 // Error code for API responses
	Message   string                 // Human-readable message
	Cause     error                  // Underlying error
	Details   map[string]interface{} // Additional error context
	Retryable bool                   // Whether the operation can be retried
}

func (e *UseCaseError) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Cause)
	}
	return e.Message
}

func (e *UseCaseError) Unwrap() error {
	return e.Cause
}

// Error codes for API responses
const (
	ErrCodeNotFound          = "DECISION_NOT_FOUND"
	ErrCodeAlreadyExists     = "DECISION_ALREADY_EXISTS"
	ErrCodeValidationFailed  = "VALIDATION_FAILED"
	ErrCodeRollbackFailed    = "ROLLBACK_FAILED"
	ErrCodeTransactionFailed = "TRANSACTION_FAILED"
	ErrCodeInternalError     = "INTERNAL_ERROR"
	ErrCodeInvalidInput      = "INVALID_INPUT"
)

// NewNotFoundError creates a not found error
func NewNotFoundError(decisionName string) *UseCaseError {
	return &UseCaseError{
		Code:      ErrCodeNotFound,
		Message:   fmt.Sprintf("decision '%s' not found", decisionName),
		Cause:     ErrDecisionNotFound,
		Retryable: false,
		Details: map[string]interface{}{
			"decision_name": decisionName,
		},
	}
}

// NewAlreadyExistsError creates an already exists error
func NewAlreadyExistsError(decisionName string) *UseCaseError {
	return &UseCaseError{
		Code:      ErrCodeAlreadyExists,
		Message:   fmt.Sprintf("decision '%s' already exists", decisionName),
		Cause:     ErrDecisionAlreadyExists,
		Retryable: false,
		Details: map[string]interface{}{
			"decision_name": decisionName,
		},
	}
}

// NewValidationError creates a validation error from domain validation result
func NewValidationError(result decision.ValidationResult) *UseCaseError {
	details := make(map[string]interface{})
	errorMessages := make([]map[string]string, 0, len(result.Errors))

	for _, err := range result.Errors {
		errorMessages = append(errorMessages, map[string]string{
			"field":   err.Field,
			"message": err.Message,
		})
	}
	details["errors"] = errorMessages

	return &UseCaseError{
		Code:      ErrCodeValidationFailed,
		Message:   "validation failed",
		Cause:     ErrValidationFailed,
		Retryable: false,
		Details:   details,
	}
}

// NewRollbackError creates a rollback error
func NewRollbackError(decisionName, targetHash string, cause error) *UseCaseError {
	return &UseCaseError{
		Code:      ErrCodeRollbackFailed,
		Message:   fmt.Sprintf("failed to rollback decision '%s' to hash '%s'", decisionName, targetHash),
		Cause:     cause,
		Retryable: true,
		Details: map[string]interface{}{
			"decision_name": decisionName,
			"target_hash":   targetHash,
		},
	}
}

// NewTransactionError creates a transaction error
func NewTransactionError(operation string, cause error) *UseCaseError {
	return &UseCaseError{
		Code:      ErrCodeTransactionFailed,
		Message:   fmt.Sprintf("transaction failed during %s", operation),
		Cause:     cause,
		Retryable: true,
		Details: map[string]interface{}{
			"operation": operation,
		},
	}
}

// NewInternalError creates an internal error
func NewInternalError(message string, cause error) *UseCaseError {
	return &UseCaseError{
		Code:      ErrCodeInternalError,
		Message:   message,
		Cause:     cause,
		Retryable: true,
	}
}

// NewInvalidInputError creates an invalid input error
func NewInvalidInputError(field, message string) *UseCaseError {
	return &UseCaseError{
		Code:      ErrCodeInvalidInput,
		Message:   message,
		Cause:     ErrInvalidCommand,
		Retryable: false,
		Details: map[string]interface{}{
			"field": field,
		},
	}
}

// NewUseCaseError creates a generic use case error
func NewUseCaseError(code, message, details string) *UseCaseError {
	return &UseCaseError{
		Code:      code,
		Message:   message,
		Retryable: false,
		Details: map[string]interface{}{
			"details": details,
		},
	}
}

// IsNotFoundError checks if error is a not found error
func IsNotFoundError(err error) bool {
	var useCaseErr *UseCaseError
	if errors.As(err, &useCaseErr) {
		return useCaseErr.Code == ErrCodeNotFound
	}
	return errors.Is(err, ErrDecisionNotFound)
}

// IsAlreadyExistsError checks if error is an already exists error
func IsAlreadyExistsError(err error) bool {
	var useCaseErr *UseCaseError
	if errors.As(err, &useCaseErr) {
		return useCaseErr.Code == ErrCodeAlreadyExists
	}
	return errors.Is(err, ErrDecisionAlreadyExists)
}

// IsValidationError checks if error is a validation error
func IsValidationError(err error) bool {
	var useCaseErr *UseCaseError
	if errors.As(err, &useCaseErr) {
		return useCaseErr.Code == ErrCodeValidationFailed
	}
	return errors.Is(err, ErrValidationFailed)
}

// IsRetryable checks if the error is retryable
func IsRetryable(err error) bool {
	var useCaseErr *UseCaseError
	if errors.As(err, &useCaseErr) {
		return useCaseErr.Retryable
	}
	return false
}
