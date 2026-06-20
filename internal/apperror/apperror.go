package apperror

import "net/http"

type AppError struct {
	Code    int
	Status  string
	Message string
	Err     error
}

func (e *AppError) Error() string {
	return e.Message
}

func NotFound(message string) *AppError {
	return &AppError{
		Code:    http.StatusNotFound,
		Status:  "NOT_FOUND",
		Message: message,
	}
}

func Conflict(message string) *AppError {
	return &AppError{
		Code:    http.StatusConflict,
		Status:  "DUPLICATE",
		Message: message,
	}
}

func BadRequest(message string) *AppError {
	return &AppError{
		Code:    http.StatusBadRequest,
		Status:  "VALIDATION_ERROR",
		Message: message,
	}
}
