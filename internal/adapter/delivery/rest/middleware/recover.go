package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	resterror "github.com/GiaBao0510/CleanArchitecture-templates/internal/adapter/delivery/rest/errors"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/usecase/shared/apperror"
	"go.uber.org/zap"
)

// Bắt lỗi nghiêm trọng, không để lỗi này làm sập cả hệ thống
func Recover(logger *zap.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			defer func() {
				rec := recover()
				if rec == nil {
					return
				}
				if rec == http.ErrAbortHandler { // net/http dùng panic này có chủ đích: phải để nó đi tiếp
					panic(rec)
				}
				logger.Error("panic recovered", zap.Any("panic", rec),
					zap.String("request_id", RequestIDFromContext(r.Context())),
					zap.String("method", r.Method), zap.String("path", r.URL.Path),
					zap.ByteString("stack", debug.Stack()))
				resterror.Write(w, apperror.New(apperror.Internal, "internal error", fmt.Errorf("panic: %v", rec)))

			}()
			next.ServeHTTP(w, r)
		})
	}
}
