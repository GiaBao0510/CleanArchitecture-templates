package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"sync"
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
	grpcAddr string
	logger *zap.Logger
	cleanup *server.Lifecycle
}

// Hàm khởi tạo
func NewAPI(
	cfg *config.Config,
	logger *zap.Logger,
	httpHandler http.Handler,
	grpcServer *grpc.Server,
	cleanup *server.Lifecycle,
) *API {
	
	return &API {
		httpServer: infraServer.NewHTTPServer(
			cfg.Http,
			httpHandler,
		),
		grpcServer: grpcServer,
		grpcAddr: cfg.GRPC.Address,
		logger: logger,
		cleanup: cleanup,
	}
}

// Khởi chạy lắng nghe dựa trên các Address
func(a *API) Run(ctx context.Context, timeout time.Duration) error {
	httpListener, err := net.Listen("tcp", a.httpServer.Addr)
	if err != nil {
		return fmt.Errorf("listen HTTP: %w", err)
	}

	grpcListener, err := net.Listen("tcp", a.grpcAddr)
	if err != nil {
		_ = httpListener.Close()
		return fmt.Errorf("listen gRPC: %w", err)
	}

	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)

	go func(){
		defer wg.Done()
		errCh <- a.httpServer.Serve(httpListener)
	}()

	go func() {
		defer wg.Done()
		errCh <- a.grpcServer.Serve(grpcListener)
	}()

	var runErr error
	select {
	case <- ctx.Done():
	case err := <- errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed){
			runErr = err
		}
		
	}

	// Không dùng lại ctx đã bị cancel để graceful shutdown
	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		a.logger.Error("HTTP shutdown failed", zap.Error(err))
		_ = a.httpServer.Close()
	}

	grpcDone := make(chan struct{})
	go func(){
		a.grpcServer.GetServiceInfo()
		close(grpcDone)
	}()

	done := make(chan struct{})
	go func() {a.grpcServer.GracefulStop(); close(done)}()

	select {
	case <- done:
	case <- shutdownCtx.Done():
		a.grpcServer.Stop()
		<-grpcDone
	}

	wg.Wait()

	if err := a.cleanup.Close(); err != nil {
		a.logger.Error("cleanup failed", zap.Error(err))
	}

	return runErr
}