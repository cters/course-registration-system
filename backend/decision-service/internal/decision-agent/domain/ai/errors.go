package ai

import "fmt"

// ErrorCode is a stable, typed identifier for AI provider failures.
// Handlers map these codes to HTTP status codes — never match on error strings.
type ErrorCode string

const (
	ErrCodeTimeout             ErrorCode = "timeout"
	ErrCodeProviderUnavailable ErrorCode = "provider_unavailable"
	ErrCodeInvalidToolCall     ErrorCode = "invalid_tool_call"
	ErrCodeNoFunctionCalls     ErrorCode = "no_function_calls"
	ErrCodeUnknown             ErrorCode = "unknown"
)

// Error wraps an AI provider failure with a stable code, provider name,
// retryability hint, and the original cause.
type Error struct {
	Code      ErrorCode
	Provider  string
	Message   string
	Retryable bool
	Cause     error
}

func (e *Error) Error() string {
	if e.Cause != nil {
		return fmt.Sprintf("[%s/%s] %s: %v", e.Provider, e.Code, e.Message, e.Cause)
	}
	return fmt.Sprintf("[%s/%s] %s", e.Provider, e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Cause }
