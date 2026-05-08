package response

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
)

const (
	// Authentication & Authorization
	ErrUnauthorized     = "UNAUTHORIZED"
	ErrInvalidToken     = "INVALID_TOKEN"
	ErrInsufficientPerm = "INSUFFICIENT_PERMISSIONS"

	// System & Validation
	ErrValidationFailed    = "VALIDATION_FAILED"
	ErrResourceNotFound    = "RESOURCE_NOT_FOUND"
	ErrInternalServer      = "INTERNAL_SERVER_ERROR"
	ErrConflict            = "RESOURCE_CONFLICT"
	ErrServiceUnavailable  = "SERVICE_UNAVAILABLE"
)

const HeaderRequestID = "X-Request-ID"

type APIError struct {
	// HTTP status code (không serialize ra JSON)
	StatusCode int `json:"-"`

	// Machine-readable error code
	// enums: UNAUTHORIZED,INVALID_TOKEN,INSUFFICIENT_PERMISSIONS,VALIDATION_FAILED,RESOURCE_NOT_FOUND,INTERNAL_SERVER_ERROR,RESOURCE_CONFLICT
	Code string `json:"code" example:"VALIDATION_FAILED"`

	// Human-readable message (ngắn gọn)
	Message string `json:"message" example:"Request validation failed"`

	// Additional context dành cho AI agent (tự do kiểu)
	Details interface{} `json:"details,omitempty"`

	// Correlation id cho trace
	RequestID string `json:"request_id,omitempty" example:"req_20250101T010203Z_3f2a4c1b0d8e7f65"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s (%d) %s: %s [rid:%s]",
		http.StatusText(e.StatusCode), e.StatusCode, e.Code, e.Message, e.RequestID)
}

// Unwrap hỗ trợ errors.Is/As nếu Details chứa error gốc.
func (e *APIError) Unwrap() error {
	if err, ok := e.Details.(error); ok {
		return err
	}
	return nil
}

// WithRequestID gắn request id (chainable).
func (e *APIError) WithRequestID(rid string) *APIError {
	e.RequestID = rid
	return e
}

func NewValidationError(details interface{}) *APIError {
	return &APIError{
		StatusCode: http.StatusBadRequest,
		Code:       ErrValidationFailed,
		Message:    "Request validation failed",
		Details:    details,
	}
}

func NewUnauthorizedError(reason string) *APIError {
	return &APIError{
		StatusCode: http.StatusUnauthorized,
		Code:       ErrUnauthorized,
		Message:    "Authentication required",
		Details:    reason,
	}
}

func NewNotFoundError(resource string) *APIError {
	return &APIError{
		StatusCode: http.StatusNotFound,
		Code:       ErrResourceNotFound,
		Message:    "Resource not found",
		Details:    resource,
	}
}

func NewConflictError(details string) *APIError {
	return &APIError{
		StatusCode: http.StatusConflict,
		Code:       ErrConflict,
		Message:    details,
		Details:    details,
	}
}

// func NewConflictError(details interface{}) *APIError {
// 	return &APIError{
// 		StatusCode: http.StatusConflict,
// 		Code:       ErrConflict,
// 		Message:    "Resource conflict",
// 		Details:    details,
// 	}
// }

func NewInternalServerError(err error) *APIError {
	return &APIError{
		StatusCode: http.StatusInternalServerError,
		Code:       ErrInternalServer,
		Message:    "Internal server error",
		Details:    err,
	}
}

func NewServiceUnavailableError(reason string) *APIError {
	return &APIError{
		StatusCode: http.StatusServiceUnavailable,
		Code:       ErrServiceUnavailable,
		Message:    "Service temporarily unavailable",
		Details:    reason,
	}
}

func NewAPIError(statusCode int, code, message string, details interface{}) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Code:       code,
		Message:    message,
		Details:    details,
	}
}

func NewAPIErrorf(statusCode int, code, format string, a ...interface{}) *APIError {
	return &APIError{
		StatusCode: statusCode,
		Code:       code,
		Message:    fmt.Sprintf(format, a...),
	}
}

// AsAPIError: nếu err đã là *APIError thì trả về luôn, ngược lại bọc 500.
func AsAPIError(err error) *APIError {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr
	}
	return NewInternalServerError(err)
}

// =====================
// ID generation (secure)
// =====================

func generateSecureID(nBytes int) string {
	b := make([]byte, nBytes)
	if _, err := rand.Read(b); err != nil {
		// fallback hiếm (không nên xảy ra)
		return "rnd_fallback"
	}
	return hex.EncodeToString(b)
}
