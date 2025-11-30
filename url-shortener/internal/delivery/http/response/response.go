package response

import (
	"net/http"

	apperrors "github.com/hriady/url-shortener/pkg/errors"
	jsoniter "github.com/json-iterator/go"
)

type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
}

type ErrorInfo struct {
	Type    apperrors.ErrorType    `json:"type"`
	Code    apperrors.ErrorCode    `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

type PaginationMeta struct {
	Page       int32 `json:"page"`
	PerPage    int32 `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int32 `json:"total_pages"`
}

type PaginatedResponse struct {
	Response
	Meta PaginationMeta `json:"meta"`
}

func JSON(w http.ResponseWriter, statusCode int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	jsoniter.NewEncoder(w).Encode(payload)
}

func Success(w http.ResponseWriter, message string, data interface{}) {
	resp := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	JSON(w, http.StatusOK, resp)
}

func Created(w http.ResponseWriter, message string, data interface{}) {
	resp := Response{
		Success: true,
		Message: message,
		Data:    data,
	}
	JSON(w, http.StatusCreated, resp)
}

func FromAppError(w http.ResponseWriter, appErr *apperrors.AppError) {
	resp := Response{
		Success: false,
		Error: &ErrorInfo{
			Type:    appErr.Type,
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
	}
	JSON(w, appErr.StatusCode, resp)
}

func Error(w http.ResponseWriter, statusCode int, errType apperrors.ErrorType, code apperrors.ErrorCode, message string, details map[string]interface{}) {
	resp := Response{
		Success: false,
		Error: &ErrorInfo{
			Type:    errType,
			Code:    code,
			Message: message,
			Details: details,
		},
	}
	JSON(w, statusCode, resp)
}

func BadRequest(w http.ResponseWriter, message string, details map[string]interface{}) {
	Error(w, http.StatusBadRequest, apperrors.ErrorTypeBadRequest, apperrors.ErrorCodeInvalidInput, message, details)
}

func InternalServerError(w http.ResponseWriter, message string, details map[string]interface{}) {
	Error(w, http.StatusInternalServerError, apperrors.ErrorTypeInternal, apperrors.ErrorCodeInternalError, message, details)
}

func Unauthorized(w http.ResponseWriter, message string, details map[string]interface{}) {
	Error(w, http.StatusUnauthorized, apperrors.ErrorTypeUnauthorized, apperrors.ErrorCodeUnauthorized, message, details)
}

func URLNotFound(w http.ResponseWriter, message string, details map[string]interface{}) {
	Error(w, http.StatusNotFound, apperrors.ErrorTypeNotFound, apperrors.ErrorCodeURLNotFound, message, details)
}

func Paginated(w http.ResponseWriter, message string, data interface{}, meta PaginationMeta) {
	resp := PaginatedResponse{
		Response: Response{
			Success: true,
			Message: message,
			Data:    data,
		},
		Meta: meta,
	}
	JSON(w, http.StatusOK, resp)
}
