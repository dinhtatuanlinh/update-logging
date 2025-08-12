package apperror

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc/codes"
)

// ExampleUseCase demonstrates how to use the apperror package in a usecase
func ExampleUseCase(ctx context.Context, userID string) (interface{}, error) {
	// Example: User not found
	if userID == "" {
		return nil, NotFoundError("User not found", nil)
	}

	// Example: Database error
	dbErr := errors.New("connection refused")
	if dbErr != nil {
		return nil, DatabaseError("Failed to connect to database", dbErr)
	}

	// Example: Validation error
	if len(userID) < 3 {
		return nil, ValidationError("User ID must be at least 3 characters", nil)
	}

	// Example: Unauthorized error
	if userID == "admin" {
		return nil, UnauthorizedError("User is not authorized", nil)
	}

	// Example: Forbidden error
	if userID == "guest" {
		return nil, ForbiddenError("User does not have permission", nil)
	}

	// Example: Conflict error
	if userID == "existing" {
		return nil, ConflictError("User already exists", nil)
	}

	// Example: Token error
	if userID == "expired" {
		return nil, TokenExpiredError("Token has expired", nil)
	}

	// Example: External service error
	if userID == "service" {
		return nil, ExternalServiceError("External service is unavailable", nil)
	}

	// Example: Too many requests
	if userID == "rate" {
		return nil, TooManyRequestsError("Too many requests", nil)
	}

	// Example: Service unavailable
	if userID == "unavailable" {
		return nil, ServiceUnavailableError("Service is temporarily unavailable", nil)
	}

	// Example: Custom error with code
	return nil, NewWithCode("Custom error", http.StatusBadRequest, codes.InvalidArgument, "CUSTOM_ERROR", nil)
}

// ExampleHTTPHandler demonstrates how to use the apperror package in an HTTP handler
func ExampleHTTPHandler(ctx *gin.Context) {
	userID := ctx.Param("userID")

	result, err := ExampleUseCase(ctx, userID)
	if err != nil {
		// Handle the error using the apperror package
		HandleHTTPError(ctx, err)
		return
	}

	ctx.JSON(http.StatusOK, result)
}

// ExampleGRPCHandler demonstrates how to use the apperror package in a gRPC handler
func ExampleGRPCHandler(ctx context.Context, userID string) (interface{}, error) {
	result, err := ExampleUseCase(ctx, userID)
	if err != nil {
		// Handle the error using the apperror package
		return nil, HandleGRPCError(err)
	}

	return result, nil
}

// ExampleErrorChecking demonstrates how to check error types
//func ExampleErrorChecking(err error) {
//	if IsNotFoundError(err) {
//		// Handle not found error
//	}
//
//	if IsUnauthorizedError(err) {
//		// Handle unauthorized error
//	}
//
//	if IsForbiddenError(err) {
//		// Handle forbidden error
//	}
//
//	if IsBadRequestError(err) {
//		// Handle bad request error
//	}
//
//	if IsInternalServerError(err) {
//		// Handle internal server error
//	}
//
//	if IsConflictError(err) {
//		// Handle conflict error
//	}
//
//	if IsValidationError(err) {
//		// Handle validation error
//	}
//
//	if IsTokenError(err) {
//		// Handle token error
//	}
//
//	if IsDatabaseError(err) {
//		// Handle database error
//	}
//
//	if IsExternalServiceError(err) {
//		// Handle external service error
//	}
//}

// ExampleErrorInformation demonstrates how to get error information
func ExampleErrorInformation(err error) {
	// Get HTTP status code
	httpCode := GetHTTPCode(err)

	// Get gRPC status code
	grpcCode := GetGRPCCode(err)

	// Get error message
	message := GetErrorMessage(err)

	// Get error code
	code := GetErrorCode(err)

	// Use the error information
	_ = httpCode
	_ = grpcCode
	_ = message
	_ = code
}
