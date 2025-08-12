package apperror

import (
	"fmt"
	"os"

	"google.golang.org/grpc/codes"
)

// AppError represents an application error with HTTP and gRPC status codes
type AppError struct {
	// Message is the user-friendly error message
	Message string
	// HTTPCode is the HTTP status code
	HTTPCode int
	// GRPCCode is the gRPC status code
	GRPCCode codes.Code
	// Internal is the original error (if any)
	Internal error
	// ErrorCode is a unique identifier for the error type
	ErrorCode string
}

// isLocalEnvironment checks if the current environment is local
func isLocalEnvironment() bool {
	return os.Getenv("ENV") == "local"
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Internal != nil && isLocalEnvironment() {
		return fmt.Sprintf("%s | internal: %v", e.Message, e.Internal)
	}
	return e.Message
}

// New creates a new AppError with the given parameters
func New(message string, httpCode int, grpcCode codes.Code, internal error) *AppError {
	return &AppError{
		Message:  message,
		HTTPCode: httpCode,
		GRPCCode: grpcCode,
		Internal: internal,
	}
}

// NewWithCode creates a new AppError with an error code
func NewWithCode(message string, httpCode int, grpcCode codes.Code, errorCode string, internal error) *AppError {
	return &AppError{
		Message:   message,
		HTTPCode:  httpCode,
		GRPCCode:  grpcCode,
		ErrorCode: errorCode,
		Internal:  internal,
	}
}

// Wrap wraps an existing error with additional context
func Wrap(err error, message string, httpCode int, grpcCode codes.Code) *AppError {
	return &AppError{
		Message:  message,
		HTTPCode: httpCode,
		GRPCCode: grpcCode,
		Internal: err,
	}
}

// WrapWithCode wraps an existing error with additional context and an error code
func WrapWithCode(err error, message string, httpCode int, grpcCode codes.Code, errorCode string) *AppError {
	return &AppError{
		Message:   message,
		HTTPCode:  httpCode,
		GRPCCode:  grpcCode,
		ErrorCode: errorCode,
		Internal:  err,
	}
}

// IsAppError checks if an error is an AppError
func IsAppError(err error) bool {
	_, ok := err.(*AppError)
	return ok
}

// FromError converts a standard error to an AppError if it's not already one
func FromError(err error, defaultMessage string, defaultHTTPCode int, defaultGRPCCode codes.Code) *AppError {
	if appErr, ok := err.(*AppError); ok {
		return appErr
	}

	return New(defaultMessage, defaultHTTPCode, defaultGRPCCode, err)
}

// GetHTTPCode returns the HTTP status code from an error
func GetHTTPCode(err error) int {
	if appErr, ok := err.(*AppError); ok {
		return appErr.HTTPCode
	}
	return 500 // Default to Internal Server Error
}

// GetGRPCCode returns the gRPC status code from an error
func GetGRPCCode(err error) codes.Code {
	if appErr, ok := err.(*AppError); ok {
		return appErr.GRPCCode
	}
	return codes.Internal // Default to Internal
}

// GetErrorMessage returns the error message from an error
func GetErrorMessage(err error) string {
	if appErr, ok := err.(*AppError); ok {
		return appErr.Message
	}
	return err.Error()
}

// GetErrorCode returns the error code from an error
func GetErrorCode(err error) string {
	if appErr, ok := err.(*AppError); ok {
		return appErr.ErrorCode
	}
	return ""
}
