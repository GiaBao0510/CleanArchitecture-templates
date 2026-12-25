package apperror

import (
	"context"
	"errors"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/domain/shared"
)

// Kind mô tả ý nghĩa của từng cấp ứng dụng
type Kind string

const (
	Invalid           Kind = "INVALID"
	NotFound          Kind = "NOT_FOUND"
	Conflict          Kind = "CONFLICT"
	Internal          Kind = "INTERNAL"
	BadRequest        Kind = "BAD_REQUEST"
	Unauthorized      Kind = "UNAUTHORIZED" // 401
	Forbidden         Kind = "FORBIDDEN"    // 403
	RateLimited       Kind = "RATE_LIMITED" // 429
	TooManyRequest    Kind = "TOO_MANY_REQUEST"
	Unauthenticated   Kind = "UNAUTHENTICATED"
	PermissionDenied  Kind = "PERMISSION_DENIED"
	ResourceExhausted Kind = "RESOURCE_EXHAUSTED"
)

// Lỗi ứng dụng được dùng chung cho các usecase, service, handler
type AppError struct {
	Kind    Kind
	Message string
	Cause   error
}

func (e *AppError) Error() string {
	return e.Message
}

// From chuyển lỗi domain hoặc lỗi thường thành lỗi ứng dụng.
func From(err error) error {
	var ae *AppError
	switch {
	case err == nil:
		return nil
	case errors.As(err, &ae): // đã là AppError thì giữ nguyên
		return err
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return err // để delivery map sang 499/504
	case errors.Is(err, shared.ErrInvalid):
		return New(Invalid, err.Error(), err)
	case errors.Is(err, shared.ErrNotFound):
		return New(NotFound, "resource not found", err)
	case errors.Is(err, shared.ErrAlreadyExists), errors.Is(err, shared.ErrConflict):
		return New(Conflict, "resource conflict", err)
	default:
		return New(Internal, "internal error", err)
	}
}

// Unwrap giữ lại lỗi gốc để errors.Is / errors.As hoạt động.
func (e *AppError) Unwrap() error {
	return e.Cause
}

// New tạo ra lỗi ứng dụng mới với kind, message và cause
func New(kind Kind, message string, cause error) error {
	return &AppError{
		Kind:    kind,
		Message: message,
		Cause:   cause,
	}
}

// KindOf cho phép delivery adapter phân loại lỗi
// mà không cần import từng domain cụ thể.
func KindOf(err error) Kind {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Kind
	}

	return Internal
}
