package server

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

type Component struct {
	Name string
	Run  func(ctx context.Context) error // chạy tới khi bị dừng hoặc lỗi
	Stop func(ctx context.Context) error // dừng êm trong thời hạn ctx
}

// Lifecycle quản lý vòng đời cleanup functions theo thứ tự LIFO (Last In First Out).
type Lifecycle struct {
	mu         sync.Mutex
	components []Component
}

func NewLifecycle() *Lifecycle {
	return &Lifecycle{}
}

// Thêm một cleanup function vào Lifecycle.
// Các function này sẽ được gọi theo thứ tự ngược lại khi Lifecycle được dọn dẹp.
func (l *Lifecycle) Add(c Component) {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.components = append(l.components, c)
}

// Run chặn tới khi mọi Component dừng. Dừng khi ctx hủy HOẶC một Component lỗi.
func (l *Lifecycle) Run(ctx context.Context, shutdownTimeout time.Duration) error {
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()

	errCh := make(chan error, len(l.components))
	var wg sync.WaitGroup
	for _, c := range l.components {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := c.Run(runCtx); err != nil {
				errCh <- fmt.Errorf("%s: %w", c.Name, err)
			}
		}()
	}

	var errs []error
	select {
	case <-ctx.Done():
	case err := <-errCh:
		errs = append(errs, err)
	}

	// thực hiện Đóng tài nguyên theo chiều ngược lại
	stopCtx, canncalStop := context.WithTimeout(context.Background(), shutdownTimeout)
	defer canncalStop()
	for i := len(l.components) - 1; i >= 0; i -- {
		if err := l.components[i].Stop(stopCtx); err != nil {
			errs = append(errs, fmt.Errorf("stop %s: %w", l.components[i].Name, err))
		}
	}
	cancelRun()

	done := make(chan struct{})
	go func() {wg.Wait(); close(done)} ()
	select{
	case <- done:
	case <- stopCtx.Done():
		errs = append(errs, errors.New("timeout waiting for components to stop"))
	}

	for { // gom nốt lỗi của component khác, không chặn
		select {
		case err := <- errCh:
			errs = append(errs, err)
		default:
			return errors.Join(errs...)
		}
	}
}

// ShutdownHTTP: dừng nhận request mới & chờ request hiện tại
func ShutdownHTTP(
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
