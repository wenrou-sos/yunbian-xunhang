package domain

import "fmt"

type ErrorCode string

const (
	CodeInvalid          ErrorCode = "invalid"
	CodeNotFound         ErrorCode = "not_found"
	CodeConflict         ErrorCode = "conflict"
	CodeForbidden        ErrorCode = "forbidden"
	CodeInvalidState     ErrorCode = "invalid_state"
	CodeRevisionConflict ErrorCode = "revision_conflict"
	CodeWeatherBlocked   ErrorCode = "weather_blocked"
	CodeCapability       ErrorCode = "capability_mismatch"
)

type Error struct {
	Code    ErrorCode
	Message string
	Details map[string]string
}

func (e *Error) Error() string { return e.Message }

func NewError(code ErrorCode, message string) *Error {
	return &Error{Code: code, Message: message, Details: map[string]string{}}
}

func Errorf(code ErrorCode, format string, args ...any) *Error {
	return NewError(code, fmt.Sprintf(format, args...))
}

func WithDetail(err *Error, key, value string) *Error {
	err.Details[key] = value
	return err
}
