package models

import "net/http"

// ErrorCode represents specific error types
type ErrorCode string

const (
	// Account related errors
	ErrCodeAccountNotFound      ErrorCode = "ACCOUNT_NOT_FOUND"
	ErrCodeAccountAlreadyExists ErrorCode = "ACCOUNT_ALREADY_EXISTS"
	ErrCodeInvalidAccountID     ErrorCode = "INVALID_ACCOUNT_ID"
	ErrCodeInvalidBalance       ErrorCode = "INVALID_BALANCE"

	// Transaction related errors
	ErrCodeInsufficientBalance    ErrorCode = "INSUFFICIENT_BALANCE"
	ErrCodeInvalidAmount          ErrorCode = "INVALID_AMOUNT"
	ErrCodeSameAccount            ErrorCode = "SAME_ACCOUNT"
	ErrCodeConcurrentModification ErrorCode = "CONCURRENT_MODIFICATION"
	ErrCodeTransactionFailed      ErrorCode = "TRANSACTION_FAILED"

	// General errors
	ErrCodeInvalidRequest ErrorCode = "INVALID_REQUEST"
	ErrCodeInternalError  ErrorCode = "INTERNAL_ERROR"
)

// ErrorResponse represents a structured error response
type ErrorResponse struct {
	Error   string    `json:"error"`
	Code    ErrorCode `json:"code"`
	Message string    `json:"message,omitempty"`
}

// NewErrorResponse creates a new error response
func NewErrorResponse(code ErrorCode, message string) ErrorResponse {
	return ErrorResponse{
		Error:   message,
		Code:    code,
		Message: message,
	}
}

// AppError represents a custom application error with error code and HTTP status
type AppError struct {
	Code           ErrorCode
	Message        string
	HTTPStatus     int
	Err            error // underlying error for wrapping
	TelemetryLabel string // label for telemetry metrics
}

// Error implements the error interface
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap implements error unwrapping for errors.Is and errors.As
func (e *AppError) Unwrap() error {
	return e.Err
}

// ToErrorResponse converts AppError to ErrorResponse
func (e *AppError) ToErrorResponse() ErrorResponse {
	return ErrorResponse{
		Error:   e.Message,
		Code:    e.Code,
		Message: e.Message,
	}
}

// Error constructors for common errors

// Account errors
func NewAccountNotFoundError(accountID int64) *AppError {
	return &AppError{
		Code:           ErrCodeAccountNotFound,
		Message:        "Account not found",
		HTTPStatus:     http.StatusNotFound,
		TelemetryLabel: "account_not_found",
	}
}

func NewAccountAlreadyExistsError(accountID int64) *AppError {
	return &AppError{
		Code:           ErrCodeAccountAlreadyExists,
		Message:        "Account already exists",
		HTTPStatus:     http.StatusConflict,
		TelemetryLabel: "account_already_exists",
	}
}

func NewInvalidAccountIDError(message string) *AppError {
	return &AppError{
		Code:           ErrCodeInvalidAccountID,
		Message:        message,
		HTTPStatus:     http.StatusBadRequest,
		TelemetryLabel: "invalid_account_id",
	}
}

func NewInvalidBalanceError(message string) *AppError {
	return &AppError{
		Code:           ErrCodeInvalidBalance,
		Message:        message,
		HTTPStatus:     http.StatusBadRequest,
		TelemetryLabel: "invalid_balance",
	}
}

// Transaction errors
func NewInsufficientBalanceError() *AppError {
	return &AppError{
		Code:           ErrCodeInsufficientBalance,
		Message:        "Insufficient balance in source account",
		HTTPStatus:     http.StatusBadRequest,
		TelemetryLabel: "insufficient_balance",
	}
}

func NewInvalidAmountError(message string) *AppError {
	return &AppError{
		Code:           ErrCodeInvalidAmount,
		Message:        message,
		HTTPStatus:     http.StatusBadRequest,
		TelemetryLabel: "invalid_amount",
	}
}

func NewSameAccountError() *AppError {
	return &AppError{
		Code:           ErrCodeSameAccount,
		Message:        "Source and destination accounts must be different",
		HTTPStatus:     http.StatusBadRequest,
		TelemetryLabel: "same_account",
	}
}

func NewConcurrentModificationError() *AppError {
	return &AppError{
		Code:           ErrCodeConcurrentModification,
		Message:        "Concurrent modification detected, please retry the transaction",
		HTTPStatus:     http.StatusConflict,
		TelemetryLabel: "concurrent_modification",
	}
}

func NewTransactionFailedError(message string, err error) *AppError {
	return &AppError{
		Code:           ErrCodeTransactionFailed,
		Message:        message,
		HTTPStatus:     http.StatusBadRequest,
		Err:            err,
		TelemetryLabel: "transaction_failed",
	}
}

// General errors
func NewInvalidRequestError(message string) *AppError {
	return &AppError{
		Code:           ErrCodeInvalidRequest,
		Message:        message,
		HTTPStatus:     http.StatusBadRequest,
		TelemetryLabel: "invalid_request",
	}
}

func NewInternalError(message string, err error) *AppError {
	return &AppError{
		Code:           ErrCodeInternalError,
		Message:        message,
		HTTPStatus:     http.StatusInternalServerError,
		Err:            err,
		TelemetryLabel: "internal_error",
	}
}
