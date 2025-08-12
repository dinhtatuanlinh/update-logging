package apperror

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// HTTPErrorResponse represents a standard HTTP error response
type HTTPErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

// HandleHTTPError handles an error in an HTTP handler
func HandleHTTPError(ctx *gin.Context, err error) {
	// Get the HTTP status code from the error
	httpCode := GetHTTPCode(err)

	// Create the error response
	response := HTTPErrorResponse{
		Error: GetErrorMessage(err),
	}

	// Add error code if available
	if errorCode := GetErrorCode(err); errorCode != "" {
		response.Code = errorCode
	}

	// Add internal error details only in local environment
	if isLocalEnvironment() {
		if appErr, ok := err.(*AppError); ok && appErr.Internal != nil {
			response.Details = appErr.Internal.Error()
		}
	}

	// Send the error response
	ctx.JSON(httpCode, response)
}

// HandleGRPCError handles an error in a gRPC handler
func HandleGRPCError(err error) error {
	// Get the gRPC status code from the error
	grpcCode := GetGRPCCode(err)

	// Create a gRPC status error
	return status.Error(grpcCode, GetErrorMessage(err))
}

// handles errors from gRPC services and converts them to appropriate AppError
func HandleGRPCServiceError(err error, message string, code codes.Code) error {
	switch code {
	case codes.InvalidArgument:
		return BadRequestError(message, err)
	case codes.NotFound:
		return NotFoundError(message, err)
	case codes.AlreadyExists:
		return ConflictError(message, err)
	case codes.PermissionDenied:
		return ForbiddenError(message, err)
	case codes.Unauthenticated:
		return UnauthorizedError(message, err)
	case codes.Unavailable:
		return ExternalServiceError(message, err)
	case codes.DeadlineExceeded:
		return ExternalTimeoutError(message, err)
	case codes.ResourceExhausted:
		return TooManyRequestsError(message, err)
	case codes.FailedPrecondition:
		return ResourceLockedError(message, err)
	case codes.Aborted:
		return ConflictError(message, err)
	case codes.OutOfRange:
		return BadRequestError(message, err)
	case codes.Unimplemented:
		return ServiceUnavailableError(message, err)
	case codes.Internal:
		return InternalServerError(message, err)
	case codes.DataLoss:
		return InternalServerError(message, err)
	default:
		return InternalServerError(message, err)
	}
}

// IsNotFoundError checks if an error is a not found error
func IsNotFoundError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.HTTPCode == http.StatusNotFound || appErr.GRPCCode == codes.NotFound
	}
	return false
}

// IsUnauthorizedError checks if an error is an unauthorized error
func IsUnauthorizedError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.HTTPCode == http.StatusUnauthorized || appErr.GRPCCode == codes.Unauthenticated
	}
	return false
}

// IsForbiddenError checks if an error is a forbidden error
func IsForbiddenError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.HTTPCode == http.StatusForbidden || appErr.GRPCCode == codes.PermissionDenied
	}
	return false
}

// IsBadRequestError checks if an error is a bad request error
func IsBadRequestError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.HTTPCode == http.StatusBadRequest || appErr.GRPCCode == codes.InvalidArgument
	}
	return false
}

// IsInternalServerError checks if an error is an internal server error
func IsInternalServerError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.HTTPCode == http.StatusInternalServerError || appErr.GRPCCode == codes.Internal
	}
	return false
}

// IsConflictError checks if an error is a conflict error
func IsConflictError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.HTTPCode == http.StatusConflict || appErr.GRPCCode == codes.AlreadyExists
	}
	return false
}

// IsValidationError checks if an error is a validation error
func IsValidationError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.ErrorCode == ErrCodeValidation
	}
	return false
}

// IsTokenError checks if an error is a token-related error
func IsTokenError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.ErrorCode == ErrCodeTokenExpired ||
			appErr.ErrorCode == ErrCodeTokenInvalid ||
			appErr.ErrorCode == ErrCodeTokenBlacklisted
	}
	return false
}

// IsDatabaseError checks if an error is a database error
func IsDatabaseError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.ErrorCode == ErrCodeDatabaseError ||
			appErr.ErrorCode == ErrCodeUniqueViolation ||
			appErr.ErrorCode == ErrCodeForeignKeyViolation
	}
	return false
}

// IsExternalServiceError checks if an error is an external service error
func IsExternalServiceError(err error) bool {
	if appErr, ok := err.(*AppError); ok {
		return appErr.ErrorCode == ErrCodeExternalService ||
			appErr.ErrorCode == ErrCodeExternalTimeout
	}
	return false
}

// AbortWithHTTPError aborts the request and sends an error response
func AbortWithHTTPError(ctx *gin.Context, err error) {
	// Get the HTTP status code from the error
	httpCode := GetHTTPCode(err)

	// Create the error response
	response := HTTPErrorResponse{
		Error: GetErrorMessage(err),
	}

	// Add error code if available
	if errorCode := GetErrorCode(err); errorCode != "" {
		response.Code = errorCode
	}

	// Add internal error details only in local environment
	if isLocalEnvironment() {
		if appErr, ok := err.(*AppError); ok && appErr.Internal != nil {
			response.Details = appErr.Internal.Error()
		}
	}

	// Abort the request and send the error response
	ctx.AbortWithStatusJSON(httpCode, response)
}
