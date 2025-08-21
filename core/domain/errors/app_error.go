package errors

import "fmt"

type ErrorCode string

const (
	ERR_BAD_REQUEST           = "400"
	ERR_UNAUTHORIZED          = "401"
	ERR_FORBIDDEN             = "403"
	ERR_RESOURCE_NOT_FOUND    = "404"
	ERR_INTERNAL_SERVER_ERROR = "500"
)

type AppError struct {
	Message   string `json:"message"`
	ErrorCode string `json:"errorCode"`
	Err       error  `json:"-"`
}

func (s *AppError) Error() string {
	return fmt.Sprintf("[%s] caused by %v", s.Message, s.Err)
}

func (s *AppError) Unwrap() error {
	return s.Err
}

func ValidationError(message string, err error) *AppError {
	return &AppError{
		Message:   message,
		ErrorCode: "400",
		Err:       err,
	}
}

func Unauthorized(message string, err error) *AppError {
	return &AppError{
		Message:   message,
		ErrorCode: ERR_UNAUTHORIZED,
		Err:       err,
	}
}

func Forbidden(message string, err error) *AppError {
	return &AppError{
		Message:   message,
		ErrorCode: ERR_FORBIDDEN,
		Err:       err,
	}
}

func ResourceNotFound(message string, err error) *AppError {
	return &AppError{
		Message:   message,
		ErrorCode: ERR_RESOURCE_NOT_FOUND,
		Err:       err,
	}
}

func InternalServerError(message string, err error) *AppError {
	return &AppError{
		Message:   message,
		ErrorCode: ERR_INTERNAL_SERVER_ERROR,
		Err:       err,
	}
}
