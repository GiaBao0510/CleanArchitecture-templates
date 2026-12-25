package middleware

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type ctxKey int

const (
	requestIDKey ctxKey = iota
	principalKey
)

const HeaderRequestID = "X-Request-ID"

// Đọc ID từ mỗi request
func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get(HeaderRequestID) // Đọc RequestID được truyền vào

		// Nếu RequestID không hợp lệ thì tạo mã requestID mới
		if !validRequestID(id) {
			id = uuid.NewString()
		}
		w.Header().Set(HeaderRequestID, id)
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), requestIDKey, id)))
	})
}

// Lấy RequestID từ context
func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// validRequestID: ≤64 ký tự [A-Za-z0-9-_.]. Client có thể gửi bất cứ thứ gì; ghi thẳng vào log
// thì kẻ xấu chèn được dòng log giả (log injection).
func validRequestID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for _, c := range id {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		default:
			return false

		}
	}

	return true
}
