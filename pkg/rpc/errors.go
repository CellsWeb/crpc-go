package rpc

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"runtime/debug"

	"github.com/CellsWeb/crpc-go/v2/pkg/schema"
)

// Standard Error Codes matching the CellsWeb RPC protocol
const (
	ErrValidation         = "validation_error"
	ErrUnauthorized       = "unauthorized"
	ErrForbidden          = "forbidden"
	ErrNotFound           = "not_found"
	ErrFunctionNotFound   = "function_not_found"
	ErrInvalidBody        = "invalid_body"
	ErrInvalidContentType = "invalid_content_type"
	ErrPayloadTooLarge    = "payload_too_large"
	ErrConflict           = "conflict"
	ErrRateLimited        = "rate_limited"
	ErrTimeout            = "timeout"
	ErrInternal           = "internal_error"
	ErrSchemaMismatch     = "schema_mismatch"
)

// ValidationErrorDetail alias to schema.ValidationErrorDetail
type ValidationErrorDetail = schema.ValidationErrorDetail

// AppError represents a uniform business, validation, or operational RPC error
type AppError struct {
	Code    string                  `json:"code"`
	Message string                  `json:"message"`
	Details []ValidationErrorDetail `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	if len(e.Details) > 0 {
		return fmt.Sprintf("[%s] %s (%d field errors)", e.Code, e.Message, len(e.Details))
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// NewError creates a new AppError with code and message
func NewError(code, message string) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
	}
}

// NewValidationError creates an AppError with field-level schema validation details
func NewValidationError(message string, details []ValidationErrorDetail) *AppError {
	return &AppError{
		Code:    ErrValidation,
		Message: message,
		Details: details,
	}
}

const internalErrorMessage = "An unexpected error occurred on the server."

type panicFailure struct {
	value any
	stack []byte
}

func (e *panicFailure) Error() string { return fmt.Sprintf("panic: %v\n%s", e.value, e.stack) }

func recoveredPanic(value any) error { return &panicFailure{value: value, stack: debug.Stack()} }

// projectError is the common client boundary. AppError is the existing explicit
// operational error API; unexpected errors and internal_error details stay local.
// Never mutate a caller-owned error, which may be reused by concurrent requests.
func projectError(err error, requestID string) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) && appErr != nil && appErr.Code != ErrInternal {
		return appErr
	}
	log.Printf("[CRPC] requestId=%s internal_error: %v", requestID, err)
	return NewError(ErrInternal, internalErrorMessage)
}

// ResponseMeta contains request lifecycle tracing metadata
type ResponseMeta struct {
	RequestID  string  `json:"requestId"`
	DurationMs float64 `json:"durationMs"`
}

// ResponseEnvelope represents the uniform HTTP 200 JSON envelope
type ResponseEnvelope struct {
	Status  string                  `json:"status"`            // "ok" or "error"
	Data    any                     `json:"data,omitempty"`    // Present on status == "ok"
	Code    string                  `json:"code,omitempty"`    // Present on status == "error"
	Message string                  `json:"message,omitempty"` // Present on status == "error"
	Details []ValidationErrorDetail `json:"details,omitempty"` // Present on status == "error"
	Meta    ResponseMeta            `json:"meta"`
}

// ToJSON serializes the envelope into bytes
func (r *ResponseEnvelope) ToJSON() ([]byte, error) {
	return json.Marshal(r)
}
