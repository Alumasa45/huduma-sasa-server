package util

import (
	"encoding/json"
	"net/http"
)

// StandardResponse is the base structure for all API responses
type StandardResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   *ErrorInfo  `json:"error,omitempty"`
	Meta    *Meta       `json:"meta,omitempty"`
}

// ErrorInfo contains detailed error information
type ErrorInfo struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Details map[string]string `json:"details,omitempty"`
}

// Meta contains pagination and other metadata
type Meta struct {
	Page       int `json:"page,omitempty"`
	PerPage    int `json:"per_page,omitempty"`
	Total      int `json:"total,omitempty"`
	TotalPages int `json:"total_pages,omitempty"`
}

// Error codes
const (
	ErrCodeBadRequest          = "BAD_REQUEST"
	ErrCodeUnauthorized        = "UNAUTHORIZED"
	ErrCodeForbidden           = "FORBIDDEN"
	ErrCodeNotFound            = "NOT_FOUND"
	ErrCodeConflict            = "CONFLICT"
	ErrCodeValidationFailed    = "VALIDATION_FAILED"
	ErrCodeInternalServer      = "INTERNAL_SERVER_ERROR"
	ErrCodeInvalidCredentials  = "INVALID_CREDENTIALS"
	ErrCodeTokenExpired        = "TOKEN_EXPIRED"
	ErrCodeTokenInvalid        = "TOKEN_INVALID"
	ErrCodeTenantNotActive     = "TENANT_NOT_ACTIVE"
	ErrCodeUserAlreadyExists   = "USER_ALREADY_EXISTS"
	ErrCodeTenantAlreadyExists = "TENANT_ALREADY_EXISTS"
)

// SuccessResponse sends a successful JSON response
func SuccessResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := StandardResponse{
		Success: true,
		Data:    data,
	}

	json.NewEncoder(w).Encode(response)
}

// SuccessResponseWithMeta sends a successful JSON response with metadata
func SuccessResponseWithMeta(w http.ResponseWriter, statusCode int, data interface{}, meta *Meta) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := StandardResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}

	json.NewEncoder(w).Encode(response)
}

// ErrorResponse sends an error JSON response
func ErrorResponse(w http.ResponseWriter, statusCode int, errorCode, message string, details map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := StandardResponse{
		Success: false,
		Error: &ErrorInfo{
			Code:    errorCode,
			Message: message,
			Details: details,
		},
	}

	json.NewEncoder(w).Encode(response)
}

// Common error response helpers

func BadRequestError(w http.ResponseWriter, message string, details map[string]string) {
	ErrorResponse(w, http.StatusBadRequest, ErrCodeBadRequest, message, details)
}

func ValidationError(w http.ResponseWriter, message string, details map[string]string) {
	ErrorResponse(w, http.StatusBadRequest, ErrCodeValidationFailed, message, details)
}

func UnauthorizedError(w http.ResponseWriter, message string) {
	ErrorResponse(w, http.StatusUnauthorized, ErrCodeUnauthorized, message, nil)
}

func InvalidCredentialsError(w http.ResponseWriter) {
	ErrorResponse(w, http.StatusUnauthorized, ErrCodeInvalidCredentials, "Invalid credentials", nil)
}

func TokenExpiredError(w http.ResponseWriter) {
	ErrorResponse(w, http.StatusUnauthorized, ErrCodeTokenExpired, "Token has expired", nil)
}

func TokenInvalidError(w http.ResponseWriter) {
	ErrorResponse(w, http.StatusUnauthorized, ErrCodeTokenInvalid, "Invalid or malformed token", nil)
}

func ForbiddenError(w http.ResponseWriter, message string) {
	ErrorResponse(w, http.StatusForbidden, ErrCodeForbidden, message, nil)
}

func NotFoundError(w http.ResponseWriter, resource string) {
	ErrorResponse(w, http.StatusNotFound, ErrCodeNotFound, resource+" not found", nil)
}

func ConflictError(w http.ResponseWriter, errorCode, message string) {
	ErrorResponse(w, http.StatusConflict, errorCode, message, nil)
}

func InternalServerError(w http.ResponseWriter, message string) {
	if message == "" {
		message = "An internal server error occurred"
	}
	ErrorResponse(w, http.StatusInternalServerError, ErrCodeInternalServer, message, nil)
}

func TenantNotActiveError(w http.ResponseWriter) {
	ErrorResponse(w, http.StatusForbidden, ErrCodeTenantNotActive, "Tenant is not active", nil)
}

// CreatedResponse sends a 201 Created response
func CreatedResponse(w http.ResponseWriter, data interface{}) {
	SuccessResponse(w, http.StatusCreated, data)
}

// OKResponse sends a 200 OK response
func OKResponse(w http.ResponseWriter, data interface{}) {
	SuccessResponse(w, http.StatusOK, data)
}

// NoContentResponse sends a 204 No Content response
func NoContentResponse(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}
