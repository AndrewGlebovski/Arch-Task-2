package shared

import "net/http"

type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
}

func (e *AppError) Error() string { return e.Message }

func NewAppError(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status}
}

var (
	ErrNotFound     = NewAppError("not_found", "resource not found", http.StatusNotFound)
	ErrInvalidInput = NewAppError("invalid_input", "invalid input", http.StatusBadRequest)
	ErrConflict     = NewAppError("conflict", "resource already exists", http.StatusConflict)
)
