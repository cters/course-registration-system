package errors

import (
	"errors"
	"fmt"
)

// Placeholder to force file rewrite

// Domain-specific errors for enrollment operations.
// These are business logic errors (not infrastructure errors like DB/RPC failures).
// They should be checked explicitly and returned to the client with appropriate HTTP status.

// ErrCreditLimitExceeded is returned when enrolling in a class would exceed
// the student's maximum allowed credits for the semester.
// HTTP Status: 409 Conflict
var ErrCreditLimitExceeded = errors.New("student credit limit exceeded")

// ErrClassFull is returned when trying to enroll in a class that has no available slots.
// HTTP Status: 409 Conflict
var ErrClassFull = errors.New("class is full")

// ErrAlreadyEnrolled is returned when the student is already enrolled in the class.
// HTTP Status: 409 Conflict
var ErrAlreadyEnrolled = errors.New("student already enrolled in this class")

// ErrAlreadyRegistered is returned when the student is already registered for this class
// (checked at transaction time to prevent race conditions).
// HTTP Status: 409 Conflict
var ErrAlreadyRegistered = errors.New("student already registered for this class")

// ErrInvalidState is returned when an operation is attempted on an entity
// in an invalid state (e.g., trying to change a cancelled registration).
// HTTP Status: 422 Unprocessable Entity
var ErrInvalidState = errors.New("invalid entity state for this operation")

// ErrRegistrationNotFound is returned when a registration record is not found.
// HTTP Status: 404 Not Found
var ErrRegistrationNotFound = errors.New("registration not found")

// ErrClassNotFound is returned when a class is not found in the course service.
// HTTP Status: 404 Not Found
var ErrClassNotFound = errors.New("class not found")

// ErrOptimisticLock is returned when a concurrent modification is detected
// (version mismatch during update).
// HTTP Status: 409 Conflict
var ErrOptimisticLock = errors.New("concurrent modification detected, please retry")

// IsBusinessError checks if an error is a domain business error.
// Useful for distinguishing business logic failures (safe to retry) from
// infrastructure failures (may need different handling).
func IsBusinessError(err error) bool {
	return errors.Is(err, ErrCreditLimitExceeded) ||
		errors.Is(err, ErrClassFull) ||
		errors.Is(err, ErrAlreadyEnrolled) ||
		errors.Is(err, ErrAlreadyRegistered) ||
		errors.Is(err, ErrInvalidState) ||
		errors.Is(err, ErrRegistrationNotFound) ||
		errors.Is(err, ErrClassNotFound) ||
		errors.Is(err, ErrOptimisticLock)
}

// WrappedError wraps a domain error with additional context.
type WrappedError struct {
	Err        error
	Context    string
	StatusCode int
}

// Error implements the error interface.
func (w *WrappedError) Error() string {
	if w.Context != "" {
		return fmt.Sprintf("%s: %v", w.Context, w.Err)
	}
	return w.Err.Error()
}

// Unwrap returns the underlying error.
func (w *WrappedError) Unwrap() error {
	return w.Err
}

// NewWrappedError creates a new wrapped error.
func NewWrappedError(err error, context string, statusCode int) *WrappedError {
	return &WrappedError{
		Err:        err,
		Context:    context,
		StatusCode: statusCode,
	}
}