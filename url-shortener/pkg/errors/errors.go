package errors

import (
	"fmt"
	"net/http"
)

type ErrorType string

const (
	ErrorTypeValidation   ErrorType = "VALIDATION_ERROR"
	ErrorTypeNotFound     ErrorType = "NOT_FOUND"
	ErrorTypeConflict     ErrorType = "CONFLICT"
	ErrorTypeInternal     ErrorType = "INTERNAL_ERROR"
	ErrorTypeUnauthorized ErrorType = "UNAUTHORIZED"
	ErrorTypeForbidden    ErrorType = "FORBIDDEN"
	ErrorTypeRateLimit    ErrorType = "RATE_LIMIT_EXCEEDED"
	ErrorTypeBadRequest   ErrorType = "BAD_REQUEST"
)

type ErrorCode string

const (
	// URL-related errors
	ErrorCodeURLNotFound ErrorCode = "URL_NOT_FOUND"
	ErrorCodeURLExpired  ErrorCode = "URL_EXPIRED"
	ErrorCodeInvalidURL  ErrorCode = "INVALID_URL"
	ErrorCodeURLTooLong  ErrorCode = "URL_TOO_LONG"
	ErrorCodeURLDeleted  ErrorCode = "URL_DELETED"
	ErrorCodeURLDisabled ErrorCode = "URL_DISABLED"

	// Short code errors
	ErrorCodeInvalidShortCode     ErrorCode = "INVALID_SHORT_CODE"
	ErrorCodeShortCodeTaken       ErrorCode = "SHORT_CODE_ALREADY_EXISTS"
	ErrorCodeShortCodeTooShort    ErrorCode = "SHORT_CODE_TOO_SHORT"
	ErrorCodeShortCodeTooLong     ErrorCode = "SHORT_CODE_TOO_LONG"
	ErrorCodeShortCodeInvalidChar ErrorCode = "SHORT_CODE_INVALID_CHARACTERS"

	// User-related errors
	ErrorCodeUserNotFound       ErrorCode = "USER_NOT_FOUND"
	ErrorCodeUserAlreadyExists  ErrorCode = "USER_ALREADY_EXISTS"
	ErrorCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrorCodeInvalidEmail       ErrorCode = "INVALID_EMAIL"
	ErrorCodeWeakPassword       ErrorCode = "WEAK_PASSWORD"

	// Authentication/Authorization errors
	ErrorCodeTokenExpired            ErrorCode = "TOKEN_EXPIRED"
	ErrorCodeTokenInvalid            ErrorCode = "TOKEN_INVALID"
	ErrorCodeTokenMissing            ErrorCode = "TOKEN_MISSING"
	ErrorCodeInsufficientPermissions ErrorCode = "INSUFFICIENT_PERMISSIONS"
	ErrorCodeUnauthorized            ErrorCode = "UNAUTHORIZED"

	// General errors
	ErrorCodeInvalidInput         ErrorCode = "INVALID_INPUT"
	ErrorCodeMissingField         ErrorCode = "MISSING_REQUIRED_FIELD"
	ErrorCodeInternalError        ErrorCode = "INTERNAL_ERROR"
	ErrorCodeCacheError           ErrorCode = "CACHE_ERROR"
	ErrorCodeExternalServiceError ErrorCode = "EXTERNAL_SERVICE_ERROR"

	// Rate limiting
	ErrorCodeTooManyRequests ErrorCode = "TOO_MANY_REQUESTS"
	ErrorCodeQuotaExceeded   ErrorCode = "QUOTA_EXCEEDED"
)

type AppError struct {
	Type       ErrorType
	Code       ErrorCode
	Message    string
	Details    map[string]interface{}
	StatusCode int
	Err        error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %s (caused by: %v)", e.Type, e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s: %s", e.Type, e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func (e *AppError) WithDetails(key string, value interface{}) *AppError {
	if e.Details == nil {
		e.Details = make(map[string]interface{})
	}

	e.Details[key] = value
	return e
}

func (e *AppError) WithError(err error) *AppError {
	e.Err = err
	return e
}

func NewValidationError(code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Type:       ErrorTypeValidation,
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusBadRequest,
	}
}

func NewNotFoundError(code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Type:       ErrorTypeNotFound,
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusNotFound,
	}
}

func NewConflictError(code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Type:       ErrorTypeConflict,
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusConflict,
	}
}

func NewUnauthorizedError(code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Type:       ErrorTypeUnauthorized,
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusUnauthorized,
	}
}

func NewForbiddenError(code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Type:       ErrorTypeForbidden,
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusForbidden,
	}
}

func NewInternalError(code ErrorCode, message string, err error) *AppError {
	return &AppError{
		Type:       ErrorTypeInternal,
		Code:       code,
		Message:    message,
		StatusCode: http.StatusInternalServerError,
		Err:        err,
	}
}

func NewRateLimitError(code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Type:       ErrorTypeRateLimit,
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusTooManyRequests,
	}
}

func NewBadRequestError(code ErrorCode, message string, details map[string]interface{}) *AppError {
	return &AppError{
		Type:       ErrorTypeBadRequest,
		Code:       code,
		Message:    message,
		Details:    details,
		StatusCode: http.StatusBadRequest,
	}
}
