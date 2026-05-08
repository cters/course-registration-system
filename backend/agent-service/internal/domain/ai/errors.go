package ai

import "fmt"

type ErrorCode string

const (
	ErrCodeTimeout             ErrorCode = "TIMEOUT"
	ErrCodeProviderUnavailable ErrorCode = "PROVIDER_UNAVAILABLE"
	ErrCodeNoFunctionCalls     ErrorCode = "NO_FUNCTION_CALLS"
	ErrCodeUnknown             ErrorCode = "UNKNOWN"
)

// Error is a typed AI provider error.
type Error struct {
	Code      ErrorCode
	Provider  string
	Message   string
	Retryable bool
	Cause     error
}

func (e *Error) Error() string {
	return fmt.Sprintf("[%s/%s] %s: %v", e.Provider, e.Code, e.Message, e.Cause)
}

func (e *Error) Unwrap() error {
	return e.Cause
}
