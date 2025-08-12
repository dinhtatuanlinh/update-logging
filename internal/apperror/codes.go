package apperror

import (
	"net/http"

	"google.golang.org/grpc/codes"
)

// Common error codes
const (
	// Generic error codes
	ErrCodeInternalServer     = "INTERNAL_SERVER_ERROR"
	ErrCodeBadRequest         = "BAD_REQUEST"
	ErrCodeUnauthorized       = "UNAUTHORIZED"
	ErrCodeForbidden          = "FORBIDDEN"
	ErrCodeNotFound           = "NOT_FOUND"
	ErrCodeValidation         = "VALIDATION_ERROR"
	ErrCodeConflict           = "CONFLICT"
	ErrCodeTooManyRequests    = "TOO_MANY_REQUESTS"
	ErrCodeServiceUnavailable = "SERVICE_UNAVAILABLE"

	// Authentication and authorization
	ErrCodeInvalidCredentials      = "INVALID_CREDENTIALS"
	ErrCodeTokenExpired            = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid            = "TOKEN_INVALID"
	ErrCodeTokenBlacklisted        = "TOKEN_BLACKLISTED"
	ErrCodeInsufficientPermissions = "INSUFFICIENT_PERMISSIONS"

	// Resource errors
	ErrCodeResourceNotFound = "RESOURCE_NOT_FOUND"
	ErrCodeResourceConflict = "RESOURCE_CONFLICT"
	ErrCodeResourceLocked   = "RESOURCE_LOCKED"

	// Database errors
	ErrCodeDatabaseError       = "DATABASE_ERROR"
	ErrCodeUniqueViolation     = "UNIQUE_VIOLATION"
	ErrCodeForeignKeyViolation = "FOREIGN_KEY_VIOLATION"

	// External service errors
	ErrCodeExternalService = "EXTERNAL_SERVICE_ERROR"
	ErrCodeExternalTimeout = "EXTERNAL_TIMEOUT"
)

// Helper functions for creating common error types

// InternalServerError creates an internal server error
func InternalServerError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusInternalServerError, codes.Internal, ErrCodeInternalServer, err)
}

// BadRequestError creates a bad request error
func BadRequestError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusBadRequest, codes.InvalidArgument, ErrCodeBadRequest, err)
}

// UnauthorizedError creates an unauthorized error
func UnauthorizedError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusUnauthorized, codes.Unauthenticated, ErrCodeUnauthorized, err)
}

// ForbiddenError creates a forbidden error
func ForbiddenError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusForbidden, codes.PermissionDenied, ErrCodeForbidden, err)
}

// NotFoundError creates a not found error
func NotFoundError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusNotFound, codes.NotFound, ErrCodeNotFound, err)
}

// ValidationError creates a validation error
func ValidationError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusBadRequest, codes.InvalidArgument, ErrCodeValidation, err)
}

// ConflictError creates a conflict error
func ConflictError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusConflict, codes.AlreadyExists, ErrCodeConflict, err)
}

// TooManyRequestsError creates a too many requests error
func TooManyRequestsError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusTooManyRequests, codes.ResourceExhausted, ErrCodeTooManyRequests, err)
}

// ServiceUnavailableError creates a service unavailable error
func ServiceUnavailableError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusServiceUnavailable, codes.Unavailable, ErrCodeServiceUnavailable, err)
}

// InvalidCredentialsError creates an invalid credentials error
func InvalidCredentialsError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusUnauthorized, codes.Unauthenticated, ErrCodeInvalidCredentials, err)
}

// TokenExpiredError creates a token expired error
func TokenExpiredError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusUnauthorized, codes.Unauthenticated, ErrCodeTokenExpired, err)
}

// TokenInvalidError creates a token invalid error
func TokenInvalidError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusUnauthorized, codes.Unauthenticated, ErrCodeTokenInvalid, err)
}

// TokenBlacklistedError creates a token blacklisted error
func TokenBlacklistedError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusUnauthorized, codes.Unauthenticated, ErrCodeTokenBlacklisted, err)
}

// InsufficientPermissionsError creates an insufficient permissions error
func InsufficientPermissionsError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusForbidden, codes.PermissionDenied, ErrCodeInsufficientPermissions, err)
}

// ResourceNotFoundError creates a resource not found error
func ResourceNotFoundError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusNotFound, codes.NotFound, ErrCodeResourceNotFound, err)
}

// ResourceConflictError creates a resource conflict error
func ResourceConflictError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusConflict, codes.AlreadyExists, ErrCodeResourceConflict, err)
}

// ResourceLockedError creates a resource locked error
func ResourceLockedError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusLocked, codes.FailedPrecondition, ErrCodeResourceLocked, err)
}

// DatabaseError creates a database error
func DatabaseError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusInternalServerError, codes.Internal, ErrCodeDatabaseError, err)
}

// UniqueViolationError creates a unique violation error
func UniqueViolationError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusConflict, codes.AlreadyExists, ErrCodeUniqueViolation, err)
}

// ForeignKeyViolationError creates a foreign key violation error
func ForeignKeyViolationError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusBadRequest, codes.InvalidArgument, ErrCodeForeignKeyViolation, err)
}

// ExternalServiceError creates an external service error
func ExternalServiceError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusBadGateway, codes.Unavailable, ErrCodeExternalService, err)
}

// ExternalTimeoutError creates an external timeout error
func ExternalTimeoutError(message string, err error) *AppError {
	return NewWithCode(message, http.StatusGatewayTimeout, codes.DeadlineExceeded, ErrCodeExternalTimeout, err)
}
