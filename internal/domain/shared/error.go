package shared

import (
	"errors"
	"fmt"
)

var (
	ErrInvalidReference   = fmt.Errorf("invalid reference") // Khóa ngoại không tồn tại / đang bị tham chiếu
	ErrInvalidData        = fmt.Errorf("invalid data")      // Vi phạm not null, check, sai định dạng
	ErrEmailAlreadyExists = fmt.Errorf("email already exists")
	ErrResourceInUse      = fmt.Errorf("resource is in use")
	ErrDBConflict         = fmt.Errorf("database conflict, please retry")

	ErrDBUnavailable = errors.New("database unavailable")
	ErrInvalidID     = errors.New("Invalid ID")
)

// ===== LOẠI lỗi (kind): apperror.From dựa vào đây để chọn status HTTP/gRPC =====
var (
	ErrInvalid       = errors.New("invalid")
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("conflict, retryable") // Xung đột giao dịch, có thể thử lại
)
