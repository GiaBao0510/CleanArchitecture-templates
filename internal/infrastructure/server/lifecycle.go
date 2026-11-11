package server

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Lifecycle quản lý vòng đời cleanup functions theo thứ tự LIFO (Last In First Out).
type Lifecycle struct {
	mu sync.Mutex
	cleanups []func() error
}

func NewLifecycle() *Lifecycle{
	return &Lifecycle{}
}

// Thêm một cleanup function vào Lifecycle. 
// Các function này sẽ được gọi theo thứ tự ngược lại khi Lifecycle được dọn dẹp.
func(l *Lifecycle) Add(fn func() error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.cleanups = append(l.cleanups, fn)
}

// Hàm Close thực hiện đóng tài nguyên
func(l *Lifecycle) Close() error {
	l.mu.Lock()
	cleanups := l.cleanups
	l.cleanups = nil
	l.mu.Unlock()

	var firsErr error
	// Đóng tài nguyên theo chiều ngược lại
	for i := len(cleanups) - 1; i >= 0; i--{
		if err := cleanups[i](); err != nil && firsErr == nil {
			firsErr = err
		}
	}

	return firsErr
}

// ShutdownHTTP: dừng nhận request mới & chờ request hiện tại
func ShutdownHTTP (
	parent context.Context,
	shutdown func(context.Context) error,
	timeout time.Duration, 
) error {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	if err := shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown HTTP: %w", err)
	}

	return nil
}

