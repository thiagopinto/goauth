package apperror

import (
	"fmt"
	"net/http"
)

// AppError is the base interface for all custom application errors.
type AppError interface {
	Error() string
	StatusCode() int
	Is(target error) bool
	Unwrap() error
}

// BaseError implements the AppError interface.
type BaseError struct {
	Msg  string
	Code int
	Err  error
}

func (e *BaseError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Msg, e.Err)
	}
	return e.Msg
}

func (e *BaseError) StatusCode() int {
	return e.Code
}

func (e *BaseError) Is(target error) bool {
	_, ok := target.(AppError)
	return ok
}

func (e *BaseError) Unwrap() error {
	return e.Err
}

// ErrorResponse represents a generic error response structure.
type ErrorResponse struct {
	Message string `json:"message"`
	Code    int    `json:"code"`
}

// New creates a new generic application error.
func New(statusCode int, message string, err error) AppError {
	return &BaseError{Msg: message, Code: statusCode, Err: err}
}

// BadRequestError represents a 400 Bad Request error.
type BadRequestError struct {
	BaseError
}

func NewBadRequest(message string, err error) AppError {
	return &BadRequestError{BaseError{Msg: message, Code: http.StatusBadRequest, Err: err}}
}

// UnauthorizedError represents a 401 Unauthorized error.
type UnauthorizedError struct {
	BaseError
}

func NewUnauthorized(message string, err error) AppError {
	return &UnauthorizedError{BaseError{Msg: message, Code: http.StatusUnauthorized, Err: err}}
}

// ForbiddenError represents a 403 Forbidden error.
type ForbiddenError struct {
	BaseError
}

func NewForbidden(message string, err error) AppError {
	return &ForbiddenError{BaseError{Msg: message, Code: http.StatusForbidden, Err: err}}
}

// NotFoundError represents a 404 Not Found error.
type NotFoundError struct {
	BaseError
}

func NewNotFound(message string, err error) AppError {
	return &NotFoundError{BaseError{Msg: message, Code: http.StatusNotFound, Err: err}}
}

// ConflictError represents a 409 Conflict error.
type ConflictError struct {
	BaseError
}

func NewConflict(message string, err error) AppError {
	return &ConflictError{BaseError{Msg: message, Code: http.StatusConflict, Err: err}}
}

// InternalServerError represents a 500 Internal Server Error.
type InternalServerError struct {
	BaseError
}

func NewInternalServer(message string, err error) AppError {
	return &InternalServerError{BaseError{Msg: message, Code: http.StatusInternalServerError, Err: err}}
}

// ValidationError represents a 422 Unprocessable Entity error due to validation.
type ValidationError struct {
	BaseError
	ValidationErrors map[string]interface{}
}

func NewValidation(message string, validationErrors map[string]interface{}, err error) AppError {
	return &ValidationError{BaseError{Msg: message, Code: http.StatusUnprocessableEntity, Err: err}, validationErrors}
}