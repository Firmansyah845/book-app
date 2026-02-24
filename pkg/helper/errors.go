package helper

import "net/http"

// AppError represents a structured application error with HTTP status code.
type AppError struct {
	Code    int    // HTTP status code
	Message string // User-facing error message
}

func (e *AppError) Error() string {
	return e.Message
}

// Pre-defined errors for common scenarios.

func ErrNotFound(entity string) *AppError {
	return &AppError{Code: http.StatusNotFound, Message: entity + " not found"}
}

func ErrConflict(message string) *AppError {
	return &AppError{Code: http.StatusConflict, Message: message}
}

func ErrBadRequest(message string) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: message}
}

func ErrUnauthorized(message string) *AppError {
	return &AppError{Code: http.StatusUnauthorized, Message: message}
}

func ErrInternal(message string) *AppError {
	return &AppError{Code: http.StatusInternalServerError, Message: message}
}
