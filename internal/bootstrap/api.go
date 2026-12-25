package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/config"
	"github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/server"
	infraServer "github.com/GiaBao0510/CleanArchitecture-templates/internal/infrastructure/server"
)

// struct API: đại diện cho tiến trình API của ứng dụng
type API struct {
	httpServer *http.Server
	grpcServer *grpc.Server
	grpcAddr   string
	logger     *zap.Logger
	cleanup    *server.Lifecycle
}

// Hàm khởi tạo
func NewAPI(
	cfg *config.Config,
	logger *zap.Logger,
	httpHandler http.Handler,
	grpcServer *grpc.Server,
	cleanup *server.Lifecycle,
) *API {

	return &API{
		httpServer: infraServer.NewHTTPServer(
			cfg.Http,
			httpHandler,
		),
		grpcServer: grpcServer,
		grpcAddr:   cfg.GRPC.Address,
		logger:     logger,
		cleanup:    cleanup,
	}
}

// Khởi chạy lắng nghe dựa trên các Address
func (a *API) Run(ctx context.Context, timeout time.Duration) error {
	// Mở cổng TRƯỚC khi chạy: cổng bị chiếm thì báo lỗi ngay.
	httpListener, err := net.Listen("tcp", a.httpServer.Addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}

	grpcListener, err := net.Listen("tcp", a.grpcAddr)
	if err != nil {
		_ = httpListener.Close()
		return fmt.Errorf("listen gRPC: %w", err)
	}

	lc := server.NewLifecycle()
	lc.Add(server.Component{
		Name: "http",
		Run: func(ctx context.Context) error {
			if err := a.httpServer.Serve(httpListener); !errors.Is(err, http.ErrServerClosed) {
				return err
			}
			return nil
		},
		Stop: func(ctx context.Context) error {
			if err := a.httpServer.Shutdown(ctx); err != nil {
				_ = a.httpServer.Close() // hết hạn thì buộc phải đóng
				return err
			}
			return nil
		},
	})
	lc.Add(server.Component{
		Name: "grpc",
		Run: func(ctx context.Context) error {
			return a.grpcServer.Serve(grpcListener)
		},
		Stop: func(ctx context.Context) error {
			done := make(chan struct{})
			go func() { a.grpcServer.GracefulStop(); close(done) }()
			select {
			case <-done:
			case <-ctx.Done():
				a.grpcServer.Stop() // hết hạn thì buộc phải đóng
			}
			return nil
		},
	})

	return lc.Run(ctx, timeout)
}
