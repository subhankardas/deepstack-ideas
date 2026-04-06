package domain

// ErrCode represents a human-readable error code.
type ErrCode string

// Error codes
const (
	ErrCodeNotFound       ErrCode = "NOT_FOUND"
	ErrCodeInvalidRequest ErrCode = "INVALID_REQUEST"
	ErrCodeInternal       ErrCode = "INTERNAL_ERROR"
)

// Error messages
var errorMessages = map[ErrCode]string{
	ErrCodeNotFound:       "The requested resource was not found.",
	ErrCodeInvalidRequest: "The request is invalid.",
	ErrCodeInternal:       "An unexpected internal error occurred.",
}

// ErrorResponse represents a standardized error response.
type ErrorResponse struct {
	Code    ErrCode `json:"code"`
	Message string  `json:"message"`
}

// NewErrorResponse creates a new error response with a default message.
func NewErrorResponse(code ErrCode) *ErrorResponse {
	return &ErrorResponse{
		Code:    code,
		Message: errorMessages[code],
	}
}

// NewErrorResponseWithMessage creates a new error response with a custom message.
func NewErrorResponseWithMessage(code ErrCode, message string) *ErrorResponse {
	return &ErrorResponse{
		Code:    code,
		Message: message,
	}
}
