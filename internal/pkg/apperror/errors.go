package apperror

import "fmt"

// AppError is a typed application error with HTTP status code.
type AppError struct {
	StatusCode int    `json:"-"`
	Code       string `json:"code"`
	Message    string `json:"error"`
}

func (e *AppError) Error() string {
	return e.Message
}

// Named constructors
func ValidationError(msg string) *AppError {
	return &AppError{StatusCode: 400, Code: "VALIDATION_ERROR", Message: msg}
}

func AuthError(msg string) *AppError {
	return &AppError{StatusCode: 401, Code: "AUTH_ERROR", Message: msg}
}

func ForbiddenError(msg string) *AppError {
	return &AppError{StatusCode: 403, Code: "FORBIDDEN", Message: msg}
}

func NotFoundError(resource string) *AppError {
	return &AppError{StatusCode: 404, Code: "NOT_FOUND", Message: resource + "不存在"}
}

func ConflictError(msg string) *AppError {
	return &AppError{StatusCode: 409, Code: "CONFLICT", Message: msg}
}

func RateLimitError() *AppError {
	return &AppError{StatusCode: 429, Code: "RATE_LIMIT", Message: "请求频率超限"}
}

func InternalError(msg string) *AppError {
	return &AppError{StatusCode: 500, Code: "INTERNAL_ERROR", Message: msg}
}

func WrapError(statusCode int, code string, msg string) *AppError {
	return &AppError{StatusCode: statusCode, Code: code, Message: msg}
}

func Errorf(statusCode int, code string, format string, args ...any) *AppError {
	return &AppError{StatusCode: statusCode, Code: code, Message: fmt.Sprintf(format, args...)}
}
