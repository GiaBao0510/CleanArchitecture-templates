package shared

import (
	"errors"
)

// ===== LOẠI lỗi (kind): apperror.From dựa vào đây để chọn status HTTP/gRPC =====
var (
	ErrInvalid       = errors.New("invalid")
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("conflict, retryable") // Xung đột giao dịch, có thể thử lại
)

// kindError giữ message riêng nhưng Unwrap về "kind"
type kindError struct {
	msg  string
	kind error
}

func (e *kindError) Error() string { return e.msg }
func (e *kindError) Unwrap() error { return e.kind }

// NewErr tạo lỗi có message riêng thuộc loại kind
func NewError(kind error, msg string) error { return &kindError{msg: msg, kind: kind} }

// Lỗi do adapter DB trả về: MỌI lỗi đều phải gắn với một kind.
var (
	ErrEmailAlreadyExists = NewError(ErrAlreadyExists, "email already exists")
	ErrInvalidID          = NewError(ErrInvalid, "Invalid ID error")
	ErrDBConflict         = NewError(ErrConflict, "database conflict, please retry")
)
